package p257

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p256"
	"math"
	"unsafe"
)

func Fn232(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var ab, b, ac, ad, t, c, e, ae, h, n, af, u, v, w, x, ag int32
	var y, f, ah, i, o, ai, z, A, B, C, aj, ak, D, j, al, k int32
	var p, am, E, F, G, an, H, g, ao, l, q, ap, I, J, K, L int32
	var aq, N, ar, as, at, au, av, aw, ax, ay int32
	var d, r, az, O, aA, aB, aC, aD, aE, P, aF, aG, aH, aI, aJ, s int64
	var aK, aL, aM, aN, aO, aP, Q, R, S, aQ, aR, aS, aT, aU, aV, T int64
	var aW, aX, U, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int64
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq int64
	var br, V int64
	var bs, bt, bu, bv, W, X, Y, bw, bx, by, bz, Z, aa float64
	ab = m.G0
	b = ab - 2544
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ac-(b+464)) < 131073 {
		goto c
	}
	Fn8678(m, b+464)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if base.I32_wrap_i64(r) == 0 {
		goto o
	}
	t = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bs = *(*float64)(unsafe.Add(a, uint32(l3)))
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if az == 7 {
		goto p
	}
	e = t
q:
	if e == 0 {
		h = t
		goto r
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	h = ae
r:
	if h == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[2])))
	if int32(uint32(n)>>16) != h {
		goto d
	}
	O = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	af = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	u = c + af
	v = n & 65535
	w = 3
	x = v << (uint(w) % 32)
	bt = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(u+x+n&65528)+8)) = bt
	*(*uint8)(unsafe.Add(a, uint32(u+v+x&524224))) = uint8(O)
	if uint32(base.I32_wrap_i64(O)) < uint32(w) {
		goto e
	}
	Fn10056(m, e)
	a = m.M
e:
	y = 0
	bu = *(*float64)(unsafe.Add(a, uint32(l3)))
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aE == 7 {
		goto s
	}
	f = y
t:
	if f == 0 {
		i = y
		goto u
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	i = ah
u:
	if i == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[3])))
	if int32(uint32(o)>>16) != i {
		goto f
	}
	P = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	z = c + ai
	A = o & 65535
	B = 3
	C = A << (uint(B) % 32)
	bv = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(z+C+o&65528)+8)) = bv
	*(*uint8)(unsafe.Add(a, uint32(z+A+C&524224))) = uint8(P)
	if uint32(base.I32_wrap_i64(P)) < uint32(B) {
		goto g
	}
	Fn10056(m, f)
	a = m.M
g:
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aJ
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = s
	W = *(*float64)(unsafe.Add(a, uint32(l3)))
	if 1 < uint64(s+-1) {
		goto v
	}
	X = *(*float64)(unsafe.Add(a, uint32(l4)))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) != 1 {
		goto b
	}
h:
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = W
	H = 0
	if r == 7 {
		goto w
	}
	g = H
x:
	if g == 0 {
		l = H
		goto y
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	l = ao
y:
	if l == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[4])))
	if int32(uint32(q)>>16) != l {
		goto i
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+456))
	ap = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	I = c + ap
	J = q & 65535
	K = 3
	L = J << (uint(K) % 32)
	by = *(*float64)(unsafe.Add(a, uint32(b)+448))
	*(*float64)(unsafe.Add(a, uint32(I+L+q&65528)+8)) = by
	*(*uint8)(unsafe.Add(a, uint32(I+J+L&524224))) = uint8(S)
	if uint32(base.I32_wrap_i64(S)) < uint32(K) {
		goto j
	}
	Fn10056(m, g)
	a = m.M
j:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aV
	N = c + l1
	T = int64(*(*uint8)(unsafe.Add(a, uint32(N)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = T
	bz = *(*float64)(unsafe.Add(a, uint32(N)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bz
	if T != 6 {
		goto z
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aX
	Fn8778(m, b+368, b+144)
	a = m.M
	U = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if 1 < uint64(U+-1) {
		goto A
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+368))
	aa = float64(0)
	if base.F64_gt(Z, aa)|base.F64_lt(Z, aa) == 1 {
		goto k
	}
l:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bp
	Fn9870(m, b+416, b+32, b+16, b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
m:
	ay = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ay == 0 {
		goto B
	}
	bq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = br
C:
	m.G0 = b + 2544
	return
a:
	return
o:
	Fn10017(m, 42, 96824)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	e = base.I32_trunc_sat_f64_u(bs)
	goto q
d:
	aA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aD
	Fn9166(m, b+2528, b+352, 430920, b+336, 4196832, 1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto e
s:
	f = base.I32_trunc_sat_f64_u(bu)
	goto t
f:
	aF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aI
	Fn9166(m, b+2528, b+320, 430904, b+304, 4196904, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto g
b:
	D = 0
	bw = *(*float64)(unsafe.Add(a, uint32(l3)))
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aM == 7 {
		goto D
	}
	j = D
E:
	if j == 0 {
		k = D
		goto F
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = al
F:
	if k == 0 {
		goto n
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[5])))
	if int32(uint32(p)>>16) != k {
		goto n
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	E = c + am
	F = p & 65535
	G = F << 3
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = aN
	bx = *(*float64)(unsafe.Add(a, uint32(E+G+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = bx
G:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Q
	goto h
v:
	if s == 0 {
		goto b
	}
	aK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aL
	ak = Fn10003(m, b+288)
	a = m.M
	if ak != 0 {
		goto h
	}
	goto b
D:
	j = base.I32_trunc_sat_f64_u(bw)
	goto E
n:
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aP
	Fn9162(m, b+2528, b+272, 428544, 4196976)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto G
w:
	g = base.I32_trunc_sat_f64_u(W)
	goto x
i:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aT
	Fn9166(m, b+2528, b+256, 428544, b+240, 4197048, 1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto j
z:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bb
	Fn10157(m, b+384, b+224, 96720, 6237240)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bj
	Fn9876(m, b+432, b+208, b+192, b+176, b+160)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto m
k:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a1
	Fn10157(m, b+400, b+112, 96720, 4197120)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a9
	Fn9876(m, b+416, b+96, b+80, b+64, b+48)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto m
A:
	if U == 0 {
		goto l
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aZ
	ar = Fn10003(m, b+128)
	a = m.M
	if ar == 0 {
		goto l
	}
	goto k
B:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
	goto C
}
func Fn268(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ad, b, ae, af, ag, ah, ai, p, c, f, aj, g, l, ak, q, r int32
	var s, al, am, an, ao, ap, aq, t, h, ar, i, n, as, u, v, w int32
	var at, au, av, aw, ax, d, x, j, ay, k, o, az, y, z, A, aA int32
	var aB, aC, aD, aE, aF, aG int32
	var e, aH, aI, B, aJ, aK, aL, aM, aN, aO, C, D, E, F, aP, aQ int64
	var G, aR, aS, H, I, aT, aU, aV, aW, aX, aY, aZ, a0, J, K, L int64
	var N, a1, a2, O, a3, a4, P, Q, a5, a6, a7, a8, a9, ba, R, S int64
	var bb, bc, T, bd, be, bf, bg, bh, bi, U int64
	var V, W, bj, bk, X, Y, bl, bm, Z, aa, bn, bo, ab, ac float64
	ad = m.G0
	b = ad - 2592
	m.G0 = b
	if 33030144 <= uint32(b+544) {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ae-(b+544)) < 131073 {
		goto e
	}
	Fn8678(m, b+544)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
e:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aI
	Fn10157(m, b+528, b+336, 128088, 3586848)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if 1 < uint64(B+-1) {
		goto n
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+528))
	W = float64(0)
	if base.F64_gt(V, W)|base.F64_lt(V, W) == 1 {
		goto f
	}
g:
	p = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bj = *(*float64)(unsafe.Add(a, uint32(l1)))
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aL == 7 {
		goto o
	}
	f = p
p:
	if f == 0 {
		g = p
		goto q
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = aj
q:
	if g == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[6])))
	if int32(uint32(l)>>16) != g {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	q = c + ak
	r = l & 65535
	s = r << 3
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aM
	bk = *(*float64)(unsafe.Add(a, uint32(q+s+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bk
r:
	C = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = D
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = E
	F = 4630122629401935872
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = C
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aP
	Fn9870(m, b+432, b+288, b+272, b+256)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if 1 < uint64(G+-1) {
		goto s
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+432))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) == 1 {
		goto i
	}
j:
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aW
	t = 0
	bl = *(*float64)(unsafe.Add(a, uint32(l1)))
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aX == 7 {
		goto t
	}
	h = t
u:
	if h == 0 {
		i = t
		goto v
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = ar
v:
	if i == 0 {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[7])))
	if int32(uint32(n)>>16) != i {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	u = c + as
	v = n & 65535
	w = v << 3
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(u+v+w&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aY
	bm = *(*float64)(unsafe.Add(a, uint32(u+w+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bm
w:
	J = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = K
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = L
	N = 4625478292286210048
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a1
	Fn9870(m, b+384, b+176, b+160, b+144)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if 1 < uint64(O+-1) {
		goto x
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+384))
	aa = float64(0)
	if base.F64_gt(Z, aa)|base.F64_lt(Z, aa) == 1 {
		goto l
	}
	d = c
b:
	x = 0
	bn = *(*float64)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a7 == 7 {
		goto y
	}
	j = x
z:
	if j == 0 {
		k = x
		goto A
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(d+j)+6)))
	k = ay
A:
	if k == 0 {
		goto m
	}
	o = *(*int32)(unsafe.Add(a, uint32(d+k<<2&28)+uint32(_consts[8])))
	if int32(uint32(o)>>16) != k {
		goto m
	}
	az = *(*int32)(unsafe.Add(a, uint32(d+j)+12))
	y = d + az
	z = o & 65535
	A = z << 3
	a8 = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a8
	bo = *(*float64)(unsafe.Add(a, uint32(y+A+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bo
B:
	R = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = R
	bb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bc
	Fn9881(m, b+464, b+64, b+48)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if 1 < uint64(T+-1) {
		goto C
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+464))
	ac = float64(0)
	if base.F64_gt(ab, ac)|base.F64_lt(ab, ac) == 1 {
		goto c
	}
d:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
	m.G0 = b + 2592
	return
a:
	return
D:
	Fn10017(m, 42, 96824)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn10017(m, 42, 96824)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	d = ai
	goto b
n:
	if B == 0 {
		goto g
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aK
	ah = Fn10003(m, b+320)
	a = m.M
	if ah == 0 {
		goto g
	}
	goto f
o:
	f = base.I32_trunc_sat_f64_u(bj)
	goto p
h:
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aO
	Fn9162(m, b+448, b+304, 264544, 3586920)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto r
i:
	ao = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ao == 0 {
		goto F
	}
	H = 2
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = H
	I = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = I
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = H
	Fn9166(m, b+496, b+224, 143928, b+208, 3586992, 1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	d = c
	goto b
s:
	if G == 0 {
		goto j
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aS
	an = Fn10003(m, b+240)
	a = m.M
	if an == 0 {
		goto j
	}
	goto i
F:
	Fn10017(m, 42, 96824)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	h = base.I32_trunc_sat_f64_u(bl)
	goto u
k:
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a0
	Fn9162(m, b+448, b+192, 264544, 3587064)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto w
l:
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aw == 0 {
		goto E
	}
	P = 2
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = P
	Q = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = Q
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a5
	Fn9166(m, b+448, b+112, 128088, b+96, 3587136, 1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	d = c
	goto b
x:
	if O == 0 {
		d = c
		goto b
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a4
	av = Fn10003(m, b+128)
	a = m.M
	if av == 0 {
		d = c
		goto b
	}
	goto l
y:
	j = base.I32_trunc_sat_f64_u(bn)
	goto z
m:
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ba
	Fn9162(m, b+448, b+80, 306272, 3587208)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto B
c:
	aD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aD == 0 {
		goto D
	}
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b))) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bi
	Fn9166(m, b+448, b+16, 127912, b, 3587280, 1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto d
C:
	if T == 0 {
		goto d
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = be
	aC = Fn10003(m, b+32)
	a = m.M
	if aC == 0 {
		goto d
	}
	goto c
	goto c
}
func Fn513(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var S, b, T, U, V, W, X, d, h, c, Y, Z, aa, i, ab, ac int32
	var ad, j, ae, af, ag, k, ah, ai, aj, l, ak, al, am, n, o, an int32
	var ao, ap, aq, p, ar, as, q, at, au, av, aw int32
	var e, r, ax, ay, s, t, az, aA, aB, aC, u, aD, aE, v, w, aF int64
	var aG, x, y, aH, aI, z, A, aJ, aK, B, C, aL, aM, D, E, aN int64
	var aO, F, G, aP, aQ, H, I, aR, aS, J, K, L, aT, f, aU, aV int64
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, N, O, a8, a9 int64
	var P, Q, ba, bb, g, R, bc float64
	S = m.G0
	b = S - 2752
	m.G0 = b
	if 33030144 <= uint32(b+704) {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(T-(b+704)) < 131073 {
		goto f
	}
	Fn8678(m, b+704)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto d
	}
f:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = e
	r = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(r+-1) {
		goto g
	}
	P = *(*float64)(unsafe.Add(a, uint32(l4)))
	Q = float64(0)
	if base.F64_gt(P, Q)|base.F64_lt(P, Q) != 1 {
		goto e
	}
h:
	aB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aC
	Fn10157(m, b+688, b+432, 97528, 2643720)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if d|128 != 195 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	ba = *(*float64)(unsafe.Add(a, uint32(b)+688))
	c = h + base.I32_trunc_sat_f64_u(ba)
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	switch Y + -11 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	case 7:
		goto l
	case 8:
		goto m
	case 12:
		goto n
	}
a:
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aw == 0 {
		goto o
	}
	N = 2
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = N
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a9
	Fn10004(m, l0, b+48, b+32)
	a = m.M
c:
	m.G0 = b + 2752
	return
d:
	return
e:
	W = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if W == 0 {
		goto p
	}
	s = 2
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = s
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aA
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto c
g:
	if r == 0 {
		goto e
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ay
	V = Fn10003(m, b+448)
	a = m.M
	if V != 0 {
		goto h
	}
	goto e
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
b:
	K = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(K == 0) == 0 {
		goto q
	}
	g = float64(1)
r:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = g
	R = float64(0)
	if base.F64_gt(g, R)|base.F64_lt(g, R) != 0 {
		goto s
	}
	q = h + l1
	bc = *(*float64)(unsafe.Add(a, uint32(q)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = bc
	L = int64(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = L
	aT = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aT
	Fn10157(m, b+656, b+160, 6328, 2643792)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto d
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	aU = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aZ
	Fn9876(m, b+480, b+144, b+128, b+112, b+96)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto d
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = a1
s:
	av = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if av == 0 {
		goto t
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a5
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto c
u:
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = I
	aR = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aS
	J = 4681508855081861120
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = I
	as = Fn10130(m, b+224, b+208)
	a = m.M
	if as == 0 {
		goto a
	}
	goto b
k:
	if d != 195 {
		goto v
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	p = ap
w:
	if p != 84 {
		goto a
	}
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = G
	aP = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aQ
	H = 4681489613628375040
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = G
	ar = Fn10130(m, b+416, b+400)
	a = m.M
	if ar != 0 {
		goto b
	}
	goto a
i:
	if d != 195 {
		goto x
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	n = al
y:
	o = n & 65535
	if o == 83 {
		goto z
	}
	if o != 67 {
		goto a
	}
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = C
	aL = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aM
	D = 4681501158500466688
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = C
	an = Fn10130(m, b+352, b+336)
	a = m.M
	if an == 0 {
		goto a
	}
	goto b
n:
	if d != 195 {
		goto A
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	l = ai
B:
	if l != 65 {
		goto a
	}
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = A
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aK
	B = 4681460476570238976
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = A
	ak = Fn10130(m, b+320, b+304)
	a = m.M
	if ak == 0 {
		goto a
	}
	goto b
j:
	if d != 195 {
		goto C
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	k = af
D:
	if k != 79 {
		goto a
	}
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = y
	aH = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aI
	z = 4681506106302791680
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = y
	ah = Fn10130(m, b+288, b+272)
	a = m.M
	if ah == 0 {
		goto a
	}
	goto b
l:
	if d != 195 {
		goto E
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	j = ac
F:
	switch j&65535 + -67 {
	case 0:
		goto G
	default:
		goto a
	case 3:
		goto u
	}
m:
	if d != 195 {
		goto H
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	i = Z
I:
	if i != 70 {
		goto a
	}
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = u
	aD = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aE
	v = 4681507205814419456
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = u
	ab = Fn10130(m, b+192, b+176)
	a = m.M
	if ab == 0 {
		goto a
	}
	goto b
H:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	i = aa
	goto I
E:
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	j = ad
	goto F
G:
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = w
	aF = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aG
	x = 4681510504349302784
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = w
	ae = Fn10130(m, b+256, b+240)
	a = m.M
	if ae == 0 {
		goto a
	}
	goto b
C:
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	k = ag
	goto D
A:
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	l = aj
	goto B
x:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	n = am
	goto y
z:
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = E
	aN = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aO
	F = 4681502258012094464
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = E
	ao = Fn10130(m, b+384, b+368)
	a = m.M
	if ao == 0 {
		goto a
	}
	goto b
v:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	p = aq
	goto w
q:
	bb = *(*float64)(unsafe.Add(a, uint32(l5)))
	g = base.F64_convert_i32_u(base.B2i32(K == 7) & base.B2i32(base.I32_trunc_sat_f64_u(bb) == 0))
	goto r
t:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a7
	goto c
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
}
func Fn788(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var X, b, Y, Z, aa, ab, p, f, q, ac, g, i, ad, c, r, ae int32
	var af, ag, ah, ai, j, s, t, l, aj, ak, al, u, am, v, n, an int32
	var ao, ap, aq, ar, as, at, w, h, au, k, o, av, x, y, z, A int32
	var aw, ax, ay, az, aA int32
	var d, B, aB, aC, aD, aE, C, aF, aG, aH, aI, aJ, aK, aL, aM, aN int64
	var D, aO, aP, aQ, aR, E, aS, aT, aU, aV, aW, aX, aY, F, G, aZ int64
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, H, I, bb, bc, bd int64
	var be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, J, K, e int64
	var L, br, bs, bt, N, bu, bv, bw, bx int64
	var O, P, Q, by, R, S, bz, T, U, V, W, bA, bB float64
	X = m.G0
	b = X - 2688
	m.G0 = b
	if 33030144 <= uint32(b+624) {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Y-(b+624)) < 131073 {
		goto f
	}
	Fn8678(m, b+624)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(B+-1) {
		goto m
	}
	O = *(*float64)(unsafe.Add(a, uint32(l2)))
	P = float64(0)
	if base.F64_gt(O, P)|base.F64_lt(O, P) == 1 {
		goto g
	}
h:
	Fn10017(m, 42, 898656)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aE
	Fn8752(m, b+608, b+416)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	p = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	q = Fn10106(m, p, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+q))) = p
	Q = base.F64_convert_i32_u(q)
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = Q
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = C
	aF = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aH
	Fn9212(m, b+2672, b+400, b+384)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aJ
	g = b + 544
	i = b + 368
	ad = m.G0
	c = ad - 48
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if r == 6 {
		goto n
	}
	if r != 33 {
		goto o
	}
	aK = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aL
	Fn8721(m, c+32, c+16)
	a = m.M
	aM = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = aN
	Fn8779(m, g, c)
	a = m.M
i:
	m.G0 = c + 48
	D = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if 1 < uint64(D+-1) {
		goto p
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+544))
	S = float64(0)
	if base.F64_gt(R, S)|base.F64_lt(R, S) == 1 {
		goto j
	}
k:
	Fn10017(m, 42, 243880)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if B == 0 {
		goto h
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aC
	aa = Fn10003(m, b+432)
	a = m.M
	if aa == 0 {
		goto h
	}
	goto g
n:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	by = *(*float64)(unsafe.Add(a, uint32(i)))
	af = *(*int32)(unsafe.Add(a, uint32(ae+base.I32_trunc_sat_f64_u(by))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[9]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(ag)>>4) & 1)
	goto i
o:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto i
j:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aR
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = Q
	aS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	aW = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = E
	Fn9894(m, b+592, b+336, b+320, b+304, b+288)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aY
	j = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if j < 6 {
		goto b
	}
	if j&2147483519 == 67 {
		goto b
	}
	bz = *(*float64)(unsafe.Add(a, uint32(b)+592))
	s = 0
	if base.B2i32(j != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bz) != s) == s {
		goto b
	}
	F = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	T = *(*float64)(unsafe.Add(a, uint32(l3)))
	U = *(*float64)(unsafe.Add(a, uint32(b)+592))
	G = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if G != 1 {
		goto q
	}
	if F != 1 {
		goto c
	}
	if base.F64_ne(U, T) != 0 {
		goto c
	}
b:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ar == 0 {
		goto r
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bq
	J = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = J
	K = 6
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = K
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e
	L = 7
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	Fn8869(m, b+2672, b+64, b+48, b+32)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bs
	at = *(*int32)(unsafe.Add(a, uint32(b)+616))
	if at == 0 {
		goto s
	}
	w = 0
	bA = *(*float64)(unsafe.Add(a, uint32(b)+608))
	bt = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if bt == 7 {
		goto t
	}
	h = w
u:
	if h == 0 {
		k = w
		goto v
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(f+h)+6)))
	k = au
v:
	if k == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(f+k<<2&28)+uint32(_consts[10])))
	if int32(uint32(o)>>16) != k {
		goto l
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+600))
	av = *(*int32)(unsafe.Add(a, uint32(f+h)+12))
	x = f + av
	y = o & 65535
	z = 3
	A = y << (uint(z) % 32)
	bB = *(*float64)(unsafe.Add(a, uint32(b)+592))
	*(*float64)(unsafe.Add(a, uint32(x+A+o&65528)+8)) = bB
	*(*uint8)(unsafe.Add(a, uint32(x+y+A&524224))) = uint8(N)
	if uint32(base.I32_wrap_i64(N)) < uint32(z) {
		goto e
	}
	Fn10056(m, h)
	a = m.M
e:
	m.G0 = b + 2688
	return
p:
	if D == 0 {
		goto k
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aP
	ah = Fn10003(m, b+352)
	a = m.M
	if ah == 0 {
		goto k
	}
	goto j
c:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a8
	Fn10157(m, b+576, b+208, 376, 6161136)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	u = j + -6
	if 27 < uint32(u) {
		goto d
	}
	if int32(1)<<(uint(u)%32)&134217731 == 0 {
		goto d
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ba
	Fn8763(m, b+512, b+192)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+512))
	H = *(*int64)(unsafe.Add(a, uint32(b)+584))
	W = *(*float64)(unsafe.Add(a, uint32(b)+576))
	I = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if I != 1 {
		goto w
	}
	if H != 1 {
		goto b
	}
	if base.F64_eq(V, W) != 0 {
		goto d
	}
	goto b
q:
	t = base.I32_wrap_i64(F)
	l = base.I32_wrap_i64(G)
	if l&-129 != 67 {
		goto x
	}
	if t&-129 == 67 {
		goto y
	}
x:
	if l != t {
		goto c
	}
	if l != 4 {
		goto z
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a2
	aj = Fn10146(m, b+272, b+256)
	a = m.M
	if aj != 0 {
		goto c
	}
	goto b
y:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a6
	ak = Fn10130(m, b+240, b+224)
	a = m.M
	if ak != 0 {
		goto b
	}
	goto c
z:
	if base.I32_trunc_sat_f64_u(U) != base.I32_trunc_sat_f64_u(T) {
		goto c
	}
	goto b
d:
	bj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bk
	Fn8763(m, b+496, b+112)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bo
	Fn9299(m, b+2672, b+96, b+80)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
w:
	v = base.I32_wrap_i64(H)
	n = base.I32_wrap_i64(I)
	if n&-129 != 67 {
		goto A
	}
	if v&-129 == 67 {
		goto B
	}
A:
	if n != v {
		goto b
	}
	if n != 4 {
		goto C
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = be
	an = Fn10146(m, b+176, b+160)
	a = m.M
	if an == 0 {
		goto d
	}
	goto b
B:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bi
	ao = Fn10130(m, b+144, b+128)
	a = m.M
	if ao == 0 {
		goto b
	}
	goto d
C:
	if base.I32_trunc_sat_f64_u(V) == base.I32_trunc_sat_f64_u(W) {
		goto d
	}
	goto b
s:
	Fn10017(m, 42, 96824)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn10017(m, 43, 262008)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	h = base.I32_trunc_sat_f64_u(bA)
	goto u
l:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b))) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bx
	Fn9166(m, b+2672, b+16, 455248, b, 6161208, 1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn918(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var P, b, Q, R, S, T, U, d, e, s, V, W, X, Y, t, f int32
	var Z, g, o, aa, u, v, w, ab, ac, ad, ae, af, x, h, i, ag int32
	var j, p, ah, y, z, A, ai, aj int32
	var c, ak, al, am, an, q, ao, ap, aq, ar, as, at, au, av, aw, r int64
	var ax, ay, k, az, aA, aB, aC, aD, aE, B, C, aF, aG, D, l, aH int64
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, E, F, aT, aU, n int64
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, G, a7, a8, a9 int64
	var ba, bb, bc, H, I, bd, be int64
	var J, K, L, bf, bg, N, O, bh, bi, bj, bk, bl float64
	P = m.G0
	b = P - 2704
	m.G0 = b
	if 33030144 <= uint32(b+656) {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Q-(b+656)) < 131073 {
		goto b
	}
	Fn8678(m, b+656)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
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
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = al
	Fn10157(m, b+624, b+400, 721928, 5777160)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = an
	Fn10157(m, b+608, b+384, 317016, 5777232)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = q
	ao = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ao
	if 1 < uint64(q+-1) {
		goto i
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+608))
	K = float64(0)
	if base.F64_gt(J, K)|base.F64_lt(J, K) == 1 {
		goto c
	}
d:
	x = 0
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	bk = *(*float64)(unsafe.Add(a, uint32(l2)))
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a9 == 7 {
		goto j
	}
	i = x
k:
	if i == 0 {
		j = x
		goto l
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(h+i)+6)))
	j = ag
l:
	if j == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(h+j<<2&28)+uint32(_consts[11])))
	if int32(uint32(p)>>16) != j {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h+i)+12))
	y = h + ah
	z = p & 65535
	A = z << 3
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ba
	bl = *(*float64)(unsafe.Add(a, uint32(y+A+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = bl
f:
	H = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	bd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = be
	Fn9900(m, l0, b+16, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
m:
	m.G0 = b + 2704
	return
a:
	return
c:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 37
	L = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = L
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = d + l1
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ar
	bf = *(*float64)(unsafe.Add(a, uint32(e)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bf
	s = b + 480
	Fn9120(m, s, 2)
	a = m.M
	as = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = as
	bg = *(*float64)(unsafe.Add(a, uint32(b)+480))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bg
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aw
	Fn9900(m, s, b+352, b+336)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if r == 0 {
		goto g
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+480))
	if r != 7 {
		goto n
	}
	if base.I32_trunc_sat_f64_u(N) == 0 {
		goto g
	}
n:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = N
o:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = k
	az = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = k
	aB = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aE
	Fn9876(m, b+592, b+320, b+304, b+288, b+272)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = B
	C = 4682414852663148544
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = B
	aF = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aG
	Fn8736(m, b+480, b+256, b+240)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = L
	D = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = D
	O = *(*float64)(unsafe.Add(a, uint32(e)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = O
	Fn9120(m, b+560, 2)
	a = m.M
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	aH = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aM
	Fn9876(m, b+480, b+224, b+208, b+192, b+176)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aO
	t = 0
	bh = *(*float64)(unsafe.Add(a, uint32(l2)))
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aP == 7 {
		goto p
	}
	f = t
q:
	if f == 0 {
		g = t
		goto r
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(d+f)+6)))
	g = Z
r:
	if g == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(d+g<<2&28)+uint32(_consts[12])))
	if int32(uint32(o)>>16) != g {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d+f)+12))
	u = d + aa
	v = o & 65535
	w = v << 3
	aQ = int64(*(*uint8)(unsafe.Add(a, uint32(u+v+w&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aQ
	bi = *(*float64)(unsafe.Add(a, uint32(u+w+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = bi
s:
	E = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = E
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aU
	Fn9900(m, b+496, b+144, b+128)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	aV = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a0
	Fn9876(m, b+528, b+112, b+96, b+80, b+64)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a2
	Fn9551(m, b+480, b+48)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a4
	bj = *(*float64)(unsafe.Add(a, uint32(b)+624))
	af = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(bj))))
	if af == 0 {
		goto t
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = a6
u:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a8
	goto m
i:
	if q == 0 {
		goto d
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aq
	U = Fn10003(m, b+368)
	a = m.M
	if U == 0 {
		goto d
	}
	goto c
g:
	Fn9120(m, b+544, 2)
	a = m.M
	ax = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ay
	goto o
p:
	f = base.I32_trunc_sat_f64_u(bh)
	goto q
h:
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aS
	Fn9162(m, b+480, b+160, 440760, 5777304)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto s
t:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = G
	goto u
j:
	i = base.I32_trunc_sat_f64_u(bk)
	goto k
e:
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bc
	Fn9162(m, b+480, b+32, 440760, 5777376)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var X, b, Y, Z, aa, ab, p, f, q, ac, g, i, ad, c, r, ae int32
	var af, ag, ah, ai, j, s, t, l, aj, ak, al, u, am, v, n, an int32
	var ao, ap, aq, ar, as, at, w, h, au, k, o, av, x, y, z, A int32
	var aw, ax, ay, az, aA int32
	var d, B, aB, aC, aD, aE, C, aF, aG, aH, aI, aJ, aK, aL, aM, aN int64
	var D, aO, aP, aQ, aR, E, aS, aT, aU, aV, aW, aX, aY, F, G, aZ int64
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, H, I, bb, bc, bd int64
	var be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, J, K, e int64
	var L, br, bs, bt, N, bu, bv, bw, bx int64
	var O, P, Q, by, R, S, bz, T, U, V, W, bA, bB float64
	X = m.G0
	b = X - 2688
	m.G0 = b
	if 33030144 <= uint32(b+624) {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Y-(b+624)) < 131073 {
		goto f
	}
	Fn8678(m, b+624)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(B+-1) {
		goto m
	}
	O = *(*float64)(unsafe.Add(a, uint32(l2)))
	P = float64(0)
	if base.F64_gt(O, P)|base.F64_lt(O, P) == 1 {
		goto g
	}
h:
	Fn10017(m, 42, 873080)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aE
	Fn8752(m, b+608, b+416)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	p = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	q = Fn10106(m, p, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+q))) = p
	Q = base.F64_convert_i32_u(q)
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = Q
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = C
	aF = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aH
	Fn9212(m, b+2672, b+400, b+384)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aJ
	g = b + 544
	i = b + 368
	ad = m.G0
	c = ad - 48
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if r == 6 {
		goto n
	}
	if r != 33 {
		goto o
	}
	aK = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aL
	Fn8721(m, c+32, c+16)
	a = m.M
	aM = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = aN
	Fn8779(m, g, c)
	a = m.M
i:
	m.G0 = c + 48
	D = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if 1 < uint64(D+-1) {
		goto p
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+544))
	S = float64(0)
	if base.F64_gt(R, S)|base.F64_lt(R, S) == 1 {
		goto j
	}
k:
	Fn10017(m, 42, 243880)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if B == 0 {
		goto h
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aC
	aa = Fn10003(m, b+432)
	a = m.M
	if aa == 0 {
		goto h
	}
	goto g
n:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	by = *(*float64)(unsafe.Add(a, uint32(i)))
	af = *(*int32)(unsafe.Add(a, uint32(ae+base.I32_trunc_sat_f64_u(by))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[9]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(ag)>>4) & 1)
	goto i
o:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto i
j:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aR
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = Q
	aS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	aW = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = E
	Fn9894(m, b+592, b+336, b+320, b+304, b+288)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aY
	j = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if j < 6 {
		goto b
	}
	if j&2147483519 == 67 {
		goto b
	}
	bz = *(*float64)(unsafe.Add(a, uint32(b)+592))
	s = 0
	if base.B2i32(j != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bz) != s) == s {
		goto b
	}
	F = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	T = *(*float64)(unsafe.Add(a, uint32(l3)))
	U = *(*float64)(unsafe.Add(a, uint32(b)+592))
	G = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if G != 1 {
		goto q
	}
	if F != 1 {
		goto c
	}
	if base.F64_ne(U, T) != 0 {
		goto c
	}
b:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ar == 0 {
		goto r
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bq
	J = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = J
	K = 6
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = K
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e
	L = 7
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	Fn8869(m, b+2672, b+64, b+48, b+32)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bs
	at = *(*int32)(unsafe.Add(a, uint32(b)+616))
	if at == 0 {
		goto s
	}
	w = 0
	bA = *(*float64)(unsafe.Add(a, uint32(b)+608))
	bt = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if bt == 7 {
		goto t
	}
	h = w
u:
	if h == 0 {
		k = w
		goto v
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(f+h)+6)))
	k = au
v:
	if k == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(f+k<<2&28)+uint32(_consts[13])))
	if int32(uint32(o)>>16) != k {
		goto l
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+600))
	av = *(*int32)(unsafe.Add(a, uint32(f+h)+12))
	x = f + av
	y = o & 65535
	z = 3
	A = y << (uint(z) % 32)
	bB = *(*float64)(unsafe.Add(a, uint32(b)+592))
	*(*float64)(unsafe.Add(a, uint32(x+A+o&65528)+8)) = bB
	*(*uint8)(unsafe.Add(a, uint32(x+y+A&524224))) = uint8(N)
	if uint32(base.I32_wrap_i64(N)) < uint32(z) {
		goto e
	}
	Fn10056(m, h)
	a = m.M
e:
	m.G0 = b + 2688
	return
p:
	if D == 0 {
		goto k
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aP
	ah = Fn10003(m, b+352)
	a = m.M
	if ah == 0 {
		goto k
	}
	goto j
c:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a8
	Fn10157(m, b+576, b+208, 376, 5939232)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	u = j + -6
	if 27 < uint32(u) {
		goto d
	}
	if int32(1)<<(uint(u)%32)&134217731 == 0 {
		goto d
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ba
	Fn8763(m, b+512, b+192)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+512))
	H = *(*int64)(unsafe.Add(a, uint32(b)+584))
	W = *(*float64)(unsafe.Add(a, uint32(b)+576))
	I = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if I != 1 {
		goto w
	}
	if H != 1 {
		goto b
	}
	if base.F64_eq(V, W) != 0 {
		goto d
	}
	goto b
q:
	t = base.I32_wrap_i64(F)
	l = base.I32_wrap_i64(G)
	if l&-129 != 67 {
		goto x
	}
	if t&-129 == 67 {
		goto y
	}
x:
	if l != t {
		goto c
	}
	if l != 4 {
		goto z
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a2
	aj = Fn10146(m, b+272, b+256)
	a = m.M
	if aj != 0 {
		goto c
	}
	goto b
y:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a6
	ak = Fn10130(m, b+240, b+224)
	a = m.M
	if ak != 0 {
		goto b
	}
	goto c
z:
	if base.I32_trunc_sat_f64_u(U) != base.I32_trunc_sat_f64_u(T) {
		goto c
	}
	goto b
d:
	bj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bk
	Fn8763(m, b+496, b+112)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bo
	Fn9299(m, b+2672, b+96, b+80)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
w:
	v = base.I32_wrap_i64(H)
	n = base.I32_wrap_i64(I)
	if n&-129 != 67 {
		goto A
	}
	if v&-129 == 67 {
		goto B
	}
A:
	if n != v {
		goto b
	}
	if n != 4 {
		goto C
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = be
	an = Fn10146(m, b+176, b+160)
	a = m.M
	if an == 0 {
		goto d
	}
	goto b
B:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bi
	ao = Fn10130(m, b+144, b+128)
	a = m.M
	if ao == 0 {
		goto b
	}
	goto d
C:
	if base.I32_trunc_sat_f64_u(V) == base.I32_trunc_sat_f64_u(W) {
		goto d
	}
	goto b
s:
	Fn10017(m, 42, 96824)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn10017(m, 43, 262008)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	h = base.I32_trunc_sat_f64_u(bA)
	goto u
l:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b))) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bx
	Fn9166(m, b+2672, b+16, 677776, b, 5939304, 1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var Y, b, Z, aa, A, o, d, ab, B, ac, ad, e, ae, af, ag, ah int32
	var ai, aj int32
	var j, ak, al, p, am, C, an, ao, ap, aq, ar, D, as, q, r, at int64
	var s, au, k, E, F, G, av, t, l, H, I, J, aw, u, K, L int64
	var N, ax, v, ay, az, aA, aB, aC, aD, aE, aF, aG, w, aH, n, O int64
	var P, Q, aI, x, R, S, T, aJ, y, U, V, W, X, aK, z, aL int64
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int64
	var f, aX, aY, aZ, a0, g, c, a1, h, i float64
	Y = m.G0
	b = Y - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Z-(b+448)) < 131073 {
		goto h
	}
	Fn8678(m, b+448)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
h:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = j
	ak = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = al
	f = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	A = 3
	Fn9120(m, b+400, A)
	a = m.M
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = *(*float64)(unsafe.Add(a, uint32(b)+400))
	d = o + base.I32_trunc_sat_f64_u(aX)
	ab = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(p)
	am = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(am)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681914574872510464
	aY = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = aY
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(A)
	B = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[14])))
	if B != 0 {
		goto o
	}
	ac = Fn10115(m, 183696)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(ac)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	an = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ap
	Fn9394(m, b+352, b+192, 2170104, b+176)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
p:
	e = o + l1
	aZ = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aZ
	aq = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ar
	D = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	as = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	Fn10157(m, b+352, b+160, 104456, 2785344)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	at = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = at
	a0 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	Fn10157(m, b+352, b+144, 130592, 2785416)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	au = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = au
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	g = *(*float64)(unsafe.Add(a, uint32(b)+400))
	E = s + -1
	if 3 < uint64(E) {
		goto b
	}
	switch base.I32_wrap_i64(E) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto q
	}
	F = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(F) {
		goto r
	}
	G = F
s:
	t = G
i:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	c = *(*float64)(unsafe.Add(a, uint32(b)+432))
	l = *(*int64)(unsafe.Add(a, uint32(b)+440))
	H = l + -1
	if 3 < uint64(H) {
		goto c
	}
	switch base.I32_wrap_i64(H) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto t
	}
	I = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(I) {
		goto u
	}
	J = I
v:
	u = J
j:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = -536561674224096
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = u
	K = p + -1
	if 3 < uint64(K) {
		goto d
	}
	switch base.I32_wrap_i64(K) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto w
	}
	L = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(L) {
		goto x
	}
	N = L
y:
	v = N
k:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = v
	ay = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aD
	Fn9895(m, b+352, b+128, b+112, b+96, 5, b+280)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aE
	a1 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a1
	aF = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aG
	Fn10157(m, b+352, b+80, 3152, 2785488)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = w
	aH = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aH
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	h = *(*float64)(unsafe.Add(a, uint32(b)+400))
	O = w + -1
	if 3 < uint64(O) {
		goto e
	}
	switch base.I32_wrap_i64(O) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto z
	}
	P = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(P) {
		goto A
	}
	Q = P
B:
	x = Q
l:
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = x
	R = l + -1
	if 3 < uint64(R) {
		goto f
	}
	switch base.I32_wrap_i64(R) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto C
	}
	S = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(S) {
		goto D
	}
	T = S
E:
	y = T
m:
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = -536561674351536
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = y
	i = *(*float64)(unsafe.Add(a, uint32(l5)))
	U = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	V = U + -1
	if 3 < uint64(V) {
		goto g
	}
	switch base.I32_wrap_i64(V) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto F
	}
	W = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(W) {
		goto G
	}
	X = W
H:
	z = X
n:
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	aL = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aQ
	Fn9895(m, b+352, b+64, b+48, b+32, 5, b+208)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aj == 0 {
		goto I
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	Fn10004(m, l0, b+16, b)
	a = m.M
J:
	m.G0 = b + 2496
	return
a:
	return
o:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(B)
	goto p
b:
	t = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto i
q:
	if base.F64_ge(g, float64(0)) == 0 {
		goto K
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
K:
	av = Fn9997(m, g)
	a = m.M
	t = av
	goto i
r:
	G = 9221120237041090560
	goto s
c:
	u = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto j
t:
	if base.F64_ge(c, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
L:
	aw = Fn9997(m, c)
	a = m.M
	u = aw
	goto j
u:
	J = 9221120237041090560
	goto v
d:
	v = p<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto k
w:
	if base.F64_ge(f, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto d
	}
M:
	ax = Fn9997(m, f)
	a = m.M
	v = ax
	goto k
x:
	N = 9221120237041090560
	goto y
e:
	x = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto l
z:
	if base.F64_ge(h, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto e
	}
N:
	aI = Fn9997(m, h)
	a = m.M
	x = aI
	goto l
A:
	Q = 9221120237041090560
	goto B
f:
	y = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto m
C:
	if base.F64_ge(c, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
O:
	aJ = Fn9997(m, c)
	a = m.M
	y = aJ
	goto m
D:
	T = 9221120237041090560
	goto E
g:
	z = U<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto n
F:
	if base.F64_ge(i, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto g
	}
P:
	aK = Fn9997(m, i)
	a = m.M
	z = aK
	goto n
G:
	X = 9221120237041090560
	goto H
I:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aW
	goto J
}
func Fn2090(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var P, b, Q, R, g, S, T, h, d, U, V, W, X, Y, Z, j int32
	var k, aa, ab, l, ac, ad, n, o, ae, af, p, q, ag int32
	var c, r, s, ah, ai, aj, ak, t, u, al, am, v, an, w, ao, ap int64
	var aq, ar, as, at, au, av, aw, ax, x, ay, y, az, aA, z, A, B int64
	var C, f, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO int64
	var aP, aQ, aR, D, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int64
	var a2, E, a3, F, a4, a5, e, G, i, H, I, J, K, a6, a7, a8 float64
	var a9, L, ba, N, bb, O, bc float64
	P = m.G0
	b = P - 2704
	m.G0 = b
	if 33030144 <= uint32(b+656) {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Q-(b+656)) < 131073 {
		goto d
	}
	Fn8678(m, b+656)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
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
	g = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if g < 6 {
		goto c
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(g == 7)&base.B2i32(base.I32_trunc_sat_f64_u(a2) == 0) != 0 {
		goto c
	}
	if g|128 == 195 {
		goto c
	}
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = r
	s = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = s
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = r
	Fn9293(m, b+624, b+368, b+352)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
k:
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = t
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = t
	al = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = am
	Fn9233(m, b+640, b+336, b+320)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	v = 37
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = v
	E = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = E
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	d = h + l1
	an = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	a3 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(l0))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = an
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = a3
	w = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = w
	F = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = F
	if w != 72 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
	U = *(*int32)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(F))))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(U)
m:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = av
	Fn9890(m, b+608, b+288, b+272, b+256)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ax
	Fn9067(m, b+400, b+240)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = x
	ay = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ay
	if base.I32_wrap_i64(x) != 4 {
		goto n
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	Fn9010(m, b+400, 1, float64(0), a4)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+400))
	Fn9010(m, b+592, 1, a5, float64(1))
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
o:
	y = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if 1 < uint64(y+-1) {
		goto p
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+592))
	J = float64(0)
	if base.F64_gt(I, J)|base.F64_lt(I, J) == 1 {
		goto e
	}
f:
	D = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = D
	N = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = N
	if D != 1 {
		goto g
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if aS != 1 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 1
	bb = *(*float64)(unsafe.Add(a, uint32(b)+640))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_add(N, bb)
	p = 1
q:
	O = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = O
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = base.I64_extend_i32_u(q) & 255
	if p == 0 {
		goto h
	}
	if q&255 != 1 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	bc = *(*float64)(unsafe.Add(a, uint32(b)+544))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(O, bc)
b:
	m.G0 = b + 2704
	return
a:
	return
c:
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ak
	goto k
l:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ap
	Fn9872(m, b+560, b+304)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto m
n:
	e = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto r
	}
	k = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
s:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_s(k ^ -1)
	goto o
r:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		j = 0
		goto t
	}
	G = float64(4.294967296e+09)
	i = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), G)), e)
	if base.F64_lt(i, float64(0)) != 0 {
		goto u
	}
	H = i
