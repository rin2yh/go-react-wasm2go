package p250

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p249"
	"unsafe"
)

func Fn1058(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ae, b, af, ag, x, d, k, ah, l, q, ai, y, z, A, aj, ak int32
	var B, n, C, D, r, E, i, F, s, al, am, G, an, ao, o, t int32
	var ap, H, I, J, aq, K, L, f, N, u, ar, as, at, O, au, av int32
	var aw, ax, ay, az, aA, aB, P, Q int32
	var c, aC, aD, aE, aF, R, S, aG, g, aH, v, T, aI, aJ, j, aK int64
	var aL, aM, U, aN, h, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int64
	var aZ, a0, a1, a2, a3, V, W, a4, X, a5, a6, a7, a8, a9, ba, bb int64
	var bc, bd, Y, Z, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, aa, bo int64
	var bp int64
	var bq, br, bs, bt, bu, ab, bv, e, bw, bx, w, ac, ad, p float64
	ae = m.G0
	b = ae - 2512
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(af-(b+464)) < 131073 {
		goto i
	}
	Fn8678(m, b+464)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
i:
	c = 0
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
	x = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	bq = *(*float64)(unsafe.Add(a, uint32(l1)))
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aC == 7 {
		goto p
	}
	k = x
q:
	if k == 0 {
		l = x
		goto r
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(d+k)+6)))
	l = ah
r:
	if l == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(d+l<<2&28)+uint32(_consts[2])))
	if int32(uint32(q)>>16) != l {
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d+k)+12))
	y = d + ai
	z = q & 65535
	A = z << 3
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aD
	br = *(*float64)(unsafe.Add(a, uint32(y+A+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = br
s:
	R = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = R
	Fn9551(m, b+336, b+256)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	bs = *(*float64)(unsafe.Add(a, uint32(b)+336))
	B = base.I32_trunc_sat_f64_u(bs)
	n = d + B
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	if C < 1 {
		goto k
	}
	D = 0
	bt = *(*float64)(unsafe.Add(a, uint32(l1)))
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aG == 7 {
		goto t
	}
	r = D
u:
	E = d + r
	i = D
	F = C
	s = d
v:
	if uint32(F) <= uint32(i) {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(al) <= uint32(i) {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(n)+4))
	g = *(*int64)(unsafe.Add(a, uint32(s+am)))
	if g == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(g) {
		goto w
	}
	j = 1
	e = base.F64_reinterpret_i64(g)
l:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = e
	if r != 0 {
		goto x
	}
	o = 0
y:
	if o == 0 {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(d+4062984+o<<2&28)))
	if int32(uint32(t)>>16) != o {
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, uint32(E)+12))
	H = d + ap
	I = t & 65535
	J = I << 3
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aK
	bw = *(*float64)(unsafe.Add(a, uint32(H+J+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = bw
z:
	U = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = U
	aN = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aN
	K = base.I32_wrap_i64(U)
	if K != 72 {
		goto A
	}
	if j != 1 {
		goto c
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto n
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto n
	}
	f = base.I32_trunc_sat_f64_u(e)
B:
	if 2147483646 < uint32(f) {
		goto o
	}
	if base.F64_ne(e, base.F64_convert_i32_u(f)) != 0 {
		goto o
	}
	bx = *(*float64)(unsafe.Add(a, uint32(b)+400))
	N = base.I32_trunc_sat_f64_u(bx)
	u = d + N
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(ar) <= uint32(f) {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(as) <= uint32(f) {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(u)+4))
	h = *(*int64)(unsafe.Add(a, uint32(d+at+f<<3)))
	if h == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(h) {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = h
e:
	W = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = W
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a4
	if base.I32_wrap_i64(W) != 0 {
		goto D
	}
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(N)
	X = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = X
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a5
	Fn9424(m, b+368, b+112, f)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
D:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a7
f:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bd
	Fn10157(m, b+336, b+96, 430168, 4063056)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = Y
	be = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bf
	Fn10157(m, b+352, b+80, 183536, 4063128)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	bk = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bi
	Fn9876(m, b+288, b+64, b+48, b+32, b+16)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if 1 < uint64(aa+-1) {
		goto E
	}
	w = float64(0)
	ac = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if base.F64_gt(ac, w)|base.F64_lt(ac, w) == 1 {
		goto g
	}
	p = w
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = p
	m.G0 = b + 2512
	return
a:
	return
p:
	k = base.I32_trunc_sat_f64_u(bq)
	goto q
j:
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aF
	Fn9162(m, b+336, b+272, 430656, 4062912)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto s
k:
	p = float64(1)
	goto h
t:
	r = base.I32_trunc_sat_f64_u(bt)
	goto u
b:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(B)
	T = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = T
	aI = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aI
	Fn9424(m, b+336, b+240, i)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+344))
	bv = *(*float64)(unsafe.Add(a, uint32(b)+336))
	j = aJ
	e = bv
	goto l
w:
	if g&4398046511104 == 0 {
		goto F
	}
	G = b + 336
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(G))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
	aH = *(*int64)(unsafe.Add(a, uint32(b)+344))
	bu = *(*float64)(unsafe.Add(a, uint32(b)+336))
	v = aH
	ab = bu
G:
	if base.I32_wrap_i64(v) != 0 {
		j = v
		e = ab
		goto l
	}
	goto b
F:
	v = int64(uint64(g)>>43) & 255
	ab = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto G
x:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(E)+6)))
	o = ao
	goto y
m:
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aM
	Fn9162(m, b+336, b+224, 430656, 4062984)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto z
d:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = V
	goto e
c:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a1
	Fn9878(m, b+336, b+176, b+160)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a3
	goto f
A:
	if K&-129 != 67 {
		goto c
	}
	if j != 1 {
		goto c
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aV
	Fn9060(m, b+336, b+208, b+192)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aX
	goto f
n:
	if base.F64_gt(e, float64(0)) != 0 {
		goto H
	}
	L = 0
I:
	f = L
	goto B
H:
	L = -1
	goto I
o:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aR
	Fn9878(m, b+384, b+144, b+128)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto f
C:
	if h&4398046511104 != 0 {
		O = b + 336
		*(*int64)(unsafe.Add(a, uint32(O)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(O))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto e
g:
	P = i + 1
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if P < Q {
		i = P
		F = Q
		s = s + 8
		goto v
	}
	goto k
E:
	ad = float64(0)
	if aa == 0 {
		p = ad
		goto h
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = bp
	aB = Fn10003(m, b)
	a = m.M
	if aB == 0 {
		p = ad
		goto h
	}
	goto g
	goto g
}
func Fn1177(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var I, b, J, K, f, o, L, N, O, P, Q, R, i, c, S, p int32
	var T, U, V, W, X, Y, Z, aa, ab, ac, q, e, ad, r, ae, af int32
	var ag int32
	var d, ah, ai, g, h, aj, ak, al, j, k, am, an, s, ao, ap, aq int64
	var ar, t, as, at, au, av, aw, ax, u, v, w, ay, az, x, aA, aB int64
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, y, z, A, B int64
	var aO, aP, aQ, aR, C, aS, aT, D, E, F, aU, aV, aW, aX, G, aY int64
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, H int64
	var a9, l, n, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk float64
	I = m.G0
	b = I - 2736
	m.G0 = b
	if 33030144 <= uint32(b+688) {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(J-(b+688)) < 131073 {
		goto c
	}
	Fn8678(m, b+688)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	o = f + l1
	L = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[3]))))
	if L != 2 {
		goto b
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(o)+uint32(_consts[4])))
	if base.I32_trunc_sat_f64_u(a9) != 1 {
		goto b
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ai
	Fn10157(m, b+656, b+384, 222304, 5464032)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if g == 0 {
		goto e
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+656))
	if g != 7 {
		h = g
		n = l
		goto d
	}
	if base.I32_trunc_sat_f64_u(l) != 0 {
		h = g
		n = l
		goto d
	}
e:
	h = 195
	n = float64(306976)
d:
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = h
	aj = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aj
	ak = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ak
	al = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = al
	Fn10157(m, b+624, b+368, 712240, 5464104)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	Fn10157(m, b+576, b+352, 713800, 5464176)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = am
	ba = *(*float64)(unsafe.Add(a, uint32(b)+576))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = ba
	an = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = an
	s = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = s
	if s&4294967167 != 67 {
		goto f
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ap
g:
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = 4694365444545445888
	as = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = as
	bb = *(*float64)(unsafe.Add(a, uint32(b)+576))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = 0
	Fn10143(m, b+592, 3, b+512)
	a = m.M
	at = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if at&4294967167 != 67 {
		goto h
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = av
i:
	u = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = v
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = 4694377607892828160
	i = 3
	Fn10143(m, b+496, i, b+448)
	a = m.M
	bc = *(*float64)(unsafe.Add(a, uint32(b)+496))
	ay = *(*int64)(unsafe.Add(a, uint32(b)+504))
	Fn9120(m, b+560, i)
	a = m.M
	bd = *(*float64)(unsafe.Add(a, uint32(b)+560))
	c = f + base.I32_trunc_sat_f64_u(bd)
	be = *(*float64)(unsafe.Add(a, uint32(b)+592))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = be
	az = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(ay)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(az)
	S = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = bc
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 4694378844843409408
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(i)
	p = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[7])))
	if p != 0 {
		goto j
	}
	T = Fn10115(m, 713840)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(T)
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = x
	aA = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aC
	Fn9394(m, b+496, b+304, 2472288, b+288)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
k:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aK
	Fn9876(m, b+496, b+272, b+256, b+240, b+224)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+504))
	bf = *(*float64)(unsafe.Add(a, uint32(b)+496))
	aM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aN
	Fn10157(m, b+496, b+208, 455032, 5464248)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = z
	A = 4693340837147312128
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = A
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = y
	Fn8774(m, b+496, b+192, b+176)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	bg = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.F64_eq(bg, float64(0)) != 0 {
		goto b
	}
	aO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aP
	Fn10157(m, b+640, b+160, 455032, 5464320)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aR
	Fn10157(m, b+496, b+144, 592976, 5464392)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if C == 0 {
		goto b
	}
	if C != 7 {
		goto l
	}
	bh = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.I32_trunc_sat_f64_u(bh) == 0 {
		goto b
	}
l:
	aS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aT
	Fn10157(m, b+496, b+128, 455032, 5464464)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	Fn10157(m, b+496, b+112, 592976, 5464536)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	bi = *(*float64)(unsafe.Add(a, uint32(b)+496))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = bi
	F = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	aU = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aU
	Fn10157(m, b+496, b+96, 686680, 5464608)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aV
	bj = *(*float64)(unsafe.Add(a, uint32(b)+496))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bj
	q = 2
	Fn9120(m, b+496, q)
	a = m.M
	aW = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aX
	bk = *(*float64)(unsafe.Add(a, uint32(b)+592))
	e = f + base.I32_trunc_sat_f64_u(bk)
	ad = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(aL)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = bf
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4694379394599223296
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(q)
	r = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[8])))
	if r != 0 {
		goto m
	}
	ae = Fn10115(m, 713912)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(ae)
	G = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	aY = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a0
	Fn9394(m, b+496, b+80, 2472360, b+64)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
n:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b))) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a8
	Fn9876(m, b+496, b+48, b+32, b+16, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	m.G0 = b + 2736
	return
a:
	return
f:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ar
	Fn9072(m, b+576, b+336)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto g
h:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ax
	Fn9072(m, b+496, b+320)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto i
j:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto k
m:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(r)
	goto n
}
func Fn1775(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ao, b, ap, aq, ar, as, z, c, d, at, l, r, au, A, B, C int32
	var D, av, aw, ax, n, s, ay, E, F, G, H, az, aA, aB, o, t int32
	var aC, I, J, K, L, aD, aE, aF, p, u, aG, N, O, P, Q, aH int32
	var R, j, aI, q, v, aJ, S, T, U, V, aK, aL, aM int32
	var W, X, aN, aO, Y, Z, e, aa, f, ab, aP, aQ, aR, aS, ac, ad int64
	var g, ae, w, aT, aU, aV, aW, aX, af, ag, h, ah, x, aY, aZ, a0 int64
	var a1, a2, ai, aj, i, ak, y, a3, a4, a5, a6, a7, a8, al, a9, ba int64
	var bb, bc, bd, be int64
	var am, an, k, bf, bg, bh, bi, bj, bk float64
	ao = m.G0
	b = ao - 2656
	m.G0 = b
	if 33030144 <= uint32(b+576) {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ap-(b+576)) < 131073 {
		goto c
	}
	Fn8678(m, b+576)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
c:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(X+-1) {
		goto o
	}
	am = *(*float64)(unsafe.Add(a, uint32(l1)))
	an = float64(0)
	if base.F64_gt(am, an)|base.F64_lt(am, an) == 1 {
		goto d
	}
e:
	Fn10017(m, 42, 889584)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	Y = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = Y
	Z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = Z
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e
	aa = 7
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e
	k = *(*float64)(unsafe.Add(a, uint32(l2)))
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	Fn9121(m, b+560, b+336, b+320, b+304)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if base.I32_wrap_i64(f) == 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = k
	z = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	if f == 7 {
		goto q
	}
	d = z
r:
	if d == 0 {
		l = z
		goto s
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	l = at
s:
	if l == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[9])))
	if int32(uint32(r)>>16) != l {
		goto f
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+568))
	au = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	A = c + au
	B = r & 65535
	C = 3
	D = B << (uint(C) % 32)
	bf = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(A+D+r&65528)+8)) = bf
	*(*uint8)(unsafe.Add(a, uint32(A+B+D&524224))) = uint8(ab)
	if uint32(base.I32_wrap_i64(ab)) < uint32(C) {
		goto g
	}
	Fn10056(m, d)
	a = m.M
g:
	ac = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ac
	ad = 6
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ad
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = g
	ae = 7
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g
	Fn9121(m, b+2640, b+256, b+240, b+224)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = w
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = k
	if d != 0 {
		goto t
	}
	n = 0
u:
	if n == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[10])))
	if int32(uint32(s)>>16) != n {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	E = c + ay
	F = s & 65535
	G = 3
	H = F << (uint(G) % 32)
	bg = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(E+H+s&65528)+8)) = bg
	*(*uint8)(unsafe.Add(a, uint32(E+F+H&524224))) = uint8(w)
	if uint32(base.I32_wrap_i64(w)) < uint32(G) {
		goto i
	}
	Fn10056(m, d)
	a = m.M
i:
	af = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = af
	ag = 6
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ag
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = h
	ah = 7
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	Fn9121(m, b+2640, b+176, b+160, b+144)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = x
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = k
	if d != 0 {
		goto v
	}
	o = 0
w:
	if o == 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[11])))
	if int32(uint32(t)>>16) != o {
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	I = c + aC
	J = t & 65535
	K = 3
	L = J << (uint(K) % 32)
	bh = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(I+L+t&65528)+8)) = bh
	*(*uint8)(unsafe.Add(a, uint32(I+J+L&524224))) = uint8(x)
	if uint32(base.I32_wrap_i64(x)) < uint32(K) {
		goto k
	}
	Fn10056(m, d)
	a = m.M
k:
	ai = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ai
	aj = 6
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aj
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = i
	ak = 7
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	Fn8869(m, b+2640, b+96, b+80, b+64)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = y
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = k
	if d != 0 {
		goto x
	}
	p = 0
y:
	if p == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[12])))
	if int32(uint32(u)>>16) != p {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	N = c + aG
	O = u & 65535
	P = 3
	Q = O << (uint(P) % 32)
	bi = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(N+Q+u&65528)+8)) = bi
	*(*uint8)(unsafe.Add(a, uint32(N+O+Q&524224))) = uint8(y)
	if uint32(base.I32_wrap_i64(y)) < uint32(P) {
		goto m
	}
	Fn10056(m, d)
	a = m.M
m:
	R = 0
	bj = *(*float64)(unsafe.Add(a, uint32(l2)))
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a8 == 7 {
		goto z
	}
	j = R
A:
	if j == 0 {
		q = R
		goto B
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	q = aI
B:
	if q == 0 {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[13])))
	if int32(uint32(v)>>16) != q {
		goto n
	}
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	S = c + aJ
	T = v & 65535
	U = 3
	V = T << (uint(U) % 32)
	bk = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(S+V+v&65528)+8)) = bk
	*(*uint8)(unsafe.Add(a, uint32(S+T+V&524224))) = uint8(al)
	if uint32(base.I32_wrap_i64(al)) < uint32(U) {
		goto b
	}
	Fn10056(m, j)
	a = m.M
b:
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = be
	m.G0 = b + 2656
	return
o:
	if X == 0 {
		goto e
	}
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aO
	ar = Fn10003(m, b+352)
	a = m.M
	if ar == 0 {
		goto e
	}
	goto d
p:
	Fn10017(m, 42, 96824)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	d = base.I32_trunc_sat_f64_u(k)
	goto r
f:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aS
	Fn9166(m, b+2640, b+288, 726720, b+272, 6065664, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto g
t:
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	n = ax
	goto u
h:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aX
	Fn9166(m, b+2640, b+208, 592120, b+192, 6065736, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto i
v:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	o = aB
	goto w
j:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a2
	Fn9166(m, b+2640, b+128, 455248, b+112, 6065808, 1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto k
x:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	p = aF
	goto y
l:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a7
	Fn9166(m, b+2640, b+48, 692784, b+32, 6065880, 1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto m
z:
	j = base.I32_trunc_sat_f64_u(bj)
	goto A
n:
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bc
	Fn9166(m, b+2640, b+16, 316048, b, 6065952, 1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1790(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var R, b, S, T, U, V, e, d, W, X, Y, Z, f, n, aa, o int32
	var ab, ac, ad, ae, af, ag, g, ah, p, ai, aj, ak, al, am, an, ao int32
	var c, q, ap, aq, r, ar, as, s, at, h, au, av, aw, ax, t, ay int64
	var az, i, u, aA, aB, aC, v, aD, aE, aF, w, aG, aH, aI, j, aJ int64
	var aK, aL, aM, aN, aO, x, aP, aQ, y, z, aR, aS, aT, aU, aV, A int64
	var aW, aX, aY, k, aZ, a0, a1, a2, a3, a4, B, a5, a6, C, D, a7 int64
	var a8, E, F, a9, ba, G, H, bb, bc int64
	var bd, l, be, I, J, bf, K, L, bg, bh, N, O, bi, bj, P, Q float64
	R = m.G0
	b = R - 2896
	m.G0 = b
	if 33030144 <= uint32(b+848) {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(S-(b+848)) < 131073 {
		goto e
	}
	Fn8678(m, b+848)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if q == c {
		goto f
	}
	if q != 7 {
		goto k
	}
	bd = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(bd) == 0 {
		goto f
	}
k:
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aq
	Fn10157(m, b+816, b+496, 214592, 3682104)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = r
	l = *(*float64)(unsafe.Add(a, uint32(b)+816))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = l
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = as
	Fn10157(m, b+800, b+480, 317016, 3682176)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	d = e + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(d)+128)))
	at = *(*int64)(unsafe.Add(a, uint32(b)+800))
	be = *(*float64)(unsafe.Add(a, uint32(d)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = be
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = h
	au = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = at
	av = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = s
	ax = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ax
	Fn9870(m, b+736, b+464, b+448, b+432)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if 1 < uint64(t+-1) {
		goto l
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+736))
	J = float64(0)
	if base.F64_gt(I, J)|base.F64_lt(I, J) == 1 {
		goto g
	}
h:
	ao = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ao == 0 {
		goto m
	}
	G = 2
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = G
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	bb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bc
	Fn10004(m, l0, b+16, b)
	a = m.M
b:
	m.G0 = b + 2896
	return
a:
	return
c:
	an = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if an == 0 {
		goto n
	}
	E = 2
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = E
	F = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ba
	Fn10004(m, l0, b+48, b+32)
	a = m.M
	goto b
d:
	aT = int64(*(*uint8)(unsafe.Add(a, uint32(d)+176)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aT
	bi = *(*float64)(unsafe.Add(a, uint32(d)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = bi
	Fn9120(m, b+656, 2)
	a = m.M
	aU = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aV
	bj = *(*float64)(unsafe.Add(a, uint32(b)+752))
	g = e + base.I32_trunc_sat_f64_u(bj)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(n)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = l
	ah = 1
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(ah)
	p = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[14])))
	if p != 0 {
		goto o
	}
	ai = Fn10115(m, 428744)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(ai)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	aW = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aY
	Fn9394(m, b+656, b+192, 2252472, b+176)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
p:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = k
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a4
	Fn9876(m, b+576, b+160, b+144, b+128, b+112)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if 1 < uint64(B+-1) {
		goto q
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+576))
	Q = float64(0)
	if base.F64_gt(P, Q)|base.F64_lt(P, Q) != 1 {
		goto c
	}
r:
	am = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if am == 0 {
		goto s
	}
	C = 2
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = C
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a8
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto b
f:
	Fn10017(m, 42, 96968)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bf = *(*float64)(unsafe.Add(a, uint32(d)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = bf
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = i
	u = int64(*(*uint8)(unsafe.Add(a, uint32(d)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = i
	aA = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aC
	Fn9870(m, b+704, b+400, b+384, b+368)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if 1 < uint64(v+-1) {
		goto t
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+704))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) == 1 {
		goto i
	}
	goto c
l:
	if t == 0 {
		goto h
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = az
	X = Fn10003(m, b+416)
	a = m.M
	if X == 0 {
		goto h
	}
	goto g
i:
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aF
	bg = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = bg
	Fn9120(m, b+752, 2)
	a = m.M
	bh = *(*float64)(unsafe.Add(a, uint32(b)+752))
	f = e + base.I32_trunc_sat_f64_u(bh)
	n = base.I32_wrap_i64(r)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(n)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = l
	aa = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(aa)
	o = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[15])))
	if o != 0 {
		goto u
	}
	ab = Fn10115(m, 428720)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(ab)
	w = 72
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = w
	aG = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aI
	Fn9394(m, b+656, b+336, 2252400, b+320)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
v:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = j
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = j
	aL = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aO
	Fn9876(m, b+640, b+304, b+288, b+272, b+256)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if 1 < uint64(x+-1) {
		goto w
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+640))
	O = float64(0)
	if base.F64_gt(N, O)|base.F64_lt(N, O) == 1 {
		goto j
	}
	goto d
t:
	if v == 0 {
		goto c
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aE
	Z = Fn10003(m, b+352)
	a = m.M
	if Z == 0 {
		goto c
	}
	goto i
u:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(o)
	goto v
j:
	af = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if af == 0 {
		goto x
	}
	y = 2
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = y
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = y
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aS
	Fn10004(m, l0, b+224, b+208)
	a = m.M
	goto b
w:
	if x == 0 {
		goto d
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aQ
	ae = Fn10003(m, b+240)
	a = m.M
	if ae == 0 {
		goto d
	}
	goto j
x:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
o:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(p)
	goto p
q:
	if B == 0 {
		goto c
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a6
	al = Fn10003(m, b+96)
	a = m.M
	if al == 0 {
		goto c
	}
	goto r
s:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
}
func Fn2367(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ah, b, ai, aj, v, c, d, ak, e, o, al, w, x, y, am, an int32
	var ao, ap, aq, z, f, ar, g, p, as, A, B, C, at, au, D, h int32
	var av, i, q, aw, E, F, G, ax, ay, H, j, az, k, r, aA, I int32
	var J, K, aB, aC, L, l, aD, n, s, aE, N, O, P, aF, aG, aH int32
	var aI int32
	var Q, aJ, aK, aL, aM, aN, aO, R, S, aP, aQ, aR, aS, aT, aU, aV int64
	var aW, aX, aY, T, aZ, a0, a1, a2, a3, a4, a5, a6, t, u, U, V int64
	var a7, a8, a9, ba, bb, bc, bd, be, W, X, Y, Z, bf, bg, bh, bi int64
	var bj, bk, aa, ab, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int64
	var ac, ad, bx, by, bz, bA, bB, bC, ae int64
	var bD, bE, af, ag, bF, bG, bH, bI, bJ, bK, bL, bM float64
	ah = m.G0
	b = ah - 2528
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ai-(b+480)) < 131073 {
		goto c
	}
	Fn8678(m, b+480)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
c:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Q
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aK
	v = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	bD = *(*float64)(unsafe.Add(a, uint32(l2)))
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aL == 7 {
		goto j
	}
	d = v
k:
	if d == 0 {
		e = v
		goto l
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = ak
l:
	if e == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[16])))
	if int32(uint32(o)>>16) != e {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	w = c + al
	x = o & 65535
	y = x << 3
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aM
	bE = *(*float64)(unsafe.Add(a, uint32(w+y+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = bE
m:
	R = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = R
	aP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aQ
	Fn10157(m, b+416, b+336, 132312, 3868152)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	aV = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aT
	Fn9870(m, b+400, b+320, b+304, b+288)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aY
	Fn10157(m, b+464, b+272, 128088, 3868224)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if 1 < uint64(T+-1) {
		goto n
	}
	af = *(*float64)(unsafe.Add(a, uint32(b)+464))
	ag = float64(0)
	if base.F64_gt(af, ag)|base.F64_lt(af, ag) == 1 {
		goto e
	}
b:
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ba
	D = 0
	bH = *(*float64)(unsafe.Add(a, uint32(l2)))
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bb == 7 {
		goto o
	}
	h = D
p:
	if h == 0 {
		i = D
		goto q
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = av
q:
	if i == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[17])))
	if int32(uint32(q)>>16) != i {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	E = c + aw
	F = q & 65535
	G = F << 3
	bc = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bc
	bI = *(*float64)(unsafe.Add(a, uint32(E+G+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = bI
r:
	W = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = X
	Y = 4633359591634108416
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Y
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = W
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bf
	Fn9870(m, b+400, b+160, b+144, b+128)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	H = 0
	bJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bh == 7 {
		goto s
	}
	j = H
t:
	if j == 0 {
		k = H
		goto u
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = az
u:
	if k == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[18])))
	if int32(uint32(r)>>16) != k {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	I = c + aA
	J = r & 65535
	K = J << 3
	bi = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bi
	bK = *(*float64)(unsafe.Add(a, uint32(I+K+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = bK
v:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aa
	bl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bm
	Fn9881(m, b+400, b+96, b+80)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bo
	L = 0
	bL = *(*float64)(unsafe.Add(a, uint32(l2)))
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bp == 7 {
		goto w
	}
	l = L
x:
	if l == 0 {
		n = L
		goto y
	}
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = aD
y:
	if n == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[19])))
	if int32(uint32(s)>>16) != n {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	N = c + aE
	O = s & 65535
	P = O << 3
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bq
	bM = *(*float64)(unsafe.Add(a, uint32(N+P+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = bM
z:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bw
	Fn10157(m, b+400, b+48, 156064, 3868584)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ad
	bx = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bz
	Fn9870(m, b+400, b+32, b+16, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aI == 0 {
		goto A
	}
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bC
B:
	m.G0 = b + 2528
	return
a:
	return
j:
	d = base.I32_trunc_sat_f64_u(bD)
	goto k
d:
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aO
	Fn9162(m, b+400, b+352, 443768, 3868080)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto m
e:
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a2
	z = 0
	bF = *(*float64)(unsafe.Add(a, uint32(l2)))
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a3 == 7 {
		goto C
	}
	f = z
D:
	if f == 0 {
		g = z
		goto E
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = ar
E:
	if g == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[20])))
	if int32(uint32(p)>>16) != g {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	A = c + as
	B = p & 65535
	C = B << 3
	a4 = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a4
	bG = *(*float64)(unsafe.Add(a, uint32(A+C+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = bG
F:
	t = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = t
	U = 4634063279075885056
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = U
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = u
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = U
	Fn9870(m, b+400, b+224, b+208, b+192)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
n:
	if T == 0 {
		goto b
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a0
	aq = Fn10003(m, b+256)
	a = m.M
	if aq == 0 {
		goto b
	}
	goto e
C:
	f = base.I32_trunc_sat_f64_u(bF)
	goto D
i:
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a6
	Fn9162(m, b+400, b+240, 444056, 3868296)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto F
o:
	h = base.I32_trunc_sat_f64_u(bH)
	goto p
f:
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = be
	Fn9162(m, b+400, b+176, 444056, 3868368)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto r
s:
	j = base.I32_trunc_sat_f64_u(bJ)
	goto t
g:
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bk
	Fn9162(m, b+400, b+112, 444040, 3868440)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto v
w:
	l = base.I32_trunc_sat_f64_u(bL)
	goto x
h:
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	Fn9162(m, b+400, b+64, 443768, 3868512)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto z
A:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(l0))) = ae
	goto B
}
func Fn2428(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var V, b, W, X, Y, Z, e, g, aa, c, p, ab, ac, ad, ae, af int32
	var h, q, r, l, ag, ah, ai, s, aj, t, n, ak, al, am, an, ao int32
	var i, ap, aq, ar, as, at, au, av, aw, ax int32
	var d, u, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, v, aI, aJ, w int64
	var x, y, z, aK, o, aL, aM, aN, aO, aP, aQ, aR, aS, A, B, aT int64
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, C, D, a5, a6, a7 int64
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, E, bj, bk, bl, j int64
	var bm, bn, bo, bp, F, bq, br, G, bs, H, I, k, bt, bu, bv, bw int64
	var J, K, bx, L, N, f, by, O, P, Q, R, S, bz, T, U, bA float64
	V = m.G0
	b = V - 2688
	m.G0 = b
	if 33030144 <= uint32(b+640) {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(W-(b+640)) < 131073 {
		goto h
	}
	Fn8678(m, b+640)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
h:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(u+-1) {
		goto o
	}
	J = *(*float64)(unsafe.Add(a, uint32(l3)))
	K = float64(0)
	if base.F64_gt(J, K)|base.F64_lt(J, K) == 1 {
		goto i
	}
j:
	Fn10017(m, 42, 510264)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
i:
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aB
	Fn8752(m, b+624, b+456)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aD
	e = b + 576
	g = b + 440
	aa = m.G0
	c = aa - 48
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if p == 6 {
		goto p
	}
	if p != 33 {
		goto q
	}
	aE = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aF
	Fn8721(m, c+32, c+16)
	a = m.M
	aG = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = aH
	Fn8779(m, e, c)
	a = m.M
k:
	m.G0 = c + 48
	v = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if 1 < uint64(v+-1) {
		goto r
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+576))
	N = float64(0)
	if base.F64_gt(L, N)|base.F64_lt(L, N) == 1 {
		goto l
	}
m:
	Fn10017(m, 42, 243880)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if u == 0 {
		goto j
	}
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = az
	Y = Fn10003(m, b+472)
	a = m.M
	if Y == 0 {
		goto j
	}
	goto i
p:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	bx = *(*float64)(unsafe.Add(a, uint32(g)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+base.I32_trunc_sat_f64_u(bx))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[21]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(ad)>>4) & 1)
	goto k
q:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto k
l:
	f = *(*float64)(unsafe.Add(a, uint32(l5)))
	w = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	x = w + -1
	if 3 < uint64(x) {
		goto e
	}
	switch base.I32_wrap_i64(x) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto s
	}
	y = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(y) {
		goto t
	}
	z = y
u:
	o = z
n:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = o
	aM = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aQ
	Fn9895(m, b+608, b+408, b+392, b+376, 1, b+568)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aS
	h = *(*int32)(unsafe.Add(a, uint32(b)+616))
	if h < 6 {
		goto b
	}
	if h&2147483519 == 67 {
		goto b
	}
	by = *(*float64)(unsafe.Add(a, uint32(b)+608))
	q = 0
	if base.B2i32(h != 7)|base.B2i32(base.I32_trunc_sat_f64_u(by) != q) == q {
		goto b
	}
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	O = *(*float64)(unsafe.Add(a, uint32(l4)))
	P = *(*float64)(unsafe.Add(a, uint32(b)+608))
	B = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if B != 1 {
		goto v
	}
	if A != 1 {
		goto c
	}
	if base.F64_ne(P, O) != 0 {
		goto c
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 37
	S = base.F64_convert_i32_u(l2)
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = S
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	i = ao + l2
	E = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	bz = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = E
	bj = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bj
	Fn10157(m, b+520, b+152, 509736, 4393464)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bl
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aq == 0 {
		goto w
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = j
	bm = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j
	bo = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bp
	Fn9870(m, b+520, b+136, b+120, b+104)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(F+-1) {
		goto x
	}
	T = *(*float64)(unsafe.Add(a, uint32(l6)))
	U = float64(0)
	if base.F64_gt(T, U)|base.F64_lt(T, U) == 1 {
		goto f
	}
g:
	m.G0 = b + 2688
	return
r:
	if v == 0 {
		goto m
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aJ
	ae = Fn10003(m, b+424)
	a = m.M
	if ae == 0 {
		goto m
	}
	goto l
e:
	o = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto n
s:
	if base.F64_ge(f, float64(0)) == 0 {
		goto y
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto e
	}
y:
	aK = Fn9997(m, f)
	a = m.M
	o = aK
	goto n
t:
	z = 9221120237041090560
	goto u
c:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a2
	Fn10157(m, b+592, b+296, 376, 4393392)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	s = h + -6
	if 27 < uint32(s) {
		goto d
	}
	if int32(1)<<(uint(s)%32)&134217731 == 0 {
		goto d
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a4
	Fn8763(m, b+552, b+280)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+552))
	C = *(*int64)(unsafe.Add(a, uint32(b)+600))
	R = *(*float64)(unsafe.Add(a, uint32(b)+592))
	D = *(*int64)(unsafe.Add(a, uint32(b)+560))
	if D != 1 {
		goto z
	}
	if C != 1 {
		goto b
	}
	if base.F64_eq(Q, R) != 0 {
		goto d
	}
	goto b
v:
	r = base.I32_wrap_i64(A)
	l = base.I32_wrap_i64(B)
	if l&-129 != 67 {
		goto A
	}
	if r&-129 == 67 {
		goto B
	}
A:
	if l != r {
		goto c
	}
	if l != 4 {
		goto C
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aW
	ag = Fn10146(m, b+360, b+344)
	a = m.M
	if ag != 0 {
		goto c
	}
	goto b
B:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a0
	ah = Fn10130(m, b+328, b+312)
	a = m.M
	if ah != 0 {
		goto b
	}
	goto c
C:
	if base.I32_trunc_sat_f64_u(P) != base.I32_trunc_sat_f64_u(O) {
		goto c
	}
	goto b
d:
	bd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = be
	Fn8763(m, b+536, b+200)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bi
	Fn9299(m, b+520, b+184, b+168)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
z:
	t = base.I32_wrap_i64(C)
	n = base.I32_wrap_i64(D)
	if n&-129 != 67 {
		goto D
	}
	if t&-129 == 67 {
		goto E
	}
D:
	if n != t {
		goto b
	}
	if n != 4 {
		goto F
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a8
	ak = Fn10146(m, b+264, b+248)
	a = m.M
	if ak == 0 {
		goto d
	}
	goto b
E:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bc
	al = Fn10130(m, b+232, b+216)
	a = m.M
	if al == 0 {
		goto b
	}
	goto d
F:
	if base.I32_trunc_sat_f64_u(Q) == base.I32_trunc_sat_f64_u(R) {
		goto d
	}
	goto b
w:
	Fn10017(m, 43, 262008)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = S
	G = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	bA = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = G
	bs = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bs
	Fn10157(m, b+520, b+72, 509760, 4393536)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = I
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	bt = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bw
	Fn9876(m, b+520, b+56, b+40, b+24, b+8)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto g
x:
	if F == 0 {
		goto g
	}
	bq = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = br
	as = Fn10003(m, b+88)
	a = m.M
	if as == 0 {
		goto g
	}
	goto f
	goto f
}
func Fn2966(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var J, b, K, L, N, O, P, e, d, g, Q, R, h, S, T, U int32
	var i, V, W, X, j, k, Y, Z, aa, l, ab, ac, ad, ae, af, ag int32
	var ah, ai, n, aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var c, au, av, aw, ax, o, ay, az, p, q, aA, aB, r, s, aC, aD int64
	var t, u, aE, aF, v, w, aG, aH, x, aI, aJ, aK, aL, aM, aN, aO int64
	var aP, y, aQ, aR, z, aS, aT, aU, aV, aW, aX, aY, aZ, A, a0, a1 int64
	var a2, a3, a4, a5, a6, a7, a8, a9, B, ba, bb, bc, bd, f, be, bf int64
	var bg, C int64
	var bh, D, E, F, G, H, I float64
	J = m.G0
	b = J - 2768
	m.G0 = b
	if 33030144 <= uint32(b+720) {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(K-(b+720)) < 131073 {
		goto i
	}
	Fn8678(m, b+720)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
i:
	c = 0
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
	N = *(*int32)(unsafe.Add(a, _consts[1]))
j:
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = av
	Fn10157(m, b+688, b+464, 317016, 4270560)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ax
	Fn10157(m, b+672, b+448, 97528, 4270632)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if e|128 != 195 {
		goto a
	}
	bh = *(*float64)(unsafe.Add(a, uint32(b)+672))
	d = N + base.I32_trunc_sat_f64_u(bh)
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	switch g + -14 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3, 4, 5, 6, 7:
		goto a
	case 8:
		goto n
	default:
	}
	if g != 9 {
		goto a
	}
	if e != 195 {
		goto o
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	n = ah
p:
	if n != 84 {
		goto a
	}
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = y
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aR
	z = 4681626502826033152
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = y
	aj = Fn10130(m, b+432, b+416)
	a = m.M
	if aj == 0 {
		goto a
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
d:
	m.G0 = b + 2768
	return
b:
	return
q:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	goto d
a:
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aT
	Fn10157(m, b+656, b+176, 428544, 4270920)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aV
	Fn10157(m, b+640, b+160, 107328, 4270992)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aZ
	Fn9881(m, b+496, b+144, b+128)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if 1 < uint64(A+-1) {
		goto r
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+496))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) != 1 {
		goto e
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
s:
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = w
	aG = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aH
	x = 4681725458872532992
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = w
	ac = Fn10130(m, b+368, b+352)
	a = m.M
	if ac == 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aJ
	Fn10157(m, b+656, b+336, 428544, 4270704)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aL
	Fn10157(m, b+640, b+320, 317016, 4270776)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aN
	Fn10157(m, b+624, b+304, 146680, 4270848)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aP
	ag = Fn10129(m, b+288, 97528, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(ag)
	goto d
k:
	if e != 195 {
		goto t
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	l = Z
u:
	if l != 84 {
		goto a
	}
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = u
	aE = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aF
	v = 4681860698802749440
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = u
	ab = Fn10130(m, b+400, b+384)
	a = m.M
	if ab != 0 {
		goto c
	}
	goto a
l:
	if e != 195 {
		goto v
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	j = W
w:
	k = j & 65535
	if k == 69 {
		goto s
	}
	if k != 84 {
		goto a
	}
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = s
	aC = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aD
	t = 4682298304430604288
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = s
	Y = Fn10130(m, b+272, b+256)
	a = m.M
	if Y != 0 {
		goto c
	}
	goto a
n:
	if e != 195 {
		goto x
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	i = T
y:
	if i != 84 {
		goto a
	}
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = q
	aA = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aB
	r = 4681606711616733184
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	V = Fn10130(m, b+240, b+224)
	a = m.M
	if V != 0 {
		goto c
	}
	goto a
m:
	if e != 195 {
		goto z
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	h = Q
A:
	if h != 84 {
		goto a
	}
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = o
	ay = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = az
	p = 4682310948814323712
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	S = Fn10130(m, b+208, b+192)
	a = m.M
	if S != 0 {
		goto c
	}
	goto a
z:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	h = R
	goto A
x:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	i = U
	goto y
v:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	j = X
	goto w
t:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	l = aa
	goto u
o:
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	n = ai
	goto p
g:
	bc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bd
	Fn10157(m, b+704, b+16, 428544, 4270488)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = f
	be = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(l1))) = be
	if 1 < uint64(f+-1) {
		goto B
	}
	H = *(*float64)(unsafe.Add(a, uint32(b)+704))
	I = float64(0)
	if base.F64_gt(H, I)|base.F64_lt(H, I) == 1 {
		goto j
	}
h:
	goto q
e:
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a3
	Fn10157(m, b+624, b+96, 428544, 4271064)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a5
	Fn10157(m, b+608, b+80, 101728, 4271136)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a9
	Fn9881(m, b+480, b+64, b+48)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if 1 < uint64(B+-1) {
		goto C
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+480))
	G = float64(0)
	if base.F64_gt(F, G)|base.F64_lt(F, G) == 1 {
		goto f
	}
	goto g
r:
	if A == 0 {
		goto e
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a1
	an = Fn10003(m, b+112)
	a = m.M
	if an != 0 {
		goto f
	}
	goto e
C:
	if B == 0 {
		goto g
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bb
	ar = Fn10003(m, b+32)
	a = m.M
	if ar == 0 {
		goto g
	}
	goto f
B:
	if f == 0 {
		goto h
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b))) = bg
	at = Fn10003(m, b)
	a = m.M
	if at != 0 {
		goto j
	}
	goto h
	goto h
}
func Fn3034(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ai, b, aj, ak, w, d, h, al, i, o, am, x, y, z, an, ao int32
	var A, B, C, D, ap, E, F, G, aq, ar, H, j, as, k, p, at int32
	var I, J, K, au, L, av, aw, ax, ay, N, l, az, n, q, aA, O int32
	var P, Q, aB, aC, aD, aE int32
	var c, aF, aG, aH, aI, g, R, aJ, aK, aL, aM, S, T, aN, aO, aP int64
	var aQ, U, V, aR, aS, aT, aU, r, aV, aW, aX, aY, aZ, a0, a1, a2 int64
	var s, a3, a4, a5, a6, a7, W, X, a8, a9, Y, ba, bb, bc, bd, Z int64
	var be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt int64
	var bu, bv, bw, bx, aa int64
	var by, bz, e, ab, t, ac, f, ad, u, ae, bA, bB, bC, bD, bE, bF float64
	var v, af, bG, ag, ah, bH, bI float64
	ai = m.G0
	b = ai - 2592
	m.G0 = b
	if 33030144 <= uint32(b+544) {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aj-(b+544)) < 131073 {
		goto c
	}
	Fn8678(m, b+544)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
c:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	w = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	by = *(*float64)(unsafe.Add(a, uint32(l1)))
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aF == 7 {
		goto k
	}
	h = w
l:
	if h == 0 {
		i = w
		goto m
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(d+h)+6)))
	i = al
m:
	if i == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(d+i<<2&28)+uint32(_consts[22])))
	if int32(uint32(o)>>16) != i {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(d+h)+12))
	x = d + am
	y = o & 65535
	z = y << 3
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aG
	bz = *(*float64)(unsafe.Add(a, uint32(x+z+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = bz
n:
	g = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = g
	R = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = g
	if base.I32_wrap_i64(g) == 4 {
		goto o
	}
	if g == 1 {
		A = b + 528
		goto p
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aK
	Fn9067(m, b+416, b+336)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	A = b + 416
p:
	e = *(*float64)(unsafe.Add(a, uint32(A)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto q
	}
	C = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
r:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 1
	D = C & 1
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(D)
	if D != 0 {
		goto e
	}
	if g == 1 {
		E = b + 528
		goto s
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aM
	Fn9067(m, b+416, b+320)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	E = b + 416
s:
	f = *(*float64)(unsafe.Add(a, uint32(E)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto t
	}
	G = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
u:
	v = base.F64_convert_i32_u(G & 8)
v:
	af = float64(0)
	if base.F64_gt(v, af)|base.F64_lt(v, af) != 1 {
		goto b
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if Y == 0 {
		goto b
	}
	if Y != 7 {
		goto w
	}
	bG = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(bG) == 0 {
		goto b
	}
w:
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bd
	Fn9878(m, b+368, b+144, b+128)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if 1 < uint64(Z+-1) {
		goto x
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+368))
	ah = float64(0)
	if base.F64_gt(ag, ah)|base.F64_lt(ag, ah) == 1 {
		goto f
	}
b:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	m.G0 = b + 2592
	return
a:
	return
k:
	h = base.I32_trunc_sat_f64_u(by)
	goto l
d:
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aI
	Fn9162(m, b+416, b+352, 450824, 4008336)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto n
y:
	W = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = W
	X = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = X
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = X
	Fn9070(m, b+416, 6, b+176, b+160)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bF = *(*float64)(unsafe.Add(a, uint32(b)+416))
	v = bF
	goto v
e:
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if U == 0 {
		goto z
	}
	if U != 7 {
		goto g
	}
	bB = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(bB) != 0 {
		goto g
	}
z:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = V
A:
	r = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = r
	aV = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aV
	if r == 0 {
		goto b
	}
	if r != 7 {
		goto B
	}
	bC = *(*float64)(unsafe.Add(a, uint32(b)+432))
	if base.I32_trunc_sat_f64_u(bC) == 0 {
		goto b
	}
B:
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aX
	H = 0
	bD = *(*float64)(unsafe.Add(a, uint32(l1)))
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aY == 7 {
		goto C
	}
	j = H
D:
	if j == 0 {
		k = H
		goto E
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(d+j)+6)))
	k = as
E:
	if k == 0 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(d+k<<2&28)+uint32(_consts[23])))
	if int32(uint32(p)>>16) != k {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(d+j)+12))
	I = d + at
	J = p & 65535
	K = J << 3
	aZ = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	L = I + K + p&65528 + 8
	s = aZ
F:
	bE = *(*float64)(unsafe.Add(a, uint32(L)))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = s
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a4
	Fn9870(m, b+416, b+224, b+208, b+192)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
o:
	S = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = S
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = T
	aN = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = T
	Fn9070(m, b+416, 6, b+304, b+288)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aQ
	bA = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.F64_eq(bA, float64(0)) != 0 {
		goto y
	}
	goto e
q:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		B = 0
		goto G
	}
	ab = float64(4.294967296e+09)
	t = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), ab)), e)
	if base.F64_lt(t, float64(0)) != 0 {
		goto H
	}
	ac = t
I:
	B = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ac))
G:
	C = B
	goto r
H:
	ac = base.F64_add(t, ab)
	goto I
t:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		F = 0
		goto J
	}
	ad = float64(4.294967296e+09)
	u = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), ad)), f)
	if base.F64_lt(u, float64(0)) != 0 {
		goto K
	}
	ae = u
L:
	F = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ae))
J:
	G = F
	goto u
K:
	ae = base.F64_add(u, ad)
	goto L
g:
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aU
	Fn9878(m, b+512, b+272, b+256)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto A
C:
	j = base.I32_trunc_sat_f64_u(bD)
	goto D
h:
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a1
	Fn9162(m, b+416, b+240, 443880, 4008552)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	L = b + 416
	s = a2
	goto F
f:
	N = 0
	bH = *(*float64)(unsafe.Add(a, uint32(l1)))
	bg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bg == 7 {
		goto M
	}
	l = N
N:
	if l == 0 {
		n = N
		goto O
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(d+l)+6)))
	n = az
O:
	if n == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(d+n<<2&28)+uint32(_consts[24])))
	if int32(uint32(q)>>16) != n {
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d+l)+12))
	O = d + aA
	P = q & 65535
	Q = P << 3
	bh = int64(*(*uint8)(unsafe.Add(a, uint32(O+P+Q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bh
	bI = *(*float64)(unsafe.Add(a, uint32(O+Q+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = bI
j:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bp
	Fn9878(m, b+464, b+80, b+64)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = br
	Fn10157(m, b+448, b+48, 222232, 4008480)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bv = *(*int64)(unsafe.Add(a, uint32(l1)))
	bw = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b))) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bu
	Fn9870(m, b+416, b+32, b+16, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
x:
	if Z == 0 {
		goto b
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bf
	ay = Fn10003(m, b+112)
	a = m.M
	if ay == 0 {
		goto b
	}
	goto f
M:
	l = base.I32_trunc_sat_f64_u(bH)
	goto N
i:
	bi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bj
	Fn9162(m, b+416, b+96, 448272, 4008408)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn3355(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aa, b, ab, ac, z, o, d, ad, A, ae, af, e, ag, ah, ai, aj int32
	var ak, al, am int32
	var f, B, C, p, an, ao, q, ap, D, aq, ar, as, at, au, E, av int64
	var r, F, aw, ax, ay, az, aA, aB, aC, aD, aE, k, G, H, I, J int64
	var aF, s, l, K, L, N, aG, t, O, P, Q, aH, u, aI, aJ, aK int64
	var aL, aM, aN, aO, aP, aQ, v, aR, n, R, S, T, aS, w, U, V int64
	var W, aT, x, X, Y, Z, aU, y, aV, aW, aX, aY, aZ, a0, a1, a2 int64
	var a3, a4, a5, a6 int64
	var g, a7, a8, a9, ba, h, c, bb, i, j float64
	aa = m.G0
	b = aa - 2512
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ab-(b+464)) < 131073 {
		goto h
	}
	Fn8678(m, b+464)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
h:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f
	B = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.I32_wrap_i64(B) != 0 {
		p = B
		goto o
	}
	C = 7
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
	p = C
o:
	an = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ao
	g = *(*float64)(unsafe.Add(a, uint32(l4)))
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	z = 3
	Fn9120(m, b+416, z)
	a = m.M
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+416))
	d = o + base.I32_trunc_sat_f64_u(a7)
	ad = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(q)
	ap = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(ap)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681623204291149824
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+432))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = a8
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(z)
	A = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[25])))
	if A != 0 {
		goto p
	}
	ae = Fn10115(m, 180736)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(ae)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = D
	aq = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = as
	Fn9394(m, b+368, b+208, 2166792, b+192)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
q:
	e = o + l1
	a9 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = a9
	at = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = au
	E = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = E
	av = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = av
	Fn10157(m, b+368, b+176, 100216, 2772528)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = r
	F = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = F
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aw
	ba = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = ba
	if base.I32_wrap_i64(r) != 9 {
		goto r
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ay
	Fn8799(m, b+368, b+144)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aA
s:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	h = *(*float64)(unsafe.Add(a, uint32(b)+416))
	G = *(*int64)(unsafe.Add(a, uint32(b)+424))
	H = G + -1
	if 3 < uint64(H) {
		goto b
	}
	switch base.I32_wrap_i64(H) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto t
	}
	I = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(I) {
		goto u
	}
	J = I
v:
	s = J
i:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = s
	c = *(*float64)(unsafe.Add(a, uint32(b)+448))
	l = *(*int64)(unsafe.Add(a, uint32(b)+456))
	K = l + -1
	if 3 < uint64(K) {
		goto c
	}
	switch base.I32_wrap_i64(K) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto w
	}
	L = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(L) {
		goto x
	}
	N = L
y:
	t = N
j:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = -536561674308400
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = t
	O = q + -1
	if 3 < uint64(O) {
		goto d
	}
	switch base.I32_wrap_i64(O) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto z
	}
	P = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(P) {
		goto A
	}
	Q = P
B:
	u = Q
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = u
	aI = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aN
	Fn9895(m, b+368, b+128, b+112, b+96, 5, b+296)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aO
	bb = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = bb
	aP = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aQ
	Fn10157(m, b+368, b+80, 146384, 2772672)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = v
	aR = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aR
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n
	i = *(*float64)(unsafe.Add(a, uint32(b)+416))
	R = v + -1
	if 3 < uint64(R) {
		goto e
	}
	switch base.I32_wrap_i64(R) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto C
	}
	S = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(S) {
		goto D
	}
	T = S
E:
	w = T
l:
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = w
	U = l + -1
	if 3 < uint64(U) {
		goto f
	}
	switch base.I32_wrap_i64(U) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto F
	}
	V = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(V) {
		goto G
	}
	W = V
H:
	x = W
m:
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = -536561674208304
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = x
	j = *(*float64)(unsafe.Add(a, uint32(l5)))
	X = p + -1
	if 3 < uint64(X) {
		goto g
	}
	switch base.I32_wrap_i64(X) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto I
	}
	Y = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(Y) {
		goto J
	}
	Z = Y
K:
	y = Z
