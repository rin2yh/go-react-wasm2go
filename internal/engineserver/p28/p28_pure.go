package p28

import (
	base "github.com/rin2yh/goreact/internal/engineserver/base"
	_ "github.com/rin2yh/goreact/internal/engineserver/p27"
	"math"
	"unsafe"
)

func Fn89(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64) {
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
	N = *(*int32)(unsafe.Add(a, _consts[16]))
	if uint32(N-(b+656)) < 131073 {
		goto g
	}
	Fn475(m, b+656)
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
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	if P != d {
		goto k
	}
	Q = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = Q
k:
	R = *(*int32)(unsafe.Add(a, _consts[2]))
	if R != d {
		goto l
	}
	S = 0
	*(*int32)(unsafe.Add(a, _consts[3])) = S
l:
	T = *(*int32)(unsafe.Add(a, _consts[4]))
	if T != d {
		goto m
	}
	U = 0
	*(*int32)(unsafe.Add(a, _consts[5])) = U
m:
	V = *(*int32)(unsafe.Add(a, _consts[6]))
	if V != d {
		goto n
	}
	W = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = W
n:
	X = *(*int32)(unsafe.Add(a, _consts[8]))
	if X != d {
		goto o
	}
	Y = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = Y
o:
	Z = *(*int32)(unsafe.Add(a, _consts[10]))
	if Z != d {
		goto p
	}
	aa = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = aa
p:
	ab = *(*int32)(unsafe.Add(a, _consts[12]))
	if ab != d {
		goto q
	}
	ac = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = ac
q:
	ad = *(*int32)(unsafe.Add(a, _consts[14]))
	if ad != d {
		goto h
	}
	ae = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = ae
h:
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = n
	aH = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aH
	Fn2112(m, b+624, b+384, 89896, 1138896)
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
	Fn661(m, b+608, b+368, b+352)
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
	Fn898(m, b+592, b+336, b+320)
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
	Fn661(m, b+576, b+304, b+288)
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
	Fn898(m, b+560, b+272, b+256)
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
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	if ap != e {
		goto w
	}
	aq = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = aq
w:
	ar = *(*int32)(unsafe.Add(a, _consts[2]))
	if ar != e {
		goto x
	}
	as = 0
	*(*int32)(unsafe.Add(a, _consts[3])) = as
x:
	at = *(*int32)(unsafe.Add(a, _consts[4]))
	if at != e {
		goto y
	}
	au = 0
	*(*int32)(unsafe.Add(a, _consts[5])) = au
y:
	av = *(*int32)(unsafe.Add(a, _consts[6]))
	if av != e {
		goto z
	}
	aw = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = aw
z:
	ax = *(*int32)(unsafe.Add(a, _consts[8]))
	if ax != e {
		goto A
	}
	ay = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = ay
A:
	az = *(*int32)(unsafe.Add(a, _consts[10]))
	if az != e {
		goto B
	}
	aA = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = aA
B:
	aB = *(*int32)(unsafe.Add(a, _consts[12]))
	if aB != e {
		goto C
	}
	aC = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = aC
C:
	aD = *(*int32)(unsafe.Add(a, _consts[14]))
	if aD != e {
		goto j
	}
	aE = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = aE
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
	Fn661(m, b+480, b+48, b+32)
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
	Fn898(m, l0, b+16, b)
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
	Fn612(m, l1, b+240, b+224)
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
	Fn1033(m, b+480, b+208, b+192)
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
	Fn661(m, b+480, b+176, b+160)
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
	Fn898(m, b+480, b+144, b+128)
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
	Fn2088(m, b+480, b+80, b+64)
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
	Fn857(m, b+480, b+112, b+96)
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
func Fn146(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	bd = *(*int32)(unsafe.Add(a, _consts[16]))
	if uint32(bd-(b+720)) < 131073 {
		goto j
	}
	Fn475(m, b+720)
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
	p = *(*int32)(unsafe.Add(a, _consts[17]))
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
	an = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(an<<1)+uint32(_consts[19]))))
	J = an * 12
	t = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[20])))
	bI = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[21])))
	if uint32(bI) <= uint32(t) {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[20]))) = t + ao
	bJ = *(*int32)(unsafe.Add(a, _consts[22]))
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
	bO = *(*int32)(unsafe.Add(a, _consts[17]))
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
	Fn143(m, b+672, b+128, b+112, b+96, b+80)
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
	Fn752(m, b+544, b+64, b+48, b+32, b+16)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b))) = cy
	Fn2001(m, b)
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
	Fn1096(m, b+672, b+416, 2)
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
	Fn1096(m, b+672, b+400, 2)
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
	Fn2112(m, b+688, b+368, 76600, 1080072)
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
	Fn2112(m, b+672, b+352, 76600, 1080144)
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
	Fn2112(m, b+672, b+336, 76600, 1080216)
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
	W = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1)+uint32(_consts[19]))))
	C = U * 12
	s = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[20])))
	bt = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[21])))
	if uint32(bt) <= uint32(s) {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[20]))) = s + W
	bu = *(*int32)(unsafe.Add(a, _consts[22]))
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
	bz = *(*int32)(unsafe.Add(a, _consts[17]))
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
	bC = *(*int32)(unsafe.Add(a, _consts[17]))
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
	bF = *(*int32)(unsafe.Add(a, _consts[17]))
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
	Fn145(m, b+672, l1, b+272, b+256, b+240, b+224, b+208, b+192)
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
		bo = *(*int32)(unsafe.Add(a, _consts[17]))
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
	bv = Fn2005(m, W, V)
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
	Y = Fn1983(m, bw, 4)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, _consts[17]))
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
	ad = Fn1983(m, bA, 4)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, _consts[17]))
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
	ai = Fn1983(m, bD, 4)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, _consts[17]))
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
	bK = Fn2005(m, ao, am)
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
	aq = Fn1983(m, bL, 4)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, _consts[17]))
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
func Fn189(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	aS = *(*int32)(unsafe.Add(a, _consts[16]))
	if uint32(aS-(b+800)) < 131073 {
		goto h
	}
	Fn475(m, b+800)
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
	k = *(*int32)(unsafe.Add(a, _consts[17]))
	g = k + l2
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(g)+192)))
	cC = *(*float64)(unsafe.Add(a, uint32(g)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ag
	bB = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bB
	Fn2112(m, b+768, b+512, 73096, 1071216)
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
	Fn2112(m, b+656, b+496, 74560, 1071288)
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
	H = int32(*(*uint16)(unsafe.Add(a, uint32(G<<1)+uint32(_consts[19]))))
	x = G * 12
	l = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[20])))
	aX = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[21])))
	if uint32(aX) <= uint32(l) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[20]))) = l + H
	aY = *(*int32)(unsafe.Add(a, _consts[22]))
	aZ = 72
	*(*uint8)(unsafe.Add(a, uint32(aY+int32(uint32(l)>>4)))) = uint8(aZ)
	h = l
v:
	a1 = 0
	I = *(*int32)(unsafe.Add(a, _consts[17]))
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
	a5 = *(*int32)(unsafe.Add(a, _consts[17]))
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
	Fn728(m, b+736, b+320, 74560, b+304, 1071360, 1)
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
	Fn1301(m, b+656, b+32, b+16, b)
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
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	Z = 72
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(Y<<1)+uint32(_consts[19]))))
	C = Y * 12
	r = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[20])))
	br = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[21])))
	if uint32(br) <= uint32(r) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[20]))) = r + aa
	bs = *(*int32)(unsafe.Add(a, _consts[22]))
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
	bx = *(*int32)(unsafe.Add(a, _consts[17]))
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
	Fn671(m, b+704, b+80, b+64, b+48)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto l
B:
	Fn2003(m, 42, 72808)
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
	Fn582(m, b+608, b+208)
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
	Fn1315(m, b+640, b+480, b+464)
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
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	R = 72
	S = int32(*(*uint16)(unsafe.Add(a, uint32(Q<<1)+uint32(_consts[19]))))
	z = Q * 12
	o = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[20])))
	a9 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[21])))
	if uint32(a9) <= uint32(o) {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[20]))) = o + S
	ba = *(*int32)(unsafe.Add(a, _consts[22]))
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
	bf = *(*int32)(unsafe.Add(a, _consts[17]))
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
	Fn670(m, b+656, b+368, b+352)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto b
u:
	a0 = Fn2005(m, H, 72)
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
	L = Fn1983(m, a2, 4)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, _consts[17]))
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
	Fn2112(m, b+704, b+448, 108552, 1251504)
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
	Fn1301(m, b+656, b+432, b+416, b+400)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto b
O:
	bb = Fn2005(m, S, R)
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
	U = Fn1983(m, bc, 4)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, _consts[17]))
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
	Fn2112(m, b+672, b+288, 74576, 1251648)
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
	Fn1308(m, b+720, b+272, b+256, b+240, b+224)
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
	Fn2112(m, b+688, b+176, 74576, 1071936)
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
	Fn1308(m, b+704, b+160, b+144, b+128, b+112)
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
		bk = *(*int32)(unsafe.Add(a, _consts[17]))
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
	bt = Fn2005(m, aa, Z)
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
	ac = Fn1983(m, bu, 4)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, _consts[17]))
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
func Fn254(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	J = *(*int32)(unsafe.Add(a, _consts[16]))
	if uint32(J-(b+832)) < 131073 {
		goto g
	}
	Fn475(m, b+832)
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
	L = *(*int32)(unsafe.Add(a, _consts[17]))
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
	P = *(*int32)(unsafe.Add(a, _consts[24]))
	Q = Fn1983(m, O, 6)
	a = m.M
	R = *(*int32)(unsafe.Add(a, _consts[17]))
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
	Fn251(m, b+736, b+48, l1, b+32, b+16, b)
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
	y = *(*int32)(unsafe.Add(a, _consts[25]))
	if y == au {
		goto i
	}
	if uint32(l1) < uint32(y) {
		goto n
	}
	av = *(*int32)(unsafe.Add(a, _consts[26]))
	z = int32(uint32(l1) >> 5)
	A = av + z&134217472 + z&224
	bl = *(*int64)(unsafe.Add(a, uint32(A)))
	bm = *(*int64)(unsafe.Add(a, uint32(A)+16))
	if bl&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(bm^-1) == 0 {
		goto i
	}
n:
	aw = *(*int32)(unsafe.Add(a, _consts[27]))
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
	N = Fn2095(m, b+512, b+496)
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
	U = *(*int32)(unsafe.Add(a, _consts[24]))
	V = Fn1983(m, T, 6)
	a = m.M
	W = *(*int32)(unsafe.Add(a, _consts[17]))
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
	Fn250(m, b+736, b+112, l1, b+96, b+80, b+64)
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
	Fn2112(m, b+768, b+480, 101232, 1146024)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aO
	Fn2112(m, b+752, b+464, 101232, 1146096)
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
	ac = *(*int32)(unsafe.Add(a, _consts[24]))
	ad = Fn1983(m, ab, 6)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, _consts[17]))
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
	Fn249(m, b+624, b+416, l1, b+400, b+384, b+368, b+352)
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
	Fn2112(m, b+720, b+336, 101232, 1146744)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a2
	Fn2112(m, b+704, b+320, 101232, 1146816)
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
	aq = *(*int32)(unsafe.Add(a, _consts[24]))
	ar = Fn1983(m, ap, 6)
	a = m.M
	as = *(*int32)(unsafe.Add(a, _consts[17]))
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
	Fn253(m, b+624, b+272, l1, b+256, b+240, b+224, b+208)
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
	aa = Fn2095(m, b+448, b+432)
	a = m.M
	if aa == 0 {
		goto c
	}
	goto k
f:
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[24]))
	am = Fn1983(m, ak, 6)
	a = m.M
	an = *(*int32)(unsafe.Add(a, _consts[17]))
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
	Fn252(m, b+624, b+192, l1, b+176, b+160, b+144, b+128)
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
	ai = Fn2107(m, b+304, b+288)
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
func Fn273(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var aF, b, aG, aH, aI, aJ, aK, aL, C, D, E, w, k, aM, aN, aO int32
	var h, l, F, aP, G, aQ, x, H, I, aR, aS, J, aT, aU, aV, aW int32
	var aX, aY, K, aZ, L, N, y, n, a0, a1, a2, a3, e, O, a4, o int32
	var a5, a6, a7, a8, P, Q, z, p, a9, ba, bb, bc, i, bd, R, q int32
	var S, be, bf, bg, bh, bi, bj, T, bk, bl, bm, U, V, W, A, r int32
	var bn, bo, bp, j, s, X, bq, Y, br, B, Z, aa, bs, bt, ab, bu int32
	var bv, bw, bx int32
	var f, by, bz, bA, bB, ac, ad, ae, af, ag, t, ah, ai, bC, bD, bE int64
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, aj, ak, bP, bQ, al, am int64
	var bR, bS, bT, bU, an, ao, bV, bW, bX, bY, u, bZ, ap, aq, b0, b1 int64
	var b2, b3, b4, ar, as, b5, b6, g, b7, b8, b9, ca, cb, cc, cd, ce int64
	var at, au, cf, cg, av, ch, ci, cj, aw, ax, ay, az, aA, v, aB, aC int64
	var ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, aD int64
	var cx, c, cy, aE, d float64
	aF = m.G0
	b = aF - 2976
	m.G0 = b
	if 33030144 <= uint32(b+928) {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, _consts[16]))
	if uint32(aG-(b+928)) < 131073 {
		goto e
	}
	Fn475(m, b+928)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
e:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = f
	aI = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if aI != 7 {
		goto f
	}
	cx = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.I32_trunc_sat_f64_u(cx) != 0 {
		goto f
	}
	by = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bz
	Fn2112(m, b+912, b+112, 89656, 1109088)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if aK != 72 {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, _consts[17]))
	C = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	D = 72
	E = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[19]))))
	w = C * 12
	k = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[20])))
	aM = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[21])))
	if uint32(aM) <= uint32(k) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[20]))) = k + E
	aN = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*uint8)(unsafe.Add(a, uint32(aN+int32(uint32(k)>>4)))) = uint8(D)
	h = k
n:
	l = aL + h
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = h + 16
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	bA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bB
	F = b + 32
	c = *(*float64)(unsafe.Add(a, uint32(F)))
	ac = *(*int64)(unsafe.Add(a, uint32(F)+8))
	ad = ac + -1
	if 3 < uint64(ad) {
		goto b
	}
	switch base.I32_wrap_i64(ad) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto o
	}
	ae = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(ae) {
		goto p
	}
	af = ae
q:
	t = af
g:
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[17]))
	J = aS + h
	*(*int32)(unsafe.Add(a, uint32(J))) = 1
	if t == 0 {
		goto r
	}
	ah = t
s:
	*(*int64)(unsafe.Add(a, uint32(J+aR)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(h)
	ai = 72
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	bC = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b))) = bE
	Fn670(m, b+896, b+16, b)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
c:
	bx = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bx == 0 {
		goto t
	}
	cv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cw