v:
	j = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(H))
t:
	k = j
	goto s
u:
	H = base.F64_add(i, G)
	goto v
e:
	z = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	K = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = z
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	l = h + ab
	a6 = *(*float64)(unsafe.Add(a, uint32(l)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = a6
	A = int64(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = A
	B = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = B
	a7 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = a7
	a8 = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = a8
	C = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = A
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f
	aB = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	aC = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	aE = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = C
	aF = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aH
	Fn9924(m, b+480, b+208, b+192, b+176, b+160, b+144, b+128)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if z != 1 {
		goto i
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if aI != 1 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 1
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_add(K, a9)
	n = 1
w:
	L = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = L
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = base.I64_extend_i32_u(o) & 255
	if n == 0 {
		goto j
	}
	if o&255 != 1 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	ba = *(*float64)(unsafe.Add(a, uint32(b)+464))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(L, ba)
	goto b
p:
	if y == 0 {
		goto f
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aA
	aa = Fn10003(m, b+224)
	a = m.M
	if aa == 0 {
		goto f
	}
	goto e
i:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aM
	Fn9558(m, b+464, b+112, b+96)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+472))
	n = base.B2i32(aN == 1)
	goto w
j:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aR
	Fn9558(m, l0, b+80, b+64)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
g:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aW
	Fn9558(m, b+544, b+48, b+32)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+552))
	p = base.B2i32(aX == 1)
	goto q
h:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b))) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	Fn9558(m, l0, b+16, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2323(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, i, aj, ak, al, v, q, j, am, w, r, k, an, x, s, l int64
	var ao, y, t, h, H, I, J, ap, z, K, L, N, aq, A, O, P int64
	var Q, ar, B, R, as, S, T, C, at, au, av, aw, ax, ay, U, az int64
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP int64
	var aQ, aR, V int64
	var aS, b, W, aT, D, aU, X, aV, aW, u, aX, aY, n, aZ, Y, a0 int32
	var o, a1, Z, a2, E, a3, aa, a4, a5, a6, F, ab, a7, ac, ad, ae int32
	var a8, G, a9, ba, af, bb, bc, bd, be, bf, bg, p, bh, ag, bi, ah int32
	var ai, bj, bk int32
	var bl, c, bm, d, bn, e, bo, f, bp float64
	_ = aY
	g = 0
	aS = m.G0
	b = aS - 272
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = g
	W = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if W != 0 {
		goto r
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	if 1 <= D {
		goto s
	}
	v = -2251799813685248
t:
	n = D
	c = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	q = int64(uint64(v)>>43) & 255
g:
	if n < 2 {
		w = -2251799813685248
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	j = *(*int64)(unsafe.Add(a, uint32(l1+aZ)+176))
	if 18444492273895866367 < uint64(j) {
		goto u
	}
	o = n
	d = base.F64_reinterpret_i64(j)
	r = 1
i:
	if o < 3 {
		x = -2251799813685248
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	k = *(*int64)(unsafe.Add(a, uint32(l1+a1)+184))
	if 18444492273895866367 < uint64(k) {
		goto v
	}
	E = o
	e = base.F64_reinterpret_i64(k)
	s = 1
k:
	if E < 4 {
		y = -2251799813685248
		goto l
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	l = *(*int64)(unsafe.Add(a, uint32(l1+a3)+192))
	if 18444492273895866367 < uint64(l) {
		goto w
	}
	f = base.F64_reinterpret_i64(l)
	t = 1
m:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = -536561673850240
	H = q + -1
	if 3 < uint64(H) {
		goto b
	}
	switch base.I32_wrap_i64(H) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto x
	}
	I = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(I) {
		goto y
	}
	J = I
z:
	z = J
n:
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = z
	K = r + -1
	if 3 < uint64(K) {
		goto c
	}
	switch base.I32_wrap_i64(K) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto A
	}
	L = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(L) {
		goto B
	}
	N = L
C:
	A = N
o:
	a4 = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	O = s + -1
	if 3 < uint64(O) {
		goto d
	}
	switch base.I32_wrap_i64(O) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto D
	}
	P = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(P) {
		goto E
	}
	Q = P
F:
	B = Q
p:
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = B
	R = t + -1
	if 3 < uint64(R) {
		goto e
	}
	switch base.I32_wrap_i64(R) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto G
	}
	S = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(S) {
		goto H
	}
	T = S
I:
	C = T
q:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = C
	at = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ay
	Fn9927(m, b+256, 2, a4+4359, b+104, aT, b+88, b+72, 5, b+120)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = U
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if a6 != 1 {
		af = 0
		goto J
	}
K:
	F = l1 + 64
L:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = ab
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if a7 == ab {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	az = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	if az == 38 {
		goto N
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = 1
O:
	G = F
P:
	aA = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aB
	a9 = *(*int32)(unsafe.Add(a, _consts[15]))
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if ba == 1 {
		goto L
	}
	af = a9
J:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aF
	bb = Fn9956(m, b+56, b+40, af)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aH
	bd = Fn9958(m, b+24)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(bf)+148)) = bd
	aI = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aJ
	Fn9957(m, b+224, b+8)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bb == 0 {
		goto Q
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aL
R:
	m.G0 = b + 272
	return
r:
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = al
	if W == 1 {
		goto K
	}
	aW = m.G0
	u = aW - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 33554495
	*(*int32)(unsafe.Add(a, uint32(u))) = 33554836
	aX = *(*int32)(unsafe.Add(a, _consts[18]))
	aY = Fn9991(m, aX, 33554854, u)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	i = *(*int64)(unsafe.Add(a, uint32(l1+aU)+168))
	if !(18444492273895866367 < uint64(i)) {
		n = D
		c = base.F64_reinterpret_i64(i)
		q = 1
		goto g
	}
	if i&4398046511104 == 0 {
		v = i
		goto t
	}
	X = b + 208
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(X))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	aj = *(*int64)(unsafe.Add(a, uint32(b)+216))
	bl = *(*float64)(unsafe.Add(a, uint32(b)+208))
	n = aV
	c = bl
	q = aj
	goto g
h:
	o = n
	d = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	r = int64(uint64(w)>>43) & 255
	goto i
u:
	if j&4398046511104 == 0 {
		w = j
		goto h
	}
	Y = b + 208
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(Y))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	am = *(*int64)(unsafe.Add(a, uint32(b)+216))
	bm = *(*float64)(unsafe.Add(a, uint32(b)+208))
	o = a0
	d = bm
	r = am
	goto i
j:
	E = o
	e = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	s = int64(uint64(x)>>43) & 255
	goto k
v:
	if k&4398046511104 == 0 {
		x = k
		goto j
	}
	Z = b + 208
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(Z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	an = *(*int64)(unsafe.Add(a, uint32(b)+216))
	bn = *(*float64)(unsafe.Add(a, uint32(b)+208))
	E = a2
	e = bn
	s = an
	goto k
l:
	f = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	t = int64(uint64(y)>>43) & 255
	goto m
w:
	if l&4398046511104 == 0 {
		y = l
		goto l
	}
	aa = b + 208
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aa))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
	ao = *(*int64)(unsafe.Add(a, uint32(b)+216))
	bo = *(*float64)(unsafe.Add(a, uint32(b)+208))
	f = bo
	t = ao
	goto m