n:
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = y
	aV = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a0
	Fn9895(m, b+368, b+64, b+48, b+32, 5, b+224)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if am == 0 {
		goto L
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a4
	Fn10004(m, l0, b+16, b)
	a = m.M
M:
	m.G0 = b + 2512
	return
a:
	return
p:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(A)
	goto q
r:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aC
	Fn10157(m, b+368, b+160, 46288, 2772600)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aE
	goto s
b:
	s = G<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto i
t:
	if base.F64_ge(h, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto b
	}
N:
	aF = Fn9997(m, h)
	a = m.M
	s = aF
	goto i
u:
	J = 9221120237041090560
	goto v
c:
	t = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto j
w:
	if base.F64_ge(c, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
O:
	aG = Fn9997(m, c)
	a = m.M
	t = aG
	goto j
x:
	N = 9221120237041090560
	goto y
d:
	u = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto k
z:
	if base.F64_ge(g, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto d
	}
P:
	aH = Fn9997(m, g)
	a = m.M
	u = aH
	goto k
A:
	Q = 9221120237041090560
	goto B
e:
	w = v<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto l
C:
	if base.F64_ge(i, float64(0)) == 0 {
		goto Q
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto e
	}
Q:
	aS = Fn9997(m, i)
	a = m.M
	w = aS
	goto l
D:
	T = 9221120237041090560
	goto E
f:
	x = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto m
F:
	if base.F64_ge(c, float64(0)) == 0 {
		goto R
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
R:
	aT = Fn9997(m, c)
	a = m.M
	x = aT
	goto m
G:
	W = 9221120237041090560
	goto H
g:
	y = p<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto n
I:
	if base.F64_ge(j, float64(0)) == 0 {
		goto S
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto g
	}
S:
	aU = Fn9997(m, j)
	a = m.M
	y = aU
	goto n
J:
	Z = 9221120237041090560
	goto K
L:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a6
	goto M
}
func Fn3398(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ab, b, ac, ad, ae, af, g, j, ag, c, s, ah, ai, aj, ak, al int32
	var k, t, u, o, am, an, ao, v, ap, w, p, aq, ar, as, at, au int32
	var av, aw, x, d, h, ax, l, q, ay, y, z, A, B, az, C, i int32
	var aA, n, r, aB, D, E, F, G, aC, aD, aE, aF, aG int32
	var e, H, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, I, aR, aS, aT int64
	var aU, aV, aW, aX, aY, aZ, a0, J, K, a1, a2, a3, a4, a5, a6, a7 int64
	var a8, a9, ba, bb, bc, L, N, bd, be, bf, bg, bh, bi, bj, bk, bl int64
	var bm, bn, bo, bp, bq, br, bs, O, P, f, Q, bt, bu, bv, R, bw int64
	var bx, by, bz, bA, bB, bC, S, bD, bE, bF, bG int64
	var T, U, bH, V, W, bI, X, Y, Z, aa, bJ, bK, bL, bM float64
	ab = m.G0
	b = ab - 2656
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ac-(b+592)) < 131073 {
		goto f
	}
	Fn8678(m, b+592)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
f:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(H+-1) {
		goto o
	}
	T = *(*float64)(unsafe.Add(a, uint32(l2)))
	U = float64(0)
	if base.F64_gt(T, U)|base.F64_lt(T, U) == 1 {
		goto g
	}
h:
	Fn10017(m, 42, 884968)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aK
	Fn8752(m, b+576, b+408)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aM
	g = b + 528
	j = b + 392
	ag = m.G0
	c = ag - 48
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if s == 6 {
		goto p
	}
	if s != 33 {
		goto q
	}
	aN = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aO
	Fn8721(m, c+32, c+16)
	a = m.M
	aP = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = aQ
	Fn8779(m, g, c)
	a = m.M
i:
	m.G0 = c + 48
	I = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if 1 < uint64(I+-1) {
		goto r
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+528))
	W = float64(0)
	if base.F64_gt(V, W)|base.F64_lt(V, W) == 1 {
		goto j
	}
k:
	Fn10017(m, 42, 243880)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if H == 0 {
		goto h
	}
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aI
	ae = Fn10003(m, b+424)
	a = m.M
	if ae == 0 {
		goto h
	}
	goto g
p:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	bH = *(*float64)(unsafe.Add(a, uint32(j)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+base.I32_trunc_sat_f64_u(bH))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[21]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(aj)>>4) & 1)
	goto i
q:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto i
j:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = -2251799813685248
	aU = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aY
	Fn9895(m, b+560, b+360, b+344, b+328, 0, b+520)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a0
	k = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if k < 6 {
		goto b
	}
	if k&2147483519 == 67 {
		goto b
	}
	bI = *(*float64)(unsafe.Add(a, uint32(b)+560))
	t = 0
	if base.B2i32(k != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bI) != t) == t {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	X = *(*float64)(unsafe.Add(a, uint32(l3)))
	Y = *(*float64)(unsafe.Add(a, uint32(b)+560))
	K = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if K != 1 {
		goto s
	}
	if J != 1 {
		goto c
	}
	if base.F64_ne(Y, X) != 0 {
		goto c
	}
b:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if au == 0 {
		goto t
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bs
	O = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = O
	P = 6
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = P
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f
	Q = 7
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	Fn9121(m, b+2640, b+104, b+88, b+72)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bu
	aw = *(*int32)(unsafe.Add(a, uint32(b)+584))
	if aw == 0 {
		goto u
	}
	x = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+576))
	bv = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if bv == 7 {
		goto v
	}
	h = x
w:
	if h == 0 {
		l = x
		goto x
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(d+h)+6)))
	l = ax
x:
	if l == 0 {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(d+l<<2&28)+uint32(_consts[26])))
	if int32(uint32(q)>>16) != l {
		goto l
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+568))
	ay = *(*int32)(unsafe.Add(a, uint32(d+h)+12))
	y = d + ay
	z = q & 65535
	A = 3
	B = z << (uint(A) % 32)
	bK = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(y+B+q&65528)+8)) = bK
	*(*uint8)(unsafe.Add(a, uint32(y+z+B&524224))) = uint8(R)
	if uint32(base.I32_wrap_i64(R)) < uint32(A) {
		goto m
	}
	Fn10056(m, h)
	a = m.M
m:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bB
	C = 0
	bL = *(*float64)(unsafe.Add(a, uint32(l0)))
	bC = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if bC == 7 {
		goto y
	}
	i = C
z:
	if i == 0 {
		n = C
		goto A
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(d+i)+6)))
	n = aA
A:
	if n == 0 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(d+n<<2&28)+uint32(_consts[27])))
	if int32(uint32(r)>>16) != n {
		goto n
	}
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(d+i)+12))
	D = d + aB
	E = r & 65535
	F = 3
	G = E << (uint(F) % 32)
	bM = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(D+G+r&65528)+8)) = bM
	*(*uint8)(unsafe.Add(a, uint32(D+E+G&524224))) = uint8(S)
	if uint32(base.I32_wrap_i64(S)) < uint32(F) {
		goto e
	}
	Fn10056(m, i)
	a = m.M
e:
	m.G0 = b + 2656
	return
r:
	if I == 0 {
		goto k
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aS
	ak = Fn10003(m, b+376)
	a = m.M
	if ak == 0 {
		goto k
	}
	goto j
c:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ba
	Fn10157(m, b+544, b+248, 376, 6009144)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	v = k + -6
	if 27 < uint32(v) {
		goto d
	}
	if int32(1)<<(uint(v)%32)&134217731 == 0 {
		goto d
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bc
	Fn8763(m, b+504, b+232)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+504))
	L = *(*int64)(unsafe.Add(a, uint32(b)+552))
	aa = *(*float64)(unsafe.Add(a, uint32(b)+544))
	N = *(*int64)(unsafe.Add(a, uint32(b)+512))
	if N != 1 {
		goto B
	}
	if L != 1 {
		goto b
	}
	if base.F64_eq(Z, aa) != 0 {
		goto d
	}
	goto b
s:
	u = base.I32_wrap_i64(J)
	o = base.I32_wrap_i64(K)
	if o&-129 != 67 {
		goto C
	}
	if u&-129 == 67 {
		goto D
	}
C:
	if o != u {
		goto c
	}
	if o != 4 {
		goto E
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a4
	am = Fn10146(m, b+312, b+296)
	a = m.M
	if am != 0 {
		goto c
	}
	goto b
D:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a8
	an = Fn10130(m, b+280, b+264)
	a = m.M
	if an != 0 {
		goto b
	}
	goto c
E:
	if base.I32_trunc_sat_f64_u(Y) != base.I32_trunc_sat_f64_u(X) {
		goto c
	}
	goto b
d:
	bl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bm
	Fn8763(m, b+488, b+152)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bq
	Fn9299(m, b+2640, b+136, b+120)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
B:
	w = base.I32_wrap_i64(L)
	p = base.I32_wrap_i64(N)
	if p&-129 != 67 {
		goto F
	}
	if w&-129 == 67 {
		goto G
	}
F:
	if p != w {
		goto b
	}
	if p != 4 {
		goto H
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bg
	aq = Fn10146(m, b+216, b+200)
	a = m.M
	if aq == 0 {
		goto d
	}
	goto b
G:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bk
	ar = Fn10130(m, b+184, b+168)
	a = m.M
	if ar == 0 {
		goto b
	}
	goto d
H:
	if base.I32_trunc_sat_f64_u(Z) == base.I32_trunc_sat_f64_u(aa) {
		goto d
	}
	goto b
u:
	Fn10017(m, 42, 96824)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn10017(m, 43, 262008)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	h = base.I32_trunc_sat_f64_u(bJ)
	goto w
l:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bz
	Fn9166(m, b+2640, b+56, 624552, b+40, 6009216, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto m
y:
	i = base.I32_trunc_sat_f64_u(bL)
	goto z
n:
	bD = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bG
	Fn9166(m, b+2640, b+24, 693408, b+8, 6009288, 1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn3955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ao, b, ap, aq, ar, as, k, N, v, O, P, z, Q, A, B, at int32
	var R, f, S, au, av, T, aw, C, U, w, ax, D, ay, o, V, g int32
	var az, aA, aB, W, aC, aD, E, p, q, X, h, aE, aF, aG, Y, aH int32
	var aI, aJ, aK, Z, F, aL, aM, aN, aa, aO int32
	var ab, aP, aQ, d, aR, G, ac, aS, aT, r, ad, x, aU, aV, aW, aX int64
	var H, aY, aZ, a0, a1, a2, i, a3, I, ae, a4, a5, a6, a7, a8, a9 int64
	var l, j, ba, J, af, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl int64
	var bm, bn, bo, s, bp, bq, br, bs, bt, bu, bv, bw, ag, ah, bx, by int64
	var ai, aj, bz, bA int64
	var bB, bC, bD, bE, ak, bF, t, al, y, K, bG, c, bH, am, L, bI float64
	var e, n, bJ, an, bK, u float64
	ao = m.G0
	b = ao - 2560
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto l
	}
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ap-(b+480)) < 131073 {
		goto l
	}
	Fn8678(m, b+480)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
l:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ab
	aP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aQ
	Fn9551(m, b+2544, b+368)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = 0
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	bB = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	N = base.I32_trunc_sat_f64_u(bB)
	v = k + N
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	if O < 1 {
		goto m
	}
	bC = *(*float64)(unsafe.Add(a, uint32(l4)))
	P = base.I32_trunc_sat_f64_u(bC)
	z = k + P
	bD = *(*float64)(unsafe.Add(a, uint32(l3)))
	Q = base.I32_trunc_sat_f64_u(bD)
	A = k + Q
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	at = base.B2i32(B == 72)
	R = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	f = as
	S = O
u:
	if uint32(S) <= uint32(f) {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(au) <= uint32(f) {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(v)+4))
	d = *(*int64)(unsafe.Add(a, uint32(k+av+f<<3)))
	if d == 0 {
		goto g
	}
	if uint64(d) < 18444492273895866368 {
		goto v
	}
	if d&4398046511104 == 0 {
		goto w
	}
	T = b + 2544
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(T))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	bE = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	G = aR
	ak = bE
x:
	if base.I32_wrap_i64(G) != 0 {
		r = G
		t = ak
		goto y
	}
g:
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(N)
	ac = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ac
	aS = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aS
	Fn9424(m, b+2544, b+352, f)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	bF = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	r = aT
	t = bF
y:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = t
	C = f + 1
	if at == 0 {
		w = C
		x = r
		y = t
		goto n
	}
	if r != 1 {
		D = C
		H = r
		K = t
		goto h
	}
	o = C
	c = t
z:
	if base.F64_gt(c, float64(-1)) == 0 {
		goto o
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto o
	}
	g = base.I32_trunc_sat_f64_u(c)
A:
	if 2147483646 < uint32(g) {
		goto p
	}
	if base.F64_ne(c, base.F64_convert_i32_u(g)) != 0 {
		goto p
	}
	az = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(az) <= uint32(g) {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if uint32(aA) <= uint32(g) {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(A)+4))
	i = *(*int64)(unsafe.Add(a, uint32(k+aB+g<<3)))
	if i == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(i) {
		goto B
	}
	p = o
	q = 1
	l = 1
	e = c
	n = base.F64_reinterpret_i64(i)
i:
	if R != 72 {
		goto C
	}
	if q == 0 {
		goto q
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto r
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto r
	}
	h = base.I32_trunc_sat_f64_u(e)
D:
	if 2147483646 < uint32(h) {
		goto s
	}
	if base.F64_ne(e, base.F64_convert_i32_u(h)) != 0 {
		goto s
	}
	aE = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(aE) <= uint32(h) {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if uint32(aF) <= uint32(h) {
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(z)+4))
	j = *(*int64)(unsafe.Add(a, uint32(k+aG+h<<3)))
	if j == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(j) {
		goto E
	}
	s = 1
	u = base.F64_reinterpret_i64(j)
t:
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = l
	if l != 1 {
		goto F
	}
	if s != 1 {
		goto b
	}
	if base.F64_eq(n, u) != 0 {
		goto e
	}
b:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aN == 0 {
		goto G
	}
	ag = 2
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ag
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	bx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = by
	Fn10004(m, l0, b+16, b)
	a = m.M
j:
	m.G0 = b + 2560
	return
a:
	return
m:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aO == 0 {
		goto H
	}
	ai = 2
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ai
	aj = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	bz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bA
	Fn10004(m, l0, b+48, b+32)
	a = m.M
	goto j
k:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	bI = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	p = E
	q = 1
	l = a9
	e = L
	n = bI
	goto i
h:
	aY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a1
	Fn9878(m, b+2544, b+304, b+288)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	bG = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	p = D
	q = base.B2i32(H == 1)
	l = a2
	e = K
	n = bG
	goto i
n:
	if B&-129 != 67 {
		D = w
		H = x
		K = y
		goto h
	}
	if x != 1 {
		D = w
		H = x
		K = y
		goto h
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aX
	Fn9060(m, b+2544, b+336, b+320)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	E = w
	L = y
	goto k
v:
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ad
	U = f + 1
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	al = base.F64_reinterpret_i64(d)
	if B == 72 {
		o = U
		c = al
		goto z
	}
	w = U
	x = ad
	y = al
	goto n
w:
	G = int64(uint64(d)>>43) & 255
	ak = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto x
o:
	if base.F64_gt(c, float64(0)) != 0 {
		goto I
	}
	V = 0
J:
	g = V
	goto A
I:
	V = -1
	goto J
p:
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a8
	Fn9878(m, b+2544, b+272, b+256)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	E = o
	L = c
	goto k
c:
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(Q)
	ae = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ae
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a4
	Fn9424(m, b+2544, b+240, g)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	E = o
	L = c
	goto k
B:
	if i&4398046511104 == 0 {
		goto K
	}
	W = b + 2544
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(W))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	bH = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	I = a3
	am = bH
L:
	if base.I32_wrap_i64(I) != 0 {
		p = o
		q = 1
		l = I
		e = c
		n = am
		goto i
	}
	goto c
K:
	I = int64(uint64(i)>>43) & 255
	am = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto L
f:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	bK = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	s = bo
	u = bK
	goto t
q:
	bk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bn
	Fn9878(m, b+2544, b+192, b+176)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto f
C:
	if base.B2i32(R&-129 == 67)&q != 1 {
		goto q
	}
	bg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bj
	Fn9060(m, b+2544, b+224, b+208)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto f
r:
	if base.F64_gt(e, float64(0)) != 0 {
		goto M
	}
	X = 0
N:
	h = X
	goto D
M:
	X = -1
	goto N
s:
	bc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bf
	Fn9878(m, b+2544, b+160, b+144)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto f
d:
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(P)
	af = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = af
	bb = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bb
	Fn9424(m, b+2544, b+128, h)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto f
E:
	if j&4398046511104 == 0 {
		goto O
	}
	Y = b + 2544
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(Y))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	J = ba
	an = bJ
P:
	if base.I32_wrap_i64(J) != 0 {
		s = J
		u = an
		goto t
	}
	goto d
O:
	J = int64(uint64(j)>>43) & 255
	an = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto P
e:
	aa = *(*int32)(unsafe.Add(a, uint32(v)))
	if p < aa {
		f = p
		S = aa
		goto u
	}
	goto m
F:
	Z = base.I32_wrap_i64(s)
	F = base.I32_wrap_i64(l)
	if F&-129 != 67 {
		goto Q
	}
	if Z&-129 == 67 {
		goto R
	}
Q:
	if F != Z {
		goto b
	}
	if F != 4 {
		goto S
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bs
	aL = Fn10146(m, b+112, b+96)
	a = m.M
	if aL == 0 {
		goto e
	}
	goto b
S:
	if base.I32_trunc_sat_f64_u(n) == base.I32_trunc_sat_f64_u(u) {
		goto e
	}
	goto b
R:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bw
	aM = Fn10130(m, b+80, b+64)
	a = m.M
	if aM == 0 {
		goto b
	}
	goto e
G:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto j
H:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto j
}
func Fn4076(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, b, q, r, s, t, u, v, w, x, y, z, i, d, A, B int32
	var C, D, E, F, G, H, I, J, K, L, N, j, c, k, O, P int32
	var Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af int64
	var ag, ah, ai, aj, ak, al, am, an, l, ao, ap, aq, ar, e, as, at int64
	var au, av, aw, ax, ay, az, f, aA, aB, aC, aD, aE, aF, aG, aH, aI int64
	var aJ, aK, aL, aM, aN, aO, g, aP, aQ, aR, aS, aT, aU, aV, aW, aX int64
	var aY, aZ, a0, h, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, n, bb int64
	var bc, bd int64
	var be, bf, bg, bh, bi, bj, bk, bl, o, bm, bn, bo, bp, bq, br, bs float64
	var bt float64
	p = m.G0
	b = p - 2896
	m.G0 = b
	if 33030144 <= uint32(b+848) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(q-(b+848)) < 131073 {
		goto b
	}
	Fn8678(m, b+848)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = R
	Fn10157(m, b+832, b+544, 313864, 3654024)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	be = *(*float64)(unsafe.Add(a, uint32(b)+832))
	S = *(*int64)(unsafe.Add(a, uint32(b)+840))
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = U
	Fn10157(m, b+832, b+528, 313824, 3654096)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+840))
	bf = *(*float64)(unsafe.Add(a, uint32(b)+832))
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = X
	Fn10157(m, b+832, b+512, 313824, 3654168)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+840))
	bg = *(*float64)(unsafe.Add(a, uint32(b)+832))
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aa
	Fn10157(m, b+832, b+496, 313824, 3654240)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+840))
	bh = *(*float64)(unsafe.Add(a, uint32(b)+832))
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ad
	Fn10157(m, b+832, b+480, 313848, 3654312)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+840))
	bi = *(*float64)(unsafe.Add(a, uint32(b)+832))
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ag
	Fn10157(m, b+832, b+464, 313808, 3654384)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+840))
	bj = *(*float64)(unsafe.Add(a, uint32(b)+832))
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aj
	Fn10157(m, b+832, b+448, 313848, 3654456)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+840))
	bk = *(*float64)(unsafe.Add(a, uint32(b)+832))
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = am
	Fn10157(m, b+832, b+432, 313888, 3654528)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+840))
	bl = *(*float64)(unsafe.Add(a, uint32(b)+832))
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	d = i + l1
	l = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = l
	o = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = o
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ap
	Fn10157(m, b+800, b+416, 313872, 3654600)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ar
	Fn10157(m, b+784, b+400, 313912, 3654672)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e
	as = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ax
	Fn9876(m, b+768, b+384, b+368, b+352, b+336)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = az
	Fn10157(m, b+752, b+320, 313680, 3654744)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	aA = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aF
	Fn9876(m, b+736, b+304, b+288, b+272, b+256)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+744))
	bm = *(*float64)(unsafe.Add(a, uint32(b)+736))
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aI
	Fn10157(m, b+736, b+240, 313888, 3654816)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+744))
	bn = *(*float64)(unsafe.Add(a, uint32(b)+736))
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aK
	bo = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = bo
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aM
	Fn10157(m, b+720, b+224, 313800, 3654888)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aO
	Fn10157(m, b+704, b+208, 313680, 3654960)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	aP = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aU
	Fn9876(m, b+688, b+192, b+176, b+160, b+144)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	bp = *(*float64)(unsafe.Add(a, uint32(b)+688))
	aV = *(*int64)(unsafe.Add(a, uint32(b)+696))
	aW = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aW
	bq = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = bq
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aY
	Fn10157(m, b+672, b+128, 313800, 3655032)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a0
	Fn10157(m, b+656, b+112, 313680, 3655104)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a6
	Fn9876(m, b+592, b+96, b+80, b+64, b+48)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	br = *(*float64)(unsafe.Add(a, uint32(b)+592))
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a9
	Fn10157(m, b+592, b+32, 313664, 3655176)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	bs = *(*float64)(unsafe.Add(a, uint32(b)+592))
	ba = *(*int64)(unsafe.Add(a, uint32(b)+600))
	j = 13
	Fn9120(m, l0, j)
	a = m.M
	bt = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = i + base.I32_trunc_sat_f64_u(bt)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = bf
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = be
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = bg
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(V)
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = bh
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(Y)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = bi
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = bj
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(ae)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = bk
	*(*uint8)(unsafe.Add(a, uint32(c)+21)) = uint8(ah)
	*(*float64)(unsafe.Add(a, uint32(c)+80)) = bl
	*(*uint8)(unsafe.Add(a, uint32(c)+22)) = uint8(ak)
	*(*float64)(unsafe.Add(a, uint32(c)+96)) = bm
	*(*uint8)(unsafe.Add(a, uint32(c)+23)) = uint8(an)
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = bn
	*(*uint8)(unsafe.Add(a, uint32(c)+88)) = uint8(aG)
	*(*uint8)(unsafe.Add(a, uint32(c)+89)) = uint8(aJ)
	*(*uint8)(unsafe.Add(a, uint32(c)+90)) = uint8(aV)
	*(*uint8)(unsafe.Add(a, uint32(c)+91)) = uint8(a7)
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(ba)
	*(*float64)(unsafe.Add(a, uint32(c)+112)) = bp
	*(*float64)(unsafe.Add(a, uint32(c)+120)) = br
	*(*float64)(unsafe.Add(a, uint32(c)+128)) = bs
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(j)
	k = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[28])))
	if k != 0 {
		goto c
	}
	O = Fn10115(m, 315672)
	a = m.M
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(O)
	bb = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b))) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn9394(m, b+592, b+16, 2226624, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
d:
	m.G0 = b + 2896
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(k)
	goto d
}
func Fn4264(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aa, b, ab, ac, z, o, d, ad, A, ae, af, e, ag, ah, ai, aj int32
	var ak, al, am int32
	var f, B, C, p, an, ao, q, ap, D, aq, ar, as, at, au, E, av int64
	var r, F, aw, ax, ay, az, aA, aB, aC, aD, aE, k, G, H, I, J int64
	var aF, s, l, K, L, N, aG, t, O, P, Q, aH, u, aI, aJ, aK int64
	var aL, aM, aN, aO, aP, aQ, v, aR, n, R, S, T, aS, w, U, V int64
	var W, aT, x, X, Y, Z, aU, y, aV, aW, aX, aY, aZ, a0, a1, a2 int64
	var a3, a4, a5, a6 int64
	var g, a7, a8, a9, ba, h, c, bb, i, j float64
	aa = m.G0
	b = aa - 2512
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ab-(b+464)) < 131073 {
		goto h
	}
	Fn8678(m, b+464)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
h:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f
	B = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.I32_wrap_i64(B) != 0 {
		p = B
		goto o
	}
	C = 7
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
	p = C
o:
	an = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ao
	g = *(*float64)(unsafe.Add(a, uint32(l4)))
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	z = 3
	Fn9120(m, b+416, z)
	a = m.M
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+416))
	d = o + base.I32_trunc_sat_f64_u(a7)
	ad = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(q)
	ap = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(ap)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681743051058577408
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+432))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = a8
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(z)
	A = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[29])))
	if A != 0 {
		goto p
	}
	ae = Fn10115(m, 183896)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(ae)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = D
	aq = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = as
	Fn9394(m, b+368, b+208, 2170320, b+192)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
q:
	e = o + l1
	a9 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = a9
	at = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = au
	E = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = E
	av = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = av
	Fn10157(m, b+368, b+176, 101960, 2786208)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = r
	F = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = F
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aw
	ba = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = ba
	if base.I32_wrap_i64(r) != 9 {
		goto r
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ay
	Fn8799(m, b+368, b+144)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aA
s:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	h = *(*float64)(unsafe.Add(a, uint32(b)+416))
	G = *(*int64)(unsafe.Add(a, uint32(b)+424))
	H = G + -1
	if 3 < uint64(H) {
		goto b
	}
	switch base.I32_wrap_i64(H) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto t
	}
	I = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(I) {
		goto u
	}
	J = I
v:
	s = J
i:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = s
	c = *(*float64)(unsafe.Add(a, uint32(b)+448))
	l = *(*int64)(unsafe.Add(a, uint32(b)+456))
	K = l + -1
	if 3 < uint64(K) {
		goto c
	}
	switch base.I32_wrap_i64(K) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto w
	}
	L = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(L) {
		goto x
	}
	N = L
y:
	t = N
j:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = -536561674308400
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = t
	O = q + -1
	if 3 < uint64(O) {
		goto d
	}
	switch base.I32_wrap_i64(O) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto z
	}
	P = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(P) {
		goto A
	}
	Q = P
B:
	u = Q
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = u
	aI = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aN
	Fn9895(m, b+368, b+128, b+112, b+96, 5, b+296)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aO
	bb = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = bb
	aP = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aQ
	Fn10157(m, b+368, b+80, 149184, 2786352)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = v
	aR = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aR
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n
	i = *(*float64)(unsafe.Add(a, uint32(b)+416))
	R = v + -1
	if 3 < uint64(R) {
		goto e
	}
	switch base.I32_wrap_i64(R) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto C
	}
	S = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(S) {
		goto D
	}
	T = S
E:
	w = T
l:
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = w
	U = l + -1
	if 3 < uint64(U) {
		goto f
	}
	switch base.I32_wrap_i64(U) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto F
	}
	V = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(V) {
		goto G
	}
	W = V
H:
	x = W
m:
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = -536561674205504
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = x
	j = *(*float64)(unsafe.Add(a, uint32(l5)))
	X = p + -1
	if 3 < uint64(X) {
		goto g
	}
	switch base.I32_wrap_i64(X) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto I
	}
	Y = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(Y) {
		goto J
	}
	Z = Y
K:
	y = Z