u:
	m.G0 = b + 2976
	return
a:
	return
f:
	bN = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bO
	Fn2112(m, b+912, b+608, 89640, 1109160)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ak
	bP = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bQ
	Fn1299(m, b+864, b+592, b+576)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+872))
	if aY == 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = 0
h:
	at = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = at
	au = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = au
	cf = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = au
	Fn1302(m, b+656, b+256, b+240)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = av
	ch = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ch
	if base.I32_wrap_i64(av) != 72 {
		goto w
	}
	bm = *(*int32)(unsafe.Add(a, _consts[17]))
	U = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	V = 72
	W = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1)+uint32(_consts[19]))))
	A = U * 12
	r = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[20])))
	bn = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[21])))
	if uint32(bn) <= uint32(r) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[20]))) = r + W
	bo = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*uint8)(unsafe.Add(a, uint32(bo+int32(uint32(r)>>4)))) = uint8(V)
	j = r
y:
	s = bm + j
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = j + 16
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	ci = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cj
	X = b + 160
	d = *(*float64)(unsafe.Add(a, uint32(X)))
	aw = *(*int64)(unsafe.Add(a, uint32(X)+8))
	ax = aw + -1
	if 3 < uint64(ax) {
		goto d
	}
	switch base.I32_wrap_i64(ax) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto z
	}
	ay = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(ay) {
		goto A
	}
	az = ay
B:
	v = az
i:
	bs = 0
	bt = *(*int32)(unsafe.Add(a, _consts[17]))
	ab = bt + j
	*(*int32)(unsafe.Add(a, uint32(ab))) = 1
	if v == 0 {
		goto C
	}
	aB = v
D:
	*(*int64)(unsafe.Add(a, uint32(ab+bs)+16)) = aB
	*(*int32)(unsafe.Add(a, uint32(s))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(j)
	aC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aC
	ck = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cm
	Fn670(m, b+656, b+144, b+128)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto c
l:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bG
	Fn2112(m, b+832, b+96, 108552, 1254744)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bM
	Fn1301(m, b+896, b+80, b+64, b+48)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto c
m:
	aO = Fn2005(m, E, D)
	a = m.M
	h = aO
	goto n
b:
	t = ac<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto g
o:
	if base.F64_ge(c, float64(0)) == 0 {
		goto E
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto b
	}
E:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto j
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto j
	}
	I = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
F:
	t = base.I64_extend_i32_u(I) | -2212217395085312
	goto g
p:
	af = 9221120237041090560
	goto q
j:
	aP = 0
	G = Fn1983(m, aP, 4)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, _consts[17]))
	x = G + aQ
	ag = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(x))) = base.F64_lt(c, float64(0))
	if uint64(ag) < 4294967296 {
		goto G
	}
	H = 2
H:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = H
	I = G
	goto F
G:
	H = 1
	goto H
r:
	ah = -2243003720663040
	goto s
v:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 2
	cy = *(*float64)(unsafe.Add(a, uint32(b)+864))
	K = base.I32_trunc_sat_f64_u(cy)
	if K != 0 {
		goto I
	}
	aE = float64(1)
J:
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = aE
	if K != 0 {
		goto h
	}
	aZ = 4
	L = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(L<<1)+uint32(_consts[19]))))
	y = L * 12
	n = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[20])))
	a0 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[21])))
	if uint32(a0) <= uint32(n) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[20]))) = n + N
	a1 = *(*int32)(unsafe.Add(a, _consts[22]))
	a2 = 72
	*(*uint8)(unsafe.Add(a, uint32(a1+int32(uint32(n)>>4)))) = uint8(a2)
	e = n
L:
	O = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[17]))
	o = a4 + e
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = e + 16
	*(*int32)(unsafe.Add(a, uint32(o))) = O
	al = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = al
	am = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = am
	bR = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = al
	Fn1302(m, b+800, b+560, b+544)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bU
	Fn2079(m, e, 0, b+528)
	a = m.M
	an = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = an
	ao = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ao
	bV = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = an
	Fn1302(m, b+768, b+512, b+496)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bY
	Fn2079(m, e, 1, b+480)
	a = m.M
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[17]))
	P = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(P<<1)+uint32(_consts[19]))))
	z = P * 12
	p = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[20])))
	a9 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[21])))
	if uint32(a9) <= uint32(p) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[20]))) = p + Q
	ba = *(*int32)(unsafe.Add(a, _consts[22]))
	bb = 72
	*(*uint8)(unsafe.Add(a, uint32(ba+int32(uint32(p)>>4)))) = uint8(bb)
	i = p
N:
	bd = 0
	R = *(*int32)(unsafe.Add(a, _consts[17]))
	q = R + i
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bd
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 4
	S = i + 16
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(q))) = a7
	base.MemoryFill(m, R+S, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(a8+i))) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(i)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = u
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bZ
	Fn2079(m, e, 2, b+464)
	a = m.M
	ap = 7
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ap
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ap
	Fn2079(m, e, 3, b+448)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(e)
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	b3 = *(*int64)(unsafe.Add(a, uint32(l6)))
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b2
	Fn1306(m, b+848, b+432, b+416, b+400)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ar = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ar
	as = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = as
	b5 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	b6 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b5
	Fn1302(m, b+896, b+384, b+368)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[24]))
	bi = Fn1983(m, bg, 6)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, _consts[17]))
	T = bi + bj
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(T))) = bh + 335
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = g
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ce
	Fn273(m, b+656, b+352, l2, b+336, b+320, b+304, b+288, b+272)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto h
I:
	aE = float64(0)
	goto J
K:
	a3 = Fn2005(m, N, 72)
	a = m.M
	e = a3
	goto L
M:
	bc = Fn2005(m, Q, 72)
	a = m.M
	i = bc
	goto N
w:
	cn = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = co
	Fn2112(m, b+832, b+224, 108552, 1254816)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cu
	Fn1301(m, b+656, b+208, b+192, b+176)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto c
x:
	bp = Fn2005(m, W, V)
	a = m.M
	j = bp
	goto y
d:
	v = aw<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto i
z:
	if base.F64_ge(d, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
O:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto k
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto k
	}
	aa = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
P:
	v = base.I64_extend_i32_u(aa) | -2212217395085312
	goto i
A:
	az = 9221120237041090560
	goto B
k:
	bq = 0
	Y = Fn1983(m, bq, 4)
	a = m.M
	br = *(*int32)(unsafe.Add(a, _consts[17]))
	B = Y + br
	aA = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(B))) = base.F64_lt(d, float64(0))
	if uint64(aA) < 4294967296 {
		goto Q
	}
	Z = 2
R:
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = Z
	aa = Y
	goto P
Q:
	Z = 1
	goto R
C:
	aB = -2243003720663040
	goto D
t:
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aD
	*(*int64)(unsafe.Add(a, uint32(l0))) = aD
	goto u
}
func Fn329(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[16]))
	if uint32(I-(b+512)) < 131073 {
		goto d
	}
	Fn475(m, b+512)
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
	Fn2112(m, b+2576, b+368, 89920, 1114848)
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
	k = *(*int32)(unsafe.Add(a, _consts[17]))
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
	Fn1309(m, b+480, b+352)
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
	Fn783(m, b+2576, b+336)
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
	Fn698(m, b+2576, b+288, b+272)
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
	Fn147(m, b+2576, l1, b+192, b+176)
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
	Fn1309(m, b+2576, b+256)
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
	Fn1302(m, b+2576, b+320, b+304)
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
	Fn1302(m, b+464, b+240, b+224)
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
	Fn1096(m, b+2576, b+208, d)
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
	Fn1302(m, b+2576, b+128, b+112)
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
	Fn728(m, b+2576, b+48, 304, b+32, 1114920, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
k:
	if 33030144 <= uint32(b+2576) {
		goto l
	}
	af = *(*int32)(unsafe.Add(a, _consts[16]))
	if uint32(af-(b+2576)) < 131073 {
		goto l
	}
	Fn475(m, b+2576)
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
	Fn147(m, b+2560, l1, b+16, b)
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
	Z = Fn2107(m, b+160, b+144)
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
	Fn2003(m, 42, 72808)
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
	Fn710(m, b+2576, b+96, b+80, b+64)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn350(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	au = *(*int32)(unsafe.Add(a, _consts[16]))
	if uint32(au-(b+688)) < 131073 {
		goto h
	}
	Fn475(m, b+688)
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
	o = *(*int32)(unsafe.Add(a, _consts[17]))
	E = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1)+uint32(_consts[19]))))
	p = E * 12
	i = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[20])))
	aw = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[21])))
	if uint32(aw) <= uint32(i) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[20]))) = i + F
	ax = *(*int32)(unsafe.Add(a, _consts[22]))
	ay = 37
	*(*uint8)(unsafe.Add(a, uint32(ax+int32(uint32(i)>>4)))) = uint8(ay)
	d = i
l:
	aA = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(aA+d))) = l1
	G = 0
	aB = *(*int32)(unsafe.Add(a, _consts[17]))
	H = aB + d + G
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(H)+16)) = uint8(G)
	aC = *(*int32)(unsafe.Add(a, _consts[17]))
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
	I = *(*int32)(unsafe.Add(a, _consts[25]))
	if I == aD {
		goto f
	}
	if uint32(d) < uint32(I) {
		goto m
	}
	aE = *(*int32)(unsafe.Add(a, _consts[26]))
	J = int32(uint32(d) >> 5)
	K = aE + J&134217472 + J&224
	bg = *(*int64)(unsafe.Add(a, uint32(K)))
	bh = *(*int64)(unsafe.Add(a, uint32(K)+16))
	if bg&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(bh^-1) == 0 {
		goto f
	}
m:
	aF = *(*int32)(unsafe.Add(a, _consts[27]))
	aG = 1
	*(*uint8)(unsafe.Add(a, uint32(aF+int32(uint32(d)>>9)))) = uint8(aG)
f:
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bj
	Fn2112(m, b+672, b+496, 73776, 1069128)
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
	Fn2112(m, b+656, b+400, 73776, 1069344)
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
	Fn1048(m, b+640, b+144, b+128, b+112)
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
	Fn2112(m, b+512, b+96, 73776, 1069920)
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
	Fn2001(m, b)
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
	az = Fn2005(m, F, 37)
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
	Fn2112(m, b+624, b+32, 73824, 1070064)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cu
	Fn2001(m, b+16)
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
	Fn2112(m, b+624, b+64, 4392, 1069992)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	D = b + 624
	goto i
j:
	Fn2003(m, 42, 73624)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn2003(m, 42, 72808)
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
	Fn2112(m, b+656, b+432, 73824, 1069272)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = co
	Fn2001(m, b+416)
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
	Fn2112(m, b+656, b+464, 4392, 1069200)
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
	s = *(*int32)(unsafe.Add(a, _consts[17]))
	t = s + r
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if aJ != O {
		goto y
	}
	if ai == 195 {
		goto z
	}
	aK = Fn2093(m, N, r, O)
	a = m.M
	e = aK
	goto b
y:
	e = aI
	goto b
z:
	bm = *(*int64)(unsafe.Add(a, uint32(t+4)))
	bn = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[29])))
	bo = *(*int64)(unsafe.Add(a, uint32(t+5)))
	bp = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[30])))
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
	v = *(*int32)(unsafe.Add(a, _consts[17]))
	w = v + u
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	if aM != R {
		goto A
	}
	if aj == 195 {
		goto B
	}
	aN = Fn2093(m, Q, u, R)
	a = m.M
	f = aN
	goto c
A:
	f = aL
	goto c
B:
	bs = *(*int64)(unsafe.Add(a, uint32(w+4)))
	bt = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[31])))
	bu = *(*int64)(unsafe.Add(a, uint32(w+4)))
	bv = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[31])))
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
	Fn728(m, b+640, b+384, 73776, b+368, 1069416, 1)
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
	W = *(*int32)(unsafe.Add(a, _consts[24]))
	X = Fn1983(m, aT, 6)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, _consts[17]))
	Y = X + aU
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(Y))) = W + 26
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(X)
	aV = 0
	Z = Fn1983(m, aV, 6)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, _consts[17]))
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
	Fn1048(m, b+576, b+272, b+256, b+240)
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
	Fn2112(m, b+608, b+224, 31320, 1251216)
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
	Fn1308(m, b+640, b+208, b+192, b+176, b+160)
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
	Fn2112(m, b+560, b+352, 31320, 1251288)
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
	Fn1308(m, b+576, b+336, b+320, b+304, b+288)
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
	y = *(*int32)(unsafe.Add(a, _consts[17]))
	z = y + x
	a2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if a2 != ad {
		goto E
	}
	if ap == 195 {
		goto F
	}
	a3 = Fn2093(m, ac, x, ad)
	a = m.M
	g = a3
	goto d
E:
	g = a1
	goto d
F:
	b7 = *(*int64)(unsafe.Add(a, uint32(z+4)))
	b8 = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[29])))
	b9 = *(*int64)(unsafe.Add(a, uint32(z+5)))
	ca = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[30])))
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
	B = *(*int32)(unsafe.Add(a, _consts[17]))
	C = B + A
	a5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if a5 != ag {
		goto G
	}
	if aq == 195 {
		goto H
	}
	a6 = Fn2093(m, af, A, ag)
	a = m.M
	h = a6
	goto e
G:
	h = a4
	goto e
H:
	cd = *(*int64)(unsafe.Add(a, uint32(C+4)))
	ce = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[31])))
	cf = *(*int64)(unsafe.Add(a, uint32(C+4)))
	cg = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[31])))
	h = base.B2i32(cd == ce) & base.B2i32(cf == cg)
	goto e
}
func Fn404(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	aC = *(*int32)(unsafe.Add(a, _consts[16]))
	if uint32(aC-(b+496)) < 131073 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = e
	Fn475(m, b+496)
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
	aE = Fn1010(m)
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
	Fn2112(m, b+464, b+264, 77568, 1054800)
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
	Fn618(m, b+432, b+216, 1159059753)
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
	Fn2112(m, b+416, b+200, 77608, 1087272)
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
	P = *(*int32)(unsafe.Add(a, _consts[17]))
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
	Fn618(m, b+480, b+72, 1159059753)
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
	Fn2112(m, b+336, b+56, 77608, 1087344)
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
	a9 = *(*int32)(unsafe.Add(a, _consts[17]))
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
	Fn1301(m, b+320, b+40, b+24, b+8)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = bc + -1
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
	I = *(*int32)(unsafe.Add(a, _consts[17]))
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
		Fn1984(m, c+32, h)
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
	Fn1046(m, c+32, c)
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
	s = *(*int32)(unsafe.Add(a, _consts[17]))
	t = s + r
	aN = *(*int32)(unsafe.Add(a, uint32(t)))
	if aN != N {
		goto P
	}
	if am == 195 {
		goto Q
	}
	aO = Fn2093(m, L, r, N)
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
	U = *(*int32)(unsafe.Add(a, _consts[32]))
	V = U + 1
	*(*int32)(unsafe.Add(a, _consts[32])) = V
	a1 = *(*int32)(unsafe.Add(a, _consts[33]))
	if U < a1 {
		Z = V
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = p
	a2 = 0
	W = *(*int32)(unsafe.Add(a, _consts[32]))
	y = *(*int32)(unsafe.Add(a, _consts[33]))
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
	*(*int32)(unsafe.Add(a, _consts[33])) = o
	X = o
R:
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[34]))
	Y = Fn471(m, a4, X*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[34])) = Y
	if Y != 0 {
		goto V
	}
	Fn1129(m)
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
		Fn1984(m, d+32, i)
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
	Fn1046(m, d+32, d)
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
	w = *(*int32)(unsafe.Add(a, _consts[17]))
	x = w + v
	aX = *(*int32)(unsafe.Add(a, uint32(x)))
	if aX != T {
		goto W
	}
	if as == 195 {
		goto X
	}
	aY = Fn2093(m, S, v, T)
	a = m.M
	n = aY
	goto e