b:
	z = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto n
x:
	if base.F64_ge(c, float64(0)) == 0 {
		goto S
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto b
	}
S:
	ap = Fn9997(m, c)
	a = m.M
	z = ap
	goto n
y:
	J = 9221120237041090560
	goto z
c:
	A = r<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto o
A:
	if base.F64_ge(d, float64(0)) == 0 {
		goto T
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
T:
	aq = Fn9997(m, d)
	a = m.M
	A = aq
	goto o
B:
	N = 9221120237041090560
	goto C
d:
	B = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto p
D:
	if base.F64_ge(e, float64(0)) == 0 {
		goto U
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto d
	}
U:
	ar = Fn9997(m, e)
	a = m.M
	B = ar
	goto p
E:
	Q = 9221120237041090560
	goto F
e:
	C = t<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto q
G:
	if base.F64_ge(f, float64(0)) == 0 {
		goto V
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto e
	}
V:
	as = Fn9997(m, f)
	a = m.M
	C = as
	goto q
H:
	T = 9221120237041090560
	goto I
a:
	return
M:
	a8 = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = a8
	goto O
N:
	bp = *(*float64)(unsafe.Add(a, uint32(F)))
	ac = base.I32_trunc_sat_f64_u(bp)
	if ac != 0 {
		goto W
	}
	ad = 2
X:
	*(*int32)(unsafe.Add(a, _consts[15])) = ad
	if ac != 0 {
		goto Y
	}
	ae = l1 + 48
Z:
	G = ae
	goto P
W:
	ad = 1
	goto X
Y:
	ae = F
	goto Z
Q:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = aN
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = 1
	aO = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l1)+168)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l1)+176)) = aP
	p = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	if p == 0 {
		goto f
	}
	bh = 0
	ag = *(*int32)(unsafe.Add(a, _consts[19]))
	if ag == bh {
		goto f
	}
	if uint32(p) < uint32(ag) {
		goto aa
	}
	bi = *(*int32)(unsafe.Add(a, _consts[20]))
	ah = int32(uint32(p) >> 5)
	ai = bi + ah&134217472 + ah&224
	aQ = *(*int64)(unsafe.Add(a, uint32(ai)))
	aR = *(*int64)(unsafe.Add(a, uint32(ai)+16))
	if aQ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(p)>>4)))%64))&(aR^-1) == 0 {
		goto f
	}
aa:
	bj = *(*int32)(unsafe.Add(a, _consts[21]))
	bk = 1
	*(*uint8)(unsafe.Add(a, uint32(bj+int32(uint32(p)>>9)))) = uint8(bk)
f:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
	goto R
}
func Fn2546(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ag, b, ah, ai, y, c, e, aj, f, p, ak, z, A, B, al, am int32
	var C, g, an, h, q, ao, D, E, F, ap, aq, ar, G, i, as, j int32
	var r, at, H, I, J, au, av, K, k, aw, l, s, ax, L, N, O int32
	var ay, az, aA, P, n, aB, o, t, aC, Q, R, S, aD, aE, aF int32
	var d, aG, aH, aI, aJ, T, U, aK, aL, aM, aN, aO, aP, aQ, aR, u int64
	var v, V, W, aS, aT, X, aU, aV, aW, aX, aY, aZ, Y, Z, aa, ab int64
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, ac, ad, a9, ba, bb, bc, bd int64
	var be, bf, bg, bh, bi, w, x, bj, bk, bl, bm int64
	var bn, bo, bp, bq, ae, af, br, bs, bt, bu, bv, bw float64
	ag = m.G0
	b = ag - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ah-(b+512)) < 131073 {
		goto b
	}
	Fn8678(m, b+512)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	y = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bn = *(*float64)(unsafe.Add(a, uint32(l1)))
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aG == 7 {
		goto k
	}
	e = y