n:
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = y
	aV = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a0
	Fn9895(m, b+368, b+64, b+48, b+32, 5, b+224)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if am == 0 {
		goto L
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a4
	Fn10004(m, l0, b+16, b)
	a = m.M
M:
	m.G0 = b + 2512
	return
a:
	return
p:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(A)
	goto q
r:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aC
	Fn10157(m, b+368, b+160, 46288, 2786280)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aE
	goto s
b:
	s = G<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto i
t:
	if base.F64_ge(h, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto b
	}
N:
	aF = Fn9997(m, h)
	a = m.M
	s = aF
	goto i
u:
	J = 9221120237041090560
	goto v
c:
	t = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto j
w:
	if base.F64_ge(c, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
O:
	aG = Fn9997(m, c)
	a = m.M
	t = aG
	goto j
x:
	N = 9221120237041090560
	goto y
d:
	u = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto k
z:
	if base.F64_ge(g, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto d
	}
P:
	aH = Fn9997(m, g)
	a = m.M
	u = aH
	goto k
A:
	Q = 9221120237041090560
	goto B
e:
	w = v<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto l
C:
	if base.F64_ge(i, float64(0)) == 0 {
		goto Q
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto e
	}
Q:
	aS = Fn9997(m, i)
	a = m.M
	w = aS
	goto l
D:
	T = 9221120237041090560
	goto E
f:
	x = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto m
F:
	if base.F64_ge(c, float64(0)) == 0 {
		goto R
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
R:
	aT = Fn9997(m, c)
	a = m.M
	x = aT
	goto m
G:
	W = 9221120237041090560
	goto H
g:
	y = p<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto n
I:
	if base.F64_ge(j, float64(0)) == 0 {
		goto S
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto g
	}
S:
	aU = Fn9997(m, j)
	a = m.M
	y = aU
	goto n
J:
	Z = 9221120237041090560
	goto K
L:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a6
	goto M
}
func Fn4409(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var J, b, K, L, N, O, P, c, Q, R, S, T, U, V, W, X int32
	var Y, Z, aa, ab, ac, ad, ae, af, ag, ah int32
	var d, h, ai, aj, i, j, ak, al, k, am, an, ao, ap, aq, e, ar int64
	var as, at, au, av, aw, l, ax, ay, n, az, aA, aB, aC, aD, aE, aF int64
	var aG, o, aH, aI, aJ, aK, aL, p, aM, q, r, aN, aO, s, t, f int64
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, u, v, aZ, a0, w, a1 int64
	var x, y, a2, a3, z, a4, g, A, B, a5, a6, a7, a8, a9, ba, bb int64
	var bc, bd, be int64
	var C, D, E, bf, F, G, H, I, bg, bh, bi, bj, bk float64
	J = m.G0
	b = J - 2832
	m.G0 = b
	if 33030144 <= uint32(b+784) {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(K-(b+784)) < 131073 {
		goto g
	}
	Fn8678(m, b+784)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
g:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d
	h = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(h+-1) {
		goto i
	}
	C = *(*float64)(unsafe.Add(a, uint32(l5)))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) != 1 {
		goto c
	}
j:
	E = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 37
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	c = P + l1
	bf = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = bf
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = k
	am = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = am
	Fn10157(m, b+720, b+528, 6328, 2692680)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aq
	Fn10157(m, b+688, b+512, 97528, 2692752)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e
	ar = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aw
	Fn9876(m, b+768, b+496, b+480, b+464, b+448)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if 1 < uint64(l+-1) {
		goto k
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+768))
	G = float64(0)
	if base.F64_gt(F, G)|base.F64_lt(F, G) != 1 {
		goto d
	}
l:
	w = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = w
	a1 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = a1
	if base.I32_wrap_i64(w) != 0 {
		goto h
	}
	bj = *(*float64)(unsafe.Add(a, uint32(b)+752))
	if base.I32_trunc_sat_f64_u(bj) != 0 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ae == 0 {
		goto m
	}
	x = 2
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = x
	y = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = x
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a3
	Fn10004(m, l0, b+304, b+288)
	a = m.M
b:
	m.G0 = b + 2832
	return
a:
	return
c:
	O = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if O == 0 {
		goto n
	}
	i = 2
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = i
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = al
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto b
i:
	if h == 0 {
		goto c
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aj
	N = Fn10003(m, b+544)
	a = m.M
	if N != 0 {
		goto j
	}
	goto c
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
d:
	n = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(n+-1) {
		goto o
	}
	H = *(*float64)(unsafe.Add(a, uint32(l6)))
	I = float64(0)
	if base.F64_gt(H, I)|base.F64_lt(H, I) != 1 {
		goto e
	}
f:
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ad == 0 {
		goto p
	}
	u = 2
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = u
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a0
	Fn10004(m, l0, b+48, b+32)
	a = m.M
	goto b
k:
	if l == 0 {
		goto d
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ay
	T = Fn10003(m, b+432)
	a = m.M
	if T != 0 {
		goto l
	}
	goto d
e:
	aB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aC
	Fn10157(m, b+752, b+256, 97528, 2692824)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aE
	W = Fn10129(m, b+240, 98296, 11)
	a = m.M
	if W == 0 {
		goto f
	}
	aF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aG
	o = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	bg = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = o
	aH = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aH
	Fn10157(m, b+704, b+224, 112280, 2692896)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aL
	Fn8774(m, b+624, b+208, b+192)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	bh = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if base.F64_eq(bh, float64(0)) != 0 {
		goto f
	}
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 37
	bi = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = bi
	p = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = p
	aM = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aM
	Fn10157(m, b+624, b+176, 6328, 2692968)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = q
	aN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aO
	Fn10157(m, b+624, b+160, 98312, 2693040)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = t
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = t
	aP = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aS
	Fn9876(m, b+672, b+144, b+128, b+112, b+96)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ac == 0 {
		goto q
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aW
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto b
o:
	if n == 0 {
		goto e
	}
	az = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aA
	U = Fn10003(m, b+272)
	a = m.M
	if U != 0 {
		goto f
	}
	goto e
q:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aY
	goto b
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
h:
	z = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	bk = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = z
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a4
	Fn10157(m, b+704, b+416, 6328, 2693112)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = g
	A = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = A
	a5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a8
	Fn9876(m, b+672, b+400, b+384, b+368, b+352)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ah == 0 {
		goto r
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bc
	Fn10004(m, l0, b+336, b+320)
	a = m.M
	goto b
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
r:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(l0))) = be
	goto b
}
func Fn4523(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var K, b, L, N, d, n, g, O, h, P, Q, R, S, T, U, V int32
	var W, o, p, i, X, Y, q, Z, aa, r, e, ab, ac, s, ad, ae int32
	var af, ag, j, ah, ai, aj, ak, t, f, u, al, am, an, ao int32
	var c, v, k, w, x, ap, aq, ar, as, at, au, av, aw, ax, ay, y int64
	var az, aA, aB, aC, aD, aE, aF, z, aG, aH, A, aI, aJ, aK, aL, aM int64
	var aN, aO, aP, B, aQ, aR, aS, aT, aU, aV, aW, C, D, l, aX, aY int64
	var aZ, a0, a1, a2, a3, a4, E, F, G, H, a5, a6, a7, a8, a9, ba int64
	var bb, I, bc, bd, be, bf, bg, bh, bi, bj, bk int64
	var bl, bm, bn, bo, J, bp, bq, br, bs, bt, bu, bv, bw, bx float64
	K = m.G0
	b = K - 2720
	m.G0 = b
	if 33030144 <= uint32(b+672) {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(L-(b+672)) < 131073 {
		goto b
	}
	Fn8678(m, b+672)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	n = Fn10114(m, l1, 1)
	a = m.M
	g = d + n
	bl = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = bl
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(v)
	if uint32(base.I32_wrap_i64(v)) < 3 {
		goto c
	}
	Fn10056(m, n)
	a = m.M
c:
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	h = d + O
	bm = *(*float64)(unsafe.Add(a, uint32(h)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = bm
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = k
	w = int64(*(*uint8)(unsafe.Add(a, uint32(h)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = w
	bn = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[30])))
	x = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[31]))))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = bn
	ap = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	as = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = x
	Fn9876(m, b+624, b+432, b+416, b+400, b+384)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = au
	Fn10157(m, b+608, b+368, 183536, 6184824)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aw
	Fn10157(m, b+592, b+352, 111736, 6184896)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ay
	S = *(*int32)(unsafe.Add(a, _consts[32]))
	T = Fn10113(m, S+8466, n)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(T)
	y = 6
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = y
	az = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aD
	Fn4506(m, l0, b+336, b+320, b+304)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aF
	Fn10157(m, b+512, b+288, 183536, 6184968)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = z
	bo = *(*float64)(unsafe.Add(a, uint32(b)+512))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = bo
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	o = d + W
	J = *(*float64)(unsafe.Add(a, uint32(o)+uint32(_consts[33])))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = J
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[34]))))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = base.I64_extend_i32_u(p) & 255
	Fn9120(m, b+512, 2)
	a = m.M
	aG = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aH
	bp = *(*float64)(unsafe.Add(a, uint32(b)+624))
	i = d + base.I32_trunc_sat_f64_u(bp)
	X = 195
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(X)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4695510448466821120
	Y = 1
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(Y)
	q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[35])))
	if q != 0 {
		goto d
	}
	Z = Fn10115(m, 901744)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(Z)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = A
	aI = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aK
	Fn9394(m, b+512, b+272, 2618664, b+256)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
e:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aM
	r = 4
	Fn9120(m, b+512, r)
	a = m.M
	aN = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aO
	bq = *(*float64)(unsafe.Add(a, uint32(b)+592))
	e = d + base.I32_trunc_sat_f64_u(bq)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = J
	ab = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(ab)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4683902491895529472
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(p)
	br = *(*float64)(unsafe.Add(a, uint32(b)+608))
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = br
	aP = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(aP)
	ac = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(ac)
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = 0
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(r)
	s = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36])))
	if s != 0 {
		goto f
	}
	ad = Fn10115(m, 901768)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(ad)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = B
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aS
	Fn9394(m, b+512, b+240, 2618736, b+224)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
g:
	if base.I32_wrap_i64(z) == 0 {
		goto h
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aW
	Fn9166(m, b+576, b+208, 97528, b+192, 6185040, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	j = d + ag
	bs = *(*float64)(unsafe.Add(a, uint32(j)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = bs
	C = int64(*(*uint8)(unsafe.Add(a, uint32(j)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = C
	D = int64(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[37]))))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = D
	bt = *(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[38])))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = bt
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	aX = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a0
	Fn9876(m, b+512, b+176, b+160, b+144, b+128)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a4
	Fn10157(m, b+512, b+112, 183536, 6185112)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = E
	Fn10157(m, b+512, b+96, 111736, 6185184)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = G
	a5 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a8
	Fn10157(m, b+512, b+80, 183536, 6185256)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	bu = *(*float64)(unsafe.Add(a, uint32(b)+512))
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	bv = *(*float64)(unsafe.Add(a, uint32(l4)))
	ba = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	t = 3
	Fn9120(m, b+544, t)
	a = m.M
	bw = *(*float64)(unsafe.Add(a, uint32(b)+544))
	f = d + base.I32_trunc_sat_f64_u(bw)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(a9)
	bb = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(bb)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(ba)
	bx = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = bx
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = bu
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = bv
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(t)
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[39])))
	if u != 0 {
		goto i
	}
	al = Fn10115(m, 901816)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(al)
	I = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	bc = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = be
	Fn9394(m, b+512, b+64, 2618808, b+48)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
j:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b))) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bk
	Fn9901(m, b+512, b+32, b+16, b)
	a = m.M
	an = m.ExcPending
	if an == 0 {
		m.G0 = b + 2720
		return
	}
a:
	return
d:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(q)
	goto e
f:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(s)
	goto g
h:
	Fn10017(m, 42, 96824)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(u)
	goto j
}
func Fn5223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ak, b, al, am, an, z, ao, ap, A, aq, d, B, f, ar, g, q int32
	var as, C, D, E, at, au, F, h, av, i, r, aw, G, H, I, ax int32
	var ay, c, J, j, az, k, s, aA, K, L, N, aB, aC, O, l, aD int32
	var n, t, aE, P, Q, R, aF, aG, S, o, aH, p, u, aI, T, U int32
	var V, aJ, aK, aL, aM int32
	var e, aN, aO, W, aP, aQ, aR, aS, aT, aU, aV, aW, v, w, X, Y int64
	var Z, aa, aX, aY, aZ, a0, a1, a2, ab, ac, a3, a4, a5, a6, a7, a8 int64
	var a9, ba, x, y, ad, ae, bb, bc, bd, be, bf, bg, af, ag, bh, bi int64
	var bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by int64
	var bz, bA, ah int64
	var ai, aj, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK float64
	ak = m.G0
	b = ak - 2528
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(al-(b+480)) < 131073 {
		goto c
	}
	Fn8678(m, b+480)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	aN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aO
	Fn10157(m, b+464, b+336, 135208, 3804216)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if 1 < uint64(W+-1) {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	ai = *(*float64)(unsafe.Add(a, uint32(b)+464))
	aj = float64(0)
	if base.F64_gt(ai, aj)|base.F64_lt(ai, aj) == 1 {
		d = z
		goto d
	}
	c = z
b:
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a6
	J = 0
	bF = *(*float64)(unsafe.Add(a, uint32(l2)))
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a7 == 7 {
		goto k
	}
	j = J
l:
	if j == 0 {
		k = J
		goto m
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = az
m:
	if k == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[40])))
	if int32(uint32(s)>>16) != k {
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	K = c + aA
	L = s & 65535
	N = L << 3
	a8 = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a8
	bG = *(*float64)(unsafe.Add(a, uint32(K+N+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = bG
n:
	x = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = x
	ad = 4683236187849097216
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ad
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = y
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ad
	Fn9870(m, b+400, b+160, b+144, b+128)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	O = 0
	bH = *(*float64)(unsafe.Add(a, uint32(l2)))
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bd == 7 {
		goto o
	}
	l = O
p:
	if l == 0 {
		n = O
		goto q
	}
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = aD
q:
	if n == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[41])))
	if int32(uint32(t)>>16) != n {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	P = c + aE
	Q = t & 65535
	R = Q << 3
	be = int64(*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = be
	bI = *(*float64)(unsafe.Add(a, uint32(P+R+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = bI
r:
	af = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = af
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bi
	Fn9881(m, b+400, b+96, b+80)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bk
	S = 0
	bJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bl == 7 {
		goto s
	}
	o = S
t:
	if o == 0 {
		p = S
		goto u
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = aH
u:
	if p == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[42])))
	if int32(uint32(u)>>16) != p {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	T = c + aI
	U = u & 65535
	V = U << 3
	bm = int64(*(*uint8)(unsafe.Add(a, uint32(T+U+V&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bm
	bK = *(*float64)(unsafe.Add(a, uint32(T+V+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = bK
v:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bs
	Fn10157(m, b+416, b+48, 127048, 3804648)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bw = *(*int64)(unsafe.Add(a, uint32(l2)))
	bx = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b))) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bv
	Fn9870(m, b+400, b+32, b+16, b)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aM == 0 {
		goto w
	}
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bA
x:
	m.G0 = b + 2528
	return
a:
	return
d:
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aS
	B = 0
	bB = *(*float64)(unsafe.Add(a, uint32(l2)))
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aT == 7 {
		goto y
	}
	f = B
z:
	if f == 0 {
		g = B
		goto A
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(d+f)+6)))
	g = ar
A:
	if g == 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(d+g<<2&28)+uint32(_consts[43])))
	if int32(uint32(q)>>16) != g {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(d+f)+12))
	C = d + as
	D = q & 65535
	E = D << 3
	aU = int64(*(*uint8)(unsafe.Add(a, uint32(C+D+E&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aU
	bC = *(*float64)(unsafe.Add(a, uint32(C+E+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = bC
B:
	v = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = v
	X = 4683885724343205888
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = X
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Y
	Z = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Z
	aa = 2
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = w
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Z
	Fn9876(m, b+400, b+288, b+272, b+256, b+240)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	F = 0
	bD = *(*float64)(unsafe.Add(a, uint32(l2)))
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aZ == 7 {
		goto C
	}
	h = F
D:
	if h == 0 {
		i = F
		goto E
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(d+h)+6)))
	i = av
E:
	if i == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(d+i<<2&28)+uint32(_consts[44])))
	if int32(uint32(r)>>16) != i {
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d+h)+12))
	G = d + aw
	H = r & 65535
	I = H << 3
	a0 = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a0
	bE = *(*float64)(unsafe.Add(a, uint32(G+I+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = bE
F:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ab
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a4
	Fn9881(m, b+400, b+208, b+192)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	c = d
	goto b
j:
	if W == 0 {
		ao = *(*int32)(unsafe.Add(a, _consts[1]))
		c = ao
		goto b
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aQ
	ap = 0
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	aq = Fn10003(m, b+320)
	a = m.M
	if aq == ap {
		c = A
		goto b
	}
	d = A
	goto d
y:
	f = base.I32_trunc_sat_f64_u(bB)
	goto z
h:
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aW
	Fn9162(m, b+400, b+304, 444072, 3804288)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto B
C:
	h = base.I32_trunc_sat_f64_u(bD)
	goto D
i:
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a2
	Fn9162(m, b+400, b+224, 444040, 3804360)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto F
k:
	j = base.I32_trunc_sat_f64_u(bF)
	goto l
e:
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ba
	Fn9162(m, b+400, b+176, 444072, 3804432)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto n
o:
	l = base.I32_trunc_sat_f64_u(bH)
	goto p
f:
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bg
	Fn9162(m, b+400, b+112, 444040, 3804504)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto r
s:
	o = base.I32_trunc_sat_f64_u(bJ)
	goto t
g:
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bo
	Fn9162(m, b+400, b+64, 443768, 3804576)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto v
w:
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(l0))) = ah
	goto x
}
func Fn5359(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aa, b, ab, ac, z, o, d, ad, A, ae, af, e, ag, ah, ai, aj int32
	var ak, al, am int32
	var f, B, C, p, an, ao, q, ap, D, aq, ar, as, at, au, E, av int64
	var r, F, aw, ax, ay, az, aA, aB, aC, aD, aE, k, G, H, I, J int64
	var aF, s, l, K, L, N, aG, t, O, P, Q, aH, u, aI, aJ, aK int64
	var aL, aM, aN, aO, aP, aQ, v, aR, n, R, S, T, aS, w, U, V int64
	var W, aT, x, X, Y, Z, aU, y, aV, aW, aX, aY, aZ, a0, a1, a2 int64
	var a3, a4, a5, a6 int64
	var g, a7, a8, a9, ba, h, c, bb, i, j float64
	aa = m.G0
	b = aa - 2512
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ab-(b+464)) < 131073 {
		goto h
	}
	Fn8678(m, b+464)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
h:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f
	B = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.I32_wrap_i64(B) != 0 {
		p = B
		goto o
	}
	C = 7
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
	p = C
o:
	an = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ao
	g = *(*float64)(unsafe.Add(a, uint32(l4)))
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	z = 3
	Fn9120(m, b+416, z)
	a = m.M
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+416))
	d = o + base.I32_trunc_sat_f64_u(a7)
	ad = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(q)
	ap = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(ap)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681592967721385984
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+432))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = a8
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(z)
	A = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[45])))
	if A != 0 {
		goto p
	}
	ae = Fn10115(m, 182416)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(ae)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = D
	aq = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = as
	Fn9394(m, b+368, b+208, 2168736, b+192)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
q:
	e = o + l1
	a9 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = a9
	at = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = au
	E = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = E
	av = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = av
	Fn10157(m, b+368, b+176, 99776, 2779224)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = r
	F = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = F
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aw
	ba = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = ba
	if base.I32_wrap_i64(r) != 9 {
		goto r
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ay
	Fn8799(m, b+368, b+144)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aA
s:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	h = *(*float64)(unsafe.Add(a, uint32(b)+416))
	G = *(*int64)(unsafe.Add(a, uint32(b)+424))
	H = G + -1
	if 3 < uint64(H) {
		goto b
	}
	switch base.I32_wrap_i64(H) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto t
	}
	I = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(I) {
		goto u
	}
	J = I
v:
	s = J
i:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = s
	c = *(*float64)(unsafe.Add(a, uint32(b)+448))
	l = *(*int64)(unsafe.Add(a, uint32(b)+456))
	K = l + -1
	if 3 < uint64(K) {
		goto c
	}
	switch base.I32_wrap_i64(K) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto w
	}
	L = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(L) {
		goto x
	}
	N = L
y:
	t = N
j:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = -536561674308400
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = t
	O = q + -1
	if 3 < uint64(O) {
		goto d
	}
	switch base.I32_wrap_i64(O) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto z
	}
	P = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(P) {
		goto A
	}
	Q = P
B:
	u = Q
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = u
	aI = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aN
	Fn9895(m, b+368, b+128, b+112, b+96, 5, b+296)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aO
	bb = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = bb
	aP = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aQ
	Fn10157(m, b+368, b+80, 146384, 2779368)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = v
	aR = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aR
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n
	i = *(*float64)(unsafe.Add(a, uint32(b)+416))
	R = v + -1
	if 3 < uint64(R) {
		goto e
	}
	switch base.I32_wrap_i64(R) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto C
	}
	S = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(S) {
		goto D
	}
	T = S
E:
	w = T
l:
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = w
	U = l + -1
	if 3 < uint64(U) {
		goto f
	}
	switch base.I32_wrap_i64(U) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto F
	}
	V = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(V) {
		goto G
	}
	W = V
H:
	x = W
m:
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = -536561674208304
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = x
	j = *(*float64)(unsafe.Add(a, uint32(l5)))
	X = p + -1
	if 3 < uint64(X) {
		goto g
	}
	switch base.I32_wrap_i64(X) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto I
	}
	Y = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(Y) {
		goto J
	}
	Z = Y
K:
	y = Z