W:
	n = aW
	goto e
X:
	bJ = *(*int64)(unsafe.Add(a, uint32(x+4)))
	bK = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[35])))
	bL = *(*int64)(unsafe.Add(a, uint32(x+4)))
	bM = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[35])))
	n = base.B2i32(bJ == bK) & base.B2i32(bL == bM)
	goto e
F:
	at = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	*(*int64)(unsafe.Add(a, uint32(l0))) = at
	goto g
p:
	a6 = *(*int32)(unsafe.Add(a, _consts[34]))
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
	a5 = *(*int32)(unsafe.Add(a, _consts[32]))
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
	be = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = be + -1
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = f
	bY = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bY
	bf = 8
	bZ = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bZ
	b0 = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b0
	b1 = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b1
	Fn2112(m, b+480, b+152, 73456, 1087416)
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
	Fn2112(m, b+304, b+136, 73256, 1087488)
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
	Fn1301(m, b+288, b+120, b+104, b+88)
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
func Fn566(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var R, S, aP, aQ, v, T, U, aR, aS, aT, aU, aV, aW, V, d, W int64
	var aX, aY, X, e, Y, aZ, a0, Z, a1, a2, w, aa, ab, a3, a4, a5 int64
	var a6, a7, a8, ac, a9, ba, x, ad, ae, bb, bc, bd, be, bf, bg int64
	var bh, b, y, af, g, bi, ag, ah, z, i, bj, bk, bl, bm, j, bn int32
	var ai, k, aj, A, bo, bp, bq, l, br, B, ak, bs, bt, bu, al, bv int32
	var bw, bx, by, am, an, ao, ap, C, D, n, aq, o, p, ar, bz, as int32
	var at, E, q, bA, bB, bC, bD, f, au, av, r, aw, ax, h, s, F int32
	var G, H, ay, az, bE, bF, I, J, bG, bH, bI, t, bJ, K, aA, bK int32
	var L, bL, bM, bN, u, bO, N, aB, bP, bQ int32
	var bR, aC, aD, aE, aF, O, bS, bT, c, aG, aH, aI, aJ, aK, P, bU float64
	var bV, aL, aM, aN, aO, Q, bW, bX float64
	R = 0
	bh = m.G0
	b = bh - 288
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	y = *(*int32)(unsafe.Add(a, _consts[17]))
	bR = *(*float64)(unsafe.Add(a, uint32(l3)))
	af = base.I32_trunc_sat_f64_u(bR)
	g = y + af
	bi = *(*int32)(unsafe.Add(a, uint32(g)))
	switch bi {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
r:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(af)
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(ac+-1) {
		goto s
	}
	aL = *(*float64)(unsafe.Add(a, uint32(l1)))
	aM = float64(0)
	if base.F64_gt(aL, aM)|base.F64_lt(aL, aM) == 1 {
		goto h
	}
a:
	m.G0 = b + 288
	return
t:
	Fn2003(m, 45, 5960)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bt = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bt != 0 {
		goto u
	}
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = V
c:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aY
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bv != 1 {
		goto r
	}
	bw = *(*int32)(unsafe.Add(a, uint32(g)))
	if bw == 0 {
		goto v
	}
	bx = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bx != 0 {
		goto w
	}
v:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = X
d:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = *(*float64)(unsafe.Add(a, uint32(l0)))
	aG = float64(0)
	if base.F64_gt(c, aG) == 0 {
		goto i
	}
	if base.F64_le(c, float64(2.147483647e+09)) == 0 {
		goto i
	}
	if base.F64_eq(c, base.F64_trunc(c)) != 0 {
		an = 0
		goto x
	}
i:
	an = base.F64_ne(base.F64_sub(c, base.F64_trunc(c)), float64(0))
x:
	if base.F64_lt(c, aG)|base.F64_gt(c, float64(4.294967295e+09))|an == 1 {
		goto t
	}
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto j
	}
	C = base.I32_trunc_sat_f64_s(c)
y:
	D = 0
	if D < C {
		goto z
	}
	n = D
A:
	aq = 4
	if aq < n {
		goto B
	}
	o = aq
C:
	if 16777217 <= n {
		goto D
	}
	p = o << 3
	ar = p + 16
	if uint32(ar) < 8193 {
		goto E
	}
	bz = Fn2005(m, ar, 72)
	a = m.M
	f = bz
k:
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[17]))
	r = av + f
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = o
	aw = f + 16
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(r))) = D
	if p == au {
		goto F
	}
	base.MemoryFill(m, av+aw, int32(0), p)
F:
	if base.F64_gt(c, float64(-1)) == 0 {
		goto l
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto l
	}
	h = base.I32_trunc_sat_f64_u(c)
G:
	s = *(*int32)(unsafe.Add(a, _consts[17]))
	F = s + f
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(G) <= uint32(h) {
		I = s
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uint32(H) <= uint32(h) {
		I = s
		goto m
	}
	if uint32(G) < uint32(H) {
		goto H
	}
	ay = H
I:
	az = (ay - h) << 3
	if az == 0 {
		goto J
	}
	bE = *(*int32)(unsafe.Add(a, uint32(F)+4))
	base.MemoryFill(m, s+bE+h<<3, int32(0), az)
J:
	bF = *(*int32)(unsafe.Add(a, _consts[17]))
	I = bF
m:
	*(*int32)(unsafe.Add(a, uint32(I+f))) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(f)
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(Z+-1) {
		goto K
	}
	aH = *(*float64)(unsafe.Add(a, uint32(l1)))
	aI = float64(0)
	if base.F64_gt(aH, aI)|base.F64_lt(aH, aI) == 1 {
		goto n
	}
	goto a
p:
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(ag<<1)+uint32(_consts[19]))))
	z = ag * 12
	i = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[20])))
	bj = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[21])))
	if uint32(bj) <= uint32(i) {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[20]))) = i + ah
	bk = *(*int32)(unsafe.Add(a, _consts[22]))
	bl = 72
	*(*uint8)(unsafe.Add(a, uint32(bk+int32(uint32(i)>>4)))) = uint8(bl)
	j = i
M:
	bn = 0
	ai = *(*int32)(unsafe.Add(a, _consts[17]))
	k = ai + j
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bn
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 4
	aj = j + 16
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	base.MemoryFill(m, ai+aj, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(j)
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(S+-1) {
		goto N
	}
	aC = *(*float64)(unsafe.Add(a, uint32(l1)))
	aD = float64(0)
	if base.F64_gt(aC, aD)|base.F64_lt(aC, aD) == 1 {
		goto o
	}
	goto a
L:
	bm = Fn2005(m, ah, 72)
	a = m.M
	j = bm
	goto M
o:
	bS = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bS) == 62296 {
		goto a
	}
	T = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = T
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = U
	aR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	Fn672(m, b+272, b+128, b+112, 132808088)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if B&-129 == 67 {
		goto a
	}
	if B < 6 {
		goto a
	}
	bT = *(*float64)(unsafe.Add(a, uint32(b)+272))
	ak = 0
	if base.B2i32(B != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bT) != ak) == ak {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aW
	Fn682(m, b+240, b+96, b+80)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	goto a
N:
	if S == 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aQ
	A = b + 144
	v = *(*int64)(unsafe.Add(a, uint32(A)+8))
	if v != 1 {
		goto O
	}
	aE = *(*float64)(unsafe.Add(a, uint32(A)))
	aF = float64(0)
	l = base.F64_gt(aE, aF) | base.F64_lt(aE, aF)
e:
	if l == 0 {
		goto a
	}
	goto o
O:
	O = *(*float64)(unsafe.Add(a, uint32(A)))
	if v&-129 == 67 {
		bo = 0
		bp = *(*int32)(unsafe.Add(a, _consts[17]))
		bq = *(*int32)(unsafe.Add(a, uint32(bp+base.I32_trunc_sat_f64_u(O))))
		l = base.B2i32(bq != bo)
		goto e
	}
	if v == 4 {
		l = base.F64_ne(O, float64(0))
		goto e
	}
	l = base.B2i32(base.I32_trunc_sat_f64_u(O) != 0)
	goto e
b:
	return
u:
	bu = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = *(*int64)(unsafe.Add(a, uint32(y+bu)))
	if d == 0 {
		W = 0
		*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
		*(*int64)(unsafe.Add(a, uint32(b)+272)) = W
		goto c
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(b)+280)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
		goto c
	}
	if d&4398046511104 != 0 {
		al = b + 272
		*(*int64)(unsafe.Add(a, uint32(al)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(al))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto c
w:
	by = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = *(*int64)(unsafe.Add(a, uint32(y+by)))
	if e == 0 {
		Y = 0
		*(*int64)(unsafe.Add(a, uint32(b)+280)) = Y
		*(*int64)(unsafe.Add(a, uint32(b)+272)) = Y
		goto d
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(b)+280)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
		goto d
	}
	if e&4398046511104 != 0 {
		am = b + 272
		*(*int64)(unsafe.Add(a, uint32(am)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(am))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto d
j:
	if base.F64_lt(c, float64(0)) != 0 {
		goto P
	}
	ao = 2147483647
Q:
	if base.F64_ne(c, c) != 0 {
		goto R
	}
	ap = ao
S:
	C = ap
	goto y
P:
	ao = -2147483648
	goto Q
R:
	ap = 0
	goto S
z:
	n = C
	goto A
B:
	o = n
	goto C
D:
	Fn2072(m, base.I64_extend_i32_u(o))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p+23)>>3))+uint32(_consts[40]))))
	at = int32(*(*uint16)(unsafe.Add(a, uint32(as<<1)+uint32(_consts[19]))))
	E = as * 12
	q = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[20])))
	bA = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[21])))
	if !(uint32(bA) <= uint32(q)) {
		*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[20]))) = q + at
		bB = *(*int32)(unsafe.Add(a, _consts[22]))
		bC = 72
		*(*uint8)(unsafe.Add(a, uint32(bB+int32(uint32(q)>>4)))) = uint8(bC)
		f = q
		goto k
	}
	bD = Fn2005(m, at, 72)
	a = m.M
	f = bD
	goto k
l:
	if base.F64_gt(c, float64(0)) != 0 {
		goto T
	}
	ax = 0
U:
	h = ax
	goto G
T:
	ax = -1
	goto U
H:
	ay = G
	goto I
n:
	bU = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bU) == 62296 {
		goto a
	}
	aa = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aa
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ab
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ab
	Fn672(m, b+272, b+208, b+192, 132808088)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if K&-129 == 67 {
		goto a
	}
	if K < 6 {
		goto a
	}
	bV = *(*float64)(unsafe.Add(a, uint32(b)+272))
	aA = 0
	if base.B2i32(K != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bV) != aA) == aA {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a8
	Fn682(m, b+240, b+176, b+160)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto b
	}
	goto a
K:
	if Z == 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a2
	J = b + 224
	w = *(*int64)(unsafe.Add(a, uint32(J)+8))
	if w != 1 {
		goto V
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(J)))
	aK = float64(0)
	t = base.F64_gt(aJ, aK) | base.F64_lt(aJ, aK)
f:
	if t == 0 {
		goto a
	}
	goto n
V:
	P = *(*float64)(unsafe.Add(a, uint32(J)))
	if w&-129 == 67 {
		bG = 0
		bH = *(*int32)(unsafe.Add(a, _consts[17]))
		bI = *(*int32)(unsafe.Add(a, uint32(bH+base.I32_trunc_sat_f64_u(P))))
		t = base.B2i32(bI != bG)
		goto f
	}
	if w == 4 {
		t = base.F64_ne(P, float64(0))
		goto f
	}
	t = base.B2i32(base.I32_trunc_sat_f64_u(P) != 0)
	goto f
h:
	bW = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bW) == 62296 {
		goto a
	}
	ad = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ad
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ae
	bb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	Fn672(m, b+272, b+48, b+32, 132808088)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if N&-129 == 67 {
		goto a
	}
	if N < 6 {
		goto a
	}
	bX = *(*float64)(unsafe.Add(a, uint32(b)+272))
	aB = 0
	if base.B2i32(N != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bX) != aB) == aB {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bg
	Fn682(m, b+240, b+16, b)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto b
	}
	goto a
s:
	if ac == 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ba
	L = b + 64
	x = *(*int64)(unsafe.Add(a, uint32(L)+8))
	if x != 1 {
		goto W
	}
	aN = *(*float64)(unsafe.Add(a, uint32(L)))
	aO = float64(0)
	u = base.F64_gt(aN, aO) | base.F64_lt(aN, aO)
g:
	if u == 0 {
		goto a
	}
	goto h