l:
	if e == 0 {
		f = y
		goto m
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = aj
m:
	if f == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[22])))
	if int32(uint32(p)>>16) != f {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	z = c + ak
	A = p & 65535
	B = A << 3
	aH = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aH
	bo = *(*float64)(unsafe.Add(a, uint32(z+B+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = bo
n:
	T = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = T
	aK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aN
	Fn9870(m, b+496, b+336, b+320, b+304)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	C = 0
	bp = *(*float64)(unsafe.Add(a, uint32(l1)))
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aO == 7 {
		goto o
	}
	g = C
p:
	if g == 0 {
		h = C
		goto q
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = an
q:
	if h == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[23])))
	if int32(uint32(q)>>16) != h {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	D = c + ao
	E = q & 65535
	F = E << 3
	aP = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aP
	bq = *(*float64)(unsafe.Add(a, uint32(D+F+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = bq
r:
	u = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = u
	V = 4639305750517121024
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = V
	W = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = u
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aS
	Fn9870(m, b+400, b+272, b+256, b+240)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if 1 < uint64(X+-1) {
		goto s
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+400))
	af = float64(0)
	if base.F64_gt(ae, af)|base.F64_lt(ae, af) == 1 {
		goto e
	}
f:
	K = 0
	bt = *(*float64)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a4 == 7 {
		goto t
	}
	k = K
u:
	if k == 0 {
		l = K
		goto v
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aw
v:
	a5 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+504)))
	if l == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[24])))
	if int32(uint32(s)>>16) != l {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	L = c + ax
	N = s & 65535
	O = N << 3
	a6 = int64(*(*uint8)(unsafe.Add(a, uint32(L+N+O&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a6
	bu = *(*float64)(unsafe.Add(a, uint32(L+O+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = bu
w:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ac
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ba
	Fn9881(m, b+464, b+112, b+96)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if a5 == 0 {
		goto x
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = be
	Fn9166(m, b+448, b+80, 368, b+64, 3263928, 1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	P = 0
	bv = *(*float64)(unsafe.Add(a, uint32(l1)))
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bf == 7 {
		goto y
	}
	n = P
z:
	if n == 0 {
		o = P
		goto A
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = aB
A:
	if o == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[25])))
	if int32(uint32(t)>>16) != o {
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	Q = c + aC
	R = t & 65535
	S = R << 3
	bg = int64(*(*uint8)(unsafe.Add(a, uint32(Q+R+S&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bg
	bw = *(*float64)(unsafe.Add(a, uint32(Q+S+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = bw
i:
	w = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	bj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b))) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bm
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
B:
	m.G0 = b + 2560
	return
a:
	return
k:
	e = base.I32_trunc_sat_f64_u(bn)
	goto l
c:
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aJ
	Fn9162(m, b+416, b+352, 269176, 3263640)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto n
o:
	g = base.I32_trunc_sat_f64_u(bp)
	goto p
d:
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aR
	Fn9162(m, b+416, b+288, 264544, 3263712)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto r
x:
	Fn10017(m, 42, 96824)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	G = 0
	br = *(*float64)(unsafe.Add(a, uint32(l1)))
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aW == 7 {
		goto C
	}
	i = G
D:
	if i == 0 {
		j = G
		goto E
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = as
E:
	if j == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[26])))
	if int32(uint32(r)>>16) != j {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	H = c + at
	I = r & 65535
	J = I << 3
	aX = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aX
	bs = *(*float64)(unsafe.Add(a, uint32(H+J+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = bs
F:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Z
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aa
	ab = 4681908527558557696
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Y
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a0
	Fn9876(m, l0, b+192, b+176, b+160, b+144)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto B
s:
	if X == 0 {
		goto f
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aV
	ar = Fn10003(m, b+224)
	a = m.M
	if ar == 0 {
		goto f
	}
	goto e
C:
	i = base.I32_trunc_sat_f64_u(br)
	goto D
j:
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aZ
	Fn9162(m, b+416, b+208, 245008, 3263784)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto F
t:
	k = base.I32_trunc_sat_f64_u(bt)
	goto u
g:
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a8
	Fn9162(m, b+416, b+128, 289088, 3263856)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto w
y:
	n = base.I32_trunc_sat_f64_u(bv)
	goto z
h:
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bi
	Fn9162(m, b+416, b+48, 282808, 3264000)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn2846(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var Y, b, Z, aa, f, ab, c, ac, ad, ae, t, af, ag, ah, u, ai int32
	var aj, ak, al, v, w, am, an, ao, x, ap, aq, ar, y, as, at, au int32
	var z, av, aw, ax, ay, az, aA, aB, aC, aD, A, B, C int32
	var D, h, E, aE, aF, i, F, aG, aH, G, H, aI, aJ, j, I, aK int64
	var aL, k, J, aM, aN, l, K, aO, aP, n, L, aQ, aR, N, O, aS int64
	var aT, P, aU, aV, aW, aX, aY, aZ, o, a0, a1, a2, a3, p, a4, Q int64
	var R, a5, a6, a7, a8, d int64
	var a9, S, T, q, U, ba, g, V, r, W, s, X, e float64
	Y = m.G0
	b = Y - 2608
	m.G0 = b
	if 33030144 <= uint32(b+544) {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Z-(b+544)) < 131073 {
		goto f
	}
	Fn8678(m, b+544)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
f:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = D
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f|128 != 195 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	a9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	c = ab + base.I32_trunc_sat_f64_u(a9)
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	switch ac + -11 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	default:
	case 6:
		goto l
	case 12:
		goto m
	}
a:
	d = 2
	e = float64(0)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 2608
	return
c:
	return
g:
	d = 2
	e = float64(1)
	goto b
n:
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = N
	O = 4681533044337672192
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = O
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = N
	aw = Fn10130(m, b+272, b+256)
	a = m.M
	if aw == 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(P+-1) {
		goto o
	}
	S = *(*float64)(unsafe.Add(a, uint32(l3)))
	T = float64(0)
	if base.F64_gt(S, T)|base.F64_lt(S, T) != 1 {
		goto d
	}
	goto a
j:
	if f != 195 {
		goto p
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	z = at
q:
	if z != 79 {
		goto a
	}
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = n
	L = 4681885987570188288
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = L
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = n
	av = Fn10130(m, b+368, b+352)
	a = m.M
	if av == 0 {
		goto a
	}
	d = n
	e = float64(130624)
	goto b
i:
	if f != 195 {
		goto r
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	y = aq
s:
	if y != 65 {
		goto a
	}
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = l
	K = 4681453329744658432
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = K
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = l
	as = Fn10130(m, b+336, b+320)
	a = m.M
	if as == 0 {
		goto a
	}
	d = l
	e = float64(130952)
	goto b
m:
	if f != 195 {
		goto t
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	x = an
u:
	if x != 80 {
		goto a
	}
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = k
	J = 4681769439337644032
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = J
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k
	ap = Fn10130(m, b+304, b+288)
	a = m.M
	if ap == 0 {
		goto a
	}
	d = k
	e = float64(133880)
	goto b
k:
	if f != 195 {
		goto v
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	v = ak
w:
	w = v & 65535
	if w == 67 {
		goto n
	}
	if w != 79 {
		goto a
	}
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = j
	I = 4682032222616682496
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = I
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	am = Fn10130(m, b+112, b+96)
	a = m.M
	if am == 0 {
		goto a
	}
	d = j
	e = float64(3152)
	goto b
h:
	if f != 195 {
		goto x
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	u = ag
y:
	switch u&65535 + -82 {
	case 0:
		goto z
	default:
		goto a
	case 4:
		goto A
	}
l:
	if f != 195 {
		goto B
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	t = ad
C:
	if t != 65 {
		goto a
	}
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = h
	E = 4681468173151633408
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = E
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	af = Fn10130(m, b+16, b)
	a = m.M
	if af == 0 {
		goto a
	}
	d = h
	e = float64(127160)
	goto b
B:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	t = ae
	goto C
x:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	u = ah
	goto y
A:
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = G
	H = 4681884888058560512
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = H
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	aj = Fn10130(m, b+80, b+64)
	a = m.M
	if aj == 0 {
		goto a
	}
	goto g
z:
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = i
	F = 4681883788546932736
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = F
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	ai = Fn10130(m, b+48, b+32)
	a = m.M
	if ai == 0 {
		goto a
	}
	d = i
	e = float64(141216)
	goto b
v:
	al = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	v = al
	goto w
t:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	x = ao
	goto u
r:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	y = ar
	goto s
p:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	z = au
	goto q
d:
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aX
	Fn10155(m, b+528, b+224, 245536, 3111144, 1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto c
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aZ
	Fn10157(m, b+2592, b+208, 124552, 3111216)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto c
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	o = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = q
	if 1 < uint64(o+-1) {
		goto D
	}
	U = float64(0)
	if base.F64_gt(q, U)|base.F64_lt(q, U) != 1 {
		goto e
	}
	goto a
o:
	if P == 0 {
		goto d
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aV
	ax = Fn10003(m, b+240)
	a = m.M
	if ax != 0 {
		goto a
	}
	goto d
e:
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a3
	Fn10155(m, b+2592, b+176, 244056, 3111288, 1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto c
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = p
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a4
	if base.I32_wrap_i64(p) != 4 {
		goto E
	}
	Q = 4665729213955833856
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = Q
	R = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = R
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = R
	Fn9070(m, b+2592, 6, b+144, b+128)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto c
	}
	ba = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	s = ba
F:
	X = float64(0)
	if base.F64_gt(s, X)|base.F64_lt(s, X) != 0 {
		goto g
	}
	goto a
D:
	if o == 0 {
		goto e
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a1
	aA = Fn10003(m, b+192)
	a = m.M
	if aA != 0 {
		goto a
	}
	goto e
E:
	if p == 1 {
		A = b + 528
		goto G
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a8
	Fn9067(m, b+2592, b+160)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto c
	}
	A = b + 2592
G:
	g = *(*float64)(unsafe.Add(a, uint32(A)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto H
	}
	C = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
I:
	s = base.F64_convert_i32_u(C & 8192)
	goto F
H:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		B = 0
		goto J
	}
	V = float64(4.294967296e+09)
	r = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), V)), g)
	if base.F64_lt(r, float64(0)) != 0 {
		goto K
	}
	W = r
L:
	B = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(W))
J:
	C = B
	goto I
K:
	W = base.F64_add(r, V)
	goto L
}
func Fn3292(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var F, b, G, H, d, h, f, I, l, J, K, L, N, O, n, P int32
	var Q, o, i, p, e, R, q, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, j, ai, aj, ak, al int32
	var c, r, s, am, an, ao, t, ap, aq, ar, u, as, at, au, av, aw int64
	var ax, v, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, w, aJ, aK int64
	var aL, aM, aN, k, g, aO, aP, aQ, aR, aS, aT, x, y, z, aU, aV int64
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, A, a5, B, C, a6, a7, a8 int64
	var a9, D int64
	var ba, bb, bc, bd, be, bf, E, bg, bh, bi, bj float64
	F = m.G0
	b = F - 2720
	m.G0 = b
	if 33030144 <= uint32(b+672) {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(G-(b+672)) < 131073 {
		goto b
	}
	Fn8678(m, b+672)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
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
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	h = Fn10114(m, l1, 1)
	a = m.M
	f = d + h
	ba = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = ba
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(r)
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto d
	}
	Fn10056(m, h)
	a = m.M
d:
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	l = d + I
	bb = *(*float64)(unsafe.Add(a, uint32(l)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = bb
	s = int64(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = s
	am = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = am
	Fn10157(m, b+624, b+416, 725912, 5555328)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ao
	Fn10157(m, b+480, b+400, 721928, 5555400)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	bc = *(*float64)(unsafe.Add(a, uint32(b)+480))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bc
	t = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = t
	ap = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ap
	Fn10157(m, b+592, b+384, 455464, 5555472)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ar
	Fn10157(m, b+576, b+368, 3152, 5555544)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	n = d + O
	bd = *(*float64)(unsafe.Add(a, uint32(n)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bd
	u = int64(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = u
	as = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = as
	Fn10157(m, b+544, b+352, 111688, 5555616)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aw
	Fn9878(m, b+528, b+336, b+320)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	o = 0
	i = 2
	p = Fn10106(m, o, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+p))) = o
	Fn9120(m, b+512, i)
	a = m.M
	be = *(*float64)(unsafe.Add(a, uint32(b)+512))
	e = d + base.I32_trunc_sat_f64_u(be)
	bf = *(*float64)(unsafe.Add(a, uint32(b)+528))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = bf
	ax = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(ax)
	R = 72
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(R)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(p)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(i)
	q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	if q != 0 {
		goto e
	}
	S = Fn10115(m, 750832)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(S)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = v
	ay = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aA
	Fn9394(m, b+480, b+304, 2495184, b+288)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
f:
	Fn9120(m, b+496, 2)
	a = m.M
	aB = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aI
	Fn9876(m, b+656, b+272, b+256, b+240, b+224)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+664))
	if V != 33 {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, _consts[28]))
	if W != 0 {
		E = float64(87832)
		goto h
	}
	X = Fn9365(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	E = base.F64_convert_i32_u(X)
h:
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = E
	w = 6
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = w
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = w
	aL = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aL
	Fn9164(m, b+480, b+192, b+176)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
i:
	bg = *(*float64)(unsafe.Add(a, uint32(b)+480))
	if base.F64_eq(bg, float64(0)) != 0 {
		goto j
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if k == 0 {
		goto c
	}
	if k != 7 {
		goto k
	}
	bh = *(*float64)(unsafe.Add(a, uint32(b)+656))
	if base.I32_trunc_sat_f64_u(bh) == 0 {
		goto c
	}
k:
	ac = *(*int32)(unsafe.Add(a, _consts[16]))
	ad = Fn10113(m, ac+6141, h)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(ad)
	if base.I32_wrap_i64(k) != 32 {
		goto l
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = g
	aO = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aR
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	Fn8768(m, b+480, b+32, b+16, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aT
m:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a2
n:
	m.G0 = b + 2720
	return
a:
	return
e:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(q)
	goto f
g:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aN
	aa = *(*int32)(unsafe.Add(a, _consts[29]))
	Fn9034(m, b+480, b+208, 32, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto i
c:
	Fn10017(m, 42, 97192)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a4
	j = d + ah
	bj = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bj
	A = int64(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = A
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a5
	Fn10157(m, b+480, b+160, 111688, 5555976)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = C
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a8
	Fn3291(m, b+480, aj, b+144, b+128, b+112)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	D = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	goto n
l:
	x = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	Fn10157(m, b+480, b+96, 54560, 6299088)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	bi = *(*float64)(unsafe.Add(a, uint32(b)+480))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bi
	z = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	aU = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aY
	Fn9870(m, b+480, b+80, b+64, b+48)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a0
	goto m
}
func Fn3730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var B, b, C, D, e, j, k, l, E, F, n, G, H, I, J, K int32
	var L, N, O, P, Q, R, S, o, p, q, T, U, V, W, X, Y int32
	var c, r, f, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, g, ak int64
	var al, am, an, ao, ap, aq, ar, s, as, at, au, av, aw, ax, ay, az int64
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, h, aM, aN, aO int64
	var aP, aQ, aR, i, t, aS, u, aT, aU, aV, d, v, aW, aX, aY, w int64
	var x, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int64
	var bd, be, y, z, bf, bg, A float64
	B = m.G0
	b = B - 2816
	m.G0 = b
	if 33030144 <= uint32(b+768) {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(C-(b+768)) < 131073 {
		goto c
	}
	Fn8678(m, b+768)
	a = m.M
	D = m.ExcPending
	if D != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	j = Fn10114(m, l1, 1)
	a = m.M
	k = e + j
	bd = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(k)+8)) = bd
	r = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(r)
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto i
	}
	Fn10056(m, j)
	a = m.M
i:
	f = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = f
	Z = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = Z
	if f == 0 {
		goto d
	}
	be = *(*float64)(unsafe.Add(a, uint32(b)+736))
	l = base.I32_trunc_sat_f64_u(be)
	if f != 7 {
		goto j
	}
	if l == 0 {
		goto d
	}
j:
	E = *(*int32)(unsafe.Add(a, _consts[16]))
	F = Fn10113(m, E+4194, j)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(F)
	n = base.I32_wrap_i64(f)
	if n == 81 {
		goto k
	}
	if n != 72 {
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(e+l)+12))
	if G == 0 {
		goto m
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ad
	Fn10157(m, b+656, b+352, 97256, 4347240)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	ah = *(*int64)(unsafe.Add(a, uint32(l5)))
	ai = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ag
	Fn9870(m, b+688, b+336, b+320, b+304)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
n:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ap
e:
	i = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = i
	t = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = i
	if i == 0 {
		goto f
	}
	if i != 7 {
		goto o
	}
	bf = *(*float64)(unsafe.Add(a, uint32(b)+736))
	if base.I32_trunc_sat_f64_u(bf) == 0 {
		goto f
	}
o:
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	o = e + S
	aS = int64(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aS
	bg = *(*float64)(unsafe.Add(a, uint32(o)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bg
	p = 0
	q = Fn10106(m, p, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+q))) = p
	A = base.F64_convert_i32_u(q)
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = A
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = u
	aT = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aV
	Fn9212(m, b+560, b+176, b+160)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = A
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	aW = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aY
	Fn9894(m, b+560, b+144, b+128, b+112, b+96)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = x
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	Fn9879(m, b+672, b+80, b+64)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a4
	Fn9878(m, b+560, b+48, b+32)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a6
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if X == 0 {
		goto p
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ba
	Fn10004(m, l0, b+16, b)
	a = m.M
q:
	m.G0 = b + 2816
	return
a:
	return
g:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aR
	goto e
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = h
	aM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = h
	Fn9106(m, b+688, b+400, b+384, b+368)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto g
d:
	Fn10017(m, 42, 97192)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aF
	Fn10157(m, b+640, b+240, 97256, 6244944)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	aK = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aI
	Fn9870(m, b+704, b+224, b+208, b+192)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto e
k:
	aq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ar
	Fn8778(m, b+608, b+496)
	a = m.M
	s = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if 1 < uint64(s+-1) {
		goto r
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+608))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) == 1 {
		goto h
	}
	goto b
m:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = g
	ak = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	Fn8733(m, b+688, b+288, b+272, b+256)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto n
h:
	au = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ax
	Fn10157(m, b+656, b+464, 97256, 4347312)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aB = *(*int64)(unsafe.Add(a, uint32(l5)))
	aC = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aA
	Fn9870(m, b+688, b+448, b+432, b+416)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto g
r:
	if s == 0 {
		goto b
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = at
	K = Fn10003(m, b+480)
	a = m.M
	if K == 0 {
		goto b
	}
	goto h
f:
	Fn10017(m, 42, 97192)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bc
	goto q
}
func Fn4171(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var Y, b, Z, aa, ab, ac, p, f, q, ad, g, i, ae, c, r, af int32
	var ag, ah, ai, aj, j, s, t, l, ak, al, am, u, an, v, n, ao int32
	var ap, aq, ar, as, at, au, w, h, av, k, o, aw, x, y, z, A int32
	var ax, ay, az, aA, aB int32
	var d, B, aC, aD, C, aE, aF, D, aG, aH, aI, aJ, aK, aL, aM, aN int64
	var aO, E, aP, aQ, aR, aS, F, aT, aU, aV, aW, aX, aY, aZ, G, H int64
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, I, J, bc, bd int64
	var be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, K, L int64
	var e, N, bs, bt, bu, O, bv, bw, bx, by int64
	var P, Q, R, bz, S, T, bA, U, V, W, X, bB, bC float64
	Y = m.G0
	b = Y - 2688
	m.G0 = b
	if 33030144 <= uint32(b+624) {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Z-(b+624)) < 131073 {
		goto f
	}
	Fn8678(m, b+624)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(B+-1) {
		goto m
	}
	P = *(*float64)(unsafe.Add(a, uint32(l2)))
	Q = float64(0)
	if base.F64_gt(P, Q)|base.F64_lt(P, Q) == 1 {
		goto g
	}
h:
	Fn10017(m, 42, 262088)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aF
	Fn8752(m, b+608, b+416)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	p = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	q = Fn10106(m, p, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+q))) = p
	R = base.F64_convert_i32_u(q)
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = R
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = D
	aG = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aI
	Fn9212(m, b+2672, b+400, b+384)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aK
	g = b + 544
	i = b + 368
	ae = m.G0
	c = ae - 48
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if r == 6 {
		goto n
	}
	if r != 33 {
		goto o
	}
	aL = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aM
	Fn8721(m, c+32, c+16)
	a = m.M
	aN = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = aO
	Fn8779(m, g, c)
	a = m.M
i:
	m.G0 = c + 48
	E = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if 1 < uint64(E+-1) {
		goto p
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+544))
	T = float64(0)
	if base.F64_gt(S, T)|base.F64_lt(S, T) == 1 {
		goto j
	}
k:
	Fn10017(m, 42, 243880)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if B == 0 {
		goto h
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aD
	ab = Fn10003(m, b+432)
	a = m.M
	if ab == 0 {
		goto h
	}
	goto g
n:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	bz = *(*float64)(unsafe.Add(a, uint32(i)))
	ag = *(*int32)(unsafe.Add(a, uint32(af+base.I32_trunc_sat_f64_u(bz))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[9]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(ah)>>4) & 1)
	goto i
o:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto i
j:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aS
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = R
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	aX = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = F
	Fn9894(m, b+592, b+336, b+320, b+304, b+288)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aZ
	j = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if j < 6 {
		goto b
	}
	if j&2147483519 == 67 {
		goto b
	}
	bA = *(*float64)(unsafe.Add(a, uint32(b)+592))
	s = 0
	if base.B2i32(j != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bA) != s) == s {
		goto b
	}
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	U = *(*float64)(unsafe.Add(a, uint32(l3)))
	V = *(*float64)(unsafe.Add(a, uint32(b)+592))
	H = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if H != 1 {
		goto q
	}
	if G != 1 {
		goto c
	}
	if base.F64_ne(V, U) != 0 {
		goto c
	}
b:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if as == 0 {
		goto r
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = br
	K = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = K
	L = 6
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = L
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e
	N = 7
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	Fn8869(m, b+2672, b+64, b+48, b+32)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bt
	au = *(*int32)(unsafe.Add(a, uint32(b)+616))
	if au == 0 {
		goto s
	}
	w = 0
	bB = *(*float64)(unsafe.Add(a, uint32(b)+608))
	bu = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if bu == 7 {
		goto t
	}
	h = w
u:
	if h == 0 {
		k = w
		goto v
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(f+h)+6)))
	k = av
v:
	if k == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(f+k<<2&28)+uint32(_consts[30])))
	if int32(uint32(o)>>16) != k {
		goto l
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+600))
	aw = *(*int32)(unsafe.Add(a, uint32(f+h)+12))
	x = f + aw
	y = o & 65535
	z = 3
	A = y << (uint(z) % 32)
	bC = *(*float64)(unsafe.Add(a, uint32(b)+592))
	*(*float64)(unsafe.Add(a, uint32(x+A+o&65528)+8)) = bC
	*(*uint8)(unsafe.Add(a, uint32(x+y+A&524224))) = uint8(O)
	if uint32(base.I32_wrap_i64(O)) < uint32(z) {
		goto e
	}
	Fn10056(m, h)
	a = m.M
e:
	m.G0 = b + 2688
	return
p:
	if E == 0 {
		goto k
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aQ
	ai = Fn10003(m, b+352)
	a = m.M
	if ai == 0 {
		goto k
	}
	goto j
c:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a9
	Fn10157(m, b+576, b+208, 376, 2987304)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	u = j + -6
	if 27 < uint32(u) {
		goto d
	}
	if int32(1)<<(uint(u)%32)&134217731 == 0 {
		goto d
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bb
	Fn8763(m, b+512, b+192)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+512))
	I = *(*int64)(unsafe.Add(a, uint32(b)+584))
	X = *(*float64)(unsafe.Add(a, uint32(b)+576))
	J = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if J != 1 {
		goto w
	}
	if I != 1 {
		goto b
	}
	if base.F64_eq(W, X) != 0 {
		goto d
	}
	goto b
q:
	t = base.I32_wrap_i64(G)
	l = base.I32_wrap_i64(H)
	if l&-129 != 67 {
		goto x
	}
	if t&-129 == 67 {
		goto y
	}
x:
	if l != t {
		goto c
	}
	if l != 4 {
		goto z
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a3
	ak = Fn10146(m, b+272, b+256)
	a = m.M
	if ak != 0 {
		goto c
	}
	goto b
y:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a7
	al = Fn10130(m, b+240, b+224)
	a = m.M
	if al != 0 {
		goto b
	}
	goto c
z:
	if base.I32_trunc_sat_f64_u(V) != base.I32_trunc_sat_f64_u(U) {
		goto c
	}
	goto b
d:
	bk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bl
	Fn8763(m, b+496, b+112)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bp
	Fn9299(m, b+2672, b+96, b+80)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
w:
	v = base.I32_wrap_i64(I)
	n = base.I32_wrap_i64(J)
	if n&-129 != 67 {
		goto A
	}
	if v&-129 == 67 {
		goto B
	}
A:
	if n != v {
		goto b
	}
	if n != 4 {
		goto C
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bf
	ao = Fn10146(m, b+176, b+160)
	a = m.M
	if ao == 0 {
		goto d
	}
	goto b
B:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bj
	ap = Fn10130(m, b+144, b+128)
	a = m.M
	if ap == 0 {
		goto b
	}
	goto d
C:
	if base.I32_trunc_sat_f64_u(W) == base.I32_trunc_sat_f64_u(X) {
		goto d
	}
	goto b
s:
	Fn10017(m, 42, 96824)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn10017(m, 43, 262008)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	h = base.I32_trunc_sat_f64_u(bB)
	goto u
l:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b))) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = by
	Fn9166(m, b+2672, b+16, 262064, b, 2987376, 1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn4639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var Y, b, Z, aa, ab, ac, p, f, q, ad, g, i, ae, c, r, af int32
	var ag, ah, ai, aj, j, s, t, l, ak, al, am, u, an, v, n, ao int32
	var ap, aq, ar, as, at, au, w, h, av, k, o, aw, x, y, z, A int32
	var ax, ay, az, aA, aB int32
	var d, B, aC, aD, C, aE, aF, D, aG, aH, aI, aJ, aK, aL, aM, aN int64
	var aO, E, aP, aQ, aR, aS, F, aT, aU, aV, aW, aX, aY, aZ, G, H int64
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, I, J, bc, bd int64
	var be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, K, L int64
	var e, N, bs, bt, bu, O, bv, bw, bx, by int64
	var P, Q, R, bz, S, T, bA, U, V, W, X, bB, bC float64
	Y = m.G0
	b = Y - 2688
	m.G0 = b
	if 33030144 <= uint32(b+624) {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Z-(b+624)) < 131073 {
		goto f
	}
	Fn8678(m, b+624)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(B+-1) {
		goto m
	}
	P = *(*float64)(unsafe.Add(a, uint32(l2)))
	Q = float64(0)
	if base.F64_gt(P, Q)|base.F64_lt(P, Q) == 1 {
		goto g
	}
h:
	Fn10017(m, 42, 289536)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aF
	Fn8752(m, b+608, b+416)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	p = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	q = Fn10106(m, p, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+q))) = p
	R = base.F64_convert_i32_u(q)
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = R
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = D
	aG = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aI
	Fn9212(m, b+2672, b+400, b+384)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aK
	g = b + 544
	i = b + 368
	ae = m.G0
	c = ae - 48
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if r == 6 {
		goto n
	}
	if r != 33 {
		goto o
	}
	aL = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aM
	Fn8721(m, c+32, c+16)
	a = m.M
	aN = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = aO
	Fn8779(m, g, c)
	a = m.M
i:
	m.G0 = c + 48
	E = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if 1 < uint64(E+-1) {
		goto p
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+544))
	T = float64(0)
	if base.F64_gt(S, T)|base.F64_lt(S, T) == 1 {
		goto j
	}
k:
	Fn10017(m, 42, 243880)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if B == 0 {
		goto h
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aD
	ab = Fn10003(m, b+432)
	a = m.M
	if ab == 0 {
		goto h
	}
	goto g
n:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	bz = *(*float64)(unsafe.Add(a, uint32(i)))
	ag = *(*int32)(unsafe.Add(a, uint32(af+base.I32_trunc_sat_f64_u(bz))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[9]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(ah)>>4) & 1)
	goto i
o:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto i
j:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aS
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = R
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	aX = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = F
	Fn9894(m, b+592, b+336, b+320, b+304, b+288)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aZ
	j = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if j < 6 {
		goto b
	}
	if j&2147483519 == 67 {
		goto b
	}
	bA = *(*float64)(unsafe.Add(a, uint32(b)+592))
	s = 0
	if base.B2i32(j != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bA) != s) == s {
		goto b
	}
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	U = *(*float64)(unsafe.Add(a, uint32(l3)))
	V = *(*float64)(unsafe.Add(a, uint32(b)+592))
	H = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if H != 1 {
		goto q
	}
	if G != 1 {
		goto c
	}
	if base.F64_ne(V, U) != 0 {
		goto c
	}
b:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if as == 0 {
		goto r
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = br
	K = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = K
	L = 6
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = L
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e
	N = 7
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	Fn9121(m, b+2672, b+64, b+48, b+32)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bt
	au = *(*int32)(unsafe.Add(a, uint32(b)+616))
	if au == 0 {
		goto s
	}
	w = 0
	bB = *(*float64)(unsafe.Add(a, uint32(b)+608))
	bu = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if bu == 7 {
		goto t
	}
	h = w
u:
	if h == 0 {
		k = w
		goto v
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(f+h)+6)))
	k = av
v:
	if k == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(f+k<<2&28)+uint32(_consts[31])))
	if int32(uint32(o)>>16) != k {
		goto l
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+600))
	aw = *(*int32)(unsafe.Add(a, uint32(f+h)+12))
	x = f + aw
	y = o & 65535
	z = 3
	A = y << (uint(z) % 32)
	bC = *(*float64)(unsafe.Add(a, uint32(b)+592))
	*(*float64)(unsafe.Add(a, uint32(x+A+o&65528)+8)) = bC
	*(*uint8)(unsafe.Add(a, uint32(x+y+A&524224))) = uint8(O)
	if uint32(base.I32_wrap_i64(O)) < uint32(z) {
		goto e
	}
	Fn10056(m, h)
	a = m.M
e:
	m.G0 = b + 2688
	return
p:
	if E == 0 {
		goto k
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aQ
	ai = Fn10003(m, b+352)
	a = m.M
	if ai == 0 {
		goto k
	}
	goto j
c:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a9
	Fn10157(m, b+576, b+208, 376, 3274152)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	u = j + -6
	if 27 < uint32(u) {
		goto d
	}
	if int32(1)<<(uint(u)%32)&134217731 == 0 {
		goto d
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bb
	Fn8763(m, b+512, b+192)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+512))
	I = *(*int64)(unsafe.Add(a, uint32(b)+584))
	X = *(*float64)(unsafe.Add(a, uint32(b)+576))
	J = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if J != 1 {
		goto w
	}
	if I != 1 {
		goto b
	}
	if base.F64_eq(W, X) != 0 {
		goto d
	}
	goto b
q:
	t = base.I32_wrap_i64(G)
	l = base.I32_wrap_i64(H)
	if l&-129 != 67 {
		goto x
	}
	if t&-129 == 67 {
		goto y
	}
x:
	if l != t {
		goto c
	}
	if l != 4 {
		goto z
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a3
	ak = Fn10146(m, b+272, b+256)
	a = m.M
	if ak != 0 {
		goto c
	}
	goto b
y:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a7
	al = Fn10130(m, b+240, b+224)
	a = m.M
	if al != 0 {
		goto b
	}
	goto c
z:
	if base.I32_trunc_sat_f64_u(V) != base.I32_trunc_sat_f64_u(U) {
		goto c
	}
	goto b
d:
	bk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bl
	Fn8763(m, b+496, b+112)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bp
	Fn9299(m, b+2672, b+96, b+80)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
w:
	v = base.I32_wrap_i64(I)
	n = base.I32_wrap_i64(J)
	if n&-129 != 67 {
		goto A
	}
	if v&-129 == 67 {
		goto B
	}
A:
	if n != v {
		goto b
	}
	if n != 4 {
		goto C
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bf
	ao = Fn10146(m, b+176, b+160)
	a = m.M
	if ao == 0 {
		goto d
	}
	goto b
B:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bj
	ap = Fn10130(m, b+144, b+128)
	a = m.M
	if ap == 0 {
		goto b
	}
	goto d
C:
	if base.I32_trunc_sat_f64_u(W) == base.I32_trunc_sat_f64_u(X) {
		goto d
	}
	goto b
s:
	Fn10017(m, 42, 96824)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn10017(m, 43, 262008)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	h = base.I32_trunc_sat_f64_u(bB)
	goto u
l:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b))) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = by
	Fn9166(m, b+2672, b+16, 289520, b, 3274224, 1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn4909(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ac, b, ad, ae, x, c, e, af, f, n, ag, y, z, A, ah, ai int32
	var aj, B, g, ak, h, o, al, C, D, E, am, an, ao, ap, F, i int32
	var aq, j, p, ar, G, H, I, as, at, au, av, J, k, aw, l, q int32
	var ax, K, L, N, ay, az, aA int32
	var d, aB, aC, aD, aE, O, P, aF, aG, Q, aH, aI, aJ, aK, aL, aM int64
	var r, s, R, S, aN, aO, aP, aQ, aR, aS, t, aT, aU, aV, aW, aX int64
	var aY, aZ, a0, T, a1, a2, a3, U, V, a4, a5, a6, a7, u, a8, a9 int64
	var ba, bb, bc, bd, be, v, w, bf, bg, bh, bi, bj, bk int64
	var bl, bm, W, X, bn, bo, Y, Z, bp, bq, aa, ab, br, bs float64
	ac = m.G0
	b = ac - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ad-(b+448)) < 131073 {
		goto e
	}
	Fn8678(m, b+448)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	x = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bl = *(*float64)(unsafe.Add(a, uint32(l1)))
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aB == 7 {
		goto n
	}
	e = x
o:
	if e == 0 {
		f = x
		goto p
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = af
p:
	if f == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[32])))
	if int32(uint32(n)>>16) != f {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	y = c + ag
	z = n & 65535
	A = z << 3
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aC
	bm = *(*float64)(unsafe.Add(a, uint32(y+A+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = bm
q:
	O = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = O
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aG
	Fn9886(m, b+416, b+304, b+288)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(Q+-1) {
		goto r
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+416))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) != 1 {
		goto b
	}
g:
	t = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = t
	aT = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aT
	if 1 < uint64(t+-1) {
		goto s
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+416))
	Z = float64(0)
	if base.F64_gt(Y, Z)|base.F64_lt(Y, Z) != 1 {
		goto c
	}
h:
	u = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a8
	if 1 < uint64(u+-1) {
		goto t
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+400))
	ab = float64(0)
	if base.F64_gt(aa, ab)|base.F64_lt(aa, ab) != 1 {
		goto d
	}
i:
	m.G0 = b + 2496
	return
a:
	return
n:
	e = base.I32_trunc_sat_f64_u(bl)
	goto o
f:
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aE
	Fn9162(m, b+336, b+320, 902168, 6187488)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto q
b:
	B = 0
	bn = *(*float64)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aJ == 7 {
		goto u
	}
	g = B
v:
	if g == 0 {
		h = B
		goto w
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = ak
w:
	if h == 0 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[33])))
	if int32(uint32(o)>>16) != h {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	C = c + al
	D = o & 65535
	E = D << 3
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(C+D+E&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aK
	bo = *(*float64)(unsafe.Add(a, uint32(C+E+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = bo
x:
	r = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = s
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	Fn10157(m, b+384, b+240, 433872, 6187632)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = R
	aN = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aQ
	Fn9870(m, b+336, b+224, b+208, b+192)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aS
	goto g
r:
	if Q == 0 {
		goto b
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aI
	aj = Fn10003(m, b+272)
	a = m.M
	if aj != 0 {
		goto g
	}
	goto b
u:
	g = base.I32_trunc_sat_f64_u(bn)
	goto v
j:
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aM
	Fn9162(m, b+336, b+256, 268120, 6187560)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto x
c:
	F = 0
	bp = *(*float64)(unsafe.Add(a, uint32(l1)))
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aW == 7 {
		goto y
	}
	i = F
z:
	if i == 0 {
		j = F
		goto A
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aq
A:
	if j == 0 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[34])))
	if int32(uint32(p)>>16) != j {
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	G = c + ar
	H = p & 65535
	I = H << 3
	aX = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aX
	bq = *(*float64)(unsafe.Add(a, uint32(G+I+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = bq
B:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a0
	T = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = T
	a1 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a3
	Fn10157(m, b+368, b+144, 433888, 6187776)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = V
	a4 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a7
	Fn9870(m, b+400, b+128, b+112, b+96)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto h
s:
	if t == 0 {
		goto c
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aV
	ap = Fn10003(m, b+176)
	a = m.M
	if ap != 0 {
		goto h
	}
	goto c
y:
	i = base.I32_trunc_sat_f64_u(bp)
	goto z
k:
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aZ
	Fn9162(m, b+336, b+160, 268120, 6187704)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto B
d:
	J = 0
	br = *(*float64)(unsafe.Add(a, uint32(l1)))
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bb == 7 {
		goto C
	}
	k = J
D:
	if k == 0 {
		l = J
		goto E
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aw
E:
	if l == 0 {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[35])))
	if int32(uint32(q)>>16) != l {
		goto l
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	K = c + ax
	L = q & 65535
	N = L << 3
	bc = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bc
	bs = *(*float64)(unsafe.Add(a, uint32(K+N+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = bs
m:
	v = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	Fn10157(m, b+352, b+48, 433904, 6187920)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bk
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto i
t:
	if u == 0 {
		goto d
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ba
	av = Fn10003(m, b+80)
	a = m.M
	if av != 0 {
		goto i
	}
	goto d
C:
	k = base.I32_trunc_sat_f64_u(br)
	goto D
l:
	bd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = be
	Fn9162(m, b+336, b+64, 268120, 6187848)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn5042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var I, b, J, K, o, g, c, i, L, j, n, N, p, q, r, O int32
	var P, Q, R, S, T, s, d, t, U, V, W, X, Y, Z, u, e int32
	var v, aa, ab, ac, k, l, w, x, ad, ae, af, ag, ah, y, f, z int32
	var ai, aj, ak int32
	var h, A, al, am, an, ao, B, ap, aq, ar, as, at, au, av, aw, C int64
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, D, aJ, aK, aL int64
	var aM, aN, E, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, F, aZ int64
	var a0, a1, a2, a3, a4, a5, a6, a7, G int64
	var H, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm float64
	var bn, bo, bp, bq, br, bs, bt, bu, bv, bw float64
	I = m.G0
	b = I - 2528
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(J-(b+464)) < 131073 {
		goto b
	}
	Fn8678(m, b+464)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = h
	o = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	c = g + l1
	H = *(*float64)(unsafe.Add(a, uint32(c)+56))
	A = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = H
	if A == 7 {
		goto e
	}
	i = o
f:
	if i == 0 {
		j = o
		goto g
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(g+i)+6)))
	j = L
g:
	if j == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(g+j<<2&28)+uint32(_consts[36])))
	if int32(uint32(n)>>16) != j {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(g+i)+12))
	p = g + N
	q = n & 65535
	r = q << 3
	al = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = al
	a8 = *(*float64)(unsafe.Add(a, uint32(p+r+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = a8
h:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ao
	B = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = B
	if base.I32_wrap_i64(B) != 72 {
		goto i
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+448))
	P = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(a9))+12))
	if P == 0 {
		goto j
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aq
	Fn10157(m, b+2512, b+160, 111680, 4403256)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ar
	ba = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = ba
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	bb = *(*float64)(unsafe.Add(a, uint32(c)+40))
	bc = *(*float64)(unsafe.Add(a, uint32(c)+8))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	bd = *(*float64)(unsafe.Add(a, uint32(c)+24))
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = at
	be = *(*float64)(unsafe.Add(a, uint32(l4)))
	bf = *(*float64)(unsafe.Add(a, uint32(l3)))
	au = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	s = 6
	Fn9120(m, b+384, s)
	a = m.M
	bg = *(*float64)(unsafe.Add(a, uint32(b)+384))
	d = g + base.I32_trunc_sat_f64_u(bg)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = bd
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(T)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = bc
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = bb
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(S)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(R)
	bh = *(*float64)(unsafe.Add(a, uint32(b)+400))
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = bh
	aw = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(av)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(aw)
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(au)
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = bf
	*(*float64)(unsafe.Add(a, uint32(d)+64)) = be
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(s)
	t = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[37])))
	if t != 0 {
		goto k
	}
	U = Fn10115(m, 513432)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(U)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	ax = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = az
	Fn9394(m, b+2512, b+144, 2310864, b+128)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
l:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aF
	Fn9870(m, b+2512, b+112, b+96, b+80)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
d:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	m.G0 = b + 2528
	return
a:
	return
e:
	i = base.I32_trunc_sat_f64_u(H)
	goto f
c:
	am = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = an
	Fn9162(m, b+352, b+272, 513384, 4403184)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
i:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aS
	Fn10157(m, b+2512, b+256, 111680, 6248688)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aT
	bp = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = bp
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	bq = *(*float64)(unsafe.Add(a, uint32(c)+40))
	br = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	bs = *(*float64)(unsafe.Add(a, uint32(c)+24))
	aU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aV
	bt = *(*float64)(unsafe.Add(a, uint32(l4)))
	aW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bu = *(*float64)(unsafe.Add(a, uint32(l2)))
	y = 6
	Fn9120(m, b+368, y)
	a = m.M
	bv = *(*float64)(unsafe.Add(a, uint32(b)+368))
	f = g + base.I32_trunc_sat_f64_u(bv)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = bs
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(ah)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = br
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = bq
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(ag)
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = bu
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(af)
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(aX)
	bw = *(*float64)(unsafe.Add(a, uint32(b)+384))
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = bw
	aY = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(aY)
	*(*uint8)(unsafe.Add(a, uint32(f)+21)) = uint8(aW)
	*(*float64)(unsafe.Add(a, uint32(f)+64)) = bt
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(y)
	z = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[38])))
	if z != 0 {
		goto m
	}
	ai = Fn10115(m, 905016)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(ai)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = F
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a1
	Fn9394(m, b+2512, b+240, 4403328, b+224)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
n:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a7
	Fn9870(m, b+2512, b+208, b+192, b+176)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto d
j:
	bi = *(*float64)(unsafe.Add(a, uint32(l4)))
	bj = *(*float64)(unsafe.Add(a, uint32(l3)))
	bk = *(*float64)(unsafe.Add(a, uint32(l2)))
	bl = *(*float64)(unsafe.Add(a, uint32(c)+40))
	bm = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bn = *(*float64)(unsafe.Add(a, uint32(c)+24))
	aG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	u = 6
	Fn9120(m, b+400, u)
	a = m.M
	bo = *(*float64)(unsafe.Add(a, uint32(b)+400))
	e = g + base.I32_trunc_sat_f64_u(bo)
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(aI)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(Y)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(aH)
	*(*uint8)(unsafe.Add(a, uint32(e)+21)) = uint8(aG)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = bn
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = bm
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = bl
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = bk
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = bj
	*(*float64)(unsafe.Add(a, uint32(e)+64)) = bi
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(u)
	v = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[39])))
	if v != 0 {
		goto o
	}
	aa = Fn10115(m, 513496)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(aa)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aL
	Fn9394(m, b+2512, b+64, 2310936, b+48)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
p:
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	k = Fn10049(m, ac, 72)
	a = m.M
	l = g + k
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	w = 16
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = k + w
	x = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = x
	aM = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aN
	Fn10109(m, k, x, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(k)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	aO = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b))) = aQ
	Fn9301(m, b+2512, b+w, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto d
k:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(t)
	goto l
o:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(v)
	goto p
m:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(z)
	goto n
}
func Fn5409(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var X, b, Y, Z, aa, ab, p, f, q, ac, g, i, ad, c, r, ae int32
	var af, ag, ah, ai, j, s, t, l, aj, ak, al, u, am, v, n, an int32
	var ao, ap, aq, ar, as, at, w, h, au, k, o, av, x, y, z, A int32
	var aw, ax, ay, az, aA int32
	var d, B, aB, aC, aD, aE, C, aF, aG, aH, aI, aJ, aK, aL, aM, aN int64
	var D, aO, aP, aQ, aR, E, aS, aT, aU, aV, aW, aX, aY, F, G, aZ int64
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, H, I, bb, bc, bd int64
	var be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, J, K, e int64
	var L, br, bs, bt, N, bu, bv, bw, bx int64
	var O, P, Q, by, R, S, bz, T, U, V, W, bA, bB float64
	X = m.G0
	b = X - 2688
	m.G0 = b
	if 33030144 <= uint32(b+624) {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Y-(b+624)) < 131073 {
		goto f
	}
	Fn8678(m, b+624)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(B+-1) {
		goto m
	}
	O = *(*float64)(unsafe.Add(a, uint32(l2)))
	P = float64(0)
	if base.F64_gt(O, P)|base.F64_lt(O, P) == 1 {
		goto g
	}
h:
	Fn10017(m, 42, 883808)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aE
	Fn8752(m, b+608, b+416)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	p = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	q = Fn10106(m, p, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+q))) = p
	Q = base.F64_convert_i32_u(q)
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = Q
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = C
	aF = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aH
	Fn9212(m, b+2672, b+400, b+384)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aJ
	g = b + 544
	i = b + 368
	ad = m.G0
	c = ad - 48
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if r == 6 {
		goto n
	}
	if r != 33 {
		goto o
	}
	aK = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aL
	Fn8721(m, c+32, c+16)
	a = m.M
	aM = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = aN
	Fn8779(m, g, c)
	a = m.M
i:
	m.G0 = c + 48
	D = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if 1 < uint64(D+-1) {
		goto p
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+544))
	S = float64(0)
	if base.F64_gt(R, S)|base.F64_lt(R, S) == 1 {
		goto j
	}
k:
	Fn10017(m, 42, 243880)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if B == 0 {
		goto h
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aC
	aa = Fn10003(m, b+432)
	a = m.M
	if aa == 0 {
		goto h
	}
	goto g
n:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	by = *(*float64)(unsafe.Add(a, uint32(i)))
	af = *(*int32)(unsafe.Add(a, uint32(ae+base.I32_trunc_sat_f64_u(by))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[9]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(ag)>>4) & 1)
	goto i
o:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto i
j:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aR
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = Q
	aS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	aW = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = E
	Fn9894(m, b+592, b+336, b+320, b+304, b+288)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aY
	j = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if j < 6 {
		goto b
	}
	if j&2147483519 == 67 {
		goto b
	}
	bz = *(*float64)(unsafe.Add(a, uint32(b)+592))
	s = 0
	if base.B2i32(j != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bz) != s) == s {
		goto b
	}
	F = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	T = *(*float64)(unsafe.Add(a, uint32(l3)))
	U = *(*float64)(unsafe.Add(a, uint32(b)+592))
	G = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if G != 1 {
		goto q
	}
	if F != 1 {
		goto c
	}
	if base.F64_ne(U, T) != 0 {
		goto c
	}
b:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ar == 0 {
		goto r
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bq
	J = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = J
	K = 6
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = K
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e
	L = 7
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	Fn9121(m, b+2672, b+64, b+48, b+32)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bs
	at = *(*int32)(unsafe.Add(a, uint32(b)+616))
	if at == 0 {
		goto s
	}
	w = 0
	bA = *(*float64)(unsafe.Add(a, uint32(b)+608))
	bt = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if bt == 7 {
		goto t
	}
	h = w
u:
	if h == 0 {
		k = w
		goto v
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(f+h)+6)))
	k = au
v:
	if k == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(f+k<<2&28)+uint32(_consts[41])))
	if int32(uint32(o)>>16) != k {
		goto l
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+600))
	av = *(*int32)(unsafe.Add(a, uint32(f+h)+12))
	x = f + av
	y = o & 65535
	z = 3
	A = y << (uint(z) % 32)
	bB = *(*float64)(unsafe.Add(a, uint32(b)+592))
	*(*float64)(unsafe.Add(a, uint32(x+A+o&65528)+8)) = bB
	*(*uint8)(unsafe.Add(a, uint32(x+y+A&524224))) = uint8(N)
	if uint32(base.I32_wrap_i64(N)) < uint32(z) {
		goto e
	}
	Fn10056(m, h)
	a = m.M