n:
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = y
	aV = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a0
	Fn9895(m, b+368, b+64, b+48, b+32, 5, b+224)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if am == 0 {
		goto L
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a4
	Fn10004(m, l0, b+16, b)
	a = m.M
M:
	m.G0 = b + 2512
	return
a:
	return
p:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(A)
	goto q
r:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aC
	Fn10157(m, b+368, b+160, 46288, 2779296)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aE
	goto s
b:
	s = G<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto i
t:
	if base.F64_ge(h, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto b
	}
N:
	aF = Fn9997(m, h)
	a = m.M
	s = aF
	goto i
u:
	J = 9221120237041090560
	goto v
c:
	t = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto j
w:
	if base.F64_ge(c, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
O:
	aG = Fn9997(m, c)
	a = m.M
	t = aG
	goto j
x:
	N = 9221120237041090560
	goto y
d:
	u = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto k
z:
	if base.F64_ge(g, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto d
	}
P:
	aH = Fn9997(m, g)
	a = m.M
	u = aH
	goto k
A:
	Q = 9221120237041090560
	goto B
e:
	w = v<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto l
C:
	if base.F64_ge(i, float64(0)) == 0 {
		goto Q
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto e
	}
Q:
	aS = Fn9997(m, i)
	a = m.M
	w = aS
	goto l
D:
	T = 9221120237041090560
	goto E
f:
	x = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto m
F:
	if base.F64_ge(c, float64(0)) == 0 {
		goto R
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
R:
	aT = Fn9997(m, c)
	a = m.M
	x = aT
	goto m
G:
	W = 9221120237041090560
	goto H
g:
	y = p<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto n
I:
	if base.F64_ge(j, float64(0)) == 0 {
		goto S
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto g
	}
S:
	aU = Fn9997(m, j)
	a = m.M
	y = aU
	goto n
J:
	Z = 9221120237041090560
	goto K
L:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a6
	goto M
}
func Fn5426(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Z, b, aa, ab, t, c, e, ac, f, n, ad, u, v, w, ae, af int32
	var x, g, ag, h, o, ah, y, z, A, ai, B, i, aj, j, p, ak int32
	var C, D, E, al, am, an, ao, ap, aq, ar, q, r, as, at, F, k int32
	var au, l, s, av, G, H, I, aw, ax int32
	var d, ay, az, aA, aB, J, K, L, N, aC, aD, aE, aF, aG, aH, aI int64
	var aJ, aK, aL, aM, aN, O, aO, aP, aQ, P, aR, aS, aT, aU, aV, aW int64
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, Q, a9, ba, bb int64
	var bc, bd, be, bf, R, S, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp int64
	var T, U, V, W, bq, br int64
	var bs, bt, bu, bv, bw, bx, X, Y, by, bz float64
	Z = m.G0
	b = Z - 2672
	m.G0 = b
	if 33030144 <= uint32(b+624) {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aa-(b+624)) < 131073 {
		goto b
	}
	Fn8678(m, b+624)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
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
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	t = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	bs = *(*float64)(unsafe.Add(a, uint32(l1)))
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ay == 7 {
		goto j
	}
	e = t
k:
	if e == 0 {
		f = t
		goto l
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = ac
l:
	if f == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[46])))
	if int32(uint32(n)>>16) != f {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	u = c + ad
	v = n & 65535
	w = v << 3
	az = int64(*(*uint8)(unsafe.Add(a, uint32(u+v+w&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = az
	bt = *(*float64)(unsafe.Add(a, uint32(u+w+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bt
m:
	J = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = K
	L = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = L
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = J
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aC
	Fn9870(m, b+512, b+400, b+384, b+368)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	x = 0
	bu = *(*float64)(unsafe.Add(a, uint32(l1)))
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aE == 7 {
		goto n
	}
	g = x
o:
	if g == 0 {
		h = x
		goto p
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = ag
p:
	if h == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[47])))
	if int32(uint32(o)>>16) != h {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	y = c + ah
	z = o & 65535
	A = z << 3
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aF
	bv = *(*float64)(unsafe.Add(a, uint32(y+A+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bv
q:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aJ
	B = 0
	bw = *(*float64)(unsafe.Add(a, uint32(l1)))
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aK == 7 {
		goto r
	}
	i = B
s:
	if i == 0 {
		j = B
		goto t
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aj
t:
	if j == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[48])))
	if int32(uint32(p)>>16) != j {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	C = c + ak
	D = p & 65535
	E = D << 3
	aL = int64(*(*uint8)(unsafe.Add(a, uint32(C+D+E&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aL
	bx = *(*float64)(unsafe.Add(a, uint32(C+E+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bx
u:
	O = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = O
	aO = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aO
	if base.I32_wrap_i64(O) != 6 {
		goto v
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aQ
	Fn8778(m, b+480, b+256)
	a = m.M
	P = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if 1 < uint64(P+-1) {
		goto w
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+480))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) == 1 {
		goto f
	}
g:
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	q = Fn10049(m, ar, 72)
	a = m.M
	r = c + q
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = q + 16
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	Q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(q)
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bc = *(*int64)(unsafe.Add(a, uint32(l1)))
	bd = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bb
	Fn9302(m, b+560, b+160, b+144, b+128)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
x:
	be = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bf
y:
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = R
	S = 4688988832685621248
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = S
	bg = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	bk = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bi
	Fn9876(m, l0, b+112, b+96, b+80, b+64)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	F = 0
	by = *(*float64)(unsafe.Add(a, uint32(l1)))
	bm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bm == 7 {
		goto z
	}
	k = F
A:
	if k == 0 {
		l = F
		goto B
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = au
B:
	if l == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[50])))
	if int32(uint32(s)>>16) != l {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	G = c + av
	H = s & 65535
	I = H << 3
	bn = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bn
	bz = *(*float64)(unsafe.Add(a, uint32(G+I+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bz
i:
	T = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = U
	V = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = V
	W = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	bq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	br = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bq
	Fn9870(m, b+512, b+32, b+16, b)
	a = m.M
	ax = m.ExcPending
	if ax == 0 {
		m.G0 = b + 2672
		return
	}
a:
	return
j:
	e = base.I32_trunc_sat_f64_u(bs)
	goto k
c:
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aB
	Fn9162(m, b+512, b+416, 268080, 3506856)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto m
n:
	g = base.I32_trunc_sat_f64_u(bu)
	goto o
d:
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aH
	Fn9162(m, b+512, b+352, 305416, 3506928)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto q
r:
	i = base.I32_trunc_sat_f64_u(bw)
	goto s
e:
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aN
	Fn9162(m, b+512, b+336, 306344, 3507000)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto u
v:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a2
	Fn10157(m, b+528, b+320, 207472, 6207648)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a8
	Fn9870(m, b+576, b+304, b+288, b+272)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto y
f:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aU
	Fn10157(m, b+544, b+224, 207472, 3507072)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a0
	Fn9870(m, b+560, b+208, b+192, b+176)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto x
w:
	if P == 0 {
		goto g
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aS
	am = Fn10003(m, b+240)
	a = m.M
	if am == 0 {
		goto g
	}
	goto f
z:
	k = base.I32_trunc_sat_f64_u(by)
	goto A
h:
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bp
	Fn9162(m, b+512, b+48, 268080, 3507144)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn5947(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Z, b, aa, ab, g, c, h, e, ac, ad, ae, d, af, ag, ah, i int32
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var j, aM, aN, f, k, l, n, o, p, q, r, s, t, u, v, w int64
	var x, y, z, A, B, C, D, E, F, G, H, I, aO, aP, J, K int64
	var L, N, O, P, Q, R, S, T, U, V, W, aQ, aR, aS, aT, X int64
	var Y, aU, aV int64
	var aW, aX, aY, aZ float64
	Z = m.G0
	b = Z - 2736
	m.G0 = b
	if 33030144 <= uint32(b+688) {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aa-(b+688)) < 131073 {
		goto d
	}
	Fn8678(m, b+688)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 37
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(l1)
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	c = g + l1
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+480)))
	if h|128 != 195 {
		goto c
	}
	aW = *(*float64)(unsafe.Add(a, uint32(c)+472))
	e = g + base.I32_trunc_sat_f64_u(aW)
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if ac != 1 {
		goto c
	}
	if h != 195 {
		goto e
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	d = ad
f:
	if d&65503 == 91 {
		goto g
	}
	if 101 < d {
		goto h
	}
	switch d + -43 {
	case 0, 2:
		goto i
	default:
	case 3:
		goto j
	case 5:
		goto k
	}
l:
	if uint32(d+-49) < 9 {
		goto m
	}
	if 72 < d {
		goto n
	}
	if d == 34 {
		goto o
	}
	if d != 39 {
		goto c
	}
o:
	Fn5927(m, b+352, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aN
	ag = Fn10129(m, b+160, 136408, 1)
	a = m.M
	ah = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+448)) = uint8(ah)
	i = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+432)) = uint8(i)
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+424)) = f
	*(*float64)(unsafe.Add(a, uint32(c)+440)) = base.F64_convert_i32_s(ag)
	Fn10056(m, l1)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+416)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = 4658498825491578880
	Fn10056(m, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
b:
	m.G0 = b + 2736
	return
a:
	return
g:
	Fn5927(m, b+656, l1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = X
	Y = 4689163929912344576
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	aU = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aV
	Fn5928(m, l0, l1, b+48, b+32)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
c:
	Fn5927(m, b+672, l1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aR
	Fn5930(m, b+336, l1, b+16)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b))) = aT
	Fn10015(m, b)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	d = ae
	goto f
p:
	Fn5927(m, b+624, l1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	R = 4693146567186579456
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = R
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = S
	Fn5929(m, b+624, l1, b+96)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	T = 4693146704625532928
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = T
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = U
	V = 9218868437227405312
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = V
	W = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = W
	Fn5928(m, l0, l1, b+80, b+64)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
m:
	Fn5927(m, b+624, l1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+624))
	P = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*uint8)(unsafe.Add(a, uint32(c)+432)) = uint8(P)
	*(*float64)(unsafe.Add(a, uint32(c)+424)) = aZ
	if uint32(base.I32_wrap_i64(P)) < 3 {
		goto q
	}
	Fn10056(m, l1)
	a = m.M
q:
	aD = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+416)) = uint8(aD)
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = 4693146361028149248
	Fn10056(m, l1)
	a = m.M
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	goto b
k:
	Fn5927(m, b+624, l1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aY = *(*float64)(unsafe.Add(a, uint32(b)+624))
	N = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*uint8)(unsafe.Add(a, uint32(c)+432)) = uint8(N)
	*(*float64)(unsafe.Add(a, uint32(c)+424)) = aY
	if uint32(base.I32_wrap_i64(N)) < 3 {
		goto r
	}
	Fn10056(m, l1)
	a = m.M
r:
	aB = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+416)) = uint8(aB)
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = 4693146292308672512
	Fn10056(m, l1)
	a = m.M
	O = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	goto b
j:
	Fn5927(m, b+624, l1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	aX = *(*float64)(unsafe.Add(a, uint32(b)+624))
	K = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*uint8)(unsafe.Add(a, uint32(c)+432)) = uint8(K)
	*(*float64)(unsafe.Add(a, uint32(c)+424)) = aX
	if uint32(base.I32_wrap_i64(K)) < 3 {
		goto s
	}
	Fn10056(m, l1)
	a = m.M
s:
	az = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+416)) = uint8(az)
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = 4693146086150242304
	Fn10056(m, l1)
	a = m.M
	L = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
	goto b
i:
	Fn5927(m, b+464, l1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aP
	av = Fn10129(m, b+320, 6344, 1)
	a = m.M
	if av == 0 {
		goto t
	}
	aw = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+464)) = uint8(aw)
	*(*int64)(unsafe.Add(a, uint32(c)+456)) = -4616189618054758400
t:
	ax = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+416)) = uint8(ax)
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = 4677985470070652928
	Fn10056(m, l1)
	a = m.M
	J = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	goto b
u:
	Fn5927(m, b+624, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	D = 4693146017430765568
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = D
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = E
	Fn5929(m, b+624, l1, b+304)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	F = 4681373615151644672
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = F
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = G
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = H
	I = 2
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = I
	Fn5928(m, l0, l1, b+288, b+272)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
v:
	Fn5927(m, b+624, l1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	x = 4693145948711288832
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = x
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = y
	Fn5929(m, b+624, l1, b+256)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	z = 4681373615151644672
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = z
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = A
	B = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = B
	C = 2
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = C
	Fn5928(m, l0, l1, b+240, b+224)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
w:
	Fn5927(m, b+624, l1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	r = 4693145879991812096
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = s
	Fn5929(m, b+624, l1, b+208)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	t = 4648066659167240192
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = t
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = u
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = v
	w = 7
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = w
	Fn5928(m, l0, l1, b+192, b+176)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
h:
	if d == 102 {
		goto u
	}
	if d == 110 {
		goto w
	}
	if d == 116 {
		goto v
	}
	goto l
n:
	if d == 73 {
		goto p
	}
	if d != 78 {
		goto c
	}
	Fn5927(m, b+624, l1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	k = 4693146842064486400
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = k
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	Fn5929(m, b+624, l1, b+144)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	n = 4693146704625532928
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = n
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = o
	p = 9221120237041090560
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = p
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	Fn5928(m, l0, l1, b+128, b+112)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6152(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var Q, b, R, S, c, g, T, p, U, q, h, V, W, X, Y, Z int32
	var aa, l, ab, r, e, s, t, ac, ad, u, d, ae, af, v, ag, ah int32
	var ai, aj, i, ak, al, am, an, w, n, ao, ap int32
	var x, y, aq, o, ar, z, A, as, j, at, au, av, aw, ax, ay, az int64
	var f, aA, aB, aC, aD, aE, aF, aG, aH, B, aI, aJ, aK, aL, aM, C int64
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, k, D, E, aY, aZ int64
	var a0, a1, F, a2, a3, a4, a5, a6, a7, a8, G, H, I, J, K, a9 int64
	var L, N, ba, bb, bc, bd, O int64
	var be, bf, P, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp float64
	_ = Y
	Q = m.G0
	b = Q - 2928
	m.G0 = b
	if 33030144 <= uint32(b+880) {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(R-(b+880)) < 131073 {
		goto b
	}
	Fn8678(m, b+880)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = x
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	g = c + l1
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	p = c + T
	be = *(*float64)(unsafe.Add(a, uint32(p)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = be
	y = int64(*(*uint8)(unsafe.Add(a, uint32(p)+1120)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = y
	aq = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aq
	Fn10157(m, b+848, b+528, 487464, 6062784)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	o = 37
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = o
	bf = *(*float64)(unsafe.Add(a, uint32(b)+848))
	ar = *(*int64)(unsafe.Add(a, uint32(b)+856))
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	P = base.F64_convert_i32_u(q)
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = P
	h = c + q
	z = int64(*(*uint8)(unsafe.Add(a, uint32(h)+256)))
	bg = *(*float64)(unsafe.Add(a, uint32(h)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ar
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = P
	A = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[51]))))
	bh = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[52])))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = z
	as = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = as
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = j
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = A
	av = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = av
	Fn9876(m, b+752, b+512, b+496, b+480, b+464)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = az
	Fn9886(m, b+736, b+448, b+432)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, _consts[32]))
	Y = Fn10113(m, X+7316, l1)
	a = m.M
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = f
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f
	aA = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f
	aC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aD
	Fn6148(m, b+704, b+416, Z, b+400, b+384, b+368)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+712))
	bi = *(*float64)(unsafe.Add(a, uint32(b)+704))
	l = Fn10106(m, 0, 2)
	a = m.M
	aF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aG
	Fn10157(m, b+704, b+352, 128032, 6062856)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	bj = *(*float64)(unsafe.Add(a, uint32(b)+704))
	aH = *(*int64)(unsafe.Add(a, uint32(b)+712))
	r = 3
	Fn9120(m, b+704, r)
	a = m.M
	bk = *(*float64)(unsafe.Add(a, uint32(b)+704))
	e = c + base.I32_trunc_sat_f64_u(bk)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(aH)
	s = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(s)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = bj
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 4695880296690614272
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(r)
	t = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[53])))
	if t != 0 {
		goto d
	}
	ac = Fn10115(m, 888912)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(ac)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = B
	aI = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aK
	Fn9394(m, b+608, b+336, 2602824, b+320)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
e:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aM
	Fn10112(m, l, 0, b+304)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+l))) = 1
	u = 4
	Fn9120(m, b+688, u)
	a = m.M
	bl = *(*float64)(unsafe.Add(a, uint32(b)+688))
	d = c + base.I32_trunc_sat_f64_u(bl)
	ae = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ae)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(aE)
	af = 1864
	*(*uint16)(unsafe.Add(a, uint32(d)+18)) = uint16(af)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = bi
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4695882289555439616
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = base.F64_convert_i32_u(l)
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 0
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(u)
	v = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54])))
	if v != 0 {
		goto f
	}
	ag = Fn10115(m, 888952)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(ag)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = C
	aN = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aP
	Fn9394(m, b+608, b+288, 2602896, b+272)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
g:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aX
	Fn9876(m, b+608, b+256, b+240, b+224, b+208)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	i = c + aj
	bm = *(*float64)(unsafe.Add(a, uint32(i)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = bm
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = k
	D = int64(*(*uint8)(unsafe.Add(a, uint32(i)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = D
	bn = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[55])))
	E = int64(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[56]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = bn
	aY = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = E
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aZ
	Fn9876(m, b+816, b+192, b+176, b+160, b+144)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if F == 0 {
		goto h
	}
	if F != 7 {
		goto c
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if base.I32_trunc_sat_f64_u(bo) != 0 {
		goto c
	}
h:
	Fn10017(m, 42, 97192)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(t)
	goto e
f:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(v)
	goto g
c:
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a3
	Fn10157(m, b+800, b+128, 183536, 6062928)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a5
	Fn10157(m, b+608, b+112, 111736, 6063000)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = a6
	bp = *(*float64)(unsafe.Add(a, uint32(b)+608))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = bp
	w = 0
	n = Fn10106(m, w, 2)
	a = m.M
	a7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a8
	Fn10109(m, n, w, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+n))) = 1
	G = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = G
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(n)
	I = 72
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = I
	J = 6
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = J
	K = 7
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a9
	Fn8869(m, b+608, b+80, b+64, b+48)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = N
	ba = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bd
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	Fn9901(m, b+608, b+32, b+16, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	O = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	m.G0 = b + 2928
	return
}
func Fn6692(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var O, b, P, Q, e, c, l, n, R, S, j, o, f, T, U, p int32
	var V, W, q, g, r, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int32
	var ai, h, i, s, t, aj, ak, al, am int32
	var d, u, an, v, w, ao, ap, aq, ar, as, x, y, at, au, av, aw int64
	var ax, ay, az, aA, aB, aC, aD, z, aE, aF, aG, A, aH, aI, B, aJ int64
	var aK, C, aL, aM, aN, aO, aP, aQ, D, aR, aS, E, aT, aU, aV, aW int64
	var aX, aY, aZ, a0, F, a1, a2, a3, a4, a5, a6, a7, G, H, a8, a9 int64
	var ba, bb, bc, bd, k int64
	var be, I, bf, J, K, bg, L, bh, bi, bj, bk, bl, bm, N, bn, bo float64
	var bp, bq float64
	O = m.G0
	b = O - 2768
	m.G0 = b
	if 33030144 <= uint32(b+720) {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(P-(b+720)) < 131073 {
		goto c
	}
	Fn8678(m, b+720)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
c:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	c = e + l1
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(l)
	n = e + l
	u = int64(*(*uint8)(unsafe.Add(a, uint32(n)+1120)))
	be = *(*float64)(unsafe.Add(a, uint32(n)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = u
	an = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = an
	Fn10157(m, b+672, b+416, 487464, 6011088)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 37
	I = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = I
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 2
	bf = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.I32_trunc_sat_f64_u(bf) != 0 {
		goto g
	}
	J = float64(0)
h:
	if S == 7 {
		goto i
	}
	K = float64(1)
j:
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = K
	j = Fn10106(m, 0, 2)
	a = m.M
	o = 3
	Fn9120(m, b+624, o)
	a = m.M
	bg = *(*float64)(unsafe.Add(a, uint32(b)+624))
	f = e + base.I32_trunc_sat_f64_u(bg)
	T = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(T)
	U = 1799
	*(*uint16)(unsafe.Add(a, uint32(f)+17)) = uint16(U)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4688354277037441024
	v = 0
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = v
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[57])))
	if p != 0 {
		goto k
	}
	V = Fn10115(m, 884056)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(V)
	w = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = w
	ao = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aq
	Fn9394(m, b+496, b+400, 2598072, b+384)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
l:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = as
	Fn10112(m, j, 0, b+368)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+j))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 72
	L = base.F64_convert_i32_u(j)
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = L
	q = 4
	Fn9120(m, b+592, q)
	a = m.M
	bh = *(*float64)(unsafe.Add(a, uint32(b)+592))
	g = e + base.I32_trunc_sat_f64_u(bh)
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 122161091
	x = 0
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4695840508113584128
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = L
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = x
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(q)
	r = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[58])))
	if r != 0 {
		goto m
	}
	X = Fn10115(m, 884096)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(X)
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = y
	at = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = av
	Fn9394(m, b+496, b+352, 2598144, b+336)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
n:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aD
	Fn9876(m, b+496, b+320, b+304, b+288, b+272)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	bi = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bi
	z = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = z
	aE = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aE
	Fn10157(m, b+688, b+256, 596760, 6011160)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aG
	bj = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = bj
	A = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = A
	aH = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aH
	Fn10157(m, b+640, b+240, 248384, 6011232)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if aI != 1 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 1
	bk = *(*float64)(unsafe.Add(a, uint32(b)+640))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_add(bk, float64(1))
p:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if aL != 1 {
		goto d
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if aM != 1 {
		goto d
	}
	bl = *(*float64)(unsafe.Add(a, uint32(b)+688))
	bm = *(*float64)(unsafe.Add(a, uint32(b)+464))
	if base.F64_gt(bl, bm) != 0 {
		goto e
	}
b:
	am = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(am)
	k = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = k
	Fn10056(m, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	m.G0 = b + 2768
	return
a:
	return
g:
	J = float64(1)
	goto h
i:
	K = J
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(p)
	goto l
m:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(r)
	goto n
o:
	B = 1
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = B
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aK
	C = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = B
	Fn9558(m, b+464, b+224, b+208)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto p
e:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = I
	D = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = D
	N = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = N
	if D != 72 {
		goto q
	}
	af = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(N))+12))
	if af == 0 {
		goto r
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	Fn10157(m, b+560, b+96, 111680, 6011304)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	bn = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = bn
	E = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = E
	aT = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	aX = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aX
	Fn9870(m, b+576, b+80, b+64, b+48)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
f:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a5
	goto b
d:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aQ
	ad = Fn10149(m, b+192, b+176)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 1 {
		goto b
	}
	goto e
q:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a7
	Fn10157(m, b+496, b+160, 111680, 6321408)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	bp = *(*float64)(unsafe.Add(a, uint32(b)+496))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = bp
	G = *(*int64)(unsafe.Add(a, uint32(b)+504))
	bq = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = G
	H = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = H
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = G
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	bb = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bb
	Fn9870(m, b+496, b+144, b+128, b+112)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bd
	goto b
r:
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aY
	bo = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bo
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	h = Fn10049(m, ai, 72)
	a = m.M
	i = e + h
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	s = 16
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h + s
	t = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a0
	Fn10109(m, h, t, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(h)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b))) = a3
	Fn9301(m, b+576, b+s, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn6741(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var J, a, K, L, N, o, O, P, Q, p, R, S, T, U, V, W int32
	var X, Y, Z, aa, ab, ac, ad, l, d, ae, af, ag, e, ah, q, ai int32
	var aj, ak int32
	var c, al, am, f, r, s, t, u, an, ao, ap, aq, g, ar, as, at int64
	var au, av, aw, v, ax, ay, w, x, y, z, az, aA, aB, aC, A, B int64
	var C, aD, aE, aF, aG, aH, aI, h, aJ, aK, aL, aM, aN, i, aO, aP int64
	var aQ, aR, j, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, D, E, a2 int64
	var a3, a4, a5, a6, F, a7, a8, a9, k, ba, bb, bc, bd, be, bf int64
	var G, H, I, bg, bh, bi, n, bj, bk, bl, bm float64
	J = m.G0
	a = J - 2864
	m.G0 = a
	if 33030144 <= uint32(a+816) {
		goto d
	}
	K = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(K-(a+816)) < 131073 {
		goto d
	}
	Fn8678(m, a+816)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = c
	al = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = al
	am = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = am
	Fn10157(m, a+768, a+544, 430584, 5233992)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = f
	G = *(*float64)(unsafe.Add(b, uint32(a)+768))
	*(*float64)(unsafe.Add(b, uint32(a)+784)) = G
	if f == 0 {
		goto e
	}
	o = base.I32_trunc_sat_f64_u(G)
	if f != 7 {
		goto h
	}
	if o == 0 {
		goto e
	}
h:
	O = 0
	P = *(*int32)(unsafe.Add(b, _consts[32]))
	Q = Fn10113(m, P+8253, O)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+768)) = base.F64_convert_i32_u(Q)
	p = base.I32_wrap_i64(f)
	if p == 81 {
		goto i
	}
	if p != 72 {
		goto j
	}
	R = 0
	S = *(*int32)(unsafe.Add(b, _consts[1]))
	T = *(*int32)(unsafe.Add(b, uint32(S+o)+12))
	if T == R {
		goto k
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = r
	Fn10157(m, a+720, a+384, 460416, 5234136)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = t
	an = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aq
	Fn9870(m, a+752, a+368, a+352, a+336)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
b:
	aN = *(*int64)(unsafe.Add(b, uint32(a)+760))
	bi = *(*float64)(unsafe.Add(b, uint32(a)+752))
	i = aN
	n = bi
l:
	*(*float64)(unsafe.Add(b, uint32(a)+800)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = i
	if i == 1 {
		goto m
	}
	if base.I32_wrap_i64(i) == 1 {
		goto f
	}
n:
	l = *(*int32)(unsafe.Add(b, _consts[1]))
	d = l + l1
	aQ = int64(*(*uint8)(unsafe.Add(b, uint32(d)+1600)))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = aQ
	bj = *(*float64)(unsafe.Add(b, uint32(d)+1592))
	*(*float64)(unsafe.Add(b, uint32(a)+768)) = bj
	aR = int64(*(*uint8)(unsafe.Add(b, uint32(d)+1616)))
	bk = *(*float64)(unsafe.Add(b, uint32(d)+1608))
	*(*float64)(unsafe.Add(b, uint32(a)+752)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = aR
	Fn9120(m, a+736, 2)
	b = m.M
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = j
	aS = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aX
	Fn9876(m, a+624, a+208, a+192, a+176, a+160)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = a1
	Fn10157(m, a+704, a+144, 430584, 5234280)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	D = 0
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = D
	E = 1
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = E
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = a5
	Fn9874(m, a+624, a+128, a+112, a+96)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	bl = *(*float64)(unsafe.Add(b, uint32(a)+624))
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+632))
	Fn9120(m, a+688, 2)
	b = m.M
	bm = *(*float64)(unsafe.Add(b, uint32(a)+688))
	e = l + base.I32_trunc_sat_f64_u(bm)
	*(*uint8)(unsafe.Add(b, uint32(e)+16)) = uint8(a6)
	*(*float64)(unsafe.Add(b, uint32(e)+24)) = bl
	ah = 1
	*(*uint16)(unsafe.Add(b, uint32(e))) = uint16(ah)
	q = *(*int32)(unsafe.Add(b, uint32(l)+uint32(_consts[59])))
	if q != 0 {
		goto o
	}
	ai = Fn10115(m, 684960)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+576)) = base.F64_convert_i32_u(ai)
	F = 72
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = F
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = a9
	Fn9394(m, a+624, a+80, 2442552, a+64)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
p:
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = k
	ba = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = k
	bc = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a))) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bf
	Fn9876(m, l0, a+48, a+32, a+16, a)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
q:
	m.G0 = a + 2864
	return
a:
	return
c:
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = h
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = h
	Fn9502(m, a+752, a+432, a+416, a+400)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
e:
	Fn10017(m, 42, 97192)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	A = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = A
	Fn10157(m, a+624, a+272, 460416, 6281952)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	bg = *(*float64)(unsafe.Add(b, uint32(a)+624))
	*(*float64)(unsafe.Add(b, uint32(a)+688)) = bg
	C = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = C
	aD = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = aH
	Fn9870(m, a+624, a+256, a+240, a+224)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(b, uint32(a)+632))
	bh = *(*float64)(unsafe.Add(b, uint32(a)+624))
	i = aI
	n = bh
	goto l
i:
	av = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = aw
	Fn8778(m, a+656, a+528)
	b = m.M
	v = *(*int64)(unsafe.Add(b, uint32(a)+664))
	if 1 < uint64(v+-1) {
		goto r
	}
	H = *(*float64)(unsafe.Add(b, uint32(a)+656))
	I = float64(0)
	if base.F64_gt(H, I)|base.F64_lt(H, I) == 1 {
		goto g
	}
	goto c
k:
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = g
	ar = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = g
	Fn8726(m, a+752, a+320, a+304, a+288)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
g:
	w = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = w
	Fn10157(m, a+720, a+496, 460416, 5234208)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = y
	az = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aC
	Fn9870(m, a+752, a+480, a+464, a+448)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
r:
	if v == 0 {
		goto c
	}
	ax = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = ay
	X = Fn10003(m, a+512)
	b = m.M
	if X == 0 {
		goto c
	}
	goto g
f:
	aO = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = aP
	goto q
m:
	if base.F64_ne(n, float64(-1)) != 0 {
		goto n
	}
	goto f
o:
	*(*uint16)(unsafe.Add(b, uint32(e)+6)) = uint16(q)
	goto p
}
func Fn7047(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var X, b, Y, Z, p, i, t, u, aa, ab, ac, ad, k, l, v, ae int32
	var w, af, q, r, x, s, c, y, ag, ah, z, ai, aj, ak, al, A int32
	var am, an, ao, n, j, ap, aq, ar int32
	var d, as, at, B, C, au, av, aw, ax, ay, az, D, aA, aB, aC, aD int64
	var aE, E, aF, F, G, aG, aH, H, I, e, aI, aJ, aK, aL, f, J int64
	var K, aM, aN, aO, aP, aQ, L, N, O, aR, P, aS, aT, Q, aU, aV int64
	var aW, aX, aY, aZ, a0, o, a1, a2, g, R, S, T, a3, a4, a5, a6 int64
	var a7, a8, U, V, W, h float64
	X = m.G0
	b = X - 2656
	m.G0 = b
	if 33030144 <= uint32(b+608) {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(Y-(b+608)) < 131073 {
		goto i
	}
	Fn8678(m, b+608)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
i:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	p = 0
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	t = Fn10106(m, p, 2)
	a = m.M
	u = i + t
	*(*int32)(unsafe.Add(a, uint32(u))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(t)
	aa = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if aa == p {
		goto k
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = at
	Fn10157(m, b+560, b+288, 178256, 3684624)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = C
	au = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ax
	Fn9870(m, b+576, b+272, b+256, b+240)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
l:
	E = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = E
	aF = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aF
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = F
	w = 0
	G = E & 4294967295
	if G == 72 {
		q = w
		goto m
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aH
	Fn9115(m, b+496, b+176)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = H
	Fn10116(m, b+160)
	a = m.M
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+576))
	q = base.I32_trunc_sat_f64_u(a7)
m:
	r = i + q
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+592))
	x = base.I32_trunc_sat_f64_u(a8)
	s = i + x
	c = w
n:
	if G != 72 {
		goto o
	}
	y = *(*int32)(unsafe.Add(a, uint32(s)))
	if y <= c {
		goto c
	}
	if uint32(y) <= uint32(c) {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(ag) <= uint32(c) {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(s)+4))
	e = *(*int64)(unsafe.Add(a, uint32(i+ah+c<<3)))
	if e == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(e) {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e
e:
	O = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = O
	aR = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aR
	if base.I32_wrap_i64(O) != 0 {
		goto q
	}
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(x)
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = P
	aS = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	Fn9424(m, b+544, b+96, c)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
q:
	n = c + 1
f:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aT
	Q = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 2
	j = base.I32_wrap_i64(Q)
	if j != 6 {
		goto r
	}
	W = float64(0)
s:
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = W
	if j == 6 {
		c = n
		goto n
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aU&4294967167 != 67 {
		goto t
	}
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aW
u:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a0
	switch j {
	case 0:
		goto v
	case 1:
		h = float64(216)
		goto b
	case 2:
		goto w
	case 3:
		goto j
	case 4:
		goto x
	case 5:
		goto y
	default:
	}
	if j == 67 {
		goto z
	}
	if j != 195 {
		goto j
	}
z:
	h = float64(2856)
b:
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = 4691122847316180992
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = o
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = 4691123534510948352
	Fn10143(m, b+512, 5, b+368)
	a = m.M
	R = 6
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = g
	S = 7
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = g
	T = 4680777130093576192
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a4
	Fn9125(m, b+352, b+64, b+48, b+32, b+16)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = a6
	Fn10015(m, b)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
k:
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	k = Fn10049(m, ad, 72)
	a = m.M
	l = i + k
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = k + 16
	v = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = v
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = az
	Fn10109(m, k, v, b+224)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(k)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = D
	aA = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aC
	Fn9289(m, b+496, b+208, b+192)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aE
	goto l
d:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = N
	goto e
c:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if aO != 0 {
		goto A
	}
	if q == 0 {
		goto B
	}
A:
	Fn10117(m)
	a = m.M
	aP = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aQ
	Fn9116(m, b+496, b+112)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
B:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
	m.G0 = b + 2656
	return
o:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aJ
	Fn9207(m, b+496, b+144)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aL
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(aj) < 3 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(ak) <= 2 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)+4))
	f = *(*int64)(unsafe.Add(a, uint32(i+al)+16))
	if f == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(f) {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = f
h:
	K = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if 1 < uint64(K+-1) {
		goto D
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+448))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) != 1 {
		n = c
		goto f
	}
	goto c