W:
	Q = *(*float64)(unsafe.Add(a, uint32(L)))
	if x&-129 == 67 {
		bL = 0
		bM = *(*int32)(unsafe.Add(a, _consts[17]))
		bN = *(*int32)(unsafe.Add(a, uint32(bM+base.I32_trunc_sat_f64_u(Q))))
		u = base.B2i32(bN != bL)
		goto g
	}
	if x == 4 {
		u = base.F64_ne(Q, float64(0))
		goto g
	}
	u = base.B2i32(base.I32_trunc_sat_f64_u(Q) != 0)
	goto g
}
func Fn589(m *base.Module, l0 int32, l1 int32) {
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
	n = *(*int32)(unsafe.Add(a, _consts[17]))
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
	Fn668(m, b+544, b+352)
	a = m.M
	bF = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if base.F64_ne(bF, float64(0)) != 0 {
		goto m
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = am
	Fn689(m, b+544, b+336)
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
	U = Fn2078(m, d, k)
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
	Z = *(*int32)(unsafe.Add(a, _consts[25]))
	if Z == bc {
		goto b
	}
	aa = int32(uint32(d) >> 4)
	if uint32(d) < uint32(Z) {
		goto v
	}
	bd = *(*int32)(unsafe.Add(a, _consts[26]))
	ab = int32(uint32(d) >> 5)
	ac = bd + ab&134217472 + ab&224
	aq = *(*int64)(unsafe.Add(a, uint32(ac)))
	ar = *(*int64)(unsafe.Add(a, uint32(ac)+16))
	if aq&(int64(1)<<(uint(base.I64_extend_i32_u(aa))%64))&(ar^-1) == 0 {
		goto w
	}
v:
	be = *(*int32)(unsafe.Add(a, _consts[27]))
	bf = 1
	*(*uint8)(unsafe.Add(a, uint32(be+int32(uint32(d)>>9)))) = uint8(bf)
w:
	bg = *(*int32)(unsafe.Add(a, _consts[22]))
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
	p = *(*int32)(unsafe.Add(a, _consts[17]))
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
	bs = *(*int32)(unsafe.Add(a, _consts[17]))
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
	Fn2003(m, 42, 5024)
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
	Fn1134(m, b+400, b+320, b+304, b+288)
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
	Fn705(m, b+544, b+272)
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
	Fn588(m, b+544, b+16, b)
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
	bq = *(*int32)(unsafe.Add(a, _consts[22]))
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
	Fn658(m, b+480, b+256, b+240)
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
	Fn708(m, b+544, b+224, b+208)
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
	Fn658(m, b+416, b+160, b+144)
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
	Fn709(m, b+544, b+128, b+112, b+96)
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
	Fn801(m, b+544, b+80, b+64)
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
	Fn588(m, b+544, b+48, b+32)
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
	Fn801(m, b+544, b+192, b+176)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn593(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	i = *(*int32)(unsafe.Add(a, _consts[17]))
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
	Fn668(m, b+448, b+304)
	a = m.M
	bI = *(*float64)(unsafe.Add(a, uint32(b)+448))
	if base.F64_ne(bI, float64(0)) != 0 {
		goto l
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ay
	Fn689(m, b+448, b+288)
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
	Y = Fn2078(m, c, h)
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
	ba = Fn2078(m, S, ad)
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
	ae = *(*int32)(unsafe.Add(a, _consts[25]))
	if ae == bb {
		goto b
	}
	af = int32(uint32(c) >> 4)
	if uint32(c) < uint32(ae) {
		goto s
	}
	bc = *(*int32)(unsafe.Add(a, _consts[26]))
	ag = int32(uint32(c) >> 5)
	ah = bc + ag&134217472 + ag&224
	aA = *(*int64)(unsafe.Add(a, uint32(ah)))
	aB = *(*int64)(unsafe.Add(a, uint32(ah)+16))
	if aA&(int64(1)<<(uint(base.I64_extend_i32_u(af))%64))&(aB^-1) == 0 {
		goto t
	}
s:
	bd = *(*int32)(unsafe.Add(a, _consts[27]))
	be = 1
	*(*uint8)(unsafe.Add(a, uint32(bd+int32(uint32(c)>>9)))) = uint8(be)
t:
	bf = *(*int32)(unsafe.Add(a, _consts[22]))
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
	q = *(*int32)(unsafe.Add(a, _consts[17]))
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
	br = *(*int32)(unsafe.Add(a, _consts[17]))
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
	Fn2003(m, 42, 5024)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn2003(m, 42, 39768)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn2003(m, 45, 39816)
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
	Fn1134(m, b+336, b+272, b+256, b+240)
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
	Fn705(m, b+448, b+224)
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
	Fn708(m, b+448, b+208, b+192)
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
	Fn658(m, b+352, b+144, b+128)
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
	Fn709(m, b+448, b+112, b+96, b+80)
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
	Fn709(m, b+448, b+64, b+48, b+32)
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
	Fn588(m, b+448, b+16, b)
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
	bp = *(*int32)(unsafe.Add(a, _consts[22]))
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
	Fn801(m, b+448, b+176, b+160)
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
func Fn614(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn661(m, b+464, b+64, b+48)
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
	Fn820(m, l0, b+16, b)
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
	Fn661(m, b+464, b+368, b+352)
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
	Fn617(m, l0, b+96, b+80)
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
	Fn576(m, b+464, b+32)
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
	Fn687(m, b+400, b+304, b+288)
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
	bo = *(*int32)(unsafe.Add(a, _consts[17]))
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
	Fn665(m, b+464, b+256)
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
	Fn661(m, b+464, b+176, b+160)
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
	Fn820(m, l0, b+128, b+112)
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
	Fn576(m, b+464, b+336)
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
	Fn616(m, b+480, b+320)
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
		bm = *(*int32)(unsafe.Add(a, _consts[17]))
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
	Fn1040(m, b+480, base.I32_wrap_i64(h))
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
	Fn663(m, b+480, b+240)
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
	Fn687(m, b+384, b+224, b+208)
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
	Fn576(m, b+464, b+144)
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
		bz = *(*int32)(unsafe.Add(a, _consts[17]))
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
func Fn633(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn819(m, b+192, b+48, b+32)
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
	Fn614(m, l0, b+16, b)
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
	c = *(*int32)(unsafe.Add(a, _consts[17]))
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
	w = Fn803(m, b+176)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto e
	}
	if w == -1 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, _consts[17]))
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
	u = *(*int32)(unsafe.Add(a, _consts[17]))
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
	bT = *(*int32)(unsafe.Add(a, _consts[43]))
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
	bF = Fn2095(m, b+80, b+64)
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
	aS = *(*int32)(unsafe.Add(a, _consts[17]))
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
	bR = Fn2095(m, b+112, b+96)
	a = m.M
	if bR != 0 {
		i = ac
		goto b
	}
af:
	a3 = r + 1
	goto ac
k:
	bI = Fn1992(m, s)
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
	a9 = *(*int32)(unsafe.Add(a, _consts[43]))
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
	b1 = Fn2095(m, b+160, b+144)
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
	be = Fn1189(m, bb, G, e)
	a = m.M
	if be == 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[43]))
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
func Fn639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	c = *(*int32)(unsafe.Add(a, _consts[17]))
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
	Fn722(m, b+272, b)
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
	aM = *(*int32)(unsafe.Add(a, _consts[25]))
	if aM == bA {
		goto b
	}
	aN = int32(uint32(e) >> 4)
	if uint32(e) < uint32(aM) {
		goto x
	}
	bB = *(*int32)(unsafe.Add(a, _consts[26]))
	aO = int32(uint32(e) >> 5)
	aP = bB + aO&134217472 + aO&224
	b1 = *(*int64)(unsafe.Add(a, uint32(aP)))
	b2 = *(*int64)(unsafe.Add(a, uint32(aP)+16))
	if b1&(int64(1)<<(uint(base.I64_extend_i32_u(aN))%64))&(b2^-1) == 0 {
		goto y
	}
x:
	bC = *(*int32)(unsafe.Add(a, _consts[27]))
	bD = 1
	*(*uint8)(unsafe.Add(a, uint32(bC+int32(uint32(e)>>9)))) = uint8(bD)
y:
	bE = *(*int32)(unsafe.Add(a, _consts[22]))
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
	Fn2092(m, b+272, b+112)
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
	Fn675(m, l0, b+96, b+80, b+64, l3)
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
	a8 = Fn2095(m, b+144, b+128)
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
	ad = *(*int32)(unsafe.Add(a, _consts[17]))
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
	bk = Fn2095(m, b+176, b+160)
	a = m.M
	if bk != 0 {
		i = J
		goto c
	}
W:
	ao = o + 1
	goto T
h:
	bb = Fn1992(m, r)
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
	aB = Fn1189(m, ay, z, l3)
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
	bv = Fn2095(m, b+224, b+208)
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
	bO = *(*int32)(unsafe.Add(a, _consts[22]))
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
	Fn815(m, l0, b+48, b+32, b+16, l3)
	a = m.M
	bQ = m.ExcPending
	if bQ == 0 {
		goto f
	}
D:
	return
}
func Fn644(m *base.Module, l0 int32) int32 {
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
	aF = *(*int32)(unsafe.Add(a, _consts[17]))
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
	aL = *(*int32)(unsafe.Add(a, _consts[17]))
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
	aT = *(*int32)(unsafe.Add(a, _consts[17]))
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
	aI = *(*int32)(unsafe.Add(a, _consts[17]))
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
	aO = *(*int32)(unsafe.Add(a, _consts[17]))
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
	a2 = *(*int32)(unsafe.Add(a, _consts[17]))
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
	bg = *(*int32)(unsafe.Add(a, _consts[17]))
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
	aW = *(*int32)(unsafe.Add(a, _consts[17]))
	bB = *(*float64)(unsafe.Add(a, _consts[47]))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW+base.I32_trunc_sat_f64_u(bB)+b)+4)))
	aa = aX
	goto x
y:
	ab = 0
	bC = *(*float64)(unsafe.Add(a, _consts[47]))
	ac = base.I32_trunc_sat_f64_u(bC)
	ad = *(*int32)(unsafe.Add(a, _consts[17]))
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
	bj = *(*int32)(unsafe.Add(a, _consts[17]))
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
func Fn661(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn657(m, b+512, b+416, b+400)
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
	Fn1301(m, b+528, b+384, b+368, b+352)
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
	K = Fn2108(m, b+144, b+128)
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
	aZ = *(*int32)(unsafe.Add(a, _consts[17]))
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
	Fn672(m, b+528, b+112, b+96, -1308455042)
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
	Fn1312(m, b+528, b+80, b+64)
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
	Fn2003(m, 42, 192)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn2003(m, 42, 152)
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
	H = Fn2108(m, b+304, b+288)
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
	aP = *(*int32)(unsafe.Add(a, _consts[17]))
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
	Fn672(m, b+496, b+272, b+256, 1769632442)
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
	Fn1312(m, b+528, b+240, b+224)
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
	Fn781(m, l0, b+336, b+320)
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
	Fn672(m, b+496, b+208, b+192, -1308455042)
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
	Fn1312(m, b+528, b+176, b+160)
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
	Fn2003(m, 42, 192)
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
	Fn672(m, b+528, b+48, b+32, 1769632442)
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
	Fn1312(m, b+528, b+16, b)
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
func Fn662(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	l = *(*int32)(unsafe.Add(a, _consts[17]))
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
	Fn1192(m, b+624, b+400, b+384)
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
	Fn680(m, l0, b+32, b+16, b)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
m:
	m.G0 = b + 640
	return
f:
	Fn2003(m, 42, 50392)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn2003(m, 42, 50232)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn2003(m, 42, 7248)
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
	Fn1941(m, b+624, b+368, b+352, b+336, b+320, b+304)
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
	Fn674(m, b+512, b+288, b+272)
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
	Fn672(m, b+624, b+256, b+240, 378559351)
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
	Fn614(m, b+624, b+224, b+208)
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
	Fn614(m, b+592, b+192, b+176)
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
	Fn672(m, b+624, b+160, b+144, 1217607948)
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
	Fn672(m, b+496, b+128, b+112, 344506837)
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
	Fn607(m, b+624, b+96, b+80)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if base.F64_ne(a9, float64(0)) != 0 {
		goto b
	}
	Fn2003(m, 42, 50304)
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
	Fn672(m, b+624, b+64, b+48, -1892672149)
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
func Fn670(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	j = *(*int32)(unsafe.Add(a, _consts[17]))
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
	Fn582(m, b+448, b+288)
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
	Fn663(m, b+432, b+240)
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
	Fn588(m, b+448, b+80, b+64)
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
	Fn2079(m, base.I32_trunc_sat_f64_u(bo), o, b)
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
	Fn2003(m, 42, 5024)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn2003(m, 42, 5248)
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
	Fn1134(m, b+416, b+224, b+208, b+192)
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
	Fn705(m, b+448, b+176)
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
	Fn709(m, b+448, b+160, b+144, b+128)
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
	Fn588(m, b+448, b+112, b+96)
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
	Fn792(m, b+448, b+272)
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
		a3 = *(*int32)(unsafe.Add(a, _consts[17]))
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
	Fn660(m, b+352, b+48, b+32, b+16)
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
func Fn738(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	q = Fn731(m, b+240)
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
	p = *(*int32)(unsafe.Add(a, _consts[17]))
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
	Fn657(m, b+320, b+144, b+128)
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
	Fn750(m, b+320, b+224)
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
	Fn698(m, b+320, b+208, b+192)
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
	Fn657(m, b+320, b+176, b+160)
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
	aP = Fn2108(m, b+48, b+32)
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
	aQ = Fn2108(m, b+16, b)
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
	aN = Fn2095(m, b+112, b+96)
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
	aO = Fn2095(m, b+80, b+64)
	a = m.M
	if aO != 0 {
		goto g
	}
	goto k
P:
	au = float64(0)
	goto Q
}
func Fn818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	q = *(*int32)(unsafe.Add(a, _consts[17]))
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
	H = *(*int32)(unsafe.Add(a, _consts[17]))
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
	K = *(*int32)(unsafe.Add(a, _consts[17]))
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
	Fn1041(m, o, d)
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
	Fn1192(m, b+592, b+400, b+384)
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
	O = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1)+uint32(_consts[19]))))
	y = N * 12
	r = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[20])))
	aJ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[21])))
	if uint32(aJ) <= uint32(r) {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[20]))) = r + O
	aK = *(*int32)(unsafe.Add(a, _consts[22]))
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
	Fn672(m, b+512, b+288, b+272, 132808088)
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
	Fn682(m, b+592, b+256, b+240)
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
	Fn1948(m, l0, b+224, b+208, b+192, b+176)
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
	Fn2003(m, 42, 7424)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn2003(m, 42, 7496)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn2003(m, 42, 7424)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn2003(m, 42, 7336)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn2003(m, 42, 7296)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn2003(m, 42, 7248)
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
		Fn1984(m, c+32, g)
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
	Fn1045(m, n, c)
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
	Fn1192(m, b+592, b+160, b+144)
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
	Fn1948(m, l0, b+48, b+32, b+16, b)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto f
v:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	aF = *(*int32)(unsafe.Add(a, _consts[17]))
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
		Fn1984(m, d+32, h)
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
	Fn1941(m, b+528, b+368, b+352, b+336, b+320, b+304)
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
	aL = Fn2005(m, O, L)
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
	Fn1941(m, b+528, b+128, b+112, b+96, b+80, b+64)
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
func Fn968(m *base.Module) int32 {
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
	l = *(*int32)(unsafe.Add(b, _consts[54]))
	if l != 0 {
		t = l
		goto b
	}
	ai = *(*int32)(unsafe.Add(b, _consts[17]))
	n = int32(*(*uint8)(unsafe.Add(b, _consts[55])))
	o = 7
	p = int32(*(*uint16)(unsafe.Add(b, uint32(n<<1)+uint32(_consts[19]))))
	j = n * 12
	d = *(*int32)(unsafe.Add(b, uint32(j)+uint32(_consts[20])))
	aj = *(*int32)(unsafe.Add(b, uint32(j)+uint32(_consts[21])))
	if uint32(aj) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(j)+uint32(_consts[20]))) = d + p
	ak = *(*int32)(unsafe.Add(b, _consts[22]))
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
	*(*int32)(unsafe.Add(b, _consts[54])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+992)) = base.F64_convert_i32_u(c)
	u = 4657548847445180416
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = u
	v = 4678902462768218112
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
	Fn956(m, a+1072, a+608, a+592, a+576, 10)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	z = 4676538512768499712
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = z
	A = 195
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = A
	e = 4678900263744962560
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
	Fn959(m, a+1072, a+560, a+544, a+528, a+512, 3)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	B = 4676540711791755264
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = B
	C = 195
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = C
	g = 4678900263744962560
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
	Fn959(m, a+1072, a+496, a+480, a+464, a+448, 3)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	D = 4676448352815022080
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = D
	E = 195
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = E
	F = 4678901363256590336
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
	Fn956(m, a+1072, a+432, a+416, a+400, 10)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	H = 4665016730421035008
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = H
	I = 195
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = I
	J = 4678896965210079232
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
	Fn956(m, a+1072, a+384, a+368, a+352, 10)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	L = 4676552806419660800
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = L
	N = 195
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = N
	O = 4678899164233334784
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
	Fn956(m, a+1072, a+336, a+320, a+304, 10)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Q = 4678895865698451456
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
	aR = *(*int64)(unsafe.Add(b, _consts[56]))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aR
	aS = *(*int64)(unsafe.Add(b, _consts[57]))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aS
	Fn956(m, a+1072, a+288, a+272, a+256, as)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	S = 4676557204466171904
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = S
	T = 195
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = T
	U = 4678898064721707008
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
	Fn956(m, a+1072, a+240, a+224, a+208, 10)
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
	Fn956(m, a+1072, a+192, a+176, a+160, 2)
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
	Fn956(m, a+1072, a+144, a+128, a+112, 2)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = 4625196817309499392
	ax = *(*int32)(unsafe.Add(b, _consts[58]))
	if ax != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(b, _consts[58])) = 1
	ac = 4678800208186834944
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = ac
	ad = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ad
	Fn663(m, a+1072, a+96)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = 4644477853214179328
	az = Fn968(m)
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
	Fn725(m, a+1008, a+80, a+64, a+48, 0)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
g:
	af = 6
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = af
	ag = 4678800208186834944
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
	Fn956(m, a+1072, a+32, a+16, a, 10)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(b, _consts[54]))
	t = aD
b:
	m.G0 = a + 1088
	return t
c:
	al = Fn2005(m, p, o)
	b = m.M
	c = al
	goto d
e:
	s = q
	goto f
a:
	return 0
}
func Fn971(m *base.Module) int32 {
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
	h = *(*int32)(unsafe.Add(b, _consts[59]))
	if h != 0 {
		p = h
		goto b
	}
	aj = *(*int32)(unsafe.Add(b, _consts[17]))
	i = int32(*(*uint8)(unsafe.Add(b, _consts[60])))
	j = 7
	k = int32(*(*uint16)(unsafe.Add(b, uint32(i<<1)+uint32(_consts[19]))))
	f = i * 12
	d = *(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[20])))
	ak = *(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[21])))
	if uint32(ak) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[20]))) = d + k
	al = *(*int32)(unsafe.Add(b, _consts[22]))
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
	*(*int32)(unsafe.Add(b, _consts[59])) = c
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
	Fn959(m, a+912, a+576, a+560, a+544, a+528, 3)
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
	Fn956(m, a+912, a+512, a+496, a+480, 10)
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
	Fn956(m, a+912, a+464, a+448, a+432, 10)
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
	Fn956(m, a+912, a+416, a+400, a+384, 10)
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
	Fn956(m, a+912, a+368, a+352, a+336, 10)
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
	Fn956(m, a+912, a+320, a+304, a+288, 10)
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
	Fn956(m, a+912, a+272, a+256, a+240, 10)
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
	Fn956(m, a+912, a+224, a+208, a+192, 10)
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
	Fn956(m, a+912, a+176, a+160, a+144, 10)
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
	aW = *(*int64)(unsafe.Add(b, _consts[61]))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aW
	aX = *(*int64)(unsafe.Add(b, _consts[62]))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aX
	Fn956(m, a+912, a+128, a+112, a+96, 10)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = 4625196817309499392
	ax = *(*int32)(unsafe.Add(b, _consts[63]))
	if ax != 0 {
		goto g
	}
	ay = Fn970(m)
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
	Fn956(m, a+912, a+80, a+64, a+48, 10)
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
	a4 = *(*int64)(unsafe.Add(b, _consts[64]))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = a4
	a5 = *(*int64)(unsafe.Add(b, _consts[65]))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = a5
	Fn956(m, a+912, a+32, a+16, a, 2)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(b, _consts[59]))
	p = aC
b:
	m.G0 = a + 992
	return p
c:
	am = Fn2005(m, k, j)
	b = m.M
	c = am
	goto d
e:
	o = l
	goto f
a:
	return 0
}
func Fn973(m *base.Module) int32 {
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
	aa = *(*int32)(unsafe.Add(b, _consts[66]))
	if aa != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[66])) = 1
	e = 4678803506721718272
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = e
	f = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = f
	Fn663(m, a+1008, a+576)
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
	Fn725(m, a+944, a+560, a+544, a+528, 0)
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
	Fn725(m, a+944, a+512, a+496, a+480, 0)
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
	Fn725(m, a+944, a+464, a+448, a+432, 0)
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
	Fn725(m, a+944, a+416, a+400, a+384, 0)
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
	Fn725(m, a+944, a+368, a+352, a+336, 0)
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
	Fn725(m, a+944, a+320, a+304, a+288, 0)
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
	Fn725(m, a+944, a+272, a+256, a+240, 0)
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
	Fn725(m, a+944, a+224, a+208, a+192, 0)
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
	Fn725(m, a+944, a+176, a+160, a+144, 10)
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
	Fn725(m, a+944, a+128, a+112, a+96, 10)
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
	Fn725(m, a+944, a+80, a+64, a+48, 10)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = 4644477853214179328
	an = Fn974(m)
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
	Fn725(m, a+944, a+32, a+16, a, 0)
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
func Fn1004(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	c = *(*int32)(unsafe.Add(a, _consts[17]))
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
	bE = Fn724(m, b)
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
	bh = *(*int32)(unsafe.Add(a, _consts[25]))
	if bh == bL {
		goto a
	}
	bi = int32(uint32(d) >> 4)
	if uint32(d) < uint32(bh) {
		goto z
	}
	bM = *(*int32)(unsafe.Add(a, _consts[26]))
	bj = int32(uint32(d) >> 5)
	bk = bM + bj&134217472 + bj&224
	ca = *(*int64)(unsafe.Add(a, uint32(bk)))
	cb = *(*int64)(unsafe.Add(a, uint32(bk)+16))
	if ca&(int64(1)<<(uint(base.I64_extend_i32_u(bi))%64))&(cb^-1) == 0 {
		goto A
	}
z:
	bN = *(*int32)(unsafe.Add(a, _consts[27]))
	bO = 1
	*(*uint8)(unsafe.Add(a, uint32(bN+int32(uint32(d)>>9)))) = uint8(bO)
A:
	bP = *(*int32)(unsafe.Add(a, _consts[22]))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bP+bi))))
	if bl == 7 {
		goto a
	}
	if bl == 246 {
		goto a
	}
	bQ = 7
	bR = *(*int32)(unsafe.Add(a, _consts[41]))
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
	O = Fn685(m, af, b+16, N, 14)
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
	Fn657(m, b+96, b+48, b+32)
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
	bZ = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*uint8)(unsafe.Add(a, uint32(bZ+int32(uint32(d)>>4)))) = uint8(bQ)
	goto b
C:
	if d&8191 != 0 {
		goto b
	}
	goto n
B:
	bT = 0
	bU = *(*int32)(unsafe.Add(a, _consts[42]))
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
func Fn1012(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn2003(m, 42, 31176)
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
	Fn1308(m, b+272, b+136, b+120, b+104, b+88)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	bd = 0
	be = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = be + -1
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
	Fn2003(m, 42, 31216)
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
	T = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	U = 32
	V = int32(*(*uint16)(unsafe.Add(a, uint32(T<<1)+uint32(_consts[19]))))
	D = T * 12
	t = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[20])))
	aN = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[21])))
	if uint32(aN) <= uint32(t) {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[20]))) = t + V
	aO = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*uint8)(unsafe.Add(a, uint32(aO+int32(uint32(t)>>4)))) = uint8(U)
	k = t
A:
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = k
	E = 0
	u = *(*int32)(unsafe.Add(a, _consts[17]))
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
	aR = *(*int32)(unsafe.Add(a, _consts[17]))
	v = Fn2081(m, E, 2)
	a = m.M
	w = aR + v
	bS = *(*float64)(unsafe.Add(a, uint32(X)))
	*(*float64)(unsafe.Add(a, uint32(w)+24)) = bS
	av = *(*int64)(unsafe.Add(a, uint32(X)+8))
	*(*uint8)(unsafe.Add(a, uint32(w)+32)) = uint8(av)
	if uint32(base.I32_wrap_i64(av)) < 3 {
		goto B
	}
	Fn2032(m, v)
	a = m.M
B:
	F = 2
	*(*uint8)(unsafe.Add(a, uint32(w)+16)) = uint8(F)
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 0
	Y = 0
	G = Fn2073(m, Y, F)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, _consts[68]))
	aS = Fn2080(m, Z+F, v)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(aS)
	A = 6
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = A
	br = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = br
	Fn2079(m, G, Y, c+16)
	a = m.M
	aT = Fn2080(m, Z+3, v)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(aT)
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = A
	bs = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = bs
	Fn2079(m, G, 1, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(W))) = base.F64_convert_i32_u(G)
	m.G0 = c + 48
	aU = 0
	aa = *(*int32)(unsafe.Add(a, _consts[32]))
	ab = aa + 1
	*(*int32)(unsafe.Add(a, _consts[32])) = ab
	bT = *(*float64)(unsafe.Add(a, uint32(b)+336))
	ac = base.I32_trunc_sat_f64_u(bT)
	aV = *(*int32)(unsafe.Add(a, _consts[33]))
	if aa < aV {
		ag = ab
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = k
	aW = 0
	ad = *(*int32)(unsafe.Add(a, _consts[32]))
	H = *(*int32)(unsafe.Add(a, _consts[33]))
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
	*(*int32)(unsafe.Add(a, _consts[33])) = r
	ae = r
C:
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[34]))
	af = Fn471(m, aY, ae*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[34])) = af
	if af != 0 {
		goto G
	}
	Fn1129(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aP = Fn2005(m, V, U)
	a = m.M
	k = aP
	goto A
l:
	a0 = *(*int32)(unsafe.Add(a, _consts[34]))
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
	aZ = *(*int32)(unsafe.Add(a, _consts[32]))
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
	a5 = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = a5 + -1
	bv = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bv
	bw = *(*int64)(unsafe.Add(a, _consts[37]))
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
	Fn1301(m, b+224, b+184, b+168, b+152)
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
	Fn672(m, b+448, b+56, b+40, 132808088)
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
	Fn682(m, b+416, b+24, b+8)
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
		bg = *(*int32)(unsafe.Add(a, _consts[17]))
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
func Fn1047(m *base.Module, l0 int32, l1 int32) {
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
	c = *(*int32)(unsafe.Add(a, _consts[17]))
	b4 = *(*float64)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(b4))))
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a9
	Fn663(m, b+336, b+240)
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
	Fn1033(m, b+320, b+112, b+96)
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
	Fn698(m, b+304, b+80, b+64)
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
	Fn956(m, b+384, b+48, b+32, b+16, 4)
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
	Fn663(m, b+384, b)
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
	b3 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[69]))) = int32(int64(a5<<(uint(a3)%32)) | int64(b3))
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
	bA = Fn2095(m, b+176, b+160)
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
	ay = *(*int32)(unsafe.Add(a, _consts[17]))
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
	bM = Fn2095(m, b+208, b+192)
	a = m.M
	if bM != 0 {
		l = L
		goto d
	}
N:
	aJ = k + 1
	goto K
g:
	bD = Fn1992(m, n)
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
	bS = Fn2095(m, b+144, b+128)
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
	aU = Fn1189(m, aR, w, g)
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
func Fn1108(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[70])) = bQ
	d = *(*int32)(unsafe.Add(a, _consts[17]))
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
	*(*int32)(unsafe.Add(a, _consts[70])) = aB
	aC = aB
F:
	A = aC + 1
	fn = int32(*(*int8)(unsafe.Add(a, uint32(aA+aC))))
	if fn < 0 {
		aC = A
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[70])) = A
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
	*(*int32)(unsafe.Add(a, _consts[70])) = aE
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
	*(*int32)(unsafe.Add(a, _consts[70])) = aI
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
	*(*int32)(unsafe.Add(a, _consts[70])) = aL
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
	*(*int32)(unsafe.Add(a, _consts[70])) = b4
	c = *(*int32)(unsafe.Add(a, _consts[71]))
	if e < 1 {
		C = c
		goto K
	}
	b5 = 0
	b6 = b5
	b7 = b5
L:
	b8 = 0
	fq = *(*int32)(unsafe.Add(a, _consts[70]))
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
	*(*int32)(unsafe.Add(a, _consts[70])) = aR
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
	*(*int32)(unsafe.Add(a, _consts[70])) = cg
	fs = *(*int32)(unsafe.Add(a, _consts[71]))
	ch = (fs + 1) << 3
	aU = *(*int32)(unsafe.Add(a, _consts[72]))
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
	fu = Fn2005(m, f, 0)
	a = m.M
	B = fu
a:
	ck = 2147483647
	if uint32(B) < uint32(ck) {
		goto U
	}
	aW = ck
V:
	e0 = *(*float64)(unsafe.Add(a, _consts[73]))
	if base.F64_eq(e0, float64(0)) != 0 {
		goto n
	}
	fC = 0
	fD = *(*int32)(unsafe.Add(a, _consts[71]))
	cl = fD << 3
	if cl == fC {
		goto n
	}
	cm = *(*int32)(unsafe.Add(a, _consts[17]))
	base.MemoryCopy(m, cm+aW, cm+base.I32_trunc_sat_f64_u(e0), cl)
n:
	*(*int64)(unsafe.Add(a, _consts[74])) = 195
	fE = 0
	*(*float64)(unsafe.Add(a, _consts[73])) = base.F64_convert_i32_u(aW)
	*(*int32)(unsafe.Add(a, _consts[72])) = f
O:
	fe = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fe
	*(*int64)(unsafe.Add(a, uint32(b))) = fe
	fF = 0
	fG = *(*int32)(unsafe.Add(a, _consts[71]))
	hS = *(*float64)(unsafe.Add(a, _consts[73]))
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
	fI = *(*int32)(unsafe.Add(a, _consts[71]))
	aX = 1
	ct = fI + aX
	*(*int32)(unsafe.Add(a, _consts[71])) = ct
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
	hT = *(*float64)(unsafe.Add(a, _consts[75]))
	if base.F64_ne(hT, float64(0)) != 0 {
		goto Z
	}
	Fn879(m, D)
	a = m.M