e:
	m.G0 = b + 2688
	return
p:
	if D == 0 {
		goto k
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aP
	ah = Fn10003(m, b+352)
	a = m.M
	if ah == 0 {
		goto k
	}
	goto j
c:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a8
	Fn10157(m, b+576, b+208, 376, 6008496)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	u = j + -6
	if 27 < uint32(u) {
		goto d
	}
	if int32(1)<<(uint(u)%32)&134217731 == 0 {
		goto d
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ba
	Fn8763(m, b+512, b+192)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+512))
	H = *(*int64)(unsafe.Add(a, uint32(b)+584))
	W = *(*float64)(unsafe.Add(a, uint32(b)+576))
	I = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if I != 1 {
		goto w
	}
	if H != 1 {
		goto b
	}
	if base.F64_eq(V, W) != 0 {
		goto d
	}
	goto b
q:
	t = base.I32_wrap_i64(F)
	l = base.I32_wrap_i64(G)
	if l&-129 != 67 {
		goto x
	}
	if t&-129 == 67 {
		goto y
	}
x:
	if l != t {
		goto c
	}
	if l != 4 {
		goto z
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a2
	aj = Fn10146(m, b+272, b+256)
	a = m.M
	if aj != 0 {
		goto c
	}
	goto b
y:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a6
	ak = Fn10130(m, b+240, b+224)
	a = m.M
	if ak != 0 {
		goto b
	}
	goto c
z:
	if base.I32_trunc_sat_f64_u(U) != base.I32_trunc_sat_f64_u(T) {
		goto c
	}
	goto b
d:
	bj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bk
	Fn8763(m, b+496, b+112)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bo
	Fn9299(m, b+2672, b+96, b+80)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
w:
	v = base.I32_wrap_i64(H)
	n = base.I32_wrap_i64(I)
	if n&-129 != 67 {
		goto A
	}
	if v&-129 == 67 {
		goto B
	}
A:
	if n != v {
		goto b
	}
	if n != 4 {
		goto C
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = be
	an = Fn10146(m, b+176, b+160)
	a = m.M
	if an == 0 {
		goto d
	}
	goto b
B:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bi
	ao = Fn10130(m, b+144, b+128)
	a = m.M
	if ao == 0 {
		goto b
	}
	goto d
C:
	if base.I32_trunc_sat_f64_u(V) == base.I32_trunc_sat_f64_u(W) {
		goto d
	}
	goto b
s:
	Fn10017(m, 42, 96824)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn10017(m, 43, 262008)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	h = base.I32_trunc_sat_f64_u(bA)
	goto u
l:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b))) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bx
	Fn9166(m, b+2672, b+16, 693408, b, 6008568, 1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn5480(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var K, a, L, N, O, P, Q, R, S, f, T, U, V, W, e, d int32
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int32
	var c, g, h, i, ai, aj, j, k, l, n, ak, al, am, an, ao, ap int64
	var o, p, q, r, aq, ar, s, as, t, u, v, w, x, y, at, au int64
	var av, aw, z, ax, ay, az, aA, aB, aC, aD, aE, aF, A, B, aG, aH int64
	var aI, aJ, aK, aL, C, D, E, aM, aN, aO, F, G, aP, aQ, aR, aS int64
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8 int64
	var H int64
	var I, J, a9 float64
	K = m.G0
	a = K - 2784
	m.G0 = a
	if 33030144 <= uint32(a+736) {
		goto b
	}
	L = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(L-(a+736)) < 131073 {
		goto b
	}
	Fn8678(m, a+736)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = c
	g = 4680796921302876160
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = g
	h = 6
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = g
	Fn8778(m, a+608, a+496)
	b = m.M
	i = *(*int64)(unsafe.Add(b, uint32(a)+616))
	if 1 < uint64(i+-1) {
		goto e
	}
	I = *(*float64)(unsafe.Add(b, uint32(a)+608))
	J = float64(0)
	if base.F64_gt(I, J)|base.F64_lt(I, J) == 1 {
		goto c
	}
d:
	o = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = p
	q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = q
	r = 1
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = o
	aq = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	ar = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aq
	Fn9870(m, a+688, a+384, a+368, a+352)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
f:
	s = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = s
	as = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = as
	if base.I32_wrap_i64(s) != 72 {
		goto g
	}
	S = 0
	f = *(*int32)(unsafe.Add(b, _consts[0]))
	a9 = *(*float64)(unsafe.Add(b, uint32(a)+720))
	T = *(*int32)(unsafe.Add(b, uint32(f+base.I32_trunc_sat_f64_u(a9))+12))
	if T == S {
		goto h
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = t
	Fn10157(m, a+560, a+272, 435512, 4205472)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = w
	x = 4691760289182384128
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = x
	y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = v
	at = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = au
	Fn9870(m, a+560, a+256, a+240, a+224)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = aw
i:
	aC = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = aD
j:
	aK = *(*int64)(unsafe.Add(b, _consts[42]))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aK
	aL = *(*int64)(unsafe.Add(b, _consts[43]))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = aL
	Fn10157(m, a+560, a+176, 97312, 4205544)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = C
	Fn10157(m, a+560, a+160, 434200, 4205616)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = E
	aM = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = aM
	if base.I32_wrap_i64(E) != 6 {
		goto k
	}
	aN = *(*int64)(unsafe.Add(b, _consts[42]))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aN
	aO = *(*int64)(unsafe.Add(b, _consts[43]))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aO
	Fn10157(m, a+560, a+48, 97312, 4205688)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = G
	aP = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = F
	aR = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a))) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aS
	Fn8974(m, a+672, a+32, a+16, a)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
l:
	ah = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if ah == 0 {
		goto m
	}
	a7 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = a8
n:
	m.G0 = a + 2784
	return
a:
	return
c:
	j = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = j
	k = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = j
	Fn10157(m, a+656, a+464, 96720, 4205400)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	l = 1
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = l
	n = 0
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = n
	ak = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	ap = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = ao
	Fn9876(m, a+688, a+448, a+432, a+416, a+400)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto f
e:
	if i == 0 {
		goto d
	}
	ai = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = aj
	O = Fn10003(m, a+480)
	b = m.M
	if O == 0 {
		goto d
	}
	goto c
g:
	aE = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = aF
	Fn10157(m, a+640, a+336, 435512, 6237744)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	A = 195
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = A
	B = 4691760289182384128
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = A
	aG = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = aJ
	Fn9870(m, a+704, a+320, a+304, a+288)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto j
h:
	W = int32(*(*uint8)(unsafe.Add(b, _consts[40])))
	e = Fn10049(m, W, 72)
	b = m.M
	d = f + e
	*(*int64)(unsafe.Add(b, uint32(d)+16)) = -536561673888056
	*(*int64)(unsafe.Add(b, uint32(d)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = e + 16
	*(*int32)(unsafe.Add(b, uint32(d))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+528)) = base.F64_convert_i32_u(e)
	z = 72
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = z
	ax = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = az
	Fn8742(m, a+560, a+208, a+192)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = aB
	goto i
k:
	aT = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aU
	Fn10157(m, a+560, a+144, 26152, 6237816)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = aW
	aX = *(*int64)(unsafe.Add(b, _consts[42]))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aX
	aY = *(*int64)(unsafe.Add(b, _consts[43]))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aY
	Fn10157(m, a+624, a+128, 97312, 6237888)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = a6
	Fn9876(m, a+672, a+112, a+96, a+80, a+64)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto l
m:
	H = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = H
	*(*int64)(unsafe.Add(b, uint32(l0))) = H
	goto n
}
func Fn5642(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, b, O, P, Q, h, e, R, S, o, j, d, p, T, U, q int32
	var V, k, W, X, Y, r, Z, aa, ab, ac, i, ad, ae, af, ag, ah int32
	var ai, aj, ak, al int32
	var c, s, am, t, u, v, an, ao, ap, aq, f, ar, as, at, au, g int64
	var w, x, av, aw, ax, ay, az, y, z, A, aA, aB, aC, B, C, D int64
	var aD, E, aE, l, n, F, G, aF, aG, aH, aI, aJ, aK, aL, aM, aN int64
	var aO, aP, aQ, aR, aS, aT, aU, aV, H, I, aW, aX, aY, aZ, a0, a1 int64
	var a2, J, a3, K, L, a4, a5, a6, a7, a8 float64
	N = m.G0
	b = N - 2624
	m.G0 = b
	if 33030144 <= uint32(b+576) {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(O-(b+576)) < 131073 {
		goto h
	}
	Fn8678(m, b+576)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
h:
	c = 0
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
	Q = 0
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	e = h + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	a2 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = s
	am = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = am
	Fn10157(m, b+400, b+352, 135176, 5273448)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = u
	J = *(*float64)(unsafe.Add(a, uint32(b)+400))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = J
	v = u & 4294967295
	if v == 72 {
		goto j
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ao
	Fn9115(m, b+528, b+336)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aq
	Fn10116(m, b+320)
	a = m.M
j:
	o = base.I32_trunc_sat_f64_u(J)
	j = h + o
	d = Q
i:
	if v != 72 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	if p <= d {
		goto b
	}
	if uint32(p) <= uint32(d) {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(T) <= uint32(d) {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)+4))
	f = *(*int64)(unsafe.Add(a, uint32(h+U+d<<3)))
	if f == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(f) {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f
d:
	D = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = D
	aD = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aD
	if base.I32_wrap_i64(D) != 0 {
		goto m
	}
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(o)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = E
	aE = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aE
	Fn9424(m, b+480, b+208, d)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
m:
	i = d + 1
e:
	l = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = l
	Fn10157(m, b+400, b+192, 139696, 5273520)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = F
	ae = Fn10129(m, b+176, 102208, 10)
	a = m.M
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aF
	a8 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = a8
	if ae == 0 {
		goto n
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aH
	Fn10157(m, b+448, b+160, 463512, 5273592)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aJ
	Fn10157(m, b+432, b+144, 183536, 5273664)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aP
	Fn9870(m, b+400, b+128, b+112, b+96)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		d = i
		goto i
	}
a:
	return
c:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = C
	goto d
b:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if ax != 0 {
		goto o
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+528))
	if base.I32_trunc_sat_f64_u(a4) == 0 {
		goto p
	}
o:
	Fn10117(m)
	a = m.M
	ay = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = az
	Fn9116(m, b+400, b+272)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
p:
	y = int64(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	z = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	a5 = *(*float64)(unsafe.Add(a, uint32(e)+40))
	a6 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = a6
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = a5
	a7 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = y
	A = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = A
	aA = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = z
	aB = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = y
	aC = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aC
	Fn5620(m, b+400, b+256, b+240, b+224)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	B = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	m.G0 = b + 2624
	return
k:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = as
	Fn9207(m, b+400, b+304)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = au
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+528))
	k = h + base.I32_trunc_sat_f64_u(a3)
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(W) < 3 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(X) <= 2 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k)+4))
	g = *(*int64)(unsafe.Add(a, uint32(h+Y)+16))
	if g == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(g) {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = g
g:
	x = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if 1 < uint64(x+-1) {
		goto r
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+368))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) != 1 {
		i = d
		goto e
	}
	goto b
l:
	if f&4398046511104 != 0 {
		q = b + 400
		*(*int64)(unsafe.Add(a, uint32(q)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(q))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto d
f:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = w
	goto g
q:
	if g&4398046511104 != 0 {
		r = b + 368
		*(*int64)(unsafe.Add(a, uint32(r)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(r))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto g
r:
	if x == 0 {
		i = d
		goto e
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aw
	Z = Fn10003(m, b+288)
	a = m.M
	if Z == 0 {
		i = d
		goto e
	}
	goto b
n:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aR
	Fn10157(m, b+400, b+80, 463512, 5273736)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aV
	Fn10157(m, b+400, b+64, 594416, 5273808)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	Fn10157(m, b+416, b+48, 183536, 5273880)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b))) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	Fn9870(m, b+400, b+32, b+16, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	d = i
	goto i
}
func Fn6632(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var af, b, ag, ah, ai, aj, u, c, e, ak, f, p, al, v, w, x int32
	var am, an, y, g, ao, h, q, ap, z, A, B, aq, ar, C, i, as int32
	var j, r, at, D, E, F, au, av, G, k, aw, l, s, ax, H, I int32
	var J, ay, az, K, n, aA, o, t, aB, L, N, O, aC, aD, aE, aF int32
	var d, P, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int64
	var Q, R, S, T, aU, aV, aW, aX, aY, aZ, a0, a1, U, V, a2, a3 int64
	var a4, a5, a6, a7, a8, a9, W, X, Y, Z, ba, bb, bc, bd, be, bf int64
	var aa, ab, bg, bh, bi, bj, bk, bl, bm, bn, ac, ad, bo, bp, bq, br int64
	var bs, bt, ae int64
	var bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE float64
	af = m.G0
	b = af - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ag-(b+448)) < 131073 {
		goto b
	}
	Fn8678(m, b+448)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if P == d {
		goto c
	}
	if P != 7 {
		goto i
	}
	bu = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(bu) == 0 {
		goto c
	}
i:
	aG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aH
	Fn10157(m, b+416, b+320, 133880, 3873336)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aL
	Fn10157(m, b+384, b+304, 127912, 3873408)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aP
	u = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bv = *(*float64)(unsafe.Add(a, uint32(l2)))
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aQ == 7 {
		goto j
	}
	e = u
k:
	if e == 0 {
		f = u
		goto l
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = ak
l:
	if f == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[44])))
	if int32(uint32(p)>>16) != f {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	v = c + al
	w = p & 65535
	x = w << 3
	aR = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aR
	bw = *(*float64)(unsafe.Add(a, uint32(v+x+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = bw
m:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = R
	S = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = S
	T = 2
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = R
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = T
	Fn9876(m, b+368, b+272, b+256, b+240, b+224)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	y = 0
	bx = *(*float64)(unsafe.Add(a, uint32(l2)))
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aY == 7 {
		goto n
	}
	g = y
o:
	if g == 0 {
		h = y
		goto p
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = ao
p:
	if h == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[45])))
	if int32(uint32(q)>>16) != h {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	z = c + ap
	A = q & 65535
	B = A << 3
	aZ = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aZ
	by = *(*float64)(unsafe.Add(a, uint32(z+B+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = by
q:
	U = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = U
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a3
	Fn9881(m, b+368, b+192, b+176)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a5
	C = 0
	bz = *(*float64)(unsafe.Add(a, uint32(l2)))
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a6 == 7 {
		goto r
	}
	i = C
s:
	if i == 0 {
		j = C
		goto t
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = as
t:
	if j == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[46])))
	if int32(uint32(r)>>16) != j {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	D = c + at
	E = r & 65535
	F = E << 3
	a7 = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a7
	bA = *(*float64)(unsafe.Add(a, uint32(D+F+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = bA
u:
	W = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = X
	Y = 4687794763057856512
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Y
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = W
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ba
	Fn9870(m, b+368, b+144, b+128, b+112)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	G = 0
	bB = *(*float64)(unsafe.Add(a, uint32(l2)))
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bc == 7 {
		goto v
	}
	k = G
w:
	if k == 0 {
		l = G
		goto x
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aw
x:
	if l == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[47])))
	if int32(uint32(s)>>16) != l {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	H = c + ax
	I = s & 65535
	J = I << 3
	bd = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bd
	bC = *(*float64)(unsafe.Add(a, uint32(H+J+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = bC
y:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bh
	Fn9881(m, b+368, b+80, b+64)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bj
	K = 0
	bD = *(*float64)(unsafe.Add(a, uint32(l2)))
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bk == 7 {
		goto z
	}
	n = K
A:
	if n == 0 {
		o = K
		goto B
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = aA
B:
	if o == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[48])))
	if int32(uint32(t)>>16) != o {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	L = c + aB
	N = t & 65535
	O = N << 3
	bl = int64(*(*uint8)(unsafe.Add(a, uint32(L+N+O&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bl
	bE = *(*float64)(unsafe.Add(a, uint32(L+O+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = bE
C:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ac
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bp = *(*int64)(unsafe.Add(a, uint32(l2)))
	bq = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b))) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bo
	Fn9870(m, b+368, b+32, b+16, b)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aE == 0 {
		goto D
	}
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bt
E:
	m.G0 = b + 2496
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	e = base.I32_trunc_sat_f64_u(bv)
	goto k
d:
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aT
	Fn9162(m, b+368, b+288, 443768, 3873480)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto m
n:
	g = base.I32_trunc_sat_f64_u(bx)
	goto o
e:
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a1
	Fn9162(m, b+368, b+208, 444040, 3873552)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto q
r:
	i = base.I32_trunc_sat_f64_u(bz)
	goto s
f:
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a9
	Fn9162(m, b+368, b+160, 444072, 3873624)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto u
v:
	k = base.I32_trunc_sat_f64_u(bB)
	goto w
g:
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bf
	Fn9162(m, b+368, b+96, 444040, 3873696)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto y
z:
	n = base.I32_trunc_sat_f64_u(bD)
	goto A
h:
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bn
	Fn9162(m, b+368, b+48, 443768, 3873768)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto C
D:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(l0))) = ae
	goto E
}
func Fn6657(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var Y, b, Z, aa, A, o, d, ab, B, ac, ad, e, ae, af, ag, ah int32
	var ai, aj int32
	var j, ak, al, p, am, C, an, ao, ap, aq, ar, D, as, q, r, at int64
	var s, au, k, E, F, G, av, t, l, H, I, J, aw, u, K, L int64
	var N, ax, v, ay, az, aA, aB, aC, aD, aE, aF, aG, w, aH, n, O int64
	var P, Q, aI, x, R, S, T, aJ, y, U, V, W, X, aK, z, aL int64
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int64
	var f, aX, aY, aZ, a0, g, c, a1, h, i float64
	Y = m.G0
	b = Y - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Z-(b+448)) < 131073 {
		goto h
	}
	Fn8678(m, b+448)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
h:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = j
	ak = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = al
	f = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	A = 3
	Fn9120(m, b+400, A)
	a = m.M
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = *(*float64)(unsafe.Add(a, uint32(b)+400))
	d = o + base.I32_trunc_sat_f64_u(aX)
	ab = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(p)
	am = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(am)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681950309000413184
	aY = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = aY
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(A)
	B = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[49])))
	if B != 0 {
		goto o
	}
	ac = Fn10115(m, 185288)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(ac)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	an = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ap
	Fn9394(m, b+352, b+192, 2171688, b+176)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
p:
	e = o + l1
	aZ = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aZ
	aq = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ar
	D = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	as = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	Fn10157(m, b+352, b+160, 104976, 2791608)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	at = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = at
	a0 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	Fn10157(m, b+352, b+144, 165592, 2791680)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	au = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = au
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	g = *(*float64)(unsafe.Add(a, uint32(b)+400))
	E = s + -1
	if 3 < uint64(E) {
		goto b
	}
	switch base.I32_wrap_i64(E) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto q
	}
	F = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(F) {
		goto r
	}
	G = F
s:
	t = G
i:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	c = *(*float64)(unsafe.Add(a, uint32(b)+432))
	l = *(*int64)(unsafe.Add(a, uint32(b)+440))
	H = l + -1
	if 3 < uint64(H) {
		goto c
	}
	switch base.I32_wrap_i64(H) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto t
	}
	I = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(I) {
		goto u
	}
	J = I
v:
	u = J
j:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = -536561674189096
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = u
	K = p + -1
	if 3 < uint64(K) {
		goto d
	}
	switch base.I32_wrap_i64(K) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto w
	}
	L = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(L) {
		goto x
	}
	N = L
y:
	v = N
k:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = v
	ay = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aD
	Fn9895(m, b+352, b+128, b+112, b+96, 5, b+280)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aE
	a1 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a1
	aF = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aG
	Fn10157(m, b+352, b+80, 368, 2791752)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = w
	aH = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aH
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	h = *(*float64)(unsafe.Add(a, uint32(b)+400))
	O = w + -1
	if 3 < uint64(O) {
		goto e
	}
	switch base.I32_wrap_i64(O) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto z
	}
	P = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(P) {
		goto A
	}
	Q = P
B:
	x = Q
l:
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = x
	R = l + -1
	if 3 < uint64(R) {
		goto f
	}
	switch base.I32_wrap_i64(R) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto C
	}
	S = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(S) {
		goto D
	}
	T = S
E:
	y = T
m:
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = -536561674354320
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = y
	i = *(*float64)(unsafe.Add(a, uint32(l5)))
	U = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	V = U + -1
	if 3 < uint64(V) {
		goto g
	}
	switch base.I32_wrap_i64(V) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto F
	}
	W = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(W) {
		goto G
	}
	X = W
H:
	z = X
n:
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	aL = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aQ
	Fn9895(m, b+352, b+64, b+48, b+32, 5, b+208)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aj == 0 {
		goto I
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	Fn10004(m, l0, b+16, b)
	a = m.M
J:
	m.G0 = b + 2496
	return
a:
	return
o:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(B)
	goto p
b:
	t = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto i
q:
	if base.F64_ge(g, float64(0)) == 0 {
		goto K
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
K:
	av = Fn9997(m, g)
	a = m.M
	t = av
	goto i
r:
	G = 9221120237041090560
	goto s
c:
	u = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto j
t:
	if base.F64_ge(c, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
L:
	aw = Fn9997(m, c)
	a = m.M
	u = aw
	goto j
u:
	J = 9221120237041090560
	goto v
d:
	v = p<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto k
w:
	if base.F64_ge(f, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto d
	}
M:
	ax = Fn9997(m, f)
	a = m.M
	v = ax
	goto k
x:
	N = 9221120237041090560
	goto y
e:
	x = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto l
z:
	if base.F64_ge(h, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto e
	}
N:
	aI = Fn9997(m, h)
	a = m.M
	x = aI
	goto l
A:
	Q = 9221120237041090560
	goto B
f:
	y = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto m
C:
	if base.F64_ge(c, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
O:
	aJ = Fn9997(m, c)
	a = m.M
	y = aJ
	goto m
D:
	T = 9221120237041090560
	goto E
g:
	z = U<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto n
F:
	if base.F64_ge(i, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto g
	}
P:
	aK = Fn9997(m, i)
	a = m.M
	z = aK
	goto n
G:
	X = 9221120237041090560
	goto H
I:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aW
	goto J
}
func Fn7617(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var Y, b, Z, aa, A, o, d, ab, B, ac, ad, e, ae, af, ag, ah int32
	var ai, aj int32
	var j, ak, al, p, am, C, an, ao, ap, aq, ar, D, as, q, r, at int64
	var s, au, k, E, F, G, av, t, l, H, I, J, aw, u, K, L int64
	var N, ax, v, ay, az, aA, aB, aC, aD, aE, aF, aG, w, aH, n, O int64
	var P, Q, aI, x, R, S, T, aJ, y, U, V, W, X, aK, z, aL int64
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int64
	var f, aX, aY, aZ, a0, g, c, a1, h, i float64
	Y = m.G0
	b = Y - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Z-(b+448)) < 131073 {
		goto h
	}
	Fn8678(m, b+448)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
h:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = j
	ak = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = al
	f = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	A = 3
	Fn9120(m, b+400, A)
	a = m.M
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = *(*float64)(unsafe.Add(a, uint32(b)+400))
	d = o + base.I32_trunc_sat_f64_u(aX)
	ab = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(p)
	am = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(am)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4682110287942254592
	aY = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = aY
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(A)
	B = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[50])))
	if B != 0 {
		goto o
	}
	ac = Fn10115(m, 196312)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(ac)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	an = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ap
	Fn9394(m, b+352, b+192, 2182488, b+176)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
p:
	e = o + l1
	aZ = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aZ
	aq = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ar
	D = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	as = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	Fn10157(m, b+352, b+160, 107304, 2834376)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	at = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = at
	a0 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	Fn10157(m, b+352, b+144, 111656, 2834448)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	au = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = au
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	g = *(*float64)(unsafe.Add(a, uint32(b)+400))
	E = s + -1
	if 3 < uint64(E) {
		goto b
	}
	switch base.I32_wrap_i64(E) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto q
	}
	F = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(F) {
		goto r
	}
	G = F
s:
	t = G
i:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	c = *(*float64)(unsafe.Add(a, uint32(b)+432))
	l = *(*int64)(unsafe.Add(a, uint32(b)+440))
	H = l + -1
	if 3 < uint64(H) {
		goto c
	}
	switch base.I32_wrap_i64(H) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto t
	}
	I = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(I) {
		goto u
	}
	J = I
v:
	u = J
j:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = -536561674243032
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = u
	K = p + -1
	if 3 < uint64(K) {
		goto d
	}
	switch base.I32_wrap_i64(K) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto w
	}
	L = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(L) {
		goto x
	}
	N = L
y:
	v = N
k:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = v
	ay = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aD
	Fn9895(m, b+352, b+128, b+112, b+96, 5, b+280)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aE
	a1 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a1
	aF = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aG
	Fn10157(m, b+352, b+80, 127048, 2834520)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = w
	aH = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aH
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	h = *(*float64)(unsafe.Add(a, uint32(b)+400))
	O = w + -1
	if 3 < uint64(O) {
		goto e
	}
	switch base.I32_wrap_i64(O) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto z
	}
	P = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(P) {
		goto A
	}
	Q = P