p:
	if e&4398046511104 != 0 {
		z = b + 496
		*(*int64)(unsafe.Add(a, uint32(z)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto e
g:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = J
	goto h
C:
	if f&4398046511104 != 0 {
		A = b + 448
		*(*int64)(unsafe.Add(a, uint32(A)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto h
D:
	if K == 0 {
		n = c
		goto f
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aN
	am = Fn10003(m, b+128)
	a = m.M
	if am == 0 {
		n = c
		goto f
	}
	goto c
r:
	W = float64(1)
	goto s
t:
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aY
	Fn9072(m, b+496, b+80)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto u
w:
	h = float64(96584)
	goto b
j:
	h = float64(111656)
	goto b
x:
	h = float64(96632)
	goto b
y:
	h = float64(96616)
	goto b
v:
	h = float64(536)
	goto b
}
func Fn7262(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var X, b, Y, Z, s, c, e, aa, f, n, ab, t, u, v, ac, ad int32
	var ae, af, w, g, ag, h, o, ah, x, y, z, ai, aj, ak, al, am int32
	var an, A, i, ao, j, p, ap, B, C, D, aq, E, ar, as, F, k int32
	var at, l, q, au, G, H, I, av, aw, ax, ay int32
	var d, az, aA, aB, aC, aD, aE, J, K, aF, aG, aH, aI, aJ, aK, aL int64
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, L, N, O, P, aV, aW, aX int64
	var aY, aZ, a0, a1, a2, r, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int64
	var bd, Q, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br int64
	var bs, R, S, T, U, bt, bu, bv, bw int64
	var bx, by, bz, bA, V, W, bB, bC, bD, bE, bF float64
	X = m.G0
	b = X - 2608
	m.G0 = b
	if 33030144 <= uint32(b+560) {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(Y-(b+560)) < 131073 {
		goto c
	}
	Fn8678(m, b+560)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aA
	s = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	bx = *(*float64)(unsafe.Add(a, uint32(l2)))
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aB == 7 {
		goto j
	}
	e = s
k:
	if e == 0 {
		f = s
		goto l
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = aa
l:
	if f == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[60])))
	if int32(uint32(n)>>16) != f {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	t = c + ab
	u = n & 65535
	v = u << 3
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(t+u+v&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aC
	by = *(*float64)(unsafe.Add(a, uint32(t+v+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = by
m:
	J = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = J
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aI
	Fn9870(m, b+544, b+368, b+352, b+336)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if ae == 0 {
		goto n
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aM
	Fn9166(m, b+528, b+320, 150880, b+304, 3305544, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aQ
	w = 0
	bz = *(*float64)(unsafe.Add(a, uint32(l2)))
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aR == 7 {
		goto o
	}
	g = w
p:
	if g == 0 {
		h = w
		goto q
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = ag
q:
	if h == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[61])))
	if int32(uint32(o)>>16) != h {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	x = c + ah
	y = o & 65535
	z = y << 3
	aS = int64(*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aS
	bA = *(*float64)(unsafe.Add(a, uint32(x+z+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = bA
r:
	L = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = N
	O = 2
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = O
	P = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = L
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aV
	Fn9870(m, b+480, b+272, b+256, b+240)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if ak == 0 {
		goto s
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a0
	Fn9166(m, b+464, b+224, 150888, b+208, 3305688, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a2
	Fn10157(m, b+432, b+192, 245624, 3305760)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = r
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a3
	if 1 < uint64(r+-1) {
		goto t
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+528))
	W = float64(0)
	if base.F64_gt(V, W)|base.F64_lt(V, W) == 1 {
		goto f
	}
b:
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bo
	F = 0
	bE = *(*float64)(unsafe.Add(a, uint32(l2)))
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bp == 7 {
		goto u
	}
	k = F
v:
	if k == 0 {
		l = F
		goto w
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = at
w:
	if l == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[62])))
	if int32(uint32(q)>>16) != l {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	G = c + au
	H = q & 65535
	I = H << 3
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bq
	bF = *(*float64)(unsafe.Add(a, uint32(G+I+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = bF
h:
	R = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = S
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = T
	U = 4681776036407410688
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	bt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bu = *(*int64)(unsafe.Add(a, uint32(l2)))
	bv = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bw
	*(*int64)(unsafe.Add(a, uint32(b))) = U
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bt
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	aw = m.ExcPending
	if aw == 0 {
		m.G0 = b + 2608
		return
	}
a:
	return
j:
	e = base.I32_trunc_sat_f64_u(bx)
	goto k
d:
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aE
	Fn9162(m, b+432, b+384, 269176, 3305472)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto m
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
n:
	Fn10017(m, 42, 96824)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	g = base.I32_trunc_sat_f64_u(bz)
	goto p
e:
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aU
	Fn9162(m, b+432, b+288, 290904, 3305616)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto r
f:
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a7
	A = 0
	bB = *(*float64)(unsafe.Add(a, uint32(l2)))
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a8 == 7 {
		goto x
	}
	i = A
y:
	if i == 0 {
		j = A
		goto z
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = ao
z:
	if j == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[63])))
	if int32(uint32(p)>>16) != j {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	B = c + ap
	C = p & 65535
	D = C << 3
	a9 = int64(*(*uint8)(unsafe.Add(a, uint32(B+C+D&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a9
	bC = *(*float64)(unsafe.Add(a, uint32(B+D+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = bC
A:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(l1)
	E = c + l1
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(E)+144)))
	bD = *(*float64)(unsafe.Add(a, uint32(E)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Q
	be = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = be
	Fn10157(m, b+448, b+144, 236704, 3305904)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	bj = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bh
	bl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bm
	Fn9876(m, b+432, b+128, b+112, b+96, b+80)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
t:
	if r == 0 {
		goto b
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a5
	an = Fn10003(m, b+176)
	a = m.M
	if an == 0 {
		goto b
	}
	goto f
x:
	i = base.I32_trunc_sat_f64_u(bB)
	goto y
i:
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bb
	Fn9162(m, b+432, b+160, 245448, 3305832)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto A
u:
	k = base.I32_trunc_sat_f64_u(bE)
	goto v
g:
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	Fn9162(m, b+432, b+64, 245008, 3305976)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn8203(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var I, a, J, K, L, N, O, P, Q, R, S, T, U, V, W, X int32
	var Y, Z, aa, ab, ac, ad, o, ae, j, af, ag, ah, ai, aj, ak int32
	var g, al, am, an, ao, p, ap, aq, ar, as, at, h, au, av, aw, ax int64
	var ay, az, k, aA, aB, aC, aD, aE, aF, aG, l, aH, aI, aJ, n, q int64
	var aK, aL, aM, aN, aO, aP, r, s, d, t, u, v, w, aQ, aR, i int64
	var aS, x, e, y, z, aT, aU, aV, aW, A, f, B, C, D, E, aX int64
	var aY int64
	var aZ, a0, F, G, a1, H, a2, a3, c float64
	I = m.G0
	a = I - 2912
	m.G0 = a
	if 33030144 <= uint32(a+864) {
		goto e
	}
	J = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(J-(a+864)) < 131073 {
		goto e
	}
	Fn8678(m, a+864)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
e:
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = g
	al = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = al
	am = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = am
	Fn9551(m, a+848, a+480)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = 0
	O = *(*int32)(unsafe.Add(b, _consts[32]))
	P = Fn10113(m, O+5163, l1)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+832)) = base.F64_convert_i32_u(P)
	Q = *(*int32)(unsafe.Add(b, _consts[1]))
	aZ = *(*float64)(unsafe.Add(b, uint32(a)+848))
	R = *(*int32)(unsafe.Add(b, uint32(Q+base.I32_trunc_sat_f64_u(aZ))+12))
	if R == N {
		goto i
	}
	an = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = ao
	Fn10157(m, a+784, a+464, 167048, 4534944)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	a0 = *(*float64)(unsafe.Add(b, uint32(a)+784))
	*(*float64)(unsafe.Add(b, uint32(a)+816)) = a0
	p = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = p
	ap = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = at
	Fn9870(m, a+784, a+448, a+432, a+416)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
j:
	ay = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = az
	Fn10157(m, a+784, a+352, 56584, 4535016)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = k
	aA = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = aA
	if 1 < uint64(k+-1) {
		goto k
	}
	F = *(*float64)(unsafe.Add(b, uint32(a)+848))
	G = float64(0)
	if base.F64_gt(F, G)|base.F64_lt(F, G) == 1 {
		goto f
	}
c:
	aI = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aJ
	Fn10157(m, a+784, a+208, 590320, 4535232)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = n
	q = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = q
	if base.I32_wrap_i64(n) != 0 {
		goto l
	}
	a2 = *(*float64)(unsafe.Add(b, uint32(a)+832))
	if base.I32_trunc_sat_f64_u(a2) == 0 {
		goto g
	}
l:
	aK = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aL
	Fn10157(m, a+784, a+192, 590320, 4535304)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(b, uint32(a)+792))
	if ac != 7 {
		goto m
	}
	a3 = *(*float64)(unsafe.Add(b, uint32(a)+784))
	if base.I32_trunc_sat_f64_u(a3) == 0 {
		goto n
	}
m:
	aM = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = aN
	Fn10157(m, a+784, a+176, 590320, 4535376)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(a)+792))
	if uint32(o&-5) < 3 {
		goto o
	}
	if o&-129 != 67 {
		goto g
	}
o:
	aO = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aP
	Fn10157(m, a+784, a+160, 590320, 4535448)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(a)+792))
	switch j {
	case 0:
		goto p
	case 1:
		c = float64(216)
		goto b
	case 2:
		goto q
	case 3:
		goto h
	case 4:
		goto r
	case 5:
		goto s
	case 6:
		goto t
	default:
	}
	if j == 67 {
		goto u
	}
	if j != 195 {
		goto h
	}
u:
	c = float64(2856)
b:
	*(*float64)(unsafe.Add(b, uint32(a)+816)) = c
	i = 195
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = 4693322557766500352
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = 4686025373970857984
	aS = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = aS
	Fn10143(m, a+800, 3, a+560)
	b = m.M
	x = 6
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = x
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = e
	y = 7
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = e
	z = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = e
	aT = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aU
	Fn9118(m, a+544, a+144, a+128, a+112, a+96)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aW
	Fn10015(m, a+80)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
i:
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = h
	au = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = h
	Fn9190(m, a+784, a+400, a+384, a+368)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto j
d:
	A = 6
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = A
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = f
	B = 7
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = B
	C = 4693321458254872576
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = C
	D = 195
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = f
	E = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = f
	Fn9118(m, a+752, a+288, a+272, a+256, a+240)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aY
	Fn10015(m, a+224)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aD = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aE
	Fn10157(m, a+832, a+320, 444304, 4535088)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(b, uint32(a)+840))
	if Y != 0 {
		goto v
	}
	a1 = *(*float64)(unsafe.Add(b, uint32(a)+832))
	if base.I32_trunc_sat_f64_u(a1) == 0 {
		goto c
	}
v:
	aF = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = aG
	Fn10157(m, a+784, a+304, 444304, 4535160)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = l
	aH = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = aH
	H = *(*float64)(unsafe.Add(b, uint32(a)+832))
	if l != 1 {
		goto w
	}
	if base.F64_eq(H, float64(0)) != 0 {
		goto c
	}
	goto d
k:
	if k == 0 {
		goto c
	}
	aB = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = aC
	W = Fn10003(m, a+336)
	b = m.M
	if W == 0 {
		goto c
	}
	goto f
w:
	if base.I32_wrap_i64(l) != 1 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(H) != 0 {
		goto d
	}
	goto c
q:
	c = float64(96584)
	goto b
n:
	s = 6
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = s
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = d
	t = 7
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = t
	u = 4693322076730163200
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = u
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = d
	w = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = d
	Fn9118(m, a+672, a+64, a+48, a+32, a+16)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a))) = aR
	Fn10015(m, a)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	r = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(b, uint32(l0))) = r
	m.G0 = a + 2912
	return
h:
	c = float64(111656)
	goto b
r:
	c = float64(96632)
	goto b
s:
	c = float64(96616)
	goto b
t:
	c = float64(96600)
	goto b
p:
	c = float64(536)
	goto b
}
func Fn8683(m *base.Module) {
	a := m.M
	var g, ag, q, ah, ai, aj, r, s, t, u, ak, al, v, am, w, d int64
	var x, k, an, y, ao, z, ap, A, B, C, D, E, F, aq, G, H int64
	var I, ar, as, at, J, K, L, au, av, aw, h, ax, ay, N, az, aA int64
	var aB, O, P, aC, aD, aE, aF, aG, aH, Q, R, S, aI, aJ, aK, T int64
	var U, aL, aM, aN, aO, V, aP, W, X int64
	var aQ, b, Y, i, l, aR, aS, aT, aU, aV, j, aW, aX, n, c, Z int32
	var o, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var aa, f, bd, be, bf, bg, bh, bi, p, ab, ac, e, bj, bk, bl, bm int32
	var bn, bo, bp, bq, br, bs int32
	var bt, bu, ad, bv, bw, ae, af, bx float64
	_, _, _ = a4, a5, bo
	g = 0
	aQ = m.G0
	b = aQ - 672
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = g
	Y = 2
	Fn9120(m, b+656, Y)
	a = m.M
	bt = *(*float64)(unsafe.Add(a, uint32(b)+656))
	ag = *(*int64)(unsafe.Add(a, uint32(b)+664))
	Fn9120(m, b+640, Y)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	bu = *(*float64)(unsafe.Add(a, uint32(b)+640))
	l = i + base.I32_trunc_sat_f64_u(bu)
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(ag)
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = bt
	aR = 1
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(aR)
	aS = Fn10115(m, 96136)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(aS)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	ah = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aj
	Fn9394(m, b+576, b+400, 2098736, b+384)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, _consts[64])) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, _consts[65])) = s
	t = 4681341729314439168
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = t
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = s
	Fn9303(m, b+576, b+368, b+352, -1057653075)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, _consts[66])) = ak
	aV = 0
	al = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, _consts[67])) = al
	j = Fn10106(m, aV, 2)
	a = m.M
	aW = Fn9404(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(aW)
	v = 7
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = v
	am = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = am
	n = 0
	Fn10112(m, j, n, b+336)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+j))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 72
	ad = base.F64_convert_i32_u(j)
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = ad
	c = b + 576
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	o = Z + j
	aY = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(aY) <= uint32(n) {
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(n) < uint32(aZ) {
		goto d
	}
c:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(c))) = w
b:
	k = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = k
	an = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = an
	if base.I32_wrap_i64(k) != 0 {
		A = k
		goto e
	}
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = ad
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = y
	ao = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ao
	Fn9424(m, b+576, b+320, 0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = z
	ap = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ap
	A = z
e:
	*(*int64)(unsafe.Add(a, _consts[68])) = A
	bv = *(*float64)(unsafe.Add(a, uint32(b)+640))
	*(*float64)(unsafe.Add(a, _consts[69])) = bv
	a2 = Fn9404(m)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = 0
	B = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, _consts[5])) = B
	a5 = 8
	C = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, _consts[6])) = C
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(a2)
	D = 7
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = D
	E = 4681344478093508608
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = E
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = C
	aq = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aq
	Fn9292(m, b+576, b+304, b+288, b+272)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = Fn9339(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(a7)
	G = 7
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = G
	H = 4658604378607845376
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = H
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = I
	ar = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ar
	Fn9303(m, b+576, b+256, b+240, 1769632442)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, _consts[70])) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, _consts[71])) = at
	ba = Fn9339(m)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(ba)
	J = 7
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = J
	K = 4658604378607845376
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = K
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = L
	au = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = au
	av = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aw
	Fn9183(m, b+576, b+224, b+208, b+192, 1769632442)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 6
	h = 4681364269302808576
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = h
	ax = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ax
	ay = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ay
	aa = 3
	Fn9120(m, b+624, aa)
	a = m.M
	bw = *(*float64)(unsafe.Add(a, uint32(b)+624))
	f = i + base.I32_trunc_sat_f64_u(bw)
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = h
	bd = 6
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(bd)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = h
	be = 1542
	*(*uint16)(unsafe.Add(a, uint32(f)+17)) = uint16(be)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(aa)
	bf = Fn10115(m, 96216)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(bf)
	N = 72
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = N
	az = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aB
	Fn9394(m, b+576, b+176, 2098736, b+160)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+664))
	if bh == 0 {
		goto f
	}
	O = 4681345027849322496
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = O
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = P
	aC = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = P
	aE = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aF
	Fn9183(m, b+576, b+144, b+128, b+112, 151426173)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aG
	aH = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aH
	p = b + 576
	ab = 2
	Fn9120(m, p, ab)
	a = m.M
	Q = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = Q
	ae = *(*float64)(unsafe.Add(a, uint32(b)+576))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = ae
	Fn9120(m, p, ab)
	a = m.M
	R = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = R
	af = *(*float64)(unsafe.Add(a, uint32(b)+576))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = af
	ac = 3
	Fn9120(m, b+608, ac)
	a = m.M
	bx = *(*float64)(unsafe.Add(a, uint32(b)+608))
	e = i + base.I32_trunc_sat_f64_u(bx)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = af
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(Q)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = ae
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 4681364269302808576
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(R)
	bj = 6
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(bj)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(ac)
	bk = Fn10115(m, 96352)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(bk)
	S = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = S
	aI = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aK
	Fn9394(m, p, b+96, 2098736, b+80)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+664))
	if bm == 0 {
		goto g
	}
	T = 4681353823942344704
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = T
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = U
	aL = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	aN = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aO
	Fn9183(m, b+576, b+64, b+48, b+32, 341110737)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = 0
	*(*int64)(unsafe.Add(a, _consts[72])) = 4681360421012111360
	V = 195
	*(*int64)(unsafe.Add(a, _consts[73])) = V
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = V
	aP = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aP
	Fn8679(m, b+576, b+16)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	W = 4681366468326064128
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = W
	X = 6
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = X
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	Fn8682(m, b+576, b)
	a = m.M
	bq = m.ExcPending
	if bq == 0 {
		m.G0 = b + 672
		return
	}
a:
	return
d:
	a0 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d = *(*int64)(unsafe.Add(a, uint32(Z+a0+0)))
	if d == 0 {
		x = 0
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = x
		*(*int64)(unsafe.Add(a, uint32(c))) = x
		goto b
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(c))) = d
		goto b
	}
	if d&4398046511104 != 0 {
		Fn9998(m, c, d)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto b
g:
	Fn10017(m, 42, 96256)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 96256)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8947(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bE, b, n, aA, D, p, aB, bF, I, J, aC, K, Z, aD, aE, aa int32
	var aF, aG, aH, q, ab, bG, aI, aJ, d, ac, aK, i, aL, aM, aN, aO int32
	var f, aP, o, aQ, aR, L, bH, t, E, bI, bJ, bK, ad, bL, N, ae int32
	var u, bM, bN, bO, bP, bQ, af, bR, bS, bT, bU, aS, O, ag, v, bV int32
	var bW, bX, bY, bZ, w, F, b0, b1, b2, ah, b3, P, ai, x, b4, b5 int32
	var b6, b7, b8, aj, b9, ca, cb, cc, G, aT, y, h, cd, H, ce, aU int32
	var e, k, cf, cg, ch, ci, cj, aV, aW, c, z, ck, cl, cm, cn, aX int32
	var aY, Q, ak, aZ, a0, a1, co, cp, R, a2, cq, cr, a3, a4, cs, ct int32
	var a5, a6, al, a7, am, an, S, a8, ao, ap, a9, aq, ba, j, bb, bc int32
	var bd, be, g, ar, cu, bf, cv, bg, bh, cw, cx, bi, cy, as, bj, cz int32
	var T, bk, cA, cB, bl, bm, cC, cD, bn, bo, at, bp, au, av, U, bq int32
	var aw, ax, br, V, W, ay, bs, bt, cE int32
	var cF, bu, cG, cH, cI, cJ, cK, bv, cL, cM, cN, cO, bw, cP, cQ, bx int64
	var cR, cS, cT, by, cU, cV, cW, cX, bz, cY, cZ, c0, bA, c1, c2, c3 int64
	var c4, c5, c6, c7, bB int64
	var c8, X, A, l, az, B, Y, C, c9, r, da, s, bC, bD float64
	_, _, _, _, _, _, _, _ = bJ, bR, bU, b1, b9, cc, cd, ce
	bE = m.G0
	b = bE - 304
	m.G0 = b
	cF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	n = base.I32_wrap_i64(cF)
	if n&-129 != 67 {
		goto H
	}
	aA = 0
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	c8 = *(*float64)(unsafe.Add(a, uint32(l1)))
	p = D + base.I32_trunc_sat_f64_u(c8)
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	if aB != -1 {
		q = aB
		goto m
	}
	X = float64(0)
	bF = *(*int32)(unsafe.Add(a, uint32(p)+4))
	I = *(*int32)(unsafe.Add(a, uint32(p)+8))
	J = *(*int32)(unsafe.Add(a, uint32(D+(bF-I)+-4)))
	if J < 0 {
		l = X
		goto f
	}
	if 83 <= uint32(n) {
		goto I
	}
	K = 1
n:
	Z = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if -1 < Z {
		goto J
	}
	if J < I {
		l = X
		goto f
	}
	A = base.F64_floor(base.F64_div(base.F64_convert_i32_s(J-I), base.F64_convert_i32_u(K)))
	if base.F64_gt(A, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(A, float64(2.147483648e+09)) == 0 {
		goto o
	}
	aa = base.I32_trunc_sat_f64_s(A)
K:
	if aa < 0 {
		l = X
		goto f
	}
	aF = aa
L:
	l = base.F64_convert_i32_u(aF)
f:
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto p
	}
	q = base.I32_trunc_sat_f64_s(l)
m:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = 0
	az = float64(6)
	if n != 67 {
		o = aA
		Y = az
		goto h
	}
	if q < 1 {
		o = aA
		Y = az
		goto h
	}
	ab = 0
M:
	bu = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bu
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(ab)
	cG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bu
	Fn8877(m, b+272, b+176, b+160)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto c
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+272))
	if base.F64_gt(B, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(B, float64(2.147483648e+09)) == 0 {
		goto q
	}
	d = base.I32_trunc_sat_f64_s(B)
N:
	if d < 256 {
		goto O
	}
	ac = 1
	aK = d + -36
	if 27 < uint32(aK) {
		goto P
	}
	if int32(1)<<(uint(aK)%32)&134221041 != 0 {
		f = ac
		goto a
	}
P:
	if uint32(d+-91) < 4 {
		f = ac
		goto a
	}
	if uint32(d+-123) < 3 {
		f = ac
		goto a
	}
	if uint32(d+-9) < 5 {
		f = 2
		goto a
	}
	i = 3
	if d&-18 == 44 {
		f = i
		goto a
	}
	if 95 < d {
		goto Q
	}
	aL = d + -37
	if 27 < uint32(aL) {
		goto r
	}
	if int32(1)<<(uint(aL)%32)&174063623 == 0 {
		goto r
	}
	f = i
a:
	if d&2147481600 == 55296 {
		goto s
	}
	if f == 0 {
		goto s
	}
O:
	aP = ab + 1
	if q != aP {
		ab = aP
		goto M
	}
	o = 0
	Y = az
h:
	C = base.F64_add(base.F64_mul(Y, base.F64_convert_i32_s(q)), float64(8))
	if base.F64_gt(C, float64(-2.147483649e+09)) == 0 {
		goto t
	}
	if base.F64_lt(C, float64(2.147483648e+09)) == 0 {
		goto t
	}
	L = base.I32_trunc_sat_f64_s(C)
R:
	if uint32(L) < 8193 {
		goto S
	}
	bH = m.G0
	t = bH - 32
	m.G0 = t
	E = L
u:
	bI = *(*int32)(unsafe.Add(a, _consts[74]))
	if bI != 0 {
		goto T
	}
	Fn10023(m)
	a = m.M
	goto u
H:
	Fn10017(m, 42, 60600)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	if !(85 <= uint32(n)) {
		K = 2
		goto n
	}
	if uint32(n) < 87 {
		goto U
	}
	aC = 8
V:
	K = aC
	goto n
U:
	aC = 4
	goto V
o:
	if base.F64_lt(A, float64(0)) != 0 {
		goto W
	}
	aD = 2147483647
X:
	if base.F64_ne(A, A) != 0 {
		goto Y
	}
	aE = aD
Z:
	aa = aE
	goto K
J:
	if Z*K+I <= J {
		aF = Z
		goto L
	}
	l = X
	goto f
W:
	aD = -2147483648
	goto X
Y:
	aE = 0
	goto Z
p:
	if base.F64_lt(l, float64(0)) != 0 {
		goto aa
	}
	aG = 2147483647
ab:
	if base.F64_ne(l, l) != 0 {
		goto ac
	}
	aH = aG
ad:
	q = aH
	goto m
aa:
	aG = -2147483648
	goto ab
ac:
	aH = 0
	goto ad
s:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = 4607182418800017408
	o = 1
	Y = float64(12)
	goto h
c:
	return
q:
	if base.F64_lt(B, float64(0)) != 0 {
		goto ae
	}
	aI = 2147483647
af:
	if base.F64_ne(B, B) != 0 {
		goto ag
	}
	aJ = aI
ah:
	d = aJ
	goto N
ae:
	aI = -2147483648
	goto af
ag:
	aJ = 0
	goto ah
d:
	if d&-2048 != 55296 {
		goto ai
	}
	aN = 3
aj:
	if uint32(d+-8203) < 4294967285 {
		goto ak
	}
	aO = 3
al:
	f = aO
	goto a
r:
	if uint32(d+-32) < 4 {
		f = i
		goto a
	}
	goto d
Q:
	if 8231 < d {
		goto am
	}
	if 159 < d {
		goto an
	}
	if d == 96 {
		f = i
		goto a
	}
	if d != 126 {
		goto d
	}
	f = i
	goto a
am:
	if 8286 < d {
		goto ao
	}
	aM = d + -8232
	if 7 < uint32(aM) {
		goto d
	}
	if int32(1)<<(uint(aM)%32)&131 == 0 {
		goto d
	}
	f = i
	goto a
an:
	if d == 160 {
		f = i
		goto a
	}
	if d != 5760 {
		goto d
	}
	f = i
	goto a
ao:
	if d == 8287 {
		f = i
		goto a
	}
	if d == 12288 {
		f = i
		goto a
	}
	if d == 65279 {
		f = i
		goto a
	}
	goto d
ai:
	aN = 0
	goto aj
ak:
	aO = aN
	goto al
t:
	if base.F64_lt(C, float64(0)) != 0 {
		goto ap
	}
	aQ = 2147483647
aq:
	if base.F64_ne(C, C) != 0 {
		goto ar
	}
	aR = aQ
as:
	L = aR
	goto R
ap:
	aQ = -2147483648
	goto aq
ar:
	aR = 0
	goto as
g:
	aT = 2147483647
	if uint32(G) < uint32(aT) {
		goto at
	}
	y = aT
au:
	if 1 <= q {
		goto av
	}
	bt = 0
aw:
	if o != 0 {
		goto ax
	}
	bB = 195
ay:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bB
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(y)
	*(*int32)(unsafe.Add(a, uint32(D+y))) = bt
	m.G0 = b + 304
	return
S:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(L+7)>>3))+uint32(_consts[75]))))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(aS<<1)+uint32(_consts[76]))))
	ag = aS * 12
	v = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[77])))
	bV = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[78])))
	if uint32(bV) <= uint32(v) {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[77]))) = v + O
	bW = 0
	bX = *(*int32)(unsafe.Add(a, _consts[79]))
	bY = 254
	*(*uint8)(unsafe.Add(a, uint32(bX+int32(uint32(v)>>4)))) = uint8(bY)
	if O == bW {
		G = v
		goto g
	}
	base.MemoryFill(m, D+v, int32(0), O)
	G = v
	goto g