Z:
	fK = 0
	aY = *(*int32)(unsafe.Add(a, _consts[71]))
	aZ = *(*int32)(unsafe.Add(a, _consts[76]))
	if aZ < 1 {
		a1 = aY
		goto o
	}
	fL = 0
	cv = *(*int32)(unsafe.Add(a, _consts[17]))
	hU = *(*float64)(unsafe.Add(a, _consts[75]))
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
	Fn873(m, D, 1)
	a = m.M
	fT = 0
	fU = *(*int32)(unsafe.Add(a, _consts[17]))
	fV = *(*int32)(unsafe.Add(a, _consts[71]))
	hW = *(*float64)(unsafe.Add(a, _consts[73]))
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
	fX = *(*int32)(unsafe.Add(a, _consts[71]))
	cM = fX + 1
	*(*int32)(unsafe.Add(a, _consts[71])) = cM
	a1 = cM
o:
	m.G0 = D + 16
	ab = a1 - aY
	fY = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[71]))
	if e < 1 {
		c4 = fY
		goto ah
	}
	fZ = 0
	hX = *(*float64)(unsafe.Add(a, _consts[73]))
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
	f1 = *(*int32)(unsafe.Add(a, _consts[71]))
	cQ = (f1 + 1) << 3
	a5 = *(*int32)(unsafe.Add(a, _consts[72]))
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
	f3 = Fn2005(m, g, 0)
	a = m.M
	G = f3
c:
	cT = 2147483647
	if uint32(G) < uint32(cT) {
		goto aq
	}
	a7 = cT
ar:
	e1 = *(*float64)(unsafe.Add(a, _consts[73]))
	if base.F64_eq(e1, float64(0)) != 0 {
		goto q
	}
	gb = 0
	gc = *(*int32)(unsafe.Add(a, _consts[71]))
	cU = gc << 3
	if cU == gb {
		goto q
	}
	cV = *(*int32)(unsafe.Add(a, _consts[17]))
	base.MemoryCopy(m, cV+a7, cV+base.I32_trunc_sat_f64_u(e1), cU)
q:
	*(*int64)(unsafe.Add(a, _consts[74])) = 195
	gd = 0
	*(*float64)(unsafe.Add(a, _consts[73])) = base.F64_convert_i32_u(a7)
	*(*int32)(unsafe.Add(a, _consts[72])) = g
ak:
	ff = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ff
	*(*int64)(unsafe.Add(a, uint32(b))) = ff
	ge = 0
	gf = *(*int32)(unsafe.Add(a, _consts[71]))
	e2 = *(*float64)(unsafe.Add(a, _consts[73]))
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
	gh = *(*int32)(unsafe.Add(a, _consts[71]))
	c1 = gh + 1
	*(*int32)(unsafe.Add(a, _consts[71])) = c1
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
	gj = *(*int32)(unsafe.Add(a, _consts[71]))
	c5 = (gj + 1) << 3
	ba = *(*int32)(unsafe.Add(a, _consts[72]))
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
	gl = Fn2005(m, h, 0)
	a = m.M
	H = gl
d:
	c8 = 2147483647
	if uint32(H) < uint32(c8) {
		goto aC
	}
	bc = c8
aD:
	e3 = *(*float64)(unsafe.Add(a, _consts[73]))
	if base.F64_eq(e3, float64(0)) != 0 {
		goto s
	}
	gu = 0
	gv = *(*int32)(unsafe.Add(a, _consts[71]))
	c9 = gv << 3
	if c9 == gu {
		goto s
	}
	da = *(*int32)(unsafe.Add(a, _consts[17]))
	base.MemoryCopy(m, da+bc, da+base.I32_trunc_sat_f64_u(e3), c9)
s:
	*(*int64)(unsafe.Add(a, _consts[74])) = 195
	gw = 0
	*(*float64)(unsafe.Add(a, _consts[73])) = base.F64_convert_i32_u(bc)
	*(*int32)(unsafe.Add(a, _consts[72])) = h
aw:
	fg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fg
	*(*int64)(unsafe.Add(a, uint32(b))) = fg
	gx = 0
	gy = *(*int32)(unsafe.Add(a, _consts[71]))
	e4 = *(*float64)(unsafe.Add(a, _consts[73]))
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
	gA = *(*int32)(unsafe.Add(a, _consts[71]))
	df = gA + 1
	*(*int32)(unsafe.Add(a, _consts[71])) = df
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
	gC = *(*int32)(unsafe.Add(a, _consts[71]))
	dj = (gC + 1) << 3
	bf = *(*int32)(unsafe.Add(a, _consts[72]))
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
	gE = Fn2005(m, i, 0)
	a = m.M
	J = gE
e:
	dm = 2147483647
	if uint32(J) < uint32(dm) {
		goto aP
	}
	bh = dm
aQ:
	e6 = *(*float64)(unsafe.Add(a, _consts[73]))
	if base.F64_eq(e6, float64(0)) != 0 {
		goto u
	}
	gM = 0
	gN = *(*int32)(unsafe.Add(a, _consts[71]))
	dn = gN << 3
	if dn == gM {
		goto u
	}
	do = *(*int32)(unsafe.Add(a, _consts[17]))
	base.MemoryCopy(m, do+bh, do+base.I32_trunc_sat_f64_u(e6), dn)
u:
	*(*int64)(unsafe.Add(a, _consts[74])) = 195
	gO = 0
	*(*float64)(unsafe.Add(a, _consts[73])) = base.F64_convert_i32_u(bh)
	*(*int32)(unsafe.Add(a, _consts[72])) = i
aJ:
	fh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fh
	*(*int64)(unsafe.Add(a, uint32(b))) = fh
	gP = 0
	gQ = *(*int32)(unsafe.Add(a, _consts[71]))
	e7 = *(*float64)(unsafe.Add(a, _consts[73]))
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
	gS = *(*int32)(unsafe.Add(a, _consts[71]))
	du = gS + 1
	*(*int32)(unsafe.Add(a, _consts[71])) = du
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
	gU = *(*int32)(unsafe.Add(a, _consts[71]))
	dy = (gU + 1) << 3
	bk = *(*int32)(unsafe.Add(a, _consts[72]))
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
	gW = Fn2005(m, j, 0)
	a = m.M
	K = gW
f:
	dB = 2147483647
	if uint32(K) < uint32(dB) {
		goto a1
	}
	bm = dB
a2:
	e8 = *(*float64)(unsafe.Add(a, _consts[73]))
	if base.F64_eq(e8, float64(0)) != 0 {
		goto w
	}
	g4 = 0
	g5 = *(*int32)(unsafe.Add(a, _consts[71]))
	dC = g5 << 3
	if dC == g4 {
		goto w
	}
	dD = *(*int32)(unsafe.Add(a, _consts[17]))
	base.MemoryCopy(m, dD+bm, dD+base.I32_trunc_sat_f64_u(e8), dC)
w:
	*(*int64)(unsafe.Add(a, _consts[74])) = 195
	g6 = 0
	*(*float64)(unsafe.Add(a, _consts[73])) = base.F64_convert_i32_u(bm)
	*(*int32)(unsafe.Add(a, _consts[72])) = j
aV:
	fi = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fi
	*(*int64)(unsafe.Add(a, uint32(b))) = fi
	g7 = 0
	g8 = *(*int32)(unsafe.Add(a, _consts[71]))
	e9 = *(*float64)(unsafe.Add(a, _consts[73]))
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
	ha = *(*int32)(unsafe.Add(a, _consts[71]))
	dI = ha + 1
	*(*int32)(unsafe.Add(a, _consts[71])) = dI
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
	hw = *(*int32)(unsafe.Add(a, _consts[71]))
	ee = (hw + 1) << 3
	by = *(*int32)(unsafe.Add(a, _consts[72]))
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
	hy = Fn2005(m, n, 0)
	a = m.M
	N = hy
i:
	eh = 2147483647
	if uint32(N) < uint32(eh) {
		goto bi
	}
	bA = eh
bj:
	fc = *(*float64)(unsafe.Add(a, _consts[73]))
	if base.F64_eq(fc, float64(0)) != 0 {
		goto y
	}
	hG = 0
	hH = *(*int32)(unsafe.Add(a, _consts[71]))
	ei = hH << 3
	if ei == hG {
		goto y
	}
	ej = *(*int32)(unsafe.Add(a, _consts[17]))
	base.MemoryCopy(m, ej+bA, ej+base.I32_trunc_sat_f64_u(fc), ei)
y:
	*(*int64)(unsafe.Add(a, _consts[74])) = 195
	hI = 0
	*(*float64)(unsafe.Add(a, _consts[73])) = base.F64_convert_i32_u(bA)
	*(*int32)(unsafe.Add(a, _consts[72])) = n
bc:
	fk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fk
	*(*int64)(unsafe.Add(a, uint32(b))) = fk
	hJ = 0
	hK = *(*int32)(unsafe.Add(a, _consts[71]))
	fd = *(*float64)(unsafe.Add(a, _consts[73]))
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
	hM = *(*int32)(unsafe.Add(a, _consts[71]))
	eo = hM + 1
	*(*int32)(unsafe.Add(a, _consts[71])) = eo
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
	*(*int32)(unsafe.Add(a, _consts[71])) = bB
	if ar < 2 {
		goto bn
	}
	hN = 0
	bC = *(*int32)(unsafe.Add(a, _consts[17]))
	hY = *(*float64)(unsafe.Add(a, _consts[73]))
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
	as = *(*int32)(unsafe.Add(a, _consts[17]))
	hZ = *(*float64)(unsafe.Add(a, _consts[73]))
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
	*(*int32)(unsafe.Add(a, _consts[71])) = bJ
	eZ = bJ - c
Y:
	m.G0 = b + 16
	return eZ
m:
	ft = Fn1992(m, P)
	a = m.M
	ci = ft
	goto R
P:
	P = base.F64_convert_i32_s(aU)
	goto Q
T:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+7)>>3))+uint32(_consts[40]))))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(cj<<1)+uint32(_consts[19]))))
	aV = cj * 12
	o = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[20])))
	fv = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[21])))
	if uint32(fv) <= uint32(o) {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[20]))) = o + Y
	fw = 0
	fx = *(*int32)(unsafe.Add(a, _consts[22]))
	fy = 254
	*(*uint8)(unsafe.Add(a, uint32(fx+int32(uint32(o)>>4)))) = uint8(fy)
	if Y == fw {
		B = o
		goto a
	}
	fz = 0
	fA = *(*int32)(unsafe.Add(a, _consts[17]))
	base.MemoryFill(m, fA+o, fz, Y)
	B = o
	goto a
bA:
	fB = Fn2005(m, Y, 0)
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
	Fn873(m, D, 1)
	a = m.M
	fP = 0
	fQ = *(*int32)(unsafe.Add(a, _consts[71]))
	hV = *(*float64)(unsafe.Add(a, _consts[73]))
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
	fS = *(*int32)(unsafe.Add(a, _consts[71]))
	cG = fS + 1
	*(*int32)(unsafe.Add(a, _consts[71])) = cG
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
	f2 = Fn1992(m, Q)
	a = m.M
	cR = f2
	goto an
al:
	Q = base.F64_convert_i32_s(a5)
	goto am
ap:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+7)>>3))+uint32(_consts[40]))))
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(cS<<1)+uint32(_consts[19]))))
	a6 = cS * 12
	q = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[20])))
	f4 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[21])))
	if uint32(f4) <= uint32(q) {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[20]))) = q + ad
	f5 = 0
	f6 = *(*int32)(unsafe.Add(a, _consts[22]))
	f7 = 254
	*(*uint8)(unsafe.Add(a, uint32(f6+int32(uint32(q)>>4)))) = uint8(f7)
	if ad == f5 {
		G = q
		goto c
	}
	f8 = 0
	f9 = *(*int32)(unsafe.Add(a, _consts[17]))
	base.MemoryFill(m, f9+q, f8, ad)
	G = q
	goto c
bD:
	ga = Fn2005(m, ad, 0)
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
	gk = Fn1992(m, R)
	a = m.M
	c6 = gk
	goto az
ax:
	R = base.F64_convert_i32_s(ba)
	goto ay
aB:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[40]))))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(c7<<1)+uint32(_consts[19]))))
	bb = c7 * 12
	r = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[20])))
	gm = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[21])))
	if uint32(gm) <= uint32(r) {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[20]))) = r + ae
	gn = 0
	gp = *(*int32)(unsafe.Add(a, _consts[22]))
	gq = 254
	*(*uint8)(unsafe.Add(a, uint32(gp+int32(uint32(r)>>4)))) = uint8(gq)
	if ae == gn {
		H = r
		goto d
	}
	gr = 0
	gs = *(*int32)(unsafe.Add(a, _consts[17]))
	base.MemoryFill(m, gs+r, gr, ae)
	H = r
	goto d
bE:
	gt = Fn2005(m, ae, 0)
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
	gD = Fn1992(m, S)
	a = m.M
	dk = gD
	goto aM
aK:
	S = base.F64_convert_i32_s(bf)
	goto aL
aO:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[40]))))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(dl<<1)+uint32(_consts[19]))))
	bg = dl * 12
	s = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[20])))
	gF = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[21])))
	if uint32(gF) <= uint32(s) {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[20]))) = s + ag
	gG = 0
	gH = *(*int32)(unsafe.Add(a, _consts[22]))
	gI = 254
	*(*uint8)(unsafe.Add(a, uint32(gH+int32(uint32(s)>>4)))) = uint8(gI)
	if ag == gG {
		J = s
		goto e
	}
	gJ = 0
	gK = *(*int32)(unsafe.Add(a, _consts[17]))
	base.MemoryFill(m, gK+s, gJ, ag)
	J = s
	goto e
bF:
	gL = Fn2005(m, ag, 0)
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
	gV = Fn1992(m, T)
	a = m.M
	dz = gV
	goto aY
aW:
	T = base.F64_convert_i32_s(bk)
	goto aX
a0:
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+7)>>3))+uint32(_consts[40]))))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(dA<<1)+uint32(_consts[19]))))
	bl = dA * 12
	t = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[20])))
	gX = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[21])))
	if uint32(gX) <= uint32(t) {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[20]))) = t + ah
	gY = 0
	gZ = *(*int32)(unsafe.Add(a, _consts[22]))
	g0 = 254
	*(*uint8)(unsafe.Add(a, uint32(gZ+int32(uint32(t)>>4)))) = uint8(g0)
	if ah == gY {
		K = t
		goto f
	}
	g1 = 0
	g2 = *(*int32)(unsafe.Add(a, _consts[17]))
	base.MemoryFill(m, g2+t, g1, ah)
	K = t
	goto f
bG:
	g3 = Fn2005(m, ah, 0)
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
	hd = *(*int32)(unsafe.Add(a, _consts[71]))
	dS = (hd + 1) << 3
	br = *(*int32)(unsafe.Add(a, _consts[72]))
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
	hf = Fn2005(m, l, 0)
	a = m.M
	L = hf