B:
	x = Q
l:
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = x
	R = l + -1
	if 3 < uint64(R) {
		goto f
	}
	switch base.I32_wrap_i64(R) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto C
	}
	S = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(S) {
		goto D
	}
	T = S
E:
	y = T
m:
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = -536561674227640
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = y
	i = *(*float64)(unsafe.Add(a, uint32(l5)))
	U = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	V = U + -1
	if 3 < uint64(V) {
		goto g
	}
	switch base.I32_wrap_i64(V) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto F
	}
	W = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(W) {
		goto G
	}
	X = W
H:
	z = X
n:
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	aL = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aQ
	Fn9895(m, b+352, b+64, b+48, b+32, 5, b+208)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aj == 0 {
		goto I
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	Fn10004(m, l0, b+16, b)
	a = m.M
J:
	m.G0 = b + 2496
	return
a:
	return
o:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(B)
	goto p
b:
	t = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto i
q:
	if base.F64_ge(g, float64(0)) == 0 {
		goto K
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
K:
	av = Fn9997(m, g)
	a = m.M
	t = av
	goto i
r:
	G = 9221120237041090560
	goto s
c:
	u = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto j
t:
	if base.F64_ge(c, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
L:
	aw = Fn9997(m, c)
	a = m.M
	u = aw
	goto j
u:
	J = 9221120237041090560
	goto v
d:
	v = p<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto k
w:
	if base.F64_ge(f, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto d
	}
M:
	ax = Fn9997(m, f)
	a = m.M
	v = ax
	goto k
x:
	N = 9221120237041090560
	goto y
e:
	x = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto l
z:
	if base.F64_ge(h, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto e
	}
N:
	aI = Fn9997(m, h)
	a = m.M
	x = aI
	goto l
A:
	Q = 9221120237041090560
	goto B
f:
	y = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto m
C:
	if base.F64_ge(c, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
O:
	aJ = Fn9997(m, c)
	a = m.M
	y = aJ
	goto m
D:
	T = 9221120237041090560
	goto E
g:
	z = U<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto n
F:
	if base.F64_ge(i, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto g
	}
P:
	aK = Fn9997(m, i)
	a = m.M
	z = aK
	goto n
G:
	X = 9221120237041090560
	goto H
I:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aW
	goto J
}
func Fn7907(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var Y, b, Z, aa, A, o, d, ab, B, ac, ad, e, ae, af, ag, ah int32
	var ai, aj int32
	var j, ak, al, p, am, C, an, ao, ap, aq, ar, D, as, q, r, at int64
	var s, au, k, E, F, G, av, t, l, H, I, J, aw, u, K, L int64
	var N, ax, v, ay, az, aA, aB, aC, aD, aE, aF, aG, w, aH, n, O int64
	var P, Q, aI, x, R, S, T, aJ, y, U, V, W, X, aK, z, aL int64
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int64
	var f, aX, aY, aZ, a0, g, c, a1, h, i float64
	Y = m.G0
	b = Y - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Z-(b+448)) < 131073 {
		goto h
	}
	Fn8678(m, b+448)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
h:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = j
	ak = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = al
	f = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	A = 3
	Fn9120(m, b+400, A)
	a = m.M
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = *(*float64)(unsafe.Add(a, uint32(b)+400))
	d = o + base.I32_trunc_sat_f64_u(aX)
	ab = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(p)
	am = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(am)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681956906070179840
	aY = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = aY
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(A)
	B = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[51])))
	if B != 0 {
		goto o
	}
	ac = Fn10115(m, 185200)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(ac)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	an = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ap
	Fn9394(m, b+352, b+192, 2171616, b+176)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
p:
	e = o + l1
	aZ = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aZ
	aq = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ar
	D = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	as = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	Fn10157(m, b+352, b+160, 105072, 2791248)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	at = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = at
	a0 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	Fn10157(m, b+352, b+144, 111656, 2791320)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	au = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = au
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	g = *(*float64)(unsafe.Add(a, uint32(b)+400))
	E = s + -1
	if 3 < uint64(E) {
		goto b
	}
	switch base.I32_wrap_i64(E) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto q
	}
	F = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(F) {
		goto r
	}
	G = F
s:
	t = G
i:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	c = *(*float64)(unsafe.Add(a, uint32(b)+432))
	l = *(*int64)(unsafe.Add(a, uint32(b)+440))
	H = l + -1
	if 3 < uint64(H) {
		goto c
	}
	switch base.I32_wrap_i64(H) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto t
	}
	I = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(I) {
		goto u
	}
	J = I
v:
	u = J
j:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = -536561674243032
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = u
	K = p + -1
	if 3 < uint64(K) {
		goto d
	}
	switch base.I32_wrap_i64(K) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto w
	}
	L = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(L) {
		goto x
	}
	N = L
y:
	v = N
k:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = v
	ay = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aD
	Fn9895(m, b+352, b+128, b+112, b+96, 5, b+280)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aE
	a1 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a1
	aF = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aG
	Fn10157(m, b+352, b+80, 111688, 2791392)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = w
	aH = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aH
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	h = *(*float64)(unsafe.Add(a, uint32(b)+400))
	O = w + -1
	if 3 < uint64(O) {
		goto e
	}
	switch base.I32_wrap_i64(O) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto z
	}
	P = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(P) {
		goto A
	}
	Q = P
B:
	x = Q
l:
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = x
	R = l + -1
	if 3 < uint64(R) {
		goto f
	}
	switch base.I32_wrap_i64(R) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto C
	}
	S = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(S) {
		goto D
	}
	T = S
E:
	y = T
m:
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = -536561674243000
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = y
	i = *(*float64)(unsafe.Add(a, uint32(l5)))
	U = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	V = U + -1
	if 3 < uint64(V) {
		goto g
	}
	switch base.I32_wrap_i64(V) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto F
	}
	W = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(W) {
		goto G
	}
	X = W
H:
	z = X
n:
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	aL = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aQ
	Fn9895(m, b+352, b+64, b+48, b+32, 5, b+208)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aj == 0 {
		goto I
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	Fn10004(m, l0, b+16, b)
	a = m.M
J:
	m.G0 = b + 2496
	return
a:
	return
o:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(B)
	goto p
b:
	t = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto i
q:
	if base.F64_ge(g, float64(0)) == 0 {
		goto K
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
K:
	av = Fn9997(m, g)
	a = m.M
	t = av
	goto i
r:
	G = 9221120237041090560
	goto s
c:
	u = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto j
t:
	if base.F64_ge(c, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
L:
	aw = Fn9997(m, c)
	a = m.M
	u = aw
	goto j
u:
	J = 9221120237041090560
	goto v
d:
	v = p<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto k
w:
	if base.F64_ge(f, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto d
	}
M:
	ax = Fn9997(m, f)
	a = m.M
	v = ax
	goto k
x:
	N = 9221120237041090560
	goto y
e:
	x = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto l
z:
	if base.F64_ge(h, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto e
	}
N:
	aI = Fn9997(m, h)
	a = m.M
	x = aI
	goto l
A:
	Q = 9221120237041090560
	goto B
f:
	y = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto m
C:
	if base.F64_ge(c, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
O:
	aJ = Fn9997(m, c)
	a = m.M
	y = aJ
	goto m
D:
	T = 9221120237041090560
	goto E
g:
	z = U<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto n
F:
	if base.F64_ge(i, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto g
	}
P:
	aK = Fn9997(m, i)
	a = m.M
	z = aK
	goto n
G:
	X = 9221120237041090560
	goto H
I:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aW
	goto J
}
func Fn7944(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var B, b, C, D, l, d, E, F, G, H, I, J, K, L, N, O int32
	var P, Q, R int32
	var c, n, o, S, T, U, V, W, X, p, e, q, r, Y, Z, aa int64
	var ab, s, ac, ad, ae, af, ag, ah, t, ai, aj, ak, u, v, al, f int64
	var am, an, ao, ap, aq, ar, as, g, at, au, av, aw, ax, ay, az, aA int64
	var aB, j, h, w, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, i, aM int64
	var aN, aO, aP, aQ, aR, aS, aT, x int64
	var aU, aV, aW, y, z, aX, k, aY, aZ, a0, a1, a2, a3, a4, A, a5 float64
	var a6, a7 float64
	B = m.G0
	b = B - 2912
	m.G0 = b
	if 33030144 <= uint32(b+848) {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(C-(b+848)) < 131073 {
		goto c
	}
	Fn8678(m, b+848)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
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
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	d = l + l1
	n = int64(*(*uint8)(unsafe.Add(a, uint32(d)+256)))
	aU = *(*float64)(unsafe.Add(a, uint32(d)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = n
	o = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[52]))))
	aV = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[53])))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = n
	S = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = o
	V = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = T
	Fn9876(m, b+800, b+512, b+496, b+480, b+464)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+808))
	if F != 72 {
		goto h
	}
	aW = *(*float64)(unsafe.Add(a, uint32(b)+800))
	G = *(*int32)(unsafe.Add(a, uint32(l+base.I32_trunc_sat_f64_u(aW))))
	z = base.F64_convert_i32_u(G)
i:
	if base.F64_eq(z, float64(0)) != 0 {
		goto d
	}
b:
	a4 = *(*float64)(unsafe.Add(a, uint32(d)+232))
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(d)+240)))
	j = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[52]))))
	A = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[53])))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = j
	a5 = *(*float64)(unsafe.Add(a, uint32(d)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = a5
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aB
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = a4
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = j
	w = int64(*(*uint8)(unsafe.Add(a, uint32(d)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = w
	aC = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	aF = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aD
	Fn9876(m, b+736, b+160, b+144, b+128, b+112)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if aG != 1 {
		goto e
	}
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aH != 1 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 1
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+736))
	a7 = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_add(a6, a7)
f:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = i
	aM = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b))) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aT
	Fn9933(m, b+2896, b+64, b+48, b+32, b+16, b)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		x = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
		*(*int64)(unsafe.Add(a, uint32(l0))) = x
		m.G0 = b + 2912
		return
	}
a:
	return
d:
	aX = *(*float64)(unsafe.Add(a, uint32(d)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = aX
	k = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = k
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e
	q = int64(*(*uint8)(unsafe.Add(a, uint32(d)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = q
	r = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[54]))))
	aY = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[55])))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = r
	Y = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	Fn9876(m, b+608, b+432, b+416, b+400, b+384)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = 0
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = s
	ac = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if ac != s {
		goto j
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+608))
	if base.F64_gt(aZ, float64(0)) != 0 {
		goto g
	}
	goto b
k:
	if base.I32_wrap_i64(p) != 1 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(y) != 0 {
		goto b
	}
	goto d
h:
	W = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = X
	Fn9872(m, b+2896, b+448)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	p = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	if p != 1 {
		goto k
	}
	z = y
	goto i
g:
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(d)+240)))
	t = 37
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = t
	a0 = *(*float64)(unsafe.Add(a, uint32(d)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = k
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[52]))))
	a1 = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[53])))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = a0
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = 4691518808941133824
	u = int64(*(*uint8)(unsafe.Add(a, uint32(d)+256)))
	a2 = *(*float64)(unsafe.Add(a, uint32(d)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = u
	v = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[54]))))
	a3 = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[55])))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = u
	al = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = al
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = v
	ao = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = an
	Fn9876(m, b+656, b+336, b+320, b+304, b+288)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = as
	Fn8883(m, b+640, b+272, b+256)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g
	at = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	ax = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = av
	az = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aA
	Fn9933(m, b+2896, b+240, b+224, b+208, b+192, b+176)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
j:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ag
	J = Fn10149(m, b+368, b+352)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 1 {
		goto b
	}
	goto g
e:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aL
	Fn9558(m, b+720, b+96, b+80)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn8078(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var Y, b, Z, aa, A, o, d, ab, B, ac, ad, e, ae, af, ag, ah int32
	var ai, aj int32
	var j, ak, al, p, am, C, an, ao, ap, aq, ar, D, as, q, r, at int64
	var s, au, k, E, F, G, av, t, l, H, I, J, aw, u, K, L int64
	var N, ax, v, ay, az, aA, aB, aC, aD, aE, aF, aG, w, aH, n, O int64
	var P, Q, aI, x, R, S, T, aJ, y, U, V, W, X, aK, z, aL int64
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int64
	var f, aX, aY, aZ, a0, g, c, a1, h, i float64
	Y = m.G0
	b = Y - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Z-(b+448)) < 131073 {
		goto h
	}
	Fn8678(m, b+448)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
h:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = j
	ak = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = al
	f = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	A = 3
	Fn9120(m, b+400, A)
	a = m.M
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = *(*float64)(unsafe.Add(a, uint32(b)+400))
	d = o + base.I32_trunc_sat_f64_u(aX)
	ab = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(p)
	am = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(am)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681734804721369088
	aY = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = aY
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(A)
	B = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[56])))
	if B != 0 {
		goto o
	}
	ac = Fn10115(m, 194168)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(ac)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	an = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ap
	Fn9394(m, b+352, b+192, 2180184, b+176)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
p:
	e = o + l1
	aZ = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aZ
	aq = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ar
	D = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	as = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	Fn10157(m, b+352, b+160, 101840, 2825808)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	at = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = at
	a0 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	Fn10157(m, b+352, b+144, 127912, 2825880)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	au = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = au
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	g = *(*float64)(unsafe.Add(a, uint32(b)+400))
	E = s + -1
	if 3 < uint64(E) {
		goto b
	}
	switch base.I32_wrap_i64(E) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto q
	}
	F = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(F) {
		goto r
	}
	G = F
s:
	t = G
i:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	c = *(*float64)(unsafe.Add(a, uint32(b)+432))
	l = *(*int64)(unsafe.Add(a, uint32(b)+440))
	H = l + -1
	if 3 < uint64(H) {
		goto c
	}
	switch base.I32_wrap_i64(H) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto t
	}
	I = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(I) {
		goto u
	}
	J = I
v:
	u = J
j:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = -536561674226776
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = u
	K = p + -1
	if 3 < uint64(K) {
		goto d
	}
	switch base.I32_wrap_i64(K) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto w
	}
	L = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(L) {
		goto x
	}
	N = L
y:
	v = N
k:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = v
	ay = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aD
	Fn9895(m, b+352, b+128, b+112, b+96, 5, b+280)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aE
	a1 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a1
	aF = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aG
	Fn10157(m, b+352, b+80, 133880, 2825952)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = w
	aH = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aH
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	h = *(*float64)(unsafe.Add(a, uint32(b)+400))
	O = w + -1
	if 3 < uint64(O) {
		goto e
	}
	switch base.I32_wrap_i64(O) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto z
	}
	P = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(P) {
		goto A
	}
	Q = P
B:
	x = Q
l:
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = x
	R = l + -1
	if 3 < uint64(R) {
		goto f
	}
	switch base.I32_wrap_i64(R) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto C
	}
	S = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(S) {
		goto D
	}
	T = S
E:
	y = T
m:
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = -536561674220808
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = y
	i = *(*float64)(unsafe.Add(a, uint32(l5)))
	U = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	V = U + -1
	if 3 < uint64(V) {
		goto g
	}
	switch base.I32_wrap_i64(V) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto F
	}
	W = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(W) {
		goto G
	}
	X = W
H:
	z = X
n:
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	aL = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aQ
	Fn9895(m, b+352, b+64, b+48, b+32, 5, b+208)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aj == 0 {
		goto I
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	Fn10004(m, l0, b+16, b)
	a = m.M
J:
	m.G0 = b + 2496
	return
a:
	return
o:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(B)
	goto p
b:
	t = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto i
q:
	if base.F64_ge(g, float64(0)) == 0 {
		goto K
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
K:
	av = Fn9997(m, g)
	a = m.M
	t = av
	goto i
r:
	G = 9221120237041090560
	goto s
c:
	u = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto j
t:
	if base.F64_ge(c, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
L:
	aw = Fn9997(m, c)
	a = m.M
	u = aw
	goto j
u:
	J = 9221120237041090560
	goto v
d:
	v = p<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto k
w:
	if base.F64_ge(f, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto d
	}
M:
	ax = Fn9997(m, f)
	a = m.M
	v = ax
	goto k
x:
	N = 9221120237041090560
	goto y
e:
	x = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto l
z:
	if base.F64_ge(h, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto e
	}
N:
	aI = Fn9997(m, h)
	a = m.M
	x = aI
	goto l
A:
	Q = 9221120237041090560
	goto B
f:
	y = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto m
C:
	if base.F64_ge(c, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
O:
	aJ = Fn9997(m, c)
	a = m.M
	y = aJ
	goto m
D:
	T = 9221120237041090560
	goto E
g:
	z = U<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto n
F:
	if base.F64_ge(i, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto g
	}
P:
	aK = Fn9997(m, i)
	a = m.M
	z = aK
	goto n
G:
	X = 9221120237041090560
	goto H
I:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aW
	goto J
}
func Fn8121(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var Y, b, Z, aa, A, o, d, ab, B, ac, ad, e, ae, af, ag, ah int32
	var ai, aj int32
	var j, ak, al, p, am, C, an, ao, ap, aq, ar, D, as, q, r, at int64
	var s, au, k, E, F, G, av, t, l, H, I, J, aw, u, K, L int64
	var N, ax, v, ay, az, aA, aB, aC, aD, aE, aF, aG, w, aH, n, O int64
	var P, Q, aI, x, R, S, T, aJ, y, U, V, W, X, aK, z, aL int64
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int64
	var f, aX, aY, aZ, a0, g, c, a1, h, i float64
	Y = m.G0
	b = Y - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Z-(b+448)) < 131073 {
		goto h
	}
	Fn8678(m, b+448)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
h:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = j
	ak = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = al
	f = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	A = 3
	Fn9120(m, b+400, A)
	a = m.M
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = *(*float64)(unsafe.Add(a, uint32(b)+400))
	d = o + base.I32_trunc_sat_f64_u(aX)
	ab = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(p)
	am = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(am)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681729856919044096
	aY = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = aY
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(A)
	B = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[57])))
	if B != 0 {
		goto o
	}
	ac = Fn10115(m, 189152)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(ac)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	an = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ap
	Fn9394(m, b+352, b+192, 2175864, b+176)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
p:
	e = o + l1
	aZ = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aZ
	aq = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ar
	D = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	as = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	Fn10157(m, b+352, b+160, 101768, 2807520)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	at = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = at
	a0 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	Fn10157(m, b+352, b+144, 151544, 2807592)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	au = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = au
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	g = *(*float64)(unsafe.Add(a, uint32(b)+400))
	E = s + -1
	if 3 < uint64(E) {
		goto b
	}
	switch base.I32_wrap_i64(E) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto q
	}
	F = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(F) {
		goto r
	}
	G = F
s:
	t = G
i:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	c = *(*float64)(unsafe.Add(a, uint32(b)+432))
	l = *(*int64)(unsafe.Add(a, uint32(b)+440))
	H = l + -1
	if 3 < uint64(H) {
		goto c
	}
	switch base.I32_wrap_i64(H) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto t
	}
	I = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(I) {
		goto u
	}
	J = I
v:
	u = J
j:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = -536561674203144
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = u
	K = p + -1
	if 3 < uint64(K) {
		goto d
	}
	switch base.I32_wrap_i64(K) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto w
	}
	L = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(L) {
		goto x
	}
	N = L
y:
	v = N
k:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = v
	ay = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aD
	Fn9895(m, b+352, b+128, b+112, b+96, 5, b+280)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aE
	a1 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a1
	aF = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aG
	Fn10157(m, b+352, b+80, 127112, 2807664)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = w
	aH = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aH
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	h = *(*float64)(unsafe.Add(a, uint32(b)+400))
	O = w + -1
	if 3 < uint64(O) {
		goto e
	}
	switch base.I32_wrap_i64(O) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto z
	}
	P = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(P) {
		goto A
	}
	Q = P
B:
	x = Q
l:
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = x
	R = l + -1
	if 3 < uint64(R) {
		goto f
	}
	switch base.I32_wrap_i64(R) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto C
	}
	S = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(S) {
		goto D
	}
	T = S
E:
	y = T
m:
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = -536561674227576
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = y
	i = *(*float64)(unsafe.Add(a, uint32(l5)))
	U = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	V = U + -1
	if 3 < uint64(V) {
		goto g
	}
	switch base.I32_wrap_i64(V) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto F
	}
	W = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(W) {
		goto G
	}
	X = W
H:
	z = X
n:
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	aL = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aQ
	Fn9895(m, b+352, b+64, b+48, b+32, 5, b+208)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aj == 0 {
		goto I
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	Fn10004(m, l0, b+16, b)
	a = m.M
J:
	m.G0 = b + 2496
	return
a:
	return
o:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(B)
	goto p
b:
	t = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto i
q:
	if base.F64_ge(g, float64(0)) == 0 {
		goto K
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
K:
	av = Fn9997(m, g)
	a = m.M
	t = av
	goto i
r:
	G = 9221120237041090560
	goto s
c:
	u = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto j
t:
	if base.F64_ge(c, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
L:
	aw = Fn9997(m, c)
	a = m.M
	u = aw
	goto j
u:
	J = 9221120237041090560
	goto v
d:
	v = p<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto k
w:
	if base.F64_ge(f, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto d
	}
M:
	ax = Fn9997(m, f)
	a = m.M
	v = ax
	goto k
x:
	N = 9221120237041090560
	goto y
e:
	x = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto l
z:
	if base.F64_ge(h, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto e
	}
N:
	aI = Fn9997(m, h)
	a = m.M
	x = aI
	goto l
A:
	Q = 9221120237041090560
	goto B
f:
	y = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto m
C:
	if base.F64_ge(c, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
O:
	aJ = Fn9997(m, c)
	a = m.M
	y = aJ
	goto m
D:
	T = 9221120237041090560
	goto E
g:
	z = U<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto n
F:
	if base.F64_ge(i, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto g
	}
P:
	aK = Fn9997(m, i)
	a = m.M
	z = aK
	goto n
G:
	X = 9221120237041090560
	goto H
I:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aW
	goto J
}
func Fn8316(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var Y, b, Z, aa, A, o, d, ab, B, ac, ad, e, ae, af, ag, ah int32
	var ai, aj int32
	var j, ak, al, p, am, C, an, ao, ap, aq, ar, D, as, q, r, at int64
	var s, au, k, E, F, G, av, t, l, H, I, J, aw, u, K, L int64
	var N, ax, v, ay, az, aA, aB, aC, aD, aE, aF, aG, w, aH, n, O int64
	var P, Q, aI, x, R, S, T, aJ, y, U, V, W, X, aK, z, aL int64
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int64
	var f, aX, aY, aZ, a0, g, c, a1, h, i float64
	Y = m.G0
	b = Y - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Z-(b+448)) < 131073 {
		goto h
	}
	Fn8678(m, b+448)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
h:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = j
	ak = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = al
	f = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	A = 3
	Fn9120(m, b+400, A)
	a = m.M
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = *(*float64)(unsafe.Add(a, uint32(b)+400))
	d = o + base.I32_trunc_sat_f64_u(aX)
	ab = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(p)
	am = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(am)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4682191651802710016
	aY = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = aY
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(A)
	B = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[58])))
	if B != 0 {
		goto o
	}
	ac = Fn10115(m, 193352)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(ac)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	an = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ap
	Fn9394(m, b+352, b+192, 2179464, b+176)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
p:
	e = o + l1
	aZ = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aZ
	aq = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ar
	D = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	as = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	Fn10157(m, b+352, b+160, 108488, 2823000)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	at = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = at
	a0 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	Fn10157(m, b+352, b+144, 127160, 2823072)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	au = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = au
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	g = *(*float64)(unsafe.Add(a, uint32(b)+400))
	E = s + -1
	if 3 < uint64(E) {
		goto b
	}
	switch base.I32_wrap_i64(E) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto q
	}
	F = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(F) {
		goto r
	}
	G = F
s:
	t = G
i:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	c = *(*float64)(unsafe.Add(a, uint32(b)+432))
	l = *(*int64)(unsafe.Add(a, uint32(b)+440))
	H = l + -1
	if 3 < uint64(H) {
		goto c
	}
	switch base.I32_wrap_i64(H) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto t
	}
	I = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(I) {
		goto u
	}
	J = I
v:
	u = J
j:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = -536561674227528
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = u
	K = p + -1
	if 3 < uint64(K) {
		goto d
	}
	switch base.I32_wrap_i64(K) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto w
	}
	L = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(L) {
		goto x
	}
	N = L
y:
	v = N
k:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = v
	ay = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aD
	Fn9895(m, b+352, b+128, b+112, b+96, 5, b+280)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aE
	a1 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a1
	aF = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aG
	Fn10157(m, b+352, b+80, 131176, 2823144)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = w
	aH = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aH
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	h = *(*float64)(unsafe.Add(a, uint32(b)+400))
	O = w + -1
	if 3 < uint64(O) {
		goto e
	}
	switch base.I32_wrap_i64(O) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto z
	}
	P = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(P) {
		goto A
	}
	Q = P
B:
	x = Q
l:
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = x
	R = l + -1
	if 3 < uint64(R) {
		goto f
	}
	switch base.I32_wrap_i64(R) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto C
	}
	S = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(S) {
		goto D
	}
	T = S
E:
	y = T
m:
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = -536561674223512
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = y
	i = *(*float64)(unsafe.Add(a, uint32(l5)))
	U = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	V = U + -1
	if 3 < uint64(V) {
		goto g
	}
	switch base.I32_wrap_i64(V) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto F
	}
	W = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(W) {
		goto G
	}
	X = W
H:
	z = X