aA:
	G = af
	goto g
aB:
	bR = 0
	bS = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(t+16))) = bS
	*(*int32)(unsafe.Add(a, uint32(t))) = E
	cM = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = int64(uint64(cM) >> 20)
	bT = *(*int32)(unsafe.Add(a, _consts[82]))
	bU = Fn9991(m, bT, 33555012, t)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = t + 32
	goto aA
aC:
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[77]))) = u + N
	bN = *(*int32)(unsafe.Add(a, _consts[79]))
	bO = -2
	*(*uint8)(unsafe.Add(a, uint32(bN+int32(uint32(u)>>4)))) = uint8(bO)
	if N == 0 {
		af = u
		goto i
	}
	bP = 0
	bQ = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, bQ+u, bP, N)
	af = u
	goto i
T:
	bJ = 0
	cJ = *(*int64)(unsafe.Add(a, _consts[83]))
	cK = *(*int64)(unsafe.Add(a, _consts[84]))
	bv = cJ + cK
	cL = Fn10050(m)
	a = m.M
	if bv < cL {
		goto aD
	}
	*(*int64)(unsafe.Add(a, _consts[83])) = 0
	Fn10051(m, bv)
	a = m.M
aD:
	if !(uint32(E) < 8193) {
		bK = Fn10052(m, E, 0)
		a = m.M
		af = bK
		goto i
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(E+7)>>3))+uint32(_consts[75]))))
	bL = Fn10048(m, ad)
	a = m.M
	if bL == 0 {
		goto aB
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(ad<<1)+uint32(_consts[76]))))
	ae = ad * 12
	u = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[77])))
	bM = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[78])))
	if uint32(bM) <= uint32(u) {
		E = N
		goto u
	}
	goto aC
az:
	bZ = m.G0
	w = bZ - 32
	m.G0 = w
	F = O
v:
	b0 = *(*int32)(unsafe.Add(a, _consts[74]))
	if b0 != 0 {
		goto aE
	}
	Fn10023(m)
	a = m.M
	goto v
aF:
	G = aj
	goto g
aG:
	b9 = 0
	ca = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(w+16))) = ca
	*(*int32)(unsafe.Add(a, uint32(w))) = F
	cQ = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = int64(uint64(cQ) >> 20)
	cb = *(*int32)(unsafe.Add(a, _consts[82]))
	cc = Fn9991(m, cb, 33555012, w)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = w + 32
	goto aF
aH:
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[77]))) = x + P
	b5 = *(*int32)(unsafe.Add(a, _consts[79]))
	b6 = -2
	*(*uint8)(unsafe.Add(a, uint32(b5+int32(uint32(x)>>4)))) = uint8(b6)
	if P == 0 {
		aj = x
		goto j
	}
	b7 = 0
	b8 = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, b8+x, b7, P)
	aj = x
	goto j
aE:
	b1 = 0
	cN = *(*int64)(unsafe.Add(a, _consts[83]))
	cO = *(*int64)(unsafe.Add(a, _consts[84]))
	bw = cN + cO
	cP = Fn10050(m)
	a = m.M
	if bw < cP {
		goto aI
	}
	*(*int64)(unsafe.Add(a, _consts[83])) = 0
	Fn10051(m, bw)
	a = m.M
aI:
	if !(uint32(F) < 8193) {
		b2 = Fn10052(m, F, 0)
		a = m.M
		aj = b2
		goto j
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(F+7)>>3))+uint32(_consts[75]))))
	b3 = Fn10048(m, ah)
	a = m.M
	if b3 == 0 {
		goto aG
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(ah<<1)+uint32(_consts[76]))))
	ai = ah * 12
	x = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[77])))
	b4 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[78])))
	if uint32(b4) <= uint32(x) {
		F = P
		goto v
	}
	goto aH
at:
	y = G
	goto au
av:
	h = D + y
	cd = base.B2i32(n != 195)
	H = n & 255
	ce = base.B2i32(H != 67)
	aU = 0
	e = aU
	k = aU
aJ:
	if k < 0 {
		goto w
	}
	if n != 195 {
		goto w
	}
	cf = *(*int32)(unsafe.Add(a, uint32(p)))
	if cf <= k {
		goto x
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(p+k)+4)))
	r = base.F64_convert_i32_u(cg)
aK:
	if base.F64_gt(r, float64(-2.147483649e+09)) == 0 {
		goto y
	}
	if base.F64_lt(r, float64(2.147483648e+09)) == 0 {
		goto y
	}
	c = base.I32_trunc_sat_f64_s(r)
aL:
	if c&-1024 != 55296 {
		goto k
	}
	z = k + 1
	if q <= z {
		goto k
	}
	if k < -1 {
		goto z
	}
	if n != 195 {
		goto z
	}
	cX = int64(*(*int32)(unsafe.Add(a, uint32(p))))
	if cX <= base.I64_extend_i32_u(z) {
		goto A
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(p+z)+4)))
	s = base.F64_convert_i32_u(ck)
aM:
	if base.F64_gt(s, float64(-2.147483649e+09)) == 0 {
		goto B
	}
	if base.F64_lt(s, float64(2.147483648e+09)) == 0 {
		goto B
	}
	Q = base.I32_trunc_sat_f64_s(s)
aN:
	if Q&-1024 != 56320 {
		goto k
	}
	if o == 0 {
		goto aO
	}
	ak = 1
	*(*uint16)(unsafe.Add(a, uint32(h+e<<(uint(ak)%32))+4)) = uint16(c)
	aZ = e + ak
	*(*uint16)(unsafe.Add(a, uint32(h+aZ<<(uint(ak)%32))+4)) = uint16(Q)
	a1 = aZ
aP:
	W = a1 + 1
	ay = z
C:
	bs = ay + 1
	if bs < q {
		e = W
		k = bs
		goto aJ
	}
	bt = W
	goto aw
D:
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+272))
	r = c9
	goto aK
x:
	by = 1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = by
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_s(k)
	cU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cV = *(*int64)(unsafe.Add(a, uint32(l1)))
	cW = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cU
	Fn8876(m, b+272, b+112, b+96)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto c
	}
	goto D
w:
	if H == 195 {
		goto x
	}
	if H != 67 {
		goto aQ
	}
	bx = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bx
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_s(k)
	cR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cS = *(*int64)(unsafe.Add(a, uint32(l1)))
	cT = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cR
	Fn8877(m, b+272, b+144, b+128)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto c
	}
	goto D
aQ:
	Fn10017(m, 42, 60640)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	if base.F64_lt(r, float64(0)) != 0 {
		goto aR
	}
	aV = 2147483647
aS:
	if base.F64_ne(r, r) != 0 {
		goto aT
	}
	aW = aV
aU:
	c = aW
	goto aL
aR:
	aV = -2147483648
	goto aS
aT:
	aW = 0
	goto aU
k:
	if k != 0 {
		goto E
	}
	if 4294967285 < uint32(c+-58) {
		goto aV
	}
	if uint32(c&-33+-91) < 4294967270 {
		goto E
	}
aV:
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c5
	co = 0
	cp = *(*int32)(unsafe.Add(a, _consts[1]))
	R = cp + y
	bC = *(*float64)(unsafe.Add(a, uint32(b+16)))
	if base.F64_eq(bC, float64(0)) != 0 {
		goto aW
	}
	a2 = R + e<<1
	cq = 92
	*(*uint16)(unsafe.Add(a, uint32(a2)+4)) = uint16(cq)
	cr = base.B2i32(c < 256)
	if c < 256 {
		goto aX
	}
	a3 = 117
aY:
	*(*uint16)(unsafe.Add(a, uint32(a2+6))) = uint16(a3)
	a6 = cr
aZ:
	if a6 != 0 {
		goto a0
	}
	al = 3
a1:
	a7 = 1
	am = al << 2
	an = R + e<<(uint(a7)%32) + 8
	S = e
	a8 = al + a7
a2:
	ao = c >> (uint(am&28) % 32) & 15
	if uint32(ao) < 10 {
		goto a3
	}
	ap = ao + 87
a4:
	if base.F64_eq(bC, float64(0)) != 0 {
		goto a5
	}
	*(*uint16)(unsafe.Add(a, uint32(an))) = uint16(ap)
a6:
	a9 = a8 + -1
	if 0 < a9 {
		am = am + -4
		an = an + 2
		S = S + 1
		a8 = a9
		goto a2
	}
	W = S + 3
	ay = co
	goto C
F:
	da = *(*float64)(unsafe.Add(a, uint32(b)+272))
	s = da
	goto aM
A:
	bA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bA
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_s(z)
	c1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	c2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c1
	Fn8876(m, b+272, b+48, b+32)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto c
	}
	goto F
z:
	if H == 195 {
		goto A
	}
	if H != 67 {
		goto a7
	}
	bz = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bz
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_s(z)
	cY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cY
	Fn8877(m, b+272, b+80, b+64)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto c
	}
	goto F
a7:
	Fn10017(m, 42, 60640)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	if base.F64_lt(s, float64(0)) != 0 {
		goto a8
	}
	aX = 2147483647
a9:
	if base.F64_ne(s, s) != 0 {
		goto ba
	}
	aY = aX
bb:
	Q = aY
	goto aN
a8:
	aX = -2147483648
	goto a9
ba:
	aY = 0
	goto bb
aO:
	*(*uint8)(unsafe.Add(a, uint32(h+e)+4)) = uint8(c)
	a0 = e + 1
	*(*uint8)(unsafe.Add(a, uint32(h+a0)+4)) = uint8(Q)
	a1 = a0
	goto aP
E:
	aq = 1
	ba = c + -36
	if 27 < uint32(ba) {
		goto bc
	}
	if int32(1)<<(uint(ba)%32)&134221041 != 0 {
		g = aq
		goto b
	}
bc:
	if uint32(c+-91) < 4 {
		g = aq
		goto b
	}
	if uint32(c+-123) < 3 {
		g = aq
		goto b
	}
	if uint32(c+-9) < 5 {
		g = 2
		goto b
	}
	j = 3
	if c&-18 == 44 {
		g = j
		goto b
	}
	if 95 < c {
		goto bd
	}
	bb = c + -37
	if 27 < uint32(bb) {
		goto G
	}
	if int32(1)<<(uint(bb)%32)&174063623 == 0 {
		goto G
	}
	g = j
b:
	switch g {
	default:
	case 1:
		goto be
	case 2:
		goto bf
	case 3:
		goto bg
	}
	if o == 0 {
		goto bh
	}
	*(*uint16)(unsafe.Add(a, uint32(h+e<<1)+4)) = uint16(c)
bi:
	V = e + 1
l:
	W = V
	ay = k
	goto C
aW:
	a4 = R + e
	cs = 92
	*(*uint8)(unsafe.Add(a, uint32(a4)+4)) = uint8(cs)
	ct = base.B2i32(c < 256)
	if c < 256 {
		goto bj
	}
	a5 = 117
bk:
	*(*uint8)(unsafe.Add(a, uint32(a4+5))) = uint8(a5)
	a6 = ct
	goto aZ
aX:
	a3 = 120
	goto aY
bj:
	a5 = 120
	goto bk
a0:
	al = 1
	goto a1
a3:
	ap = ao | 48
	goto a4
a5:
	*(*uint8)(unsafe.Add(a, uint32(R+6+S))) = uint8(ap)
	goto a6
bg:
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = c7
	cz = *(*int32)(unsafe.Add(a, _consts[1]))
	T = cz + y
	bD = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_eq(bD, float64(0)) != 0 {
		goto bl
	}
	bk = T + e<<1
	cA = 92
	*(*uint16)(unsafe.Add(a, uint32(bk)+4)) = uint16(cA)
	cB = base.B2i32(c < 256)
	if c < 256 {
		goto bm
	}
	bl = 117
bn:
	*(*uint16)(unsafe.Add(a, uint32(bk+6))) = uint16(bl)
	bo = cB
bo:
	if bo != 0 {
		goto bp
	}
	at = 3
bq:
	bp = 1
	au = at << 2
	av = T + e<<(uint(bp)%32) + 8
	U = e
	bq = at + bp
br:
	aw = c >> (uint(au&28) % 32) & 15
	if uint32(aw) < 10 {
		goto bs
	}
	ax = aw + 87
bt:
	if base.F64_eq(bD, float64(0)) != 0 {
		goto bu
	}
	*(*uint16)(unsafe.Add(a, uint32(av))) = uint16(ax)
bv:
	br = bq + -1
	if 0 < br {
		au = au + -4
		av = av + 2
		U = U + 1
		bq = br
		goto br
	}
	V = U + 3
	goto l
bf:
	if o == 0 {
		goto bw
	}
	cw = 92
	*(*uint16)(unsafe.Add(a, uint32(h+e<<1)+4)) = uint16(cw)
bx:
	bi = c + -9
	if 3 < uint32(bi) {
		as = 114
		goto by
	}
	cy = *(*int32)(unsafe.Add(a, uint32(bi<<2)+uint32(_consts[85])))
	as = cy
by:
	bj = e + 1
	if o == 0 {
		goto bz
	}
	*(*uint16)(unsafe.Add(a, uint32(h+bj<<1)+4)) = uint16(as)
bA:
	V = e + 2
	goto l
be:
	if o == 0 {
		goto bB
	}
	ar = 1
	cu = 92
	*(*uint16)(unsafe.Add(a, uint32(h+e<<(uint(ar)%32))+4)) = uint16(cu)
	bf = e + ar
	*(*uint16)(unsafe.Add(a, uint32(h+bf<<(uint(ar)%32))+4)) = uint16(c)
	bh = bf
bC:
	V = bh + 1
	goto l
e:
	if c&-2048 != 55296 {
		goto bD
	}
	bd = 3
bE:
	if uint32(c+-8203) < 4294967285 {
		goto bF
	}
	be = 3
bG:
	g = be
	goto b
G:
	if uint32(c+-32) < 4 {
		g = j
		goto b
	}
	goto e
bd:
	if 8231 < c {
		goto bH
	}
	if 159 < c {
		goto bI
	}
	if c == 96 {
		g = j
		goto b
	}
	if c != 126 {
		goto e
	}
	g = j
	goto b
bH:
	if 8286 < c {
		goto bJ
	}
	bc = c + -8232
	if 7 < uint32(bc) {
		goto e
	}
	if int32(1)<<(uint(bc)%32)&131 == 0 {
		goto e
	}
	g = j
	goto b
bI:
	if c == 160 {
		g = j
		goto b
	}
	if c != 5760 {
		goto e
	}
	g = j
	goto b
bJ:
	if c == 8287 {
		g = j
		goto b
	}
	if c == 12288 {
		g = j
		goto b
	}
	if c == 65279 {
		g = j
		goto b
	}
	goto e
bD:
	bd = 0
	goto bE
bF:
	be = bd
	goto bG
bB:
	cv = 92
	*(*uint8)(unsafe.Add(a, uint32(h+e)+4)) = uint8(cv)
	bg = e + 1
	*(*uint8)(unsafe.Add(a, uint32(h+bg)+4)) = uint8(c)
	bh = bg
	goto bC
bw:
	cx = 92
	*(*uint8)(unsafe.Add(a, uint32(h+e)+4)) = uint8(cx)
	goto bx
bz:
	*(*uint8)(unsafe.Add(a, uint32(h+bj)+4)) = uint8(as)
	goto bA
bl:
	bm = T + e
	cC = 92
	*(*uint8)(unsafe.Add(a, uint32(bm)+4)) = uint8(cC)
	cD = base.B2i32(c < 256)
	if c < 256 {
		goto bK
	}
	bn = 117
bL:
	*(*uint8)(unsafe.Add(a, uint32(bm+5))) = uint8(bn)
	bo = cD
	goto bo
bm:
	bl = 120
	goto bn
bK:
	bn = 120
	goto bL
bp:
	at = 1
	goto bq
bs:
	ax = aw | 48
	goto bt
bu:
	*(*uint8)(unsafe.Add(a, uint32(T+6+U))) = uint8(ax)
	goto bv
bh:
	*(*uint8)(unsafe.Add(a, uint32(h+e)+4)) = uint8(c)
	goto bi
ax:
	bB = 67
	goto ay
}
func Fn9019(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var v, c, d, n, b, e, o, w, f, g, h, i, j, p, k, l int32
	var x, q, r int32
	var s, y, t, z, u int64
	v = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	d = c + l0
	n = c + l1
	b = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if uint32(b+2) < 3 {
		goto b
	}
	e = 8
	o = c + l2
	w = *(*int32)(unsafe.Add(a, uint32(o)+4))
	f = n + e
	g = o + e
	h = v
	i = d + e
	s = 0
c:
	if uint32(w+2) <= uint32(h+2) {
		t = 0
		goto d
	}
	y = int64(*(*uint32)(unsafe.Add(a, uint32(g))))
	t = y
d:
	z = int64(*(*uint32)(unsafe.Add(a, uint32(f))))
	u = z - t + s
	*(*uint32)(unsafe.Add(a, uint32(i))) = uint32(u)
	j = 4
	p = h + 1
	if b != p {
		f = f + j
		g = g + j
		h = p
		i = i + j
		s = u >> 32
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b
	if b == 0 {
		goto a
	}
	k = b + -1
	l = l0 + b<<2 + c + 4
e:
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	q = -1
	r = k + q
	if r != q {
		k = r
		l = l + -4
		goto e
	}
a:
	return
}
func Fn9101(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, G, v, H, I, av, aw, ax, ay, az, aA, J, f, aB, aC, aD int64
	var K, L, aE, aF, aG, aH, aI, aJ, N, w, O, P, Q, aK, aL, aM int64
	var aN, aO, aP, aQ, aR, h, R, S, T, U, aS, aT, aU, aV, aW, aX int64
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int64
	var be, bf, bg, bh, bi, bj, bk, V, bl, bm, bn, bo, bp int64
	var bq, b, br, j, o, bs, c, W, bt, bu, bv, x, bw, bx, by, bz int32
	var bA, d, p, q, bB, bC, y, z, X, Y, Z, bD, bE, bF, bG, bH int32
	var bI, aa, g, A, bJ, bK, bL, ab, bM, bN, bO, B, bP, bQ, bR, ac int32
	var ad, ae, bS, bT, bU, af, bV, ag, r, bW, s, t, ah, k, ai, aj int32
	var l, ak, C, bX, al, D, n, am, an, E, bY, ao, ap, bZ, aq, b0 int32
	var b1, b2 int32
	var b3, b4, ar, b5, as, b6, b7, b8, i, b9, ca, cb, u, at, F, au float64
	e = 0
	bq = m.G0
	b = bq - 576
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e
	G = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if G != e {
		H = G
		goto m
	}
	v = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l3))) = v
	H = v
m:
	br = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if br != 0 {
		goto n
	}
	I = 0
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(l4))) = I
n:
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aw
	j = b + 512
	o = b + 384
	bs = m.G0
	c = bs - 48
	m.G0 = c
	W = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if W == 6 {
		goto o
	}
	if W != 33 {
		goto p
	}
	ax = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ay
	Fn8721(m, c+32, c+16)
	a = m.M
	az = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = aA
	Fn8779(m, j, c)
	a = m.M
h:
	m.G0 = c + 48
	b4 = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.F64_eq(b4, float64(0)) != 0 {
		goto q
	}
	x = base.I32_wrap_i64(H)
	if x == 0 {
		goto r
	}
	if x != 6 {
		goto s
	}
r:
	bw = *(*int32)(unsafe.Add(a, _consts[86]))
	if bw != 0 {
		ar = float64(87744)
		goto t
	}
	bx = Fn9340(m)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	ar = base.F64_convert_i32_u(bx)
t:
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = ar
	J = 6
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = J
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = J
	aB = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	Fn9128(m, b+512, b+368, b+352, b+336, b+320)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+512))
	p = d + base.I32_trunc_sat_f64_u(b5)
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	bB = 7
	bC = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	y = Fn10049(m, bC, bB)
	a = m.M
	z = d + y
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = bA
	*(*int64)(unsafe.Add(a, uint32(z))) = 281474976972800
	X = y + 16
	Y = 2147483647
	if uint32(X) < uint32(Y) {
		goto u
	}
	Z = Y
v:
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 7
	K = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = K
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(y)
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aE
	Fn9303(m, b+544, b+304, b+288, 132808088)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aJ
	Fn9306(m, b+512, b+272, b+256)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	N = base.I64_reinterpret_f64(base.F64_convert_i32_s(q))
	if 18444492273895866367 < uint64(N) {
		goto w
	}
	w = N
x:
	if w == 0 {
		goto y
	}
	O = w
z:
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[88]))) = O
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[89]))) = 2
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[90]))) = 9012353215496193
	P = 4701760553595437056
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = P
	Q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Q
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aL = *(*int64)(unsafe.Add(a, uint32(l1)))
	aM = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aK
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = P
	Fn9894(m, l0, b+240, b+224, b+208, b+192)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aR
	bG = Fn9099(m, b+176)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG < q {
		goto A
	}
	if q < 1 {
		goto i
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aa = 0
	g = aa
	A = aa
B:
	bJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(bJ) <= uint32(g) {
		goto c
	}
	bK = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(bK) <= uint32(g) {
		goto c
	}
	bL = *(*int32)(unsafe.Add(a, uint32(p)+4))
	h = *(*int64)(unsafe.Add(a, uint32(d+(A+bL))))
	if h == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(h) {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = h
d:
	as = base.F64_convert_i32_u(g)
	S = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = S
	if x == 0 {
		goto D
	}
	U = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = as
	aS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	aY = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aY
	Fn9876(m, b+512, b+160, b+144, b+128, b+112)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a0
D:
	a1 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a2
	if 4294967293 < uint32(bI+-89) {
		goto j
	}
	a3 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+536)))
	if a3 != 1 {
		goto j
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a5
E:
	B = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if B == 72 {
		goto F
	}
	if B == 81 {
		goto G
	}
	if B != 0 {
		goto H
	}
	Fn10017(m, 42, 68344)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	bt = *(*int32)(unsafe.Add(a, _consts[1]))
	b3 = *(*float64)(unsafe.Add(a, uint32(o)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt+base.I32_trunc_sat_f64_u(b3))))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+uint32(_consts[21]))))
	*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_convert_i32_u(int32(uint32(bv)>>4) & 1)
	goto h
p:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	goto h
q:
	Fn10017(m, 42, 60464)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn10017(m, 42, 60512)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
u:
	Z = X
	goto v
w:
	w = 9221120237041090560
	goto x
y:
	O = -2243003720663040
	goto z
A:
	Fn10017(m, 42, 60560)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = b + 576
	return
c:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = R
	goto d
C:
	if h&4398046511104 != 0 {
		ab = b + 512
		*(*int64)(unsafe.Add(a, uint32(ab)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ab))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto d
j:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if bN != 1 {
		goto I
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a7
J:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bb
	goto E
I:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a9
	Fn9062(m, b+512, b+96)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto J
b:
	aq = g + 1
	if q != aq {
		g = aq
		A = A + 8
		goto B
	}
	goto i
H:
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = as
	bl = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	bm = *(*int64)(unsafe.Add(a, uint32(l0)))
	bn = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = V
	bo = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b))) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bl
	Fn9292(m, b+512, b+32, b+16, b)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto b
G:
	be = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if be != 1 {
		goto K
	}
	b7 = *(*float64)(unsafe.Add(a, uint32(b)+544))
	i = b7
L:
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+560))
	ac = d + base.I32_trunc_sat_f64_u(b9)
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ad != -1 {
		E = ad
		goto k
	}
	ca = *(*float64)(unsafe.Add(a, uint32(l0)))
	ae = d + base.I32_trunc_sat_f64_u(ca)
	bS = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(bS-bT+d)))
	if bU&2147483647 == 2147483646 {
		E = 0
		goto k
	}
	bj = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	af = b + 64
	bV = 0
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	cb = *(*float64)(unsafe.Add(a, uint32(af)))
	r = ag + base.I32_trunc_sat_f64_u(cb)
	bW = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	t = *(*int32)(unsafe.Add(a, uint32(ag+(bW-s)+-4)))
	if bV <= t {
		goto M
	}
	n = -1
e:
	am = 0
	if am < n {
		goto N
	}
	an = am
O:
	E = an
k:
	if uint32(E) <= uint32(g) {
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto P
	}
	ap = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
Q:
	*(*uint8)(unsafe.Add(a, uint32(d+(g+bY)+4))) = uint8(ap)
	goto b
F:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bd
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+560))
	Fn10112(m, base.I32_trunc_sat_f64_u(b6), g, b+48)
	a = m.M
	goto b
K:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if bQ != 1 {
		goto R
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bg
S:
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+512))
	i = b8
	goto L
R:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bi
	Fn9062(m, b+512, b+80)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto S
M:
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if -1 < ah {
		D = ah
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if 83 <= k {
		goto T
	}
	l = 1
g:
	ak = -1
	C = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if ak < C {
		goto U
	}
	if t < s {
		D = ak
		goto f
	}
	u = base.F64_floor(base.F64_div(base.F64_convert_i32_s(t-s), base.F64_convert_i32_u(l)))
	if base.F64_gt(u, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(u, float64(2.147483648e+09)) == 0 {
		goto l
	}
	n = base.I32_trunc_sat_f64_s(u)
	goto e
f:
	n = D
	goto e
T:
	if !(85 <= uint32(k)) {
		l = 2
		goto g
	}
	if !(87 <= uint32(k)) {
		l = 4
		goto g
	}
	if k == 90 {
		goto V
	}
	ai = 8
W:
	if k == 89 {
		goto X
	}
	aj = ai
Y:
	l = aj
	goto g
V:
	ai = 4
	goto W
X:
	aj = 2
	goto Y
U:
	if t < C*l+s {
		goto Z
	}
	al = C
aa:
	D = al
	goto f
l:
	bX = Fn10005(m, u)
	a = m.M
	n = bX
	goto e
Z:
	al = -1
	goto aa
N:
	an = n
	goto O
P:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		ao = 0
		goto ab
	}
	at = float64(4.294967296e+09)
	F = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), at)), i)
	if base.F64_lt(F, float64(0)) != 0 {
		goto ac
	}
	au = F