j:
	dV = 2147483647
	if uint32(L) < uint32(dV) {
		goto bT
	}
	bt = dV
bU:
	fa = *(*float64)(unsafe.Add(a, _consts[73]))
	if base.F64_eq(fa, float64(0)) != 0 {
		goto D
	}
	hn = 0
	ho = *(*int32)(unsafe.Add(a, _consts[71]))
	dW = ho << 3
	if dW == hn {
		goto D
	}
	dX = *(*int32)(unsafe.Add(a, _consts[17]))
	base.MemoryCopy(m, dX+bt, dX+base.I32_trunc_sat_f64_u(fa), dW)
D:
	*(*int64)(unsafe.Add(a, _consts[74])) = 195
	hp = 0
	*(*float64)(unsafe.Add(a, _consts[73])) = base.F64_convert_i32_u(bt)
	*(*int32)(unsafe.Add(a, _consts[72])) = l
bN:
	fj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fj
	*(*int64)(unsafe.Add(a, uint32(b))) = fj
	hq = 0
	hr = *(*int32)(unsafe.Add(a, _consts[71]))
	fb = *(*float64)(unsafe.Add(a, _consts[73]))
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
	ht = *(*int32)(unsafe.Add(a, _consts[71]))
	d2 = ht + 1
	*(*int32)(unsafe.Add(a, _consts[71])) = d2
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
	he = Fn1992(m, U)
	a = m.M
	dT = he
	goto bQ
bO:
	U = base.F64_convert_i32_s(br)
	goto bP
bS:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l+7)>>3))+uint32(_consts[40]))))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(dU<<1)+uint32(_consts[19]))))
	bs = dU * 12
	u = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[20])))
	hg = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[21])))
	if uint32(hg) <= uint32(u) {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[20]))) = u + ak
	hh = 0
	hi = *(*int32)(unsafe.Add(a, _consts[22]))
	hj = 254
	*(*uint8)(unsafe.Add(a, uint32(hi+int32(uint32(u)>>4)))) = uint8(hj)
	if ak == hh {
		L = u
		goto j
	}
	hk = 0
	hl = *(*int32)(unsafe.Add(a, _consts[17]))
	base.MemoryFill(m, hl+u, hk, ak)
	L = u
	goto j
bX:
	hm = Fn2005(m, ak, 0)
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
	hx = Fn1992(m, V)
	a = m.M
	ef = hx
	goto bf
bd:
	V = base.F64_convert_i32_s(by)
	goto be
bh:
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+7)>>3))+uint32(_consts[40]))))
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(eg<<1)+uint32(_consts[19]))))
	bz = eg * 12
	w = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[20])))
	hz = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[21])))
	if uint32(hz) <= uint32(w) {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[20]))) = w + ao
	hA = 0
	hB = *(*int32)(unsafe.Add(a, _consts[22]))
	hC = 254
	*(*uint8)(unsafe.Add(a, uint32(hB+int32(uint32(w)>>4)))) = uint8(hC)
	if ao == hA {
		N = w
		goto i
	}
	hD = 0
	hE = *(*int32)(unsafe.Add(a, _consts[17]))
	base.MemoryFill(m, hE+w, hD, ao)
	N = w
	goto i
bY:
	hF = Fn2005(m, ao, 0)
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
func Fn1129(m *base.Module) {
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1207(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4674778194652430336
	return
}
func Fn1235(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	h = *(*int32)(unsafe.Add(a, _consts[17]))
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
	cx = *(*int32)(unsafe.Add(a, _consts[25]))
	if cx != 0 {
		goto F
	}
	Fn2007(m)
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
	c = *(*int32)(unsafe.Add(a, _consts[17]))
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
	c5 = *(*int32)(unsafe.Add(a, _consts[25]))
	if c5 != 0 {
		goto N
	}
	Fn2007(m)
	a = m.M
	goto l
B:
	dB = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(dB) != 0 {
		goto i
	}
	Fn2003(m, 42, 41552)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn2003(m, 42, 41552)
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
	Fn576(m, b+48, b+32)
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
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aR+13)>>3))+uint32(_consts[40]))))
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(aW<<1)+uint32(_consts[19]))))
	aa = aW * 12
	B = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[20])))
	cH = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[21])))
	if uint32(cH) <= uint32(B) {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[20]))) = B + aX
	cI = *(*int32)(unsafe.Add(a, _consts[22]))
	cJ = 67
	*(*uint8)(unsafe.Add(a, uint32(cI+int32(uint32(B)>>4)))) = uint8(cJ)
	l = B
	goto e
S:
	l = aV
	goto e
T:
	cD = 0
	cE = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(j+16))) = cE
	*(*int32)(unsafe.Add(a, uint32(j))) = u
	dP = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = int64(uint64(dP) >> 20)
	cF = *(*int32)(unsafe.Add(a, _consts[79]))
	cG = Fn1977(m, cF, 33561946, j)
	a = m.M
	Fn1129(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = j + 32
	goto S
U:
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[20]))) = A + aU
	cC = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*uint8)(unsafe.Add(a, uint32(cC+int32(uint32(A)>>4)))) = uint8(aT)
	aV = A
	goto n
F:
	cy = 0
	dL = *(*int64)(unsafe.Add(a, _consts[80]))
	dM = *(*int64)(unsafe.Add(a, _consts[81]))
	bO = dL + dM
	aE = int64(*(*uint32)(unsafe.Add(a, _consts[82])))
	dN = *(*int64)(unsafe.Add(a, _consts[83]))
	if dN < 51 {
		aG = aE
		goto V
	}
	dO = *(*int64)(unsafe.Add(a, _consts[84]))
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
	bT = int64(*(*uint32)(unsafe.Add(a, _consts[77])))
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
	*(*int64)(unsafe.Add(a, _consts[80])) = 0
	Fn2026(m, bO)
	a = m.M
ag:
	if uint32(u) < 8193 {
		goto ah
	}
	cz = Fn2027(m, u, aT)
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
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u+7)>>3))+uint32(_consts[40]))))
	cA = Fn2025(m, Y)
	a = m.M
	if cA == 0 {
		goto T
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(Y<<1)+uint32(_consts[19]))))
	Z = Y * 12
	A = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[20])))
	cB = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[21])))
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
	cL = *(*int32)(unsafe.Add(a, _consts[25]))
	if cL != 0 {
		goto ai
	}
	Fn2007(m)
	a = m.M
	goto o
aj:
	l = a0
	goto e
ak:
	cR = 0
	cS = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(k+16))) = cS
	*(*int32)(unsafe.Add(a, uint32(k))) = v
	dU = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = int64(uint64(dU) >> 20)
	cT = *(*int32)(unsafe.Add(a, _consts[79]))
	cU = Fn1977(m, cT, 33561946, k)
	a = m.M
	Fn1129(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = k + 32
	goto aj
al:
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[20]))) = C + aZ
	cQ = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*uint8)(unsafe.Add(a, uint32(cQ+int32(uint32(C)>>4)))) = uint8(aY)
	a0 = C
	goto p
ai:
	cM = 0
	dQ = *(*int64)(unsafe.Add(a, _consts[80]))
	dR = *(*int64)(unsafe.Add(a, _consts[81]))
	bX = dQ + dR
	aH = int64(*(*uint32)(unsafe.Add(a, _consts[82])))
	dS = *(*int64)(unsafe.Add(a, _consts[83]))
	if dS < 51 {
		aJ = aH
		goto am
	}
	dT = *(*int64)(unsafe.Add(a, _consts[84]))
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
	b2 = int64(*(*uint32)(unsafe.Add(a, _consts[77])))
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
	*(*int64)(unsafe.Add(a, _consts[80])) = 0
	Fn2026(m, bX)
	a = m.M
ax:
	if uint32(v) < 8193 {
		goto ay
	}
	cN = Fn2027(m, v, aY)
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
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(v+7)>>3))+uint32(_consts[40]))))
	cO = Fn2025(m, ab)
	a = m.M
	if cO == 0 {
		goto ak
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(ab<<1)+uint32(_consts[19]))))
	ac = ab * 12
	C = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[20])))
	cP = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[21])))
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
	Fn576(m, b+48, b+16)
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
	Fn750(m, b+48, b)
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
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a8+13)>>3))+uint32(_consts[40]))))
	be = int32(*(*uint16)(unsafe.Add(a, uint32(bd<<1)+uint32(_consts[19]))))
	am = bd * 12
	H = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[20])))
	df = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[21])))
	if uint32(df) <= uint32(H) {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[20]))) = H + be
	dg = *(*int32)(unsafe.Add(a, _consts[22]))
	dh = 67
	*(*uint8)(unsafe.Add(a, uint32(dg+int32(uint32(H)>>4)))) = uint8(dh)
	q = H
	goto h
aR:
	q = bc
	goto h
aS:
	db = 0
	dc = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(o+16))) = dc
	*(*int32)(unsafe.Add(a, uint32(o))) = w
	ea = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = int64(uint64(ea) >> 20)
	dd = *(*int32)(unsafe.Add(a, _consts[79]))
	de = Fn1977(m, dd, 33561946, o)
	a = m.M
	Fn1129(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.G0 = o + 32
	goto aR
aT:
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[20]))) = G + bb
	da = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*uint8)(unsafe.Add(a, uint32(da+int32(uint32(G)>>4)))) = uint8(ba)
	bc = G
	goto w
N:
	c6 = 0
	d6 = *(*int64)(unsafe.Add(a, _consts[80]))
	d7 = *(*int64)(unsafe.Add(a, _consts[81]))
	b8 = d6 + d7
	aK = int64(*(*uint32)(unsafe.Add(a, _consts[82])))
	d8 = *(*int64)(unsafe.Add(a, _consts[83]))
	if d8 < 51 {
		aM = aK
		goto aU
	}
	d9 = *(*int64)(unsafe.Add(a, _consts[84]))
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
	cd = int64(*(*uint32)(unsafe.Add(a, _consts[77])))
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
	*(*int64)(unsafe.Add(a, _consts[80])) = 0
	Fn2026(m, b8)
	a = m.M
a5:
	if uint32(w) < 8193 {
		goto a6
	}
	c7 = Fn2027(m, w, ba)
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
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(w+7)>>3))+uint32(_consts[40]))))
	c8 = Fn2025(m, ak)
	a = m.M
	if c8 == 0 {
		goto aS
	}
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(ak<<1)+uint32(_consts[19]))))
	al = ak * 12
	G = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[20])))
	c9 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[21])))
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
	dj = *(*int32)(unsafe.Add(a, _consts[25]))
	if dj != 0 {
		goto a7
	}
	Fn2007(m)
	a = m.M
	goto x
a8:
	q = bh
	goto h
a9:
	dp = 0
	dq = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(p+16))) = dq
	*(*int32)(unsafe.Add(a, uint32(p))) = x
	ef = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = int64(uint64(ef) >> 20)
	dr = *(*int32)(unsafe.Add(a, _consts[79]))
	ds = Fn1977(m, dr, 33561946, p)
	a = m.M
	Fn1129(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.G0 = p + 32
	goto a8
ba:
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[20]))) = I + bg
	do = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*uint8)(unsafe.Add(a, uint32(do+int32(uint32(I)>>4)))) = uint8(bf)
	bh = I
	goto y
a7:
	dk = 0
	eb = *(*int64)(unsafe.Add(a, _consts[80]))
	ec = *(*int64)(unsafe.Add(a, _consts[81]))
	ch = eb + ec
	aN = int64(*(*uint32)(unsafe.Add(a, _consts[82])))
	ed = *(*int64)(unsafe.Add(a, _consts[83]))
	if ed < 51 {
		aP = aN
		goto bb
	}
	ee = *(*int64)(unsafe.Add(a, _consts[84]))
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
	cm = int64(*(*uint32)(unsafe.Add(a, _consts[77])))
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
	*(*int64)(unsafe.Add(a, _consts[80])) = 0
	Fn2026(m, ch)
	a = m.M
bm:
	if uint32(x) < 8193 {
		goto bn
	}
	dl = Fn2027(m, x, bf)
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
	an = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x+7)>>3))+uint32(_consts[40]))))
	dm = Fn2025(m, an)
	a = m.M
	if dm == 0 {
		goto a9
	}
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(an<<1)+uint32(_consts[19]))))
	ao = an * 12
	I = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[20])))
	dn = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[21])))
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
func Fn1243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	k = *(*int32)(unsafe.Add(a, _consts[17]))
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
	Fn2003(m, 42, 36816)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn2003(m, 42, 36784)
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
	aM = Fn2106(m, b+160, b+144)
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
	Fn657(m, b+256, b+48, b+32)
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
	Fn750(m, b+256, b+128)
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
	aZ = Fn2095(m, b+16, b)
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
	Fn698(m, b+256, b+112, b+96)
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
	Fn657(m, b+256, b+80, b+64)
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
func Fn1244(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	h = *(*int32)(unsafe.Add(a, _consts[17]))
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
	Fn2003(m, 42, 36816)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn2003(m, 42, 36784)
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
	bd = Fn2106(m, b+240, b+224)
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
	Fn657(m, b+336, b+112, b+96)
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
	Fn1942(m, b+336, b+80, b+64, b+48, b+32, b+16, b)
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
	Fn2003(m, 42, 41888)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn2003(m, 42, 41920)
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
	Fn657(m, b+416, b+208, b+192)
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
	Fn698(m, b+400, b+176, b+160)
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
	Fn657(m, b+336, b+144, b+128)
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
func Fn1281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	aG = Fn1275(m, l1)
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
	aM = Fn1275(m, l1)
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
	aR = Fn1275(m, l1)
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
	aW = Fn1275(m, l1)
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
	a2 = Fn1275(m, l1)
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
	Fn2153(m, b+32, s, r, 0, 4610278643543834624)
	a = m.M
	ba = 16
	gf = *(*int64)(unsafe.Add(a, uint32(b)+48))
	gg = *(*int64)(unsafe.Add(a, uint32(b)+56))
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	Fn2153(m, b+ba, gf, gg, d7, d8)
	a = m.M
	gh = *(*int64)(unsafe.Add(a, uint32(b)+16))
	gi = *(*int64)(unsafe.Add(a, uint32(b)+24))
	fG = m.G0
	R = fG - ba
	m.G0 = R
	Fn2155(m, R, gh, gi, l, n)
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
	Fn2153(m, b+80, s, r, 0, 4611123068473966592)
	a = m.M
	co = b + 64
	gn = *(*int64)(unsafe.Add(a, uint32(b)+80))
	gp = *(*int64)(unsafe.Add(a, uint32(b)+88))
	fH = m.G0
	cp = 16
	S = fH - cp
	m.G0 = S
	Fn2155(m, S, gn, gp, l, n)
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
	Fn2170(m, Q, base.I64_extend_i32_u(cm), d3, 112-cn)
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
	bg = Fn1275(m, l1)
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
	eo = Fn1282(m, l1, l5)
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
	Fn2170(m, W, t, 0, cw+49)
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
	*(*int32)(unsafe.Add(a, _consts[85])) = 68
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
	Fn2153(m, b+144, gI, gJ, ez, eA)
	a = m.M
	gK = *(*int64)(unsafe.Add(a, uint32(b)+144))
	gL = *(*int64)(unsafe.Add(a, uint32(b)+152))
	Fn2153(m, b+128, gK, gL, ez, eA)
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
	Fn2170(m, X, u, 0, cB+49)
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
	Fn2155(m, Z, o, g, 0, -4611967493404098560)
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
		D = 33739696
		goto b
	}
	if base.B2i32(G|o|(4611123068473966592|bC) == 0) == 0 {
		goto a0
	}
	D = 33739704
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
	Fn2155(m, aa, o, g, eE, eF)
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
		E = 33739696
		goto c
	}
	if base.B2i32(e|y|(0|bI) == 0) == 0 {
		goto bh
	}
	E = 33739704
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
	Fn2153(m, b+304, bG, bF, g7, g8)
	a = m.M
	dk = b + 272
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	ha = *(*int64)(unsafe.Add(a, uint32(b)+312))
	f3 = m.G0
	dl = 16
	ag = f3 - dl
	m.G0 = ag
	Fn2155(m, ag, g9, ha, bE, bH)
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
	Fn2153(m, b+288, bG, bF, e3, e4)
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
	Fn2155(m, ah, hd, he, hf, hg)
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
	Fn2155(m, ai, hj, hk, bE, bH^int64(-9223372036854775807-1))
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
		F = 33739696
		goto d
	}
	if base.B2i32(f|w|(0|bJ) == 0) == 0 {
		goto bs
	}
	F = 33739704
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
	*(*int32)(unsafe.Add(a, _consts[85])) = 68