n:
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	aL = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aQ
	Fn9895(m, b+352, b+64, b+48, b+32, 5, b+208)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aj == 0 {
		goto I
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	Fn10004(m, l0, b+16, b)
	a = m.M
J:
	m.G0 = b + 2496
	return
a:
	return
o:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(B)
	goto p
b:
	t = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto i
q:
	if base.F64_ge(g, float64(0)) == 0 {
		goto K
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
K:
	av = Fn9997(m, g)
	a = m.M
	t = av
	goto i
r:
	G = 9221120237041090560
	goto s
c:
	u = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto j
t:
	if base.F64_ge(c, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
L:
	aw = Fn9997(m, c)
	a = m.M
	u = aw
	goto j
u:
	J = 9221120237041090560
	goto v
d:
	v = p<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto k
w:
	if base.F64_ge(f, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto d
	}
M:
	ax = Fn9997(m, f)
	a = m.M
	v = ax
	goto k
x:
	N = 9221120237041090560
	goto y
e:
	x = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto l
z:
	if base.F64_ge(h, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto e
	}
N:
	aI = Fn9997(m, h)
	a = m.M
	x = aI
	goto l
A:
	Q = 9221120237041090560
	goto B
f:
	y = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto m
C:
	if base.F64_ge(c, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
O:
	aJ = Fn9997(m, c)
	a = m.M
	y = aJ
	goto m
D:
	T = 9221120237041090560
	goto E
g:
	z = U<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto n
F:
	if base.F64_ge(i, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto g
	}
P:
	aK = Fn9997(m, i)
	a = m.M
	z = aK
	goto n
G:
	X = 9221120237041090560
	goto H
I:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aW
	goto J
}
func Fn8371(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var af, b, ag, ah, ai, aj, u, c, e, ak, f, p, al, v, w, x int32
	var am, an, y, g, ao, h, q, ap, z, A, B, aq, ar, C, i, as int32
	var j, r, at, D, E, F, au, av, G, k, aw, l, s, ax, H, I int32
	var J, ay, az, K, n, aA, o, t, aB, L, N, O, aC, aD, aE, aF int32
	var d, P, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int64
	var Q, R, S, T, aU, aV, aW, aX, aY, aZ, a0, a1, U, V, a2, a3 int64
	var a4, a5, a6, a7, a8, a9, W, X, Y, Z, ba, bb, bc, bd, be, bf int64
	var aa, ab, bg, bh, bi, bj, bk, bl, bm, bn, ac, ad, bo, bp, bq, br int64
	var bs, bt, ae int64
	var bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE float64
	af = m.G0
	b = af - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ag-(b+448)) < 131073 {
		goto b
	}
	Fn8678(m, b+448)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if P == d {
		goto c
	}
	if P != 7 {
		goto i
	}
	bu = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(bu) == 0 {
		goto c
	}
i:
	aG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aH
	Fn10157(m, b+416, b+320, 133880, 3846264)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aL
	Fn10157(m, b+384, b+304, 127912, 3846336)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aP
	u = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bv = *(*float64)(unsafe.Add(a, uint32(l2)))
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aQ == 7 {
		goto j
	}
	e = u
k:
	if e == 0 {
		f = u
		goto l
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = ak
l:
	if f == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[59])))
	if int32(uint32(p)>>16) != f {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	v = c + al
	w = p & 65535
	x = w << 3
	aR = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aR
	bw = *(*float64)(unsafe.Add(a, uint32(v+x+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = bw
m:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = R
	S = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = S
	T = 2
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = R
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = T
	Fn9876(m, b+368, b+272, b+256, b+240, b+224)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	y = 0
	bx = *(*float64)(unsafe.Add(a, uint32(l2)))
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aY == 7 {
		goto n
	}
	g = y
o:
	if g == 0 {
		h = y
		goto p
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = ao
p:
	if h == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[60])))
	if int32(uint32(q)>>16) != h {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	z = c + ap
	A = q & 65535
	B = A << 3
	aZ = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aZ
	by = *(*float64)(unsafe.Add(a, uint32(z+B+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = by
q:
	U = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = U
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a3
	Fn9881(m, b+368, b+192, b+176)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a5
	C = 0
	bz = *(*float64)(unsafe.Add(a, uint32(l2)))
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a6 == 7 {
		goto r
	}
	i = C
s:
	if i == 0 {
		j = C
		goto t
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = as
t:
	if j == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[61])))
	if int32(uint32(r)>>16) != j {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	D = c + at
	E = r & 65535
	F = E << 3
	a7 = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a7
	bA = *(*float64)(unsafe.Add(a, uint32(D+F+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = bA
u:
	W = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = X
	Y = 4687769474290417664
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Y
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = W
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ba
	Fn9870(m, b+368, b+144, b+128, b+112)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	G = 0
	bB = *(*float64)(unsafe.Add(a, uint32(l2)))
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bc == 7 {
		goto v
	}
	k = G
w:
	if k == 0 {
		l = G
		goto x
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aw
x:
	if l == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[62])))
	if int32(uint32(s)>>16) != l {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	H = c + ax
	I = s & 65535
	J = I << 3
	bd = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bd
	bC = *(*float64)(unsafe.Add(a, uint32(H+J+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = bC
y:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bh
	Fn9881(m, b+368, b+80, b+64)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bj
	K = 0
	bD = *(*float64)(unsafe.Add(a, uint32(l2)))
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bk == 7 {
		goto z
	}
	n = K
A:
	if n == 0 {
		o = K
		goto B
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = aA
B:
	if o == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[63])))
	if int32(uint32(t)>>16) != o {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	L = c + aB
	N = t & 65535
	O = N << 3
	bl = int64(*(*uint8)(unsafe.Add(a, uint32(L+N+O&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bl
	bE = *(*float64)(unsafe.Add(a, uint32(L+O+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = bE
C:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ac
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bp = *(*int64)(unsafe.Add(a, uint32(l2)))
	bq = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b))) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bo
	Fn9870(m, b+368, b+32, b+16, b)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aE == 0 {
		goto D
	}
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bt
E:
	m.G0 = b + 2496
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	e = base.I32_trunc_sat_f64_u(bv)
	goto k
d:
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aT
	Fn9162(m, b+368, b+288, 443768, 3846408)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto m
n:
	g = base.I32_trunc_sat_f64_u(bx)
	goto o
e:
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a1
	Fn9162(m, b+368, b+208, 444040, 3846480)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto q
r:
	i = base.I32_trunc_sat_f64_u(bz)
	goto s
f:
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a9
	Fn9162(m, b+368, b+160, 444072, 3846552)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto u
v:
	k = base.I32_trunc_sat_f64_u(bB)
	goto w
g:
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bf
	Fn9162(m, b+368, b+96, 444040, 3846624)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto y
z:
	n = base.I32_trunc_sat_f64_u(bD)
	goto A
h:
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bn
	Fn9162(m, b+368, b+48, 443768, 3846696)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto C
D:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(l0))) = ae
	goto E
}
func Fn8409(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var Y, b, Z, aa, A, o, d, ab, B, ac, ad, e, ae, af, ag, ah int32
	var ai, aj int32
	var j, ak, al, p, am, C, an, ao, ap, aq, ar, D, as, q, r, at int64
	var s, au, k, E, F, G, av, t, l, H, I, J, aw, u, K, L int64
	var N, ax, v, ay, az, aA, aB, aC, aD, aE, aF, aG, w, aH, n, O int64
	var P, Q, aI, x, R, S, T, aJ, y, U, V, W, X, aK, z, aL int64
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int64
	var f, aX, aY, aZ, a0, g, c, a1, h, i float64
	Y = m.G0
	b = Y - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Z-(b+448)) < 131073 {
		goto h
	}
	Fn8678(m, b+448)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
h:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = j
	ak = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = al
	f = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	A = 3
	Fn9120(m, b+400, A)
	a = m.M
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = *(*float64)(unsafe.Add(a, uint32(b)+400))
	d = o + base.I32_trunc_sat_f64_u(aX)
	ab = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(p)
	am = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(am)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681613858442313728
	aY = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = aY
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(A)
	B = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[64])))
	if B != 0 {
		goto o
	}
	ac = Fn10115(m, 190576)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(ac)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	an = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ap
	Fn9394(m, b+352, b+192, 2177160, b+176)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
p:
	e = o + l1
	aZ = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aZ
	aq = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ar
	D = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	as = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	Fn10157(m, b+352, b+160, 100080, 2812848)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	at = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = at
	a0 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	Fn10157(m, b+352, b+144, 111736, 2812920)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	au = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = au
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	g = *(*float64)(unsafe.Add(a, uint32(b)+400))
	E = s + -1
	if 3 < uint64(E) {
		goto b
	}
	switch base.I32_wrap_i64(E) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto q
	}
	F = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(F) {
		goto r
	}
	G = F
s:
	t = G
i:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	c = *(*float64)(unsafe.Add(a, uint32(b)+432))
	l = *(*int64)(unsafe.Add(a, uint32(b)+440))
	H = l + -1
	if 3 < uint64(H) {
		goto c
	}
	switch base.I32_wrap_i64(H) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto t
	}
	I = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(I) {
		goto u
	}
	J = I
v:
	u = J
j:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = -536561674242952
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = u
	K = p + -1
	if 3 < uint64(K) {
		goto d
	}
	switch base.I32_wrap_i64(K) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto w
	}
	L = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(L) {
		goto x
	}
	N = L
y:
	v = N
k:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = v
	ay = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aD
	Fn9895(m, b+352, b+128, b+112, b+96, 5, b+280)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aE
	a1 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a1
	aF = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aG
	Fn10157(m, b+352, b+80, 162888, 2812992)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = w
	aH = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aH
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	h = *(*float64)(unsafe.Add(a, uint32(b)+400))
	O = w + -1
	if 3 < uint64(O) {
		goto e
	}
	switch base.I32_wrap_i64(O) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto z
	}
	P = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(P) {
		goto A
	}
	Q = P
B:
	x = Q
l:
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = x
	R = l + -1
	if 3 < uint64(R) {
		goto f
	}
	switch base.I32_wrap_i64(R) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto C
	}
	S = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(S) {
		goto D
	}
	T = S
E:
	y = T
m:
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = -536561674191800
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = y
	i = *(*float64)(unsafe.Add(a, uint32(l5)))
	U = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	V = U + -1
	if 3 < uint64(V) {
		goto g
	}
	switch base.I32_wrap_i64(V) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto F
	}
	W = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(W) {
		goto G
	}
	X = W
H:
	z = X
n:
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	aL = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aQ
	Fn9895(m, b+352, b+64, b+48, b+32, 5, b+208)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aj == 0 {
		goto I
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	Fn10004(m, l0, b+16, b)
	a = m.M
J:
	m.G0 = b + 2496
	return
a:
	return
o:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(B)
	goto p
b:
	t = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto i
q:
	if base.F64_ge(g, float64(0)) == 0 {
		goto K
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
K:
	av = Fn9997(m, g)
	a = m.M
	t = av
	goto i
r:
	G = 9221120237041090560
	goto s
c:
	u = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto j
t:
	if base.F64_ge(c, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
L:
	aw = Fn9997(m, c)
	a = m.M
	u = aw
	goto j
u:
	J = 9221120237041090560
	goto v
d:
	v = p<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto k
w:
	if base.F64_ge(f, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto d
	}
M:
	ax = Fn9997(m, f)
	a = m.M
	v = ax
	goto k
x:
	N = 9221120237041090560
	goto y
e:
	x = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto l
z:
	if base.F64_ge(h, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto e
	}
N:
	aI = Fn9997(m, h)
	a = m.M
	x = aI
	goto l
A:
	Q = 9221120237041090560
	goto B
f:
	y = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto m
C:
	if base.F64_ge(c, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
O:
	aJ = Fn9997(m, c)
	a = m.M
	y = aJ
	goto m
D:
	T = 9221120237041090560
	goto E
g:
	z = U<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto n
F:
	if base.F64_ge(i, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto g
	}
P:
	aK = Fn9997(m, i)
	a = m.M
	z = aK
	goto n
G:
	X = 9221120237041090560
	goto H
I:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aW
	goto J
}
func Fn9090(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, A, B, ar, as, at, au, n, C, D, av, aw, E, ax, d, F int64
	var ay, az, aA, aB, o, aC, aD, p, aE, aF, aG, aH, aI, s, e, h int64
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, t, aT, G, H, i, q int64
	var aU, aV, I, u, J, K, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int64
	var a6, a7, a8, a9, ba, bb, bc, r, k, bd, be, bf, L, N int64
	var bg, b, v, O, bh, w, P, bi, Q, R, S, T, U, bj, bk, bl int32
	var bm, bn, bo, bp, bq, br, x, V, bs, bt, bu, W, X, Y, bv, Z int32
	var bw, aa, bx, by, ab, ac, ad, ae, af, bz, bA, bB, ag, c int32
	var bC, bD, bE, bF, ah, ai, aj, ak, al, am, j, an, ao, l, f, ap float64
	var aq, y, z float64
	_, _, _ = bq, bx, by
	g = 0
	bg = m.G0
	b = bg - 480
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = g
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if v&-129 == 67 {
		goto e
	}
	if v < 6 {
		goto e
	}
	bC = *(*float64)(unsafe.Add(a, uint32(l0)))
	O = 0
	if base.B2i32(v != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bC) != O) == O {
		goto e
	}
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = A
	B = 4641803840935428096
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = B
	ar = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = A
	Fn9293(m, b+448, b+384, b+368)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
e:
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	w = base.I32_wrap_i64(n)
	if w&-129 == 67 {
		d = n
		goto f
	}
	if w < 6 {
		d = n
		goto f
	}
	bD = *(*float64)(unsafe.Add(a, uint32(l1)))
	P = 0
	if base.B2i32(w != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bD) != P) == P {
		d = n
		goto f
	}
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = C
	D = 4641803840935428096
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = D
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = C
	Fn9293(m, b+448, b+352, b+336)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = E
	ax = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l1))) = ax
	d = E
f:
	Q = base.I32_wrap_i64(d)
	R = -129
	S = Q & R
	F = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	T = base.I32_wrap_i64(F)
	U = T & R
	if U != 67 {
		goto j
	}
	if S != 67 {
		goto j
	}
	ay = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aB
	bj = Fn10148(m, b+16, b)
	a = m.M
	c = bj
a:
	m.G0 = b + 480
	return c
b:
	return 0
j:
	o = F & 4294967295
	if T != 4 {
		goto k
	}
	if S != 67 {
		goto k
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aD
	Fn9425(m, b+464, b+304)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = p
	aE = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aE
	if base.I32_wrap_i64(p) != 0 {
		e = p
		h = o
		goto c
	}
	bE = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bE) != 0 {
		e = p
		h = o
		goto c
	}
d:
	c = 2
	goto a
g:
	c = 0
	goto a
c:
	if base.I32_wrap_i64(h) == 4 {
		goto p
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bm != 1 {
		goto q
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aK
r:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aO
p:
	if base.I32_wrap_i64(e) == 4 {
		G = e
		ai = float64(1)
		goto s
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bo != 1 {
		goto t
	}
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aQ
u:
	t = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = t
	aT = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aT
	if base.I32_wrap_i64(t) == 4 {
		goto v
	}
	ah = float64(0)
w:
	G = t
	ai = ah
s:
	H = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = ai
	i = H & 4294967295
	bq = base.B2i32(i == 4)
	if i == 4 {
		goto x
	}
	aj = float64(0)
y:
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = aj
	q = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = q
	aU = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aV
	br = Fn10151(m, b+256, b+240)
	a = m.M
	switch br {
	case 0, 2:
		goto z
	default:
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a8
	Y = -1
	bv = Fn10148(m, b+112, b+96)
	a = m.M
	if bv == Y {
		c = Y
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bc
	Z = 1
	bw = Fn10148(m, b+80, b+64)
	a = m.M
	if bw == Z {
		c = Z
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(l0)))
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aq = *(*float64)(unsafe.Add(a, uint32(l1)))
	k = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	bd = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bf
	aa = Fn10151(m, b+48, b+32)
	a = m.M
	if aa != 2 {
		ag = aa
		goto l
	}
	bx = base.B2i32(base.I32_wrap_i64(r) == 2)
	if base.I32_wrap_i64(r) == 2 {
		goto A
	}
	y = aq
B:
	by = base.B2i32(base.I32_wrap_i64(k) == 2)
	if base.I32_wrap_i64(k) == 2 {
		goto C
	}
	z = ap
D:
	if base.I32_wrap_i64(r) == 2 {
		goto E
	}
	L = r
F:
	ab = base.I32_wrap_i64(L)
	if base.I32_wrap_i64(k) == 2 {
		goto G
	}
	N = k
H:
	ac = base.I32_wrap_i64(N)
	if ac&-129 != 67 {
		goto m
	}
	if ab != 1 {
		goto m
	}
	if base.F64_ne(y, float64(0)) != 0 {
		goto d
	}
	ad = base.I32_trunc_sat_f64_u(z)
	if ad != 0 {
		af = ad
		goto n
	}
	goto g
k:
	if U != 67 {
		e = d
		h = o
		goto c
	}
	if Q != 4 {
		e = d
		h = o
		goto c
	}
	aF = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aG
	Fn9425(m, b+464, b+320)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aI
	s = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	if s != 0 {
		e = d
		h = s
		goto c
	}
	bF = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(bF) == 0 {
		goto d
	}
	e = d
	h = s
	goto c
q:
	aL = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aM
	Fn9062(m, b+464, b+288)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	goto r
t:
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aS
	Fn9062(m, b+464, b+272)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	goto u
v:
	ah = float64(1)
	goto w
x:
	aj = float64(1)
	goto y
z:
	if i == 4 {
		goto I
	}
	I = G
J:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = I
	ak = *(*float64)(unsafe.Add(a, uint32(l0)))
	al = *(*float64)(unsafe.Add(a, uint32(l1)))
	if i == 4 {
		goto K
	}
	am = al
L:
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = am
	if i == 4 {
		goto M
	}
	j = ak
N:
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = j
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = u
	J = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = J
	x = 2
	V = Fn10151(m, b+224, b+208)
	a = m.M
	if V == x {
		c = x
		goto a
	}
	if V == 0 {
		c = x
		goto a
	}
	if base.F64_eq(j, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto h
	}
	an = float64(1)
	if base.F64_eq(j, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		l = an
		goto i
	}
	ao = base.F64_floor(j)
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = ao
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = K
	aW = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aW
	Fn9065(m, b+400, b+192)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a0
	bt = Fn10148(m, b+176, b+160)
	a = m.M
	if bt == -1 {
		goto h
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a4
	bu = Fn10148(m, b+144, b+128)
	a = m.M
	if bu == 1 {
		l = an
		goto i
	}
	if base.F64_ne(ao, j) != 0 {
		goto h
	}
	l = float64(0)
i:
	if i == 4 {
		goto O
	}
	f = base.F64_neg(l)
P:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto o
	}
	c = base.I32_trunc_sat_f64_s(f)
	goto a
I:
	I = H
	goto J
K:
	am = ak
	goto L
M:
	j = al
	goto N
h:
	l = float64(-1)
	goto i
o:
	if base.F64_lt(f, float64(0)) != 0 {
		goto Q
	}
	W = 2147483647
R:
	if base.F64_ne(f, f) != 0 {
		goto S
	}
	X = W
T:
	c = X
	goto a
O:
	f = l
	goto P
Q:
	W = -2147483648
	goto R
S:
	X = 0
	goto T
l:
	if ag != 0 {
		goto g
	}
	goto d
A:
	y = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aq))
	goto B
C:
	z = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ap))
	goto D
E:
	L = 1
	goto F
n:
	bz = 0
	bA = *(*int32)(unsafe.Add(a, _consts[0]))
	bB = *(*int32)(unsafe.Add(a, uint32(bA+af)))
	ag = base.B2i32(bB == bz)
	goto l
m:
	if ac != 1 {
		goto d
	}
	if ab&-129 != 67 {
		goto d
	}
	if base.F64_ne(z, float64(0)) != 0 {
		goto d
	}
	ae = base.I32_trunc_sat_f64_u(y)
	if ae == 0 {
		goto g
	}
	af = ae
	goto n
G:
	N = 1
	goto H
}
func Fn9973(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h int32
	b = *(*int32)(unsafe.Add(a, _consts[65]))
	if b != 0 {
		d = b
	} else {
		c = 35128704
		*(*int32)(unsafe.Add(a, _consts[65])) = c
		d = c
	}
	if 76 < uint32(l0) {
		e = 0
	} else {
		e = l0
	}
	f = int32(*(*uint16)(unsafe.Add(a, uint32(e<<1)+uint32(_consts[66]))))
	g = *(*int32)(unsafe.Add(a, uint32(d)+20))
	h = Fn9971(m, f+35111360, g)
	a = m.M
	return h
}
func Fn10142(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var cx, b, cy, S, cz, aW, cA, aj, cB, cC, cD, aX, cE, aY, cF, aZ int32
	var cG, ak, cH, al, a0, cI, v, a1, cJ, a2, a3, a4, cK, i, cL, w int32
	var cM, a5, cN, T, a6, x, y, z, a7, a8, cO, j, A, cP, cQ, cR int32
	var am, cS, a9, an, U, cT, cU, ba, cV, cW, cX, cY, bb, bc, ao, V int32
	var cZ, c0, c1, bd, c2, k, B, c3, c4, c5, ap, c6, be, aq, W, c7 int32
	var c8, bf, c9, da, db, dc, C, dd, bg, bh, bi, bj, bk, bl, bm, bn int32
	var de, l, D, df, dg, dh, ar, di, bo, as, X, dj, dk, bp, dl, dm int32
	var dn, do, bq, br, at, Y, dp, dq, dr, bs, ds, n, E, dt, du, dv int32
	var au, dw, bt, av, Z, dx, dy, bu, dz, dA, dB, dC, F, dD, bv, bw int32
	var bx, aw, dE, ax, ay, by, dF, bz, az, bA, aA, dG, dH, dI, bB, bC int32
	var G, H, bD, o, d, I, dJ, bE, bF, dK, p, J, dL, dM, dN, aB int32
	var dO, bG, aC, aa, dP, dQ, bH, dR, dS, dT, dU, bI, bJ, aD, ab, dV int32
	var dW, dX, bK, dY, q, K, dZ, d0, d1, aE, d2, bL, aF, ac, d3, d4 int32
	var bM, d5, d6, d7, d8, L, d9, bN, bO, bP, bQ, bR, bS, bT, bU, ea int32
	var r, N, eb, ec, ed, aG, ee, bV, aH, ad, ef, eg, bW, eh, ei, ej int32
	var ek, bX, bY, aI, ae, el, em, en, bZ, eo, s, O, ep, eq, er, aJ int32
	var es, b0, aK, af, et, eu, b1, ev, ew, ex, ey, t, aL, b2, aM, aN int32
	var aO, b3, ez, b4, b5, b6, eA, aP, aQ, b7, eB, b8, b9, eC, ag, ca int32
	var cb, cc, P, u, eD, aR, cd, eE, ce, cf, aS, ah, eF, eG, eH, eI int32
	var Q, eJ, eK int32
	var cg, eL, eM, eN, aT, eO, eP, ch, eQ, eR, eS, eT, ci, eU, eV, eW int64
	var eX, cj, eY, eZ, e0, e1, ck, e2, e3, cl, aU, c, e, e4, cm, cn int64
	var e5, e6, co, e7, e8, cp, e9, fa, fb, fc, cq, fd, fe, ff, fg, cr int64
	var fh, fi, fj, fk, cs, fl, fm, ct, ai, f, cu int64
	var R, fn, cv, aV, g, fo, fp, h, cw, fq, fr float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cQ, cV, cY, c4, c9, dc, dg, dl, do, du, dz, dC, dJ, dM, dR, dU
	_, _, _, _, _, _, _, _, _ = d0, d5, d8, ec, eh, ek, eq, ev, ey
	cx = m.G0
	b = cx - 64
	m.G0 = b
	cg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cg != 1 {
		goto G
	}
	R = *(*float64)(unsafe.Add(a, uint32(l1)))
	cy = m.G0
	S = cy - 32
	m.G0 = S
	if base.F64_eq(R, R) != 0 {
		goto H
	}
	cz = 0
	aW = Fn10049(m, cz, 195)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(aW)
	cA = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = aW + cA
	*(*int32)(unsafe.Add(a, uint32(aj))) = 3
	cB = int32(*(*uint16)(unsafe.Add(a, _consts[67])))
	*(*uint16)(unsafe.Add(a, uint32(aj)+4)) = uint16(cB)
	cC = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	*(*uint8)(unsafe.Add(a, uint32(aj)+6)) = uint8(cC)
d:
	m.G0 = S + 32
e:
	m.G0 = b + 64
	return
G:
	v = base.I32_wrap_i64(cg)
	if v&-129 != 67 {
		goto I
	}
	eM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eN
	goto e
H:
	if base.F64_ne(R, math.Float64frombits(uint64(0x7ff0000000000000))) == 0 {
		cD = 0
		aX = Fn10049(m, cD, 195)
		a = m.M
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
		*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(aX)
		cE = *(*int32)(unsafe.Add(a, _consts[0]))
		aY = aX + cE
		*(*int64)(unsafe.Add(a, uint32(aY)+4)) = 8751735898823355977
		*(*int32)(unsafe.Add(a, uint32(aY))) = 8
		goto d
	}
	if base.F64_ne(R, math.Float64frombits(uint64(0xfff0000000000000))) == 0 {
		cF = 0
		aZ = Fn10049(m, cF, 195)
		a = m.M
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
		*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(aZ)
		cG = *(*int32)(unsafe.Add(a, _consts[0]))
		ak = aZ + cG
		*(*int32)(unsafe.Add(a, uint32(ak))) = 9
		eL = *(*int64)(unsafe.Add(a, _consts[69]))
		*(*int64)(unsafe.Add(a, uint32(ak)+4)) = eL
		cH = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
		*(*uint8)(unsafe.Add(a, uint32(ak)+12)) = uint8(cH)
		goto d
	}
	al = Fn10135(m, S, R)
	a = m.M
	a0 = Fn10121(m, al)
	a = m.M
	if al == 0 {
		goto J
	}
	cI = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, cI+a0+4, S, al)
J:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(a0)
	goto d
I:
	switch v {
	case 0:
		P = 33554754
		goto b
	case 1:
		goto f
	case 2:
		goto K
	default:
	}
	if v == 7 {
		goto L
	}
	if v != 72 {
		goto f
	}
	a1 = 0
	cJ = *(*int32)(unsafe.Add(a, _consts[0]))
	fn = *(*float64)(unsafe.Add(a, uint32(l1)))
	a2 = base.I32_trunc_sat_f64_u(fn)
	a3 = *(*int32)(unsafe.Add(a, uint32(cJ+a2)))
	a4 = Fn10049(m, a1, 195)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(a4+cK))) = a1
	cv = base.F64_convert_i32_u(a4)
	if 1 <= a3 {
		goto M
	}
	cu = 195
	cw = cv
N:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cu
	*(*float64)(unsafe.Add(a, uint32(l0))) = cw
	goto e
b:
	u = 0
O:
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(P+u))))
	if eD != 0 {
		u = u + 1
		goto O
	}
	aR = u + 0
	cd = u + 4
	if uint32(cd) < 8193 {
		goto P
	}
	eE = Fn10019(m, cd, 195)
	a = m.M
	Q = eE
m:
	eJ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(eJ+Q))) = aR
	if aR == 0 {
		goto Q
	}
	eK = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, eK+Q+4, P, aR)
Q:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(Q)
	goto e
f:
	if v == 6 {
		goto R
	}
	cc = 33554776
S:
	P = cc
	goto b
L:
	fr = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(fr) != 0 {
		goto f
	}
	P = 33554633
	goto b
K:
	fq = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(fq) != 0 {
		goto T
	}
	cb = 33554652
U:
	P = cb
	goto b
M:
	aT = 195
	aV = cv
	i = 0
V:
	if i == 0 {
		c = aT
		g = aV
		goto n
	}
	cL = 0
	w = Fn10049(m, cL, 195)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, _consts[0]))
	a5 = w + cM
	*(*int32)(unsafe.Add(a, uint32(a5))) = 1
	cN = 44
	*(*uint8)(unsafe.Add(a, uint32(a5+4))) = uint8(cN)
	T = base.I32_trunc_sat_f64_u(aV)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	a6 = *(*int32)(unsafe.Add(a, _consts[0]))
	x = *(*int32)(unsafe.Add(a, uint32(a6+w)))
	y = *(*int32)(unsafe.Add(a, uint32(a6+T)))
	z = x + y
	if aT != 195 {
		goto W
	}
	a7 = z + 4
	if uint32(a7) < 8193 {
		goto X
	}
	a8 = 195
	cO = m.G0
	j = cO - 32
	m.G0 = j
	A = a7
o:
	cP = *(*int32)(unsafe.Add(a, _consts[19]))
	if cP != 0 {
		goto Y
	}
	Fn10023(m)
	a = m.M
	goto o
Z:
	cu = f
	cw = h
	goto N
n:
	bA = *(*int32)(unsafe.Add(a, _consts[0]))
	aA = bA + a2
	dG = *(*int32)(unsafe.Add(a, uint32(aA)))
	if uint32(dG) <= uint32(i) {
		f = c
		h = g
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	if uint32(dH) <= uint32(i) {
		f = c
		h = g
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	e = *(*int64)(unsafe.Add(a, uint32(bA+dI+i<<3)))
	if e == 0 {
		f = c
		h = g
		goto a
	}
	if 18444492273895866367 < uint64(e) {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
p:
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e6
	Fn10142(m, b+24, b+8)
	a = m.M
	co = *(*int64)(unsafe.Add(a, uint32(b)+32))
	fp = *(*float64)(unsafe.Add(a, uint32(b)+24))
	G = base.I32_trunc_sat_f64_u(g)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	H = base.I32_trunc_sat_f64_u(fp)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	bD = *(*int32)(unsafe.Add(a, _consts[0]))
	o = *(*int32)(unsafe.Add(a, uint32(bD+H)))
	d = *(*int32)(unsafe.Add(a, uint32(bD+G)))
	I = o + d
	dJ = base.B2i32(c != 195)
	if c != 195 {
		goto q
	}
	if co != 195 {
		goto q
	}
	bE = I + 4
	if uint32(bE) < 8193 {
		goto ab
	}
	bF = 195
	dK = m.G0
	p = dK - 32
	m.G0 = p
	J = bE
r:
	dL = *(*int32)(unsafe.Add(a, _consts[19]))
	if dL != 0 {
		goto ac
	}
	Fn10023(m)
	a = m.M
	goto r
g:
	c = aU
	g = base.F64_convert_i32_u(az)
	goto n
W:
	bl = z << 1
	bm = bl + 4
	if uint32(bm) < 8193 {
		goto ad
	}
	bn = 67
	de = m.G0
	l = de - 32
	m.G0 = l
	D = bm
s:
	df = *(*int32)(unsafe.Add(a, _consts[19]))
	if df != 0 {
		goto ae
	}
	Fn10023(m)
	a = m.M
	goto s
h:
	dd = 0
	bg = *(*int32)(unsafe.Add(a, _consts[0]))
	bh = bg + C
	*(*int32)(unsafe.Add(a, uint32(bh))) = z
	if y == dd {
		goto af
	}
	bi = 4
	base.MemoryCopy(m, bh+bi, bg+T+bi, y)
af:
	if x == 0 {
		goto ag
	}
	bj = *(*int32)(unsafe.Add(a, _consts[0]))
	bk = 4
	base.MemoryCopy(m, bj+C+y+bk, bj+w+bk, x)
ag:
	aU = 195
	az = C
	goto g
X:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(z+11)>>3))+uint32(_consts[71]))))
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(bb<<1)+uint32(_consts[72]))))
	ao = bb * 12
	V = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[73])))
	cZ = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[74])))
	if uint32(cZ) <= uint32(V) {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[73]))) = V + bc
	c0 = *(*int32)(unsafe.Add(a, _consts[75]))
	c1 = 195
	*(*uint8)(unsafe.Add(a, uint32(c0+int32(uint32(V)>>4)))) = uint8(c1)
	C = V
	goto h
ai:
	C = ba
	goto h
aj:
	cV = 0
	cW = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(j+16))) = cW
	*(*int32)(unsafe.Add(a, uint32(j))) = A
	eR = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = int64(uint64(eR) >> 20)
	cX = *(*int32)(unsafe.Add(a, _consts[18]))
	cY = Fn9991(m, cX, 33555012, j)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.G0 = j + 32
	goto ai
ak:
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[73]))) = U + a9
	cU = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*uint8)(unsafe.Add(a, uint32(cU+int32(uint32(U)>>4)))) = uint8(a8)
	ba = U
	goto t
Y:
	cQ = 0
	eO = *(*int64)(unsafe.Add(a, _consts[78]))
	eP = *(*int64)(unsafe.Add(a, _consts[79]))
	ch = eO + eP
	eQ = Fn10050(m)
	a = m.M
	if ch < eQ {
		goto al
	}
	*(*int64)(unsafe.Add(a, _consts[78])) = 0
	Fn10051(m, ch)
	a = m.M
al:
	if !(uint32(A) < 8193) {
		cR = Fn10052(m, A, a8)
		a = m.M
		ba = cR
		goto t
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(A+7)>>3))+uint32(_consts[71]))))
	cS = Fn10048(m, am)
	a = m.M
	if cS == 0 {
		goto aj
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(am<<1)+uint32(_consts[72]))))
	an = am * 12
	U = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[73])))
	cT = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[74])))
	if uint32(cT) <= uint32(U) {
		A = a9
		goto o
	}
	goto ak
ah:
	bd = 195
	c2 = m.G0
	k = c2 - 32
	m.G0 = k
	B = bc
u:
	c3 = *(*int32)(unsafe.Add(a, _consts[19]))
	if c3 != 0 {
		goto am
	}
	Fn10023(m)
	a = m.M
	goto u
an:
	C = bf
	goto h
ao:
	c9 = 0
	da = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(k+16))) = da
	*(*int32)(unsafe.Add(a, uint32(k))) = B
	eV = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = int64(uint64(eV) >> 20)
	db = *(*int32)(unsafe.Add(a, _consts[18]))
	dc = Fn9991(m, db, 33555012, k)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.G0 = k + 32
	goto an
ap:
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[73]))) = W + be
	c8 = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*uint8)(unsafe.Add(a, uint32(c8+int32(uint32(W)>>4)))) = uint8(bd)
	bf = W
	goto v
am:
	c4 = 0
	eS = *(*int64)(unsafe.Add(a, _consts[78]))
	eT = *(*int64)(unsafe.Add(a, _consts[79]))
	ci = eS + eT
	eU = Fn10050(m)
	a = m.M
	if ci < eU {
		goto aq
	}
	*(*int64)(unsafe.Add(a, _consts[78])) = 0
	Fn10051(m, ci)
	a = m.M
aq:
	if !(uint32(B) < 8193) {
		c5 = Fn10052(m, B, bd)
		a = m.M
		bf = c5
		goto v
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(B+7)>>3))+uint32(_consts[71]))))
	c6 = Fn10048(m, ap)
	a = m.M
	if c6 == 0 {
		goto ao
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(ap<<1)+uint32(_consts[72]))))
	aq = ap * 12
	W = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[73])))
	c7 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[74])))
	if uint32(c7) <= uint32(W) {
		B = be
		goto u
	}
	goto ap
i:
	dD = 0
	bv = *(*int32)(unsafe.Add(a, _consts[0]))
	bw = bv + F
	*(*int32)(unsafe.Add(a, uint32(bw))) = z
	bx = bw + 4
	aw = y << 1
	if aw == dD {
		goto ar
	}
	base.MemoryCopy(m, bx, bv+T+4, aw)
ar:
	cl = 67
	if x == 0 {
		aU = cl
		az = F
		goto g
	}
	dE = *(*int32)(unsafe.Add(a, _consts[0]))
	ax = bx + aw
	ay = dE + w + 4
	by = x
as:
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	*(*uint16)(unsafe.Add(a, uint32(ax))) = uint16(dF)
	bz = by + -1
	if bz != 0 {
		ax = ax + 2
		ay = ay + 1
		by = bz
		goto as
	}
	aU = cl
	az = F
	goto g
ad:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bl+11)>>3))+uint32(_consts[71]))))
	br = int32(*(*uint16)(unsafe.Add(a, uint32(bq<<1)+uint32(_consts[72]))))
	at = bq * 12
	Y = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[73])))
	dp = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[74])))
	if uint32(dp) <= uint32(Y) {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[73]))) = Y + br
	dq = *(*int32)(unsafe.Add(a, _consts[75]))
	dr = 67
	*(*uint8)(unsafe.Add(a, uint32(dq+int32(uint32(Y)>>4)))) = uint8(dr)
	F = Y
	goto i
au:
	F = bp
	goto i
av:
	dl = 0
	dm = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(l+16))) = dm
	*(*int32)(unsafe.Add(a, uint32(l))) = D
	eZ = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = int64(uint64(eZ) >> 20)
	dn = *(*int32)(unsafe.Add(a, _consts[18]))
	do = Fn9991(m, dn, 33555012, l)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.G0 = l + 32
	goto au
aw:
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[73]))) = X + bo
	dk = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*uint8)(unsafe.Add(a, uint32(dk+int32(uint32(X)>>4)))) = uint8(bn)
	bp = X
	goto w
ae:
	dg = 0
	eW = *(*int64)(unsafe.Add(a, _consts[78]))
	eX = *(*int64)(unsafe.Add(a, _consts[79]))
	cj = eW + eX
	eY = Fn10050(m)
	a = m.M
	if cj < eY {
		goto ax
	}
	*(*int64)(unsafe.Add(a, _consts[78])) = 0
	Fn10051(m, cj)
	a = m.M
ax:
	if !(uint32(D) < 8193) {
		dh = Fn10052(m, D, bn)
		a = m.M
		bp = dh
		goto w
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(D+7)>>3))+uint32(_consts[71]))))
	di = Fn10048(m, ar)
	a = m.M
	if di == 0 {
		goto av
	}
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(ar<<1)+uint32(_consts[72]))))
	as = ar * 12
	X = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[73])))
	dj = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[74])))
	if uint32(dj) <= uint32(X) {
		D = bo
		goto s
	}
	goto aw
at:
	bs = 67
	ds = m.G0
	n = ds - 32
	m.G0 = n
	E = br
x:
	dt = *(*int32)(unsafe.Add(a, _consts[19]))
	if dt != 0 {
		goto ay
	}
	Fn10023(m)
	a = m.M
	goto x
az:
	F = bu
	goto i
aA:
	dz = 0
	dA = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(n+16))) = dA
	*(*int32)(unsafe.Add(a, uint32(n))) = E
	e3 = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = int64(uint64(e3) >> 20)
	dB = *(*int32)(unsafe.Add(a, _consts[18]))
	dC = Fn9991(m, dB, 33555012, n)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.G0 = n + 32
	goto az
aB:
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[73]))) = Z + bt
	dy = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*uint8)(unsafe.Add(a, uint32(dy+int32(uint32(Z)>>4)))) = uint8(bs)
	bu = Z
	goto y
ay:
	du = 0
	e0 = *(*int64)(unsafe.Add(a, _consts[78]))
	e1 = *(*int64)(unsafe.Add(a, _consts[79]))
	ck = e0 + e1
	e2 = Fn10050(m)
	a = m.M
	if ck < e2 {
		goto aC
	}
	*(*int64)(unsafe.Add(a, _consts[78])) = 0
	Fn10051(m, ck)
	a = m.M
aC:
	if !(uint32(E) < 8193) {
		dv = Fn10052(m, E, bs)
		a = m.M
		bu = dv
		goto y
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(E+7)>>3))+uint32(_consts[71]))))
	dw = Fn10048(m, au)
	a = m.M
	if dw == 0 {
		goto aA
	}
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(au<<1)+uint32(_consts[72]))))
	av = au * 12
	Z = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[73])))
	dx = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[74])))
	if uint32(dx) <= uint32(Z) {
		E = bt
		goto x
	}
	goto aB
a:
	ca = i + 1
	if ca != a3 {
		aT = f
		aV = h
		i = ca
		goto V
	}
	goto Z
aa:
	if e&4398046511104 == 0 {
		goto aD
	}
	bB = b + 40
	*(*int64)(unsafe.Add(a, uint32(bB)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(bB))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	cn = e4
aE:
	bC = base.I32_wrap_i64(cn)
	if bC == 0 {
		f = c
		h = g
		goto a
	}
	if bC != 7 {
		goto p
	}
	fo = *(*float64)(unsafe.Add(a, uint32(b)+40))
	if base.I32_trunc_sat_f64_u(fo) == 0 {
		f = c
		h = g
		goto a
	}
	goto p
aD:
	cm = int64(uint64(e)>>43) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cm
	*(*float64)(unsafe.Add(a, uint32(b)+40)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	cn = cm
	goto aE
c:
	f = ai
	h = base.F64_convert_i32_u(ag)
	goto a
q:
	bS = I << 1
	bT = bS + 4
	if uint32(bT) < 8193 {
		goto aF
	}
	bU = 67
	ea = m.G0
	r = ea - 32
	m.G0 = r
	N = bT
z:
	eb = *(*int32)(unsafe.Add(a, _consts[19]))
	if eb != 0 {
		goto aG
	}
	Fn10023(m)
	a = m.M
	goto z
j:
	d9 = 0
	bN = *(*int32)(unsafe.Add(a, _consts[0]))
	bO = bN + L
	*(*int32)(unsafe.Add(a, uint32(bO))) = I
	if d == d9 {
		goto aH
	}
	bP = 4
	base.MemoryCopy(m, bO+bP, bN+G+bP, d)
aH:
	if o == 0 {
		goto aI
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[0]))
	bR = 4
	base.MemoryCopy(m, bQ+L+d+bR, bQ+H+bR, o)
aI:
	ai = 195
	ag = L
	goto c
ab:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(I+11)>>3))+uint32(_consts[71]))))
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(bI<<1)+uint32(_consts[72]))))
	aD = bI * 12
	ab = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[73])))
	dV = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[74])))
	if uint32(dV) <= uint32(ab) {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[73]))) = ab + bJ
	dW = *(*int32)(unsafe.Add(a, _consts[75]))
	dX = 195
	*(*uint8)(unsafe.Add(a, uint32(dW+int32(uint32(ab)>>4)))) = uint8(dX)
	L = ab
	goto j
aK:
	L = bH
	goto j
aL:
	dR = 0
	dS = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(p+16))) = dS
	*(*int32)(unsafe.Add(a, uint32(p))) = J
	fa = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = int64(uint64(fa) >> 20)
	dT = *(*int32)(unsafe.Add(a, _consts[18]))
	dU = Fn9991(m, dT, 33555012, p)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	m.G0 = p + 32
	goto aK
aM:
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[73]))) = aa + bG
	dQ = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*uint8)(unsafe.Add(a, uint32(dQ+int32(uint32(aa)>>4)))) = uint8(bF)
	bH = aa
	goto A
ac:
	dM = 0
	e7 = *(*int64)(unsafe.Add(a, _consts[78]))
	e8 = *(*int64)(unsafe.Add(a, _consts[79]))
	cp = e7 + e8
	e9 = Fn10050(m)
	a = m.M
	if cp < e9 {
		goto aN
	}
	*(*int64)(unsafe.Add(a, _consts[78])) = 0
	Fn10051(m, cp)
	a = m.M
aN:
	if !(uint32(J) < 8193) {
		dN = Fn10052(m, J, bF)
		a = m.M
		bH = dN
		goto A
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(J+7)>>3))+uint32(_consts[71]))))
	dO = Fn10048(m, aB)
	a = m.M
	if dO == 0 {
		goto aL
	}
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(aB<<1)+uint32(_consts[72]))))
	aC = aB * 12
	aa = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[73])))
	dP = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[74])))
	if uint32(dP) <= uint32(aa) {
		J = bG
		goto r
	}
	goto aM
aJ:
	bK = 195
	dY = m.G0
	q = dY - 32
	m.G0 = q
	K = bJ
B:
	dZ = *(*int32)(unsafe.Add(a, _consts[19]))
	if dZ != 0 {
		goto aO
	}
	Fn10023(m)
	a = m.M
	goto B
aP:
	L = bM
	goto j
aQ:
	d5 = 0
	d6 = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(q+16))) = d6
	*(*int32)(unsafe.Add(a, uint32(q))) = K
	fe = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = int64(uint64(fe) >> 20)
	d7 = *(*int32)(unsafe.Add(a, _consts[18]))
	d8 = Fn9991(m, d7, 33555012, q)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	m.G0 = q + 32
	goto aP
aR:
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[73]))) = ac + bL
	d4 = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*uint8)(unsafe.Add(a, uint32(d4+int32(uint32(ac)>>4)))) = uint8(bK)
	bM = ac
	goto C
aO:
	d0 = 0
	fb = *(*int64)(unsafe.Add(a, _consts[78]))
	fc = *(*int64)(unsafe.Add(a, _consts[79]))
	cq = fb + fc
	fd = Fn10050(m)
	a = m.M
	if cq < fd {
		goto aS
	}
	*(*int64)(unsafe.Add(a, _consts[78])) = 0
	Fn10051(m, cq)
	a = m.M
aS:
	if !(uint32(K) < 8193) {
		d1 = Fn10052(m, K, bK)
		a = m.M
		bM = d1
		goto C
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(K+7)>>3))+uint32(_consts[71]))))
	d2 = Fn10048(m, aE)
	a = m.M
	if d2 == 0 {
		goto aQ
	}
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(aE<<1)+uint32(_consts[72]))))
	aF = aE * 12
	ac = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[73])))
	d3 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[74])))
	if uint32(d3) <= uint32(ac) {
		K = bL
		goto B
	}
	goto aR
k:
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	b2 = aL + t
	*(*int32)(unsafe.Add(a, uint32(b2))) = I
	aM = b2 + 4
	if c != 195 {
		goto aT
	}
	if d == 0 {
		goto l
	}
	aN = aL + G + 4
	aO = aM
	b3 = d
aU:
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	*(*uint16)(unsafe.Add(a, uint32(aO))) = uint16(ez)
	b4 = b3 + -1
	if b4 != 0 {
		aN = aN + 1
		aO = aO + 2
		b3 = b4
		goto aU
	}
l:
	b6 = aM + d<<1
	if co != 195 {
		goto aV
	}
	ct = 67
	if o == 0 {
		ai = ct
		ag = t
		goto c
	}
	eA = *(*int32)(unsafe.Add(a, _consts[0]))
	aP = b6
	aQ = eA + H + 4
	b7 = o
aW:
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	*(*uint16)(unsafe.Add(a, uint32(aP))) = uint16(eB)
	b8 = b7 + -1
	if b8 != 0 {
		aP = aP + 2
		aQ = aQ + 1
		b7 = b8
		goto aW
	}
	ai = ct
	ag = t
	goto c
aF:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bS+11)>>3))+uint32(_consts[71]))))
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(bX<<1)+uint32(_consts[72]))))
	aI = bX * 12
	ae = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[73])))
	el = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[74])))
	if uint32(el) <= uint32(ae) {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[73]))) = ae + bY
	em = *(*int32)(unsafe.Add(a, _consts[75]))
	en = 67
	*(*uint8)(unsafe.Add(a, uint32(em+int32(uint32(ae)>>4)))) = uint8(en)
	t = ae
	goto k
aY:
	t = bW
	goto k
aZ:
	eh = 0
	ei = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(r+16))) = ei
	*(*int32)(unsafe.Add(a, uint32(r))) = N
	fi = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = int64(uint64(fi) >> 20)
	ej = *(*int32)(unsafe.Add(a, _consts[18]))
	ek = Fn9991(m, ej, 33555012, r)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.G0 = r + 32
	goto aY
a0:
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[73]))) = ad + bV
	eg = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*uint8)(unsafe.Add(a, uint32(eg+int32(uint32(ad)>>4)))) = uint8(bU)
	bW = ad
	goto D
aG:
	ec = 0
	ff = *(*int64)(unsafe.Add(a, _consts[78]))
	fg = *(*int64)(unsafe.Add(a, _consts[79]))
	cr = ff + fg
	fh = Fn10050(m)
	a = m.M
	if cr < fh {
		goto a1
	}
	*(*int64)(unsafe.Add(a, _consts[78])) = 0
	Fn10051(m, cr)
	a = m.M
a1:
	if !(uint32(N) < 8193) {
		ed = Fn10052(m, N, bU)
		a = m.M
		bW = ed
		goto D
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(N+7)>>3))+uint32(_consts[71]))))
	ee = Fn10048(m, aG)
	a = m.M
	if ee == 0 {
		goto aZ
	}
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(aG<<1)+uint32(_consts[72]))))
	aH = aG * 12
	ad = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[73])))
	ef = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[74])))
	if uint32(ef) <= uint32(ad) {
		N = bV
		goto z
	}
	goto a0
aX:
	bZ = 67
	eo = m.G0
	s = eo - 32
	m.G0 = s
	O = bY
E:
	ep = *(*int32)(unsafe.Add(a, _consts[19]))
	if ep != 0 {
		goto a2
	}
	Fn10023(m)
	a = m.M
	goto E
a3:
	t = b1
	goto k
a4:
	ev = 0
	ew = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(s+16))) = ew
	*(*int32)(unsafe.Add(a, uint32(s))) = O
	fm = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = int64(uint64(fm) >> 20)
	ex = *(*int32)(unsafe.Add(a, _consts[18]))
	ey = Fn9991(m, ex, 33555012, s)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.G0 = s + 32
	goto a3
a5:
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[73]))) = af + b0
	eu = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*uint8)(unsafe.Add(a, uint32(eu+int32(uint32(af)>>4)))) = uint8(bZ)
	b1 = af
	goto F
a2:
	eq = 0
	fj = *(*int64)(unsafe.Add(a, _consts[78]))
	fk = *(*int64)(unsafe.Add(a, _consts[79]))
	cs = fj + fk
	fl = Fn10050(m)
	a = m.M
	if cs < fl {
		goto a6
	}
	*(*int64)(unsafe.Add(a, _consts[78])) = 0
	Fn10051(m, cs)
	a = m.M
a6:
	if !(uint32(O) < 8193) {
		er = Fn10052(m, O, bZ)
		a = m.M
		b1 = er
		goto F
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(O+7)>>3))+uint32(_consts[71]))))
	es = Fn10048(m, aJ)
	a = m.M
	if es == 0 {
		goto a4
	}
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(aJ<<1)+uint32(_consts[72]))))
	aK = aJ * 12
	af = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[73])))
	et = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[74])))
	if uint32(et) <= uint32(af) {
		O = b0
		goto E
	}
	goto a5
aT:
	b5 = d << 1
	if b5 == 0 {
		goto l
	}
	base.MemoryCopy(m, aM, aL+G+4, b5)
	goto l
aV:
	b9 = o << 1
	if b9 == 0 {
		goto a7
	}
	eC = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, b6, eC+H+4, b9)
a7:
	ai = 67
	ag = t
	goto c
T:
	cb = 33554647
	goto U
R:
	cc = 33554593
	goto S
P:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u+11)>>3))+uint32(_consts[71]))))
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(ce<<1)+uint32(_consts[72]))))
	aS = ce * 12
	ah = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[73])))
	eF = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[74])))
	if !(uint32(eF) <= uint32(ah)) {
		*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[73]))) = ah + cf
		eG = *(*int32)(unsafe.Add(a, _consts[75]))
		eH = 195
		*(*uint8)(unsafe.Add(a, uint32(eG+int32(uint32(ah)>>4)))) = uint8(eH)
		Q = ah
		goto m
	}
	eI = Fn10019(m, cf, 195)
	a = m.M
	Q = eI
	goto m
}