ad:
	ao = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(au))
ab:
	ap = ao
	goto Q
ac:
	au = base.F64_add(F, at)
	goto ad
}
func Fn9394(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	c = *(*int32)(unsafe.Add(a, _consts[1]))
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
	bE = Fn9161(m, b)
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
	bh = *(*int32)(unsafe.Add(a, _consts[74]))
	if bh == bL {
		goto a
	}
	bi = int32(uint32(d) >> 4)
	if uint32(d) < uint32(bh) {
		goto z
	}
	bM = *(*int32)(unsafe.Add(a, _consts[91]))
	bj = int32(uint32(d) >> 5)
	bk = bM + bj&134217472 + bj&224
	ca = *(*int64)(unsafe.Add(a, uint32(bk)))
	cb = *(*int64)(unsafe.Add(a, uint32(bk)+16))
	if ca&(int64(1)<<(uint(base.I64_extend_i32_u(bi))%64))&(cb^-1) == 0 {
		goto A
	}
z:
	bN = *(*int32)(unsafe.Add(a, _consts[92]))
	bO = 1
	*(*uint8)(unsafe.Add(a, uint32(bN+int32(uint32(d)>>9)))) = uint8(bO)
A:
	bP = *(*int32)(unsafe.Add(a, _consts[79]))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bP+bi))))
	if bl == 7 {
		goto a
	}
	if bl == 246 {
		goto a
	}
	bQ = 7
	bR = *(*int32)(unsafe.Add(a, _consts[93]))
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
	O = Fn9314(m, af, b+16, N, 14)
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
	Fn9290(m, b+96, b+48, b+32)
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
	bZ = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*uint8)(unsafe.Add(a, uint32(bZ+int32(uint32(d)>>4)))) = uint8(bQ)
	goto b
C:
	if d&8191 != 0 {
		goto b
	}
	goto n
B:
	bT = 0
	bU = *(*int32)(unsafe.Add(a, _consts[94]))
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
func Fn9927(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var A, bw, b, Z, g, i, B, h, ax, l, q, n, j, k, aa, C int32
	var ay, w, c, az, aA, bx, aB, S, ab, x, by, bz, bA, aC, aD, aE int32
	var bB, bC, bD, o, bE, bF, bG, ac, bH, bI, bJ, ad, bK, bL, aF, bM int32
	var bN, bO, bP, d, T, bQ, aG, aH, aI, ae, af, aJ, ag, aK, aL, bR int32
	var H, bS, bT, aM, ah, ai, I, aN, bU, bV, aO, bW, aP, aQ, y, D int32
	var J, K, aR, bX, bY, aS, aT, bZ, b0, aU, aj, ak, aV, aW, b1, aX int32
	var aY, al, U, b2, b3, b4, b5, t, b6, b7, b8, am, b9, ca, cb, an int32
	var cc, cd, aZ, ce, cf, cg, ch, V, ci, a0, a1, e, L, a2, a3, a4 int32
	var ao, ap, a5, aq, a6, a7, ar, W, cj, N, ck, cl, cm, O, cn, co int32
	var a8, as, at, P, a9, cp, cq, ba, cr, bb, bc, au, u, f, z, bd int32
	var cs, ct, cu, cv, cw, cx, be, E, cy, cz, bf, bg, F, bh, G, cA int32
	var p, cB, cC, Q, cD, cE, bi, v, cF, bj, cG, bk, bl, cH, bm, bn int32
	var cI, cJ, cK, cL, bo, cM, bp, cN, R, cO, bq, br, av, bs, bt, cP int32
	var aw, cQ, cR, cS, cT, cU, cV, cW, cX int32
	var cY, cZ, c0, c1, c2, c3, r, c4, c5, c6, c7, c8, c9, da, X, db int64
	var dc, dd, de, df, dg, dh, di, s, dj, dk, dl, dm, dn, do, dp, bu int64
	var bv, Y, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD int64
	var dE, dF, dG, dH, dI, dJ, dK, dL, dM int64
	var dN float64
	_, _, _, _, _, _, _ = bR, bT, bU, bX, cm, co, cp
	A = 0
	bw = m.G0
	b = bw - 352
	m.G0 = b
	Z = l1 & 7
	if Z == 2 {
		goto F
	}
	g = 39
G:
	i = l1
	B = b
	h = Z
	ax = -1
	l = A
	q = A
	n = A
	j = A
	k = A
	aa = A
H:
	switch ax + -1 {
	case 0:
		y = i
		D = h
		J = j
		K = k
		aR = aa
		goto p
	case 1:
		au = B
		u = l
		f = q
		z = n
		bd = aa
		goto q
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[95])) = 10
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = k
	C = 24
	if 5738 < l2 {
		goto I
	}
	if 5502 < l2 {
		goto J
	}
	if 5284 < l2 {
		goto K
	}
	if 5227 < l2 {
		goto L
	}
	if uint32(l2+-5190) < 5 {
		goto c
	}
	if l2 == 3651 {
		w = C
		goto e
	}
	if l2 != 4498 {
		goto a
	}
r:
	c = 104
b:
	switch Z + -2 {
	case 0, 2:
		goto M
	default:
	}
	aU = l7<<3 + c
	if 1024 < uint32(aU+168) {
		goto N
	}
	aj = B - (aU+183)&-16
	m.G0 = aj
	a0 = aj
	a1 = 0
	e = aj
	L = n
O:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = k
	dd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = di
	a2 = b + 152
	a3 = b + 136
	a4 = b + 120
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = ao
	s = 0
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = s
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = s
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = s
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = s
	dj = *(*int64)(unsafe.Add(a, uint32(a2)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(a2)))
	*(*int64)(unsafe.Add(a, uint32(e))) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(a3)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(a3)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(a4)))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(a4)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = do
	*(*int32)(unsafe.Add(a, uint32(e)+160)) = ao
	*(*int32)(unsafe.Add(a, uint32(e)+132)) = l7
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+124)) = l4
	*(*int32)(unsafe.Add(a, uint32(e)+120)) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+116)) = a1
	*(*int64)(unsafe.Add(a, uint32(e)+80)) = s
	*(*int64)(unsafe.Add(a, uint32(e)+88)) = s
	*(*int64)(unsafe.Add(a, uint32(e)+96)) = s
	*(*int64)(unsafe.Add(a, uint32(e)+104)) = s
	*(*int64)(unsafe.Add(a, uint32(e)+136)) = s
	*(*int64)(unsafe.Add(a, uint32(e)+144)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+152)) = ao
	if l7 < 1 {
		goto P
	}
	ap = e + c + 168
	a5 = l7
	aq = l8
Q:
	dp = *(*int64)(unsafe.Add(a, uint32(aq)))
	*(*int64)(unsafe.Add(a, uint32(ap))) = dp
	a6 = 8
	a7 = a5 + -1
	if a7 != 0 {
		ap = ap + a6
		a5 = a7
		aq = aq + a6
		goto Q
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = k
	ar = 0
	W = Fn10049(m, 2, 32)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, _consts[1]))
	N = W + cj
	*(*uint8)(unsafe.Add(a, uint32(N)+32)) = uint8(ar)
	bu = 0
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = bu
	bv = -2251799813685248
	*(*int64)(unsafe.Add(a, uint32(N))) = bv
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = bu
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = bv
	ck = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*uint8)(unsafe.Add(a, uint32(W+ck)+33)) = uint8(ar)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 32
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(W)
	cl = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*uint8)(unsafe.Add(a, uint32(W+cl)+34)) = uint8(ar)
	cm = 0
	O = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, _consts[96])) = O + 1
	cn = *(*int32)(unsafe.Add(a, _consts[97]))
	if O < cn {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = k
	co = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[96]))
	as = *(*int32)(unsafe.Add(a, _consts[97]))
	if a8 <= as {
		a9 = as
		goto R
	}
	at = as
S:
	if at != 0 {
		goto T
	}
	P = 8
U:
	if P < a8 {
		at = P
		goto S
	}
	*(*int32)(unsafe.Add(a, _consts[97])) = P
	a9 = P
R:
	cp = 0
	cq = *(*int32)(unsafe.Add(a, _consts[98]))
	ba = Fn8674(m, cq, a9*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[98])) = ba
	if ba != 0 {
		goto s
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	g = 38
	goto G
V:
	m.G0 = b + 352
	return
i:
	goto V
j:
	cO = int32(m.ExcTag)
	dM = int64(m.ExcVals[0])
	m.ExcPending = 0
	if cO == 0 {
		goto W
	}
	m.ExcPending = 1
X:
	return
q:
	if bd != 0 {
		goto Y
	}
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Y
	cs = Fn10169(m, f, b+72, 0)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		R = au
		goto j
	}
	cu = 0
	*(*int32)(unsafe.Add(a, _consts[96])) = u
	if cs == cu {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = f
	dq = *(*int64)(unsafe.Add(a, uint32(f)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(f)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dt
	Fn9167(m, b+272, b+56, b+40)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		R = au
		goto j
	}
	goto i
aa:
	*(*int32)(unsafe.Add(a, _consts[96])) = D
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = K
	Fn10167(m, y)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(y)+136)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = K
	db = *(*int64)(unsafe.Add(a, _consts[99]))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = db
	dc = *(*int64)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dc
	Fn10015(m, b+184)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		R = B
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_extend_i32_u(aT)
	bZ = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(bZ)
	goto i
p:
	if aR != 0 {
		goto aa
	}
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = X
	bX = Fn10169(m, y, b+168, 0)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		R = B
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[96])) = D
	aS = J
	aT = K
	goto t
k:
	c = 56
	goto b
d:
	c = 16
	goto b
c:
	c = 8
	goto b
e:
	c = w
	goto b
a:
	w = 0
	goto e
ab:
	if l2 == 5471 {
		goto c
	}
	goto a
ac:
	c = 176
	goto b
ad:
	c = 248
	goto b
ae:
	c = 224
	goto b
af:
	if l2 != 8934 {
		goto a
	}
	c = 144
	goto b
ag:
	c = 200
	goto b
u:
	c = 88
	goto b
ah:
	c = 64
	goto b
ai:
	c = 192
	goto b
f:
	c = 40
	goto b
aj:
	if l2 != 8488 {
		goto a
	}
	goto f
v:
	c = 160
	goto b
m:
	c = 120
	goto b
ak:
	c = 216
	goto b
al:
	c = 440
	goto b
w:
	c = 152
	goto b
x:
	c = 112
	goto b
am:
	c = 48
	goto b
an:
	if 8933 < l2 {
		goto ao
	}
	if uint32(l2+-8490) < 2 {
		goto f
	}
	switch l2 + -8507 {
	case 0, 2:
		goto k
	case 1:
		goto a
	default:
		goto aj
	}
n:
	c = 128
	goto b
ap:
	if 8487 < l2 {
		goto an
	}
	if 8483 < l2 {
		goto aq
	}
	ay = l2 + -8017
	if 14 < uint32(ay) {
		goto a
	}
	if int32(1)<<(uint(ay)%32)&20805 == 0 {
		goto a
	}
	goto c
ar:
	if 7146 < l2 {
		goto as
	}
	if 7136 < l2 {
		goto at
	}
	if l2 == 6035 {
		w = C
		goto e
	}
	if l2 == 7122 {
		goto d
	}
	if l2 != 7129 {
		goto a
	}
	goto d
au:
	switch l2 + -5883 {
	case 0:
		goto u
	case 1:
		goto ag
	case 2, 3, 4:
		goto a
	case 5:
		goto f
	default:
	}
	if l2 == 5899 {
		goto k
	}
	if l2 != 5906 {
		goto a
	}
	goto k
y:
	c = 72
	goto b
I:
	if 8016 < l2 {
		goto ap
	}
	if 6034 < l2 {
		goto ar
	}
	if 5882 < l2 {
		goto au
	}
	if 5822 < l2 {
		goto av
	}
	if l2 == 5739 {
		goto u
	}
	if l2 == 5750 {
		goto d
	}
	goto a
J:
	if 5703 < l2 {
		goto aw
	}
	if 5617 < l2 {
		goto ax
	}
	if 5593 < l2 {
		goto ay
	}
	if l2 == 5503 {
		goto y
	}
	if l2 == 5585 {
		goto k
	}
	goto a
K:
	if 5470 < l2 {
		goto az
	}
	switch l2 + -5285 {
	case 0:
		goto c
	case 1, 2, 3, 4, 5, 7:
		goto a
	case 6:
		goto n
	case 8:
		goto x
	case 9:
		goto r
	default:
	}
	if l2 == 5306 {
		goto x
	}
	if l2 == 5342 {
		goto d
	}
	goto a
L:
	if 5255 < l2 {
		goto aA
	}
	if l2 == 5228 {
		goto am
	}
	if l2 == 5248 {
		goto d
	}
	goto a
aA:
	if l2 == 5256 {
		goto c
	}
	if l2 == 5265 {
		goto c
	}
	if l2 != 5279 {
		goto a
	}
	c = 80
	goto b
az:
	switch l2 + -5484 {
	case 0, 4:
		w = C
		goto e
	case 1, 2, 3, 5, 6, 7, 11:
		goto a
	case 8, 9, 10:
		goto d
	case 12:
		goto w
	default:
		goto ab
	}
aw:
	switch l2 + -5717 {
	case 0:
		goto ai
	case 1, 3, 4, 5, 7, 8, 9, 11, 14, 15:
		goto a
	case 2:
		goto v
	case 6:
		goto m
	case 10:
		w = C
		goto e
	case 12:
		goto w
	case 13:
		goto n
	case 16:
		goto ah
	default:
	}
	switch l2 + -5704 {
	case 0:
		goto v
	default:
		goto a
	case 4:
		goto f
	}
z:
	c = 32
	goto b
ax:
	switch l2 + -5656 {
	case 0:
		goto ak
	case 1, 2, 4, 5:
		goto a
	case 3:
		goto m
	case 6:
		goto r
	default:
	}
	if l2 == 5618 {
		goto al
	}
	if l2 != 5638 {
		goto a
	}
	goto z
ay:
	switch l2 + -5594 {
	case 0:
		goto z
	case 1:
		goto d
	default:
	}
	if l2 != 5602 {
		goto a
	}
	w = C
	goto e
av:
	if l2 == 5823 {
		goto m
	}
	if l2 != 5834 {
		goto a
	}
	goto y
as:
	switch l2 + -7147 {
	case 0, 3:
		goto c
	case 1, 2:
		goto a
	default:
	}
	if l2 == 7295 {
		goto c
	}
	if l2 != 7540 {
		goto a
	}
	w = C
	goto e
at:
	switch l2 + -7137 {
	case 0, 3:
		goto c
	default:
		goto a
	}
aq:
	if uint32(l2+-8485) < 2 {
		goto d
	}
	if l2 == 8484 {
		goto f
	}
	if l2 != 8487 {
		goto a
	}
	goto n
ao:
	if 9584 < l2 {
		goto aB
	}
	switch l2 + -9460 {
	case 0:
		goto ae
	case 1, 2, 3:
		goto a
	case 4:
		goto ad
	default:
		goto af
	}
aB:
	if l2 == 9585 {
		goto ac
	}
	if l2 == 9745 {
		goto f
	}
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = g
	az = c + l7<<3
	aA = az + 168
	if uint32(aA) < 8193 {
		goto aC
	}
	bx = Fn10019(m, aA, g)
	a = m.M
	o = bx
l:
	if o < 1 {
		goto g
	}
	bE = 0
	bF = *(*int32)(unsafe.Add(a, _consts[74]))
	if bF == bE {
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, _consts[93]))
	ac = int32(uint32(o) >> 13)
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(bG+ac))))
	switch bH + -1 {
	case 0:
		goto aD
	case 1:
		goto aE
	default:
	}
g:
	bP = *(*int32)(unsafe.Add(a, _consts[1]))
	d = bP + o
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = g
	T = d + 116
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = T
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+116))
	cY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c3
	aG = b + 232
	aH = b + 216
	aI = b + 200
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = ae
	r = 0
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = r
	c4 = *(*int64)(unsafe.Add(a, uint32(aG)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(aG)))
	*(*int64)(unsafe.Add(a, uint32(d))) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(aH)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(aH)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(aI)))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(aI)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = c9
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = l7
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = l4
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = bQ
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+136)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+144)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = ae
	if l7 < 1 {
		goto aF
	}
	af = d + c + 168
	aJ = l7
	ag = l8
aG:
	da = *(*int64)(unsafe.Add(a, uint32(ag)))
	*(*int64)(unsafe.Add(a, uint32(af))) = da
	aK = 8
	aL = aJ + -1
	if aL != 0 {
		af = af + aK
		aJ = aL
		ag = ag + aK
		goto aG
	}
aF:
	if l1&32 != 0 {
		goto aH
	}
	aS = T
	aT = g
	goto t
aC:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(az+175)>>3))+uint32(_consts[75]))))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(aB<<1)+uint32(_consts[76]))))
	ab = aB * 12
	x = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[77])))
	by = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[78])))
	if uint32(by) <= uint32(x) {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[77]))) = x + S
	bz = 0
	bA = *(*int32)(unsafe.Add(a, _consts[79]))
	if g == 250 {
		goto aJ
	}
	aC = bz
aK:
	if uint32(g) < 196 {
		goto aL
	}
	aD = aC
aM:
	if g != 0 {
		goto aN
	}
	aE = -2
aO:
	*(*uint8)(unsafe.Add(a, uint32(bA+int32(uint32(x)>>4)))) = uint8(aE)
	if g != 0 {
		o = x
		goto l
	}
	if S == 0 {
		o = x
		goto l
	}
	bB = 0
	bC = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, bC+x, bB, S)
	o = x
	goto l
aI:
	bD = Fn10019(m, S, g)
	a = m.M
	o = bD
	goto l
aJ:
	aC = g
	goto aK
aL:
	aD = g
	goto aM
aN:
	aE = aD
	goto aO
A:
	bO = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*uint8)(unsafe.Add(a, uint32(bO+int32(uint32(o)>>4)))) = uint8(g)
	goto g
aE:
	if o&8191 != 0 {
		goto g
	}
	goto A
aD:
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[94]))
	ad = bJ + ac*12
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+2)))
	if bK&8 == bI {
		aF = ac
		goto aP
	}
	bL = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	aF = bL
aP:
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	bN = base.I32_rem_u_s(o-aF<<13, bM)
	if bN == 0 {
		goto A
	}
	goto g
aH:
	bR = 0
	H = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, _consts[96])) = H + 1
	bS = *(*int32)(unsafe.Add(a, _consts[97]))
	if H < bS {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = g
	bT = 0
	aM = *(*int32)(unsafe.Add(a, _consts[96]))
	ah = *(*int32)(unsafe.Add(a, _consts[97]))
	if aM <= ah {
		aN = ah
		goto aQ
	}
	ai = ah
aR:
	if ai != 0 {
		goto aS
	}
	I = 8
aT:
	if I < aM {
		ai = I
		goto aR
	}
	*(*int32)(unsafe.Add(a, _consts[97])) = I
	aN = I
aQ:
	bU = 0
	bV = *(*int32)(unsafe.Add(a, _consts[98]))
	aO = Fn8674(m, bV, aN*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[98])) = aO
	if aO != 0 {
		goto B
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bW = *(*int32)(unsafe.Add(a, _consts[98]))
	aP = bW + H*164
	aQ = b + 252
	if aQ == 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aP))) = aQ
	y = d
	D = H
	J = T
	K = g
	aR = 0
	goto p
aS:
	I = ai << 1
	goto aT
aU:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = k
	ak = 247
	aV = c + l7<<3
	aW = aV + 168
	if uint32(aW) < 8193 {
		goto aV
	}
	b1 = Fn10019(m, aW, ak)
	a = m.M
	t = b1
C:
	if t < 1 {
		goto h
	}
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[74]))
	if b7 == b6 {
		goto h
	}
	b8 = *(*int32)(unsafe.Add(a, _consts[93]))
	am = int32(uint32(t) >> 13)
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b8+am))))
	switch b9 + -1 {
	case 0:
		goto aW
	case 1:
		goto aX
	default:
	}
h:
	ch = *(*int32)(unsafe.Add(a, _consts[1]))
	V = ch + t
	*(*int32)(unsafe.Add(a, uint32(V)+116)) = t
	ci = *(*int32)(unsafe.Add(a, uint32(V)+116))
	a0 = B
	a1 = ci
	e = V
	L = V
	goto O
aV:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aV+175)>>3))+uint32(_consts[75]))))
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(aX<<1)+uint32(_consts[76]))))
	al = aX * 12
	U = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[77])))
	b2 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[78])))
	if !(uint32(b2) <= uint32(U)) {
		*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[77]))) = U + aY
		b3 = 0
		b4 = *(*int32)(unsafe.Add(a, _consts[79]))
		*(*uint8)(unsafe.Add(a, uint32(b4+int32(uint32(U)>>4)))) = uint8(b3)
		t = U
		goto C
	}
	b5 = Fn10019(m, aY, ak)
	a = m.M
	t = b5
	goto C
D:
	cg = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*uint8)(unsafe.Add(a, uint32(cg+int32(uint32(t)>>4)))) = uint8(ak)
	goto h
aX:
	if t&8191 != 0 {
		goto h
	}
	goto D
aW:
	ca = 0
	cb = *(*int32)(unsafe.Add(a, _consts[94]))
	an = cb + am*12
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(an)+2)))
	if cc&8 == ca {
		aZ = am
		goto aY
	}
	cd = *(*int32)(unsafe.Add(a, uint32(an)+8))
	aZ = cd
aY:
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	cf = base.I32_rem_u_s(t-aZ<<13, ce)
	if cf == 0 {
		goto D
	}
	goto h
s:
	cr = *(*int32)(unsafe.Add(a, _consts[98]))
	bb = cr + O*164
	bc = b + 252
	if bc == 0 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(bb))) = bc
	au = a0
	u = O
	f = e
	z = L
	bd = 0
	goto q
T:
	P = at << 1
	goto U
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	*(*int32)(unsafe.Add(a, _consts[96])) = u
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = k
	Fn10167(m, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(f)+136)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = k
	dI = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dJ
	dK = *(*int64)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dK
	dL = *(*int64)(unsafe.Add(a, _consts[99]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dL
	Fn9168(m, b+256, b+104, b+88)
	a = m.M
	goto i
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = k
	cw = *(*int32)(unsafe.Add(a, uint32(f)+116))
	if cw == 0 {
		goto a0
	}
	F = f
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = k
	du = *(*int64)(unsafe.Add(a, uint32(F)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(F)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dx
	bh = b + 24
	G = b + 8
	cA = m.G0
	p = cA - 48
	m.G0 = p
	dy = *(*int64)(unsafe.Add(a, uint32(bh)+8))
	if dy != 32 {
		goto a2
	}
	cB = 0
	cC = *(*int32)(unsafe.Add(a, _consts[1]))
	dN = *(*float64)(unsafe.Add(a, uint32(bh)))
	Q = base.I32_trunc_sat_f64_u(dN)
	cD = 1
	*(*uint8)(unsafe.Add(a, uint32(cC+Q)+34)) = uint8(cD)
	cE = *(*int32)(unsafe.Add(a, _consts[1]))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(cE+Q)+32)))
	if bi == cB {
		goto a3
	}
	dz = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = dA
	v = Fn10160(m, F, p+32, base.B2i32(bi == 2))
	a = m.M
	cF = 0
	bj = *(*int32)(unsafe.Add(a, _consts[1]))
	dB = *(*int64)(unsafe.Add(a, uint32(bj+Q)))
	*(*int64)(unsafe.Add(a, uint32(v+bj)+16)) = dB
	if v == cF {
		goto o
	}
	cG = 0
	bk = *(*int32)(unsafe.Add(a, _consts[74]))
	if bk == cG {
		goto o
	}
	bl = int32(uint32(v) >> 4)
	if uint32(v) < uint32(bk) {
		goto a4
	}
	cH = *(*int32)(unsafe.Add(a, _consts[91]))
	bm = int32(uint32(v) >> 5)
	bn = cH + bm&134217472 + bm&224
	dC = *(*int64)(unsafe.Add(a, uint32(bn)))
	dD = *(*int64)(unsafe.Add(a, uint32(bn)+16))
	if dC&(int64(1)<<(uint(base.I64_extend_i32_u(bl))%64))&(dD^-1) == 0 {
		goto a5
	}
a4:
	cI = *(*int32)(unsafe.Add(a, _consts[92]))
	cJ = 1
	*(*uint8)(unsafe.Add(a, uint32(cI+int32(uint32(v)>>9)))) = uint8(cJ)
a5:
	cK = *(*int32)(unsafe.Add(a, _consts[79]))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(cK+bl))))
	switch cL + -246 {
	case 0, 2:
		goto o
	default:
	}
	Fn10053(m, v, 248)
	a = m.M
o:
	Fn10000(m, v)
	a = m.M
a6:
	m.G0 = p + 48
	goto i
a0:
	cx = *(*int32)(unsafe.Add(a, uint32(f)+128))
	be = 0
	E = Fn10164(m, 247, cx, be)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(E)+116))
	cz = *(*int32)(unsafe.Add(a, uint32(f)+128))
	bf = cz + 168
	if bf == be {
		goto a7
	}
	base.MemoryCopy(m, E, f, bf)
a7:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(E)+132)) = bg
	*(*int32)(unsafe.Add(a, uint32(E)+116)) = cy
	*(*int32)(unsafe.Add(a, uint32(E)+112)) = bg
	F = E
	goto a1
a2:
	Fn10020(m, 33554658)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	dE = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = dF
	bo = 0
	cM = Fn10160(m, F, p+16, bo)
	a = m.M
	Fn10161(m, Q, cM, bo)
	a = m.M
	dG = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(p))) = dH
	bp = 1
	cN = Fn10160(m, F, p, bp)
	a = m.M
	Fn10161(m, Q, cN, bp)
	a = m.M
	goto a6
W:
	bq = int32(dM)
	m.G0 = R
	br = *(*int32)(unsafe.Add(a, uint32(bq+4)))
	av = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = b + 252
	bt = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if bt == 0 {
		goto E
	}
	if bs == 0 {
		goto E
	}
	cP = *(*int32)(unsafe.Add(a, uint32(av)))
	if cP == bs {
		goto a8
	}
	aw = 0
a9:
	if aw != 0 {
		cQ = *(*int32)(unsafe.Add(a, uint32(b)+348))
		cR = *(*int32)(unsafe.Add(a, uint32(b)+344))
		cS = *(*int32)(unsafe.Add(a, uint32(b)+340))
		cT = *(*int32)(unsafe.Add(a, uint32(b)+336))
		cU = *(*int32)(unsafe.Add(a, uint32(b)+332))
		cV = *(*int32)(unsafe.Add(a, uint32(b)+328))
		cW = *(*int32)(unsafe.Add(a, uint32(b)+324))
		i = cR
		B = R
		h = cT
		ax = aw
		l = cW
		q = cV
		n = cU
		j = cS
		k = cQ
		aa = br
		goto H
	}
	Fn66(m, av, br)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	aw = bt
	goto a9
}