bv:
	dw = b + 224
	j = base.I32_wrap_i64(bD)
	f6 = m.G0
	c = f6 - 80
	m.G0 = c
	if j < 16384 {
		goto bw
	}
	Fn2153(m, c+32, w, k, 0, 9222809086901354496)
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
	Fn2153(m, c, ap, aq, 0, base.I64_extend_i32_u(aj+16383)<<48)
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
	Fn2170(m, Y, base.I64_extend_i32_u(cF), ev, 112-cG)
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
	*(*int32)(unsafe.Add(a, _consts[85])) = 68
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
	Fn2153(m, b+192, hx, hy, fg, fh)
	a = m.M
	hz = *(*int64)(unsafe.Add(a, uint32(b)+192))
	hA = *(*int64)(unsafe.Add(a, uint32(b)+200))
	Fn2153(m, b+176, hz, hA, fg, fh)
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
	D = 33739712
	goto b
bG:
	if o^G|(g^A) == 0 {
		goto bH
	}
	cO = 33739720
bI:
	D = cO
	goto b
bF:
	if o^G|(g^A) == 0 {
		goto bJ
	}
	cN = 33739720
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
	D = 33739712
	goto b
bD:
	cL = base.B2i32(uint64(o) < uint64(G))
	goto bE
bL:
	cM = base.B2i32(uint64(G) < uint64(o))
	goto bM
bJ:
	cN = 33739704
	goto bK
bH:
	cO = 33739704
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
	Fn2170(m, ab, base.I64_extend_i32_u(cZ), eL, 112-c0)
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
	Fn2170(m, ad, v, 0, c6+49)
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
	Fn2170(m, ae, base.I64_extend_i32_u(da), eT, 112-db)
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
	E = 33739712
	goto c
b5:
	if y^e|(p^e) == 0 {
		goto b6
	}
	dh = 33739720
b7:
	E = dh
	goto c
b4:
	if y^e|(p^e) == 0 {
		goto b8
	}
	dg = 33739720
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
	E = 33739712
	goto c
b2:
	de = base.B2i32(uint64(y) < uint64(e))
	goto b3
ca:
	df = base.B2i32(uint64(e) < uint64(y))
	goto cb
b8:
	dg = 33739704
	goto b9
b6:
	dh = 33739704
	goto b7
bi:
	di = 1
	goto bj
bk:
	dj = base.I32_clz(bn) ^ 31
	Fn2170(m, af, base.I64_extend_i32_u(bn), 0, 112-dj)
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
	F = 33739712
	goto d
cg:
	if w^f|(k^f) == 0 {
		goto ch
	}
	du = 33739720
ci:
	F = du
	goto d
cf:
	if w^f|(k^f) == 0 {
		goto cj
	}
	dt = 33739720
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
	F = 33739712
	goto d
cd:
	dr = base.B2i32(uint64(w) < uint64(f))
	goto ce
cl:
	ds = base.B2i32(uint64(f) < uint64(w))
	goto cm
cj:
	dt = 33739704
	goto ck
ch:
	du = 33739704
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
	Fn2153(m, c+64, w, k, 0, 32088147345014784)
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
	Fn2153(m, c+16, e8, e7, 0, 9222809086901354496)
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
	Fn2153(m, c+48, fa, e9, 0, 32088147345014784)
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
	Fn2170(m, ak, base.I64_extend_i32_u(dE), fc, 112-dF)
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
func Fn1339(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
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
	*(*int32)(unsafe.Add(a, _consts[86])) = 8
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
	Z = Fn1983(m, 2, 32)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, _consts[17]))
	J = Z + cO
	*(*uint8)(unsafe.Add(a, uint32(J)+32)) = uint8(av)
	bO = 0
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = bO
	bP = -2251799813685248
	*(*int64)(unsafe.Add(a, uint32(J))) = bP
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = bO
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = bP
	cP = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*uint8)(unsafe.Add(a, uint32(Z+cP)+33)) = uint8(av)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 32
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(Z)
	cQ = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*uint8)(unsafe.Add(a, uint32(Z+cQ)+34)) = uint8(av)
	cR = 0
	K = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = K + 1
	cS = *(*int32)(unsafe.Add(a, _consts[33]))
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
	bt = *(*int32)(unsafe.Add(a, _consts[32]))
	aw = *(*int32)(unsafe.Add(a, _consts[33]))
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
	*(*int32)(unsafe.Add(a, _consts[33])) = L
	bu = L
D:
	cU = 0
	cV = *(*int32)(unsafe.Add(a, _consts[34]))
	bv = Fn471(m, cV, bu*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[34])) = bv
	if bv != 0 {
		goto l
	}
	Fn1129(m)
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
	Fn2006(m, 33561643)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	co = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = z
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = F
	cp = *(*int32)(unsafe.Add(a, uint32(f)+112))
	*(*int32)(unsafe.Add(a, _consts[87])) = cp
	dL = *(*int64)(unsafe.Add(a, _consts[88]))
	dM = *(*int64)(unsafe.Add(a, uint32(f)+96))
	*(*int64)(unsafe.Add(a, _consts[88])) = dM
	*(*int64)(unsafe.Add(a, uint32(f)+80)) = dL
	dN = *(*int64)(unsafe.Add(a, _consts[89]))
	dO = *(*int64)(unsafe.Add(a, uint32(f)+104))
	*(*int64)(unsafe.Add(a, _consts[89])) = dO
	*(*int64)(unsafe.Add(a, uint32(f)+88)) = dN
	cq = *(*int32)(unsafe.Add(a, uint32(f)+156))
	*(*int32)(unsafe.Add(a, _consts[90])) = cq
	H = *(*int32)(unsafe.Add(a, uint32(f)+116))
	if H == co {
		goto g
	}
	cr = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[25]))
	if a8 == cr {
		goto g
	}
	if uint32(H) < uint32(a8) {
		goto N
	}
	cs = *(*int32)(unsafe.Add(a, _consts[26]))
	a9 = int32(uint32(H) >> 5)
	ba = cs + a9&134217472 + a9&224
	dP = *(*int64)(unsafe.Add(a, uint32(ba)))
	dQ = *(*int64)(unsafe.Add(a, uint32(ba)+16))
	if dP&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(H)>>4)))%64))&(dQ^-1) == 0 {
		goto g
	}
N:
	ct = *(*int32)(unsafe.Add(a, _consts[27]))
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
	dR = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dR
	dS = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dS
	Fn2001(m, b+184)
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
	Fn2006(m, 33561643)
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
	bR = Fn2005(m, aF, g)
	a = m.M
	n = bR
f:
	if n < 1 {
		goto c
	}
	bY = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[25]))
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
	b9 = *(*int32)(unsafe.Add(a, _consts[17]))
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
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aE+175)>>3))+uint32(_consts[40]))))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(aG<<1)+uint32(_consts[19]))))
	af = aG * 12
	u = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[20])))
	bS = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[21])))
	if uint32(bS) <= uint32(u) {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[20]))) = u + P
	bT = 0
	bU = *(*int32)(unsafe.Add(a, _consts[22]))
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
	bW = *(*int32)(unsafe.Add(a, _consts[17]))
	base.MemoryFill(m, bW+u, bV, P)
	n = u
	goto f
W:
	bX = Fn2005(m, P, g)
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
	b8 = *(*int32)(unsafe.Add(a, _consts[22]))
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
	C = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = C + 1
	cc = *(*int32)(unsafe.Add(a, _consts[33]))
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
	aW = *(*int32)(unsafe.Add(a, _consts[32]))
	al = *(*int32)(unsafe.Add(a, _consts[33]))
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
	*(*int32)(unsafe.Add(a, _consts[33])) = D
	aX = D
ae:
	ce = 0
	cf = *(*int32)(unsafe.Add(a, _consts[34]))
	aY = Fn471(m, cf, aX*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[34])) = aY
	if aY != 0 {
		goto q
	}
	Fn1129(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cg = *(*int32)(unsafe.Add(a, _consts[34]))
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
	*(*int32)(unsafe.Add(a, _consts[32])) = z
	a6 = E
	a7 = F
	goto n
b:
	cm = Fn2122(m, f)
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
	a3 = *(*int32)(unsafe.Add(a, _consts[25]))
	if a3 == ci {
		goto b
	}
	if uint32(G) < uint32(a3) {
		goto ak
	}
	cj = *(*int32)(unsafe.Add(a, _consts[26]))
	a4 = int32(uint32(G) >> 5)
	a5 = cj + a4&134217472 + a4&224
	dJ = *(*int64)(unsafe.Add(a, uint32(a5)))
	dK = *(*int64)(unsafe.Add(a, uint32(a5)+16))
	if dJ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(G)>>4)))%64))&(dK^-1) == 0 {
		goto b
	}
ak:
	ck = *(*int32)(unsafe.Add(a, _consts[27]))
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
	cw = Fn2005(m, bc, ao)
	a = m.M
	s = cw
r:
	if s < 1 {
		goto d
	}
	cB = 0
	cC = *(*int32)(unsafe.Add(a, _consts[25]))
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
	cM = *(*int32)(unsafe.Add(a, _consts[17]))
	V = cM + s
	*(*int32)(unsafe.Add(a, uint32(V)+116)) = s
	cN = *(*int32)(unsafe.Add(a, uint32(V)+116))
	bg = B
	d = V
	I = V
	bh = cN
	goto z
al:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bb+175)>>3))+uint32(_consts[40]))))
	be = int32(*(*uint16)(unsafe.Add(a, uint32(bd<<1)+uint32(_consts[19]))))
	ap = bd * 12
	U = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[20])))
	cx = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[21])))
	if !(uint32(cx) <= uint32(U)) {
		*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[20]))) = U + be
		cy = 0
		cz = *(*int32)(unsafe.Add(a, _consts[22]))
		*(*uint8)(unsafe.Add(a, uint32(cz+int32(uint32(U)>>4)))) = uint8(cy)
		s = U
		goto r
	}
	cA = Fn2005(m, be, ao)
	a = m.M
	s = cA
	goto r
s:
	cL = *(*int32)(unsafe.Add(a, _consts[22]))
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
	cW = *(*int32)(unsafe.Add(a, _consts[34]))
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
	*(*int32)(unsafe.Add(a, _consts[32])) = t
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = k
	da = *(*int32)(unsafe.Add(a, uint32(e)+112))
	*(*int32)(unsafe.Add(a, _consts[87])) = da
	em = *(*int64)(unsafe.Add(a, _consts[88]))
	en = *(*int64)(unsafe.Add(a, uint32(e)+96))
	*(*int64)(unsafe.Add(a, _consts[88])) = en
	*(*int64)(unsafe.Add(a, uint32(e)+80)) = em
	eo = *(*int64)(unsafe.Add(a, _consts[89]))
	ep = *(*int64)(unsafe.Add(a, uint32(e)+104))
	*(*int64)(unsafe.Add(a, _consts[89])) = ep
	*(*int64)(unsafe.Add(a, uint32(e)+88)) = eo
	db = *(*int32)(unsafe.Add(a, uint32(e)+156))
	*(*int32)(unsafe.Add(a, _consts[90])) = db
	O = *(*int32)(unsafe.Add(a, uint32(e)+116))
	if O == c9 {
		goto h
	}
	dc = 0
	bH = *(*int32)(unsafe.Add(a, _consts[25]))
	if bH == dc {
		goto h
	}
	if uint32(O) < uint32(bH) {
		goto aq
	}
	dd = *(*int32)(unsafe.Add(a, _consts[26]))
	bI = int32(uint32(O) >> 5)
	bJ = dd + bI&134217472 + bI&224
	eq = *(*int64)(unsafe.Add(a, uint32(bJ)))
	er = *(*int64)(unsafe.Add(a, uint32(bJ)+16))
	if eq&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(O)>>4)))%64))&(er^-1) == 0 {
		goto h
	}
aq:
	de = *(*int32)(unsafe.Add(a, _consts[27]))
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
	eu = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eu
	ev = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ev
	Fn893(m, b+256, b+104, b+88)
	a = m.M
	goto e
ar:
	c3 = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = t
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
	Fn816(m, b+272, b+56, b+40)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		ay = by
		goto m
	}
	goto e
a:
	c2 = Fn2122(m, e)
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
	bB = *(*int32)(unsafe.Add(a, _consts[25]))
	if bB == cY {
		goto a
	}
	if uint32(N) < uint32(bB) {
		goto at
	}
	cZ = *(*int32)(unsafe.Add(a, _consts[26]))
	bC = int32(uint32(N) >> 5)
	bD = cZ + bC&134217472 + bC&224
	ec = *(*int64)(unsafe.Add(a, uint32(bD)))
	ed = *(*int64)(unsafe.Add(a, uint32(bD)+16))
	if ec&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(N)>>4)))%64))&(ed^-1) == 0 {
		goto a
	}
at:
	c0 = *(*int32)(unsafe.Add(a, _consts[27]))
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
	Fn2117(m, b+24, aa, b+8)
	a = m.M
	goto e
au:
	c6 = *(*int32)(unsafe.Add(a, uint32(e)+128))
	bE = 0
	A = Fn2119(m, 247, c6, bE)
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
