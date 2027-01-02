package p252

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p251"
	"unsafe"
)

func Fn54(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, b, R, S, h, n, d, i, T, o, U, V, p, j, W, q int32
	var X, Y, r, k, Z, s, aa, ab, t, l, ac, u, ad, ae, v, e int32
	var w, af, ag, g, ah, ai, aj, ak, x, c, y, al, z, A, am, an int32
	var ao, ap int32
	var f, B, aq, ar, as, at, C, au, av, aw, ax, D, ay, az, aA, aB int64
	var E, aC, aD, aE, aF, F, aG, aH, aI, G, aJ, aK, H, I, aL, aM int64
	var aN, J int64
	var K, L, N, O, P, aO, aP float64
	Q = m.G0
	b = Q - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(R-(b+384)) < 131073 {
		goto b
	}
	Fn8678(m, b+384)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	h = Fn10114(m, l1, 3)
	a = m.M
	n = 2
	Fn9120(m, b+368, n)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	K = *(*float64)(unsafe.Add(a, uint32(b)+368))
	i = d + base.I32_trunc_sat_f64_u(K)
	T = 50115
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(T)
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = 4694986874773569536
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4694986737334616064
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(n)
	o = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[1])))
	if o != 0 {
		goto c
	}
	U = Fn10115(m, 784616)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(U)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	aq = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	Fn9394(m, b+272, b+176, 2515416, b+160)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
d:
	at = *(*int64)(unsafe.Add(a, uint32(b)+376))
	p = 2
	Fn9120(m, b+352, p)
	a = m.M
	L = *(*float64)(unsafe.Add(a, uint32(b)+352))
	j = d + base.I32_trunc_sat_f64_u(L)
	W = 50115
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(W)
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = 4694986874773569536
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4686654569499852800
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[2])))
	if q != 0 {
		goto e
	}
	X = Fn10115(m, 784648)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(X)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	au = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aw
	Fn9394(m, b+272, b+144, 2515488, b+128)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
f:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+360))
	r = 2
	Fn9120(m, b+336, r)
	a = m.M
	N = *(*float64)(unsafe.Add(a, uint32(b)+336))
	k = d + base.I32_trunc_sat_f64_u(N)
	Z = 50115
	*(*uint16)(unsafe.Add(a, uint32(k)+16)) = uint16(Z)
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = 4694986874773569536
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4694987561968336896
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(r)
	s = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[3])))
	if s != 0 {
		goto g
	}
	aa = Fn10115(m, 784688)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(aa)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	ay = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aA
	Fn9394(m, b+272, b+112, 2515560, b+96)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
h:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+344))
	t = 2
	Fn9120(m, b+320, t)
	a = m.M
	O = *(*float64)(unsafe.Add(a, uint32(b)+320))
	l = d + base.I32_trunc_sat_f64_u(O)
	ac = 50115
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(ac)
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = 4694986874773569536
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4694987561968336896
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(t)
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[4])))
	if u != 0 {
		goto i
	}
	ad = Fn10115(m, 784720)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(ad)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	aC = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	Fn9394(m, b+272, b+80, 2515632, b+64)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
j:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+328))
	v = 4
	Fn9120(m, b+304, v)
	a = m.M
	P = *(*float64)(unsafe.Add(a, uint32(b)+304))
	e = d + base.I32_trunc_sat_f64_u(P)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(aB)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(at)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(ax)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(aF)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = L
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = K
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = N
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = O
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(v)
	w = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[5])))
	if w != 0 {
		goto k
	}
	af = Fn10115(m, 784752)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(af)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	aG = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aI
	Fn9394(m, b+272, b+48, 2515704, b+32)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
l:
	g = d + h
	G = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(G)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = P
	if uint32(base.I32_wrap_i64(G)) < 3 {
		goto m
	}
	Fn10056(m, h)
	a = m.M
m:
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[6]))
	aj = Fn10113(m, ai+6550, ah)
	a = m.M
	ak = 6
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(ak)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = base.F64_convert_i32_u(aj)
	Fn10056(m, h)
	a = m.M
	x = 28
	Fn9120(m, b+272, x)
	a = m.M
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aK
	aO = *(*float64)(unsafe.Add(a, uint32(b)+368))
	c = d + base.I32_trunc_sat_f64_u(aO)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4694988867638394880
	H = 4694988730199441408
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = H
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 4694703544370987008
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 4694453680353574912
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 4694781815854989312
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 4694781884574466048
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 4694782022013419520
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 4694477800889909248
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 4694782159452372992
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -4340410370284600381
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 4694450656696598528
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = 4694451137732935680
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = 4694782228171849728
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = -1010580541
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = 4694782296891326464
	y = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(y)
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = 4694782365610803200
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = 4694989005077348352
	al = 17347
	*(*uint16)(unsafe.Add(a, uint32(c)+93)) = uint16(al)
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = 4694989279955255296
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = 4694989417394208768
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(y)
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = 4694989623552638976
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = 4694989967150022656
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = 4694990104588976128
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = 4694990242027929600
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = 4694990448186359808
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = 4694990654344790016
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = 4694990860503220224
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = -4340410370284633277
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = 4694801469625335808
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = 4694991135381127168
	z = 50115
	*(*uint16)(unsafe.Add(a, uint32(c)+232)) = uint16(z)
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = 4694548032195133440
	*(*uint16)(unsafe.Add(a, uint32(c)+234)) = uint16(z)
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = H
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(x)
	A = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[7])))
	if A != 0 {
		goto n
	}
	am = Fn10115(m, 785112)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(am)
	I = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	aL = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = aN
	Fn9394(m, b+272, b+16, 2515776, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
o:
	aP = *(*float64)(unsafe.Add(a, uint32(b)+368))
	J = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*uint8)(unsafe.Add(a, uint32(g)+48)) = uint8(J)
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = aP
	if uint32(base.I32_wrap_i64(J)) < 3 {
		goto p
	}
	Fn10056(m, h)
	a = m.M
p:
	ao = *(*int32)(unsafe.Add(a, _consts[6]))
	ap = Fn10113(m, ao+6551, h)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(ap)
	m.G0 = b + 2432
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(o)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(q)
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(s)
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(u)
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(w)
	goto l
n:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(A)
	goto o
}
func Fn98(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var R, b, S, T, h, o, d, i, U, p, V, W, q, j, X, r int32
	var Y, Z, s, k, aa, t, ab, ac, u, l, ad, v, ae, af, w, e int32
	var x, ag, ah, g, ai, aj, ak, al, y, c, z, n, A, am, an, ao int32
	var ap int32
	var f, B, aq, ar, as, at, C, au, av, aw, ax, D, ay, az, aA, aB int64
	var E, aC, aD, aE, aF, F, aG, aH, aI, G, aJ, aK, H, I, J, aL int64
	var aM, aN, K int64
	var L, N, O, P, Q, aO, aP float64
	R = m.G0
	b = R - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(S-(b+384)) < 131073 {
		goto b
	}
	Fn8678(m, b+384)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	h = Fn10114(m, l1, 3)
	a = m.M
	o = 2
	Fn9120(m, b+368, o)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	L = *(*float64)(unsafe.Add(a, uint32(b)+368))
	i = d + base.I32_trunc_sat_f64_u(L)
	U = 50115
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(U)
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = 4694953889424736256
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4694953751985782784
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[9])))
	if p != 0 {
		goto c
	}
	V = Fn10115(m, 780776)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(V)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	aq = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	Fn9394(m, b+272, b+176, 2514120, b+160)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
d:
	at = *(*int64)(unsafe.Add(a, uint32(b)+376))
	q = 2
	Fn9120(m, b+352, q)
	a = m.M
	N = *(*float64)(unsafe.Add(a, uint32(b)+352))
	j = d + base.I32_trunc_sat_f64_u(N)
	X = 50115
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(X)
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = 4694953889424736256
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4694954301741596672
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(q)
	r = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[10])))
	if r != 0 {
		goto e
	}
	Y = Fn10115(m, 780824)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(Y)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	au = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aw
	Fn9394(m, b+272, b+144, 2514192, b+128)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
f:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+360))
	s = 2
	Fn9120(m, b+336, s)
	a = m.M
	O = *(*float64)(unsafe.Add(a, uint32(b)+336))
	k = d + base.I32_trunc_sat_f64_u(O)
	aa = 50115
	*(*uint16)(unsafe.Add(a, uint32(k)+16)) = uint16(aa)
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = 4694953889424736256
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4694954714058457088
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(s)
	t = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[11])))
	if t != 0 {
		goto g
	}
	ab = Fn10115(m, 780872)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(ab)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	ay = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aA
	Fn9394(m, b+272, b+112, 2514264, b+96)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
h:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+344))
	u = 2
	Fn9120(m, b+320, u)
	a = m.M
	P = *(*float64)(unsafe.Add(a, uint32(b)+320))
	l = d + base.I32_trunc_sat_f64_u(P)
	ad = 50115
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(ad)
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = 4694953889424736256
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4694954714058457088
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(u)
	v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[12])))
	if v != 0 {
		goto i
	}
	ae = Fn10115(m, 780904)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(ae)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	aC = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	Fn9394(m, b+272, b+80, 2514336, b+64)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
j:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+328))
	w = 4
	Fn9120(m, b+304, w)
	a = m.M
	Q = *(*float64)(unsafe.Add(a, uint32(b)+304))
	e = d + base.I32_trunc_sat_f64_u(Q)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(aB)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(at)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(ax)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(aF)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = N
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = L
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = O
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = P
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(w)
	x = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[13])))
	if x != 0 {
		goto k
	}
	ag = Fn10115(m, 780936)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(ag)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	aG = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aI
	Fn9394(m, b+272, b+48, 2514408, b+32)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
l:
	g = d + h
	G = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(G)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = Q
	if uint32(base.I32_wrap_i64(G)) < 3 {
		goto m
	}
	Fn10056(m, h)
	a = m.M
m:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[6]))
	ak = Fn10113(m, aj+6535, ai)
	a = m.M
	al = 6
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(al)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = base.F64_convert_i32_u(ak)
	Fn10056(m, h)
	a = m.M
	y = 28
	Fn9120(m, b+272, y)
	a = m.M
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aK
	aO = *(*float64)(unsafe.Add(a, uint32(b)+368))
	c = d + base.I32_trunc_sat_f64_u(aO)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4694956225886945280
	H = 4694956088447991808
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = H
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 4694703544370987008
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 4694453680353574912
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 4694781815854989312
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 4694781884574466048
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 4694782022013419520
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 4694477800889909248
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 4694782159452372992
	I = -4340410370284600381
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = I
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 4694450656696598528
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = 4694451137732935680
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = 4694782228171849728
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = -1010580541
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = 4694782296891326464
	z = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(z)
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = 4694782365610803200
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = 4694956432045375488
	n = 50115
	*(*uint16)(unsafe.Add(a, uint32(c)+93)) = uint16(n)
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = 4694956638203805696
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = 4694956775642759168
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(z)
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = 4694956913081712640
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = 4694957050520666112
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = 4694957187959619584
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = 4694957325398573056
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = 4694957462837526528
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = 4694957600276480000
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = 4694957875154386944
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = I
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = 4694958150032293888
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = 4694958287471247360
	*(*uint16)(unsafe.Add(a, uint32(c)+232)) = uint16(n)
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = 4694548032195133440
	*(*uint16)(unsafe.Add(a, uint32(c)+234)) = uint16(n)
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = H
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(y)
	A = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[14])))
	if A != 0 {
		goto n
	}
	am = Fn10115(m, 781288)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(am)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	aL = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = aN
	Fn9394(m, b+272, b+16, 2514480, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
o:
	aP = *(*float64)(unsafe.Add(a, uint32(b)+368))
	K = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*uint8)(unsafe.Add(a, uint32(g)+48)) = uint8(K)
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = aP
	if uint32(base.I32_wrap_i64(K)) < 3 {
		goto p
	}
	Fn10056(m, h)
	a = m.M
p:
	ao = *(*int32)(unsafe.Add(a, _consts[6]))
	ap = Fn10113(m, ao+6536, h)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(ap)
	m.G0 = b + 2432
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(p)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(r)
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(t)
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(v)
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(x)
	goto l
n:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(A)
	goto o
}
func Fn184(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var K, b, L, N, k, d, O, P, Q, R, S, T, n, o, U, V int32
	var p, q, W, X, Y, Z, aa, ab, ac, ad, ae, af int32
	var c, r, ag, s, ah, ai, t, aj, ak, al, am, an, u, ao, ap, aq int64
	var v, ar, as, at, au, av, aw, e, ax, ay, w, x, az, aA, aB, aC int64
	var aD, aE, f, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int64
	var aS, aT, aU, aV, aW, aX, y, z, l, A, B, C, D, g, E, aY int64
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7 int64
	var a8, i, F, G, a9, ba, bb, bc, h, H, bd, be, j, I, J, bf float64
	K = m.G0
	b = K - 2736
	m.G0 = b
	if 33030144 <= uint32(b+672) {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(L-(b+672)) < 131073 {
		goto e
	}
	Fn8678(m, b+672)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c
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
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	d = k + l1
	r = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	a8 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = r
	ag = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ag
	Fn10157(m, b+624, b+384, 590320, 4532136)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	i = base.F64_convert_i32_u(l1)
	s = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if 1 < uint64(s+-1) {
		goto j
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+624))
	G = float64(0)
	if base.F64_gt(F, G)|base.F64_lt(F, G) == 1 {
		goto f
	}
c:
	v = 37
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = v
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(n)
	o = k + n
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(o)+240)))
	bc = *(*float64)(unsafe.Add(a, uint32(o)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ar
k:
	as = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = av
	Fn9878(m, b+608, b+288, b+272)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aw
	e = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = e
	h = *(*float64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = h
	if 1 < uint64(e+-1) {
		goto l
	}
	H = float64(0)
	if base.F64_gt(h, H)|base.F64_lt(h, H) == 1 {
		goto g
	}
	f = e
	j = h
d:
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = f
	if 1 < uint64(f+-1) {
		goto m
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+544))
	J = float64(0)
	if base.F64_gt(I, J)|base.F64_lt(I, J) == 1 {
		goto h
	}
b:
	aN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aN&4294967167 != 67 {
		goto n
	}
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = aP
o:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	bf = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	aT = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if aT&4294967167 != 67 {
		goto p
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = aV
i:
	y = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = z
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = 4693319396670570496
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aS
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = 4693318984353710080
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = 4693319602829000704
	Fn10143(m, b+2720, 5, b+464)
	a = m.M
	A = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = B
	C = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = C
	D = 6
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = D
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = g
	E = 7
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	Fn9118(m, b+448, b+64, b+48, b+32, b+16)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b))) = aZ
	Fn10015(m, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
f:
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = i
	t = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	a9 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = t
	aj = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aj
	Fn10157(m, b+576, b+352, 590320, 4532208)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = an
	Fn9878(m, b+560, b+336, b+320)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if S != 0 {
		goto q
	}
	ba = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if base.I32_trunc_sat_f64_u(ba) == 0 {
		goto c
	}
q:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = i
	u = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	bb = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = u
	ao = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ao
	Fn10157(m, b+2720, b+304, 590320, 4532280)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aq
	goto k
j:
	if s == 0 {
		goto c
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ai
	P = Fn10003(m, b+368)
	a = m.M
	if P == 0 {
		goto c
	}
	goto f
g:
	w = 37
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = w
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(p)
	q = k + p
	x = int64(*(*uint8)(unsafe.Add(a, uint32(q)+256)))
	bd = *(*float64)(unsafe.Add(a, uint32(q)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = x
	az = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = az
	Fn10157(m, b+592, b+240, 6328, 4532352)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aD
	Fn9878(m, b+2720, b+224, b+208)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	be = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	f = aE
	j = be
	goto d
l:
	if e == 0 {
		f = 0
		j = h
		goto d
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ay
	V = Fn10003(m, b+256)
	a = m.M
	if V == 0 {
		f = e
		j = h
		goto d
	}
	goto g
r:
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a5
	Fn9873(m, b+2720, b+144, b+128, b+112)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a7
	m.G0 = b + 2736
	return
h:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aI
	Fn10157(m, b+2720, b+176, 584920, 4532424)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	if aJ&4294967167 != 67 {
		goto b
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aL
	Fn10157(m, b+2720, b+160, 584912, 4532496)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	if aM&4294967167 == 67 {
		goto r
	}
	goto b
m:
	if f == 0 {
		goto b
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aG
	Y = Fn10003(m, b+192)
	a = m.M
	if Y == 0 {
		goto b
	}
	goto h
n:
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aR
	Fn9072(m, b+2720, b+96)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto o
p:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aX
	Fn9072(m, b+2720, b+80)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn2393(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var P, b, Q, R, h, n, d, i, S, o, T, U, p, j, V, q int32
	var W, X, r, k, Y, s, Z, aa, t, l, ab, u, ac, ad, v, e int32
	var w, ae, af, g, ag, ah, ai, aj, x, c, ak, y, al, am, z, an int32
	var ao, ap, aq int32
	var f, A, ar, as, at, au, B, av, aw, ax, ay, C, az, aA, aB, aC int64
	var D, aD, aE, aF, aG, E, aH, aI, aJ, F, aK, aL, G, H, aM, aN int64
	var aO, I int64
	var J, K, L, N, O, aP, aQ float64
	P = m.G0
	b = P - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(Q-(b+384)) < 131073 {
		goto b
	}
	Fn8678(m, b+384)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	h = Fn10114(m, l1, 3)
	a = m.M
	n = 2
	Fn9120(m, b+368, n)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	J = *(*float64)(unsafe.Add(a, uint32(b)+368))
	i = d + base.I32_trunc_sat_f64_u(J)
	S = 49987
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(S)
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = 4694885169948000256
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4695084181552627712
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(n)
	o = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[15])))
	if o != 0 {
		goto c
	}
	T = Fn10115(m, 795936)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(T)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = A
	ar = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = at
	Fn9394(m, b+272, b+176, 2518512, b+160)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
d:
	au = *(*int64)(unsafe.Add(a, uint32(b)+376))
	p = 2
	Fn9120(m, b+352, p)
	a = m.M
	K = *(*float64)(unsafe.Add(a, uint32(b)+352))
	j = d + base.I32_trunc_sat_f64_u(K)
	V = 49987
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(V)
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = 4694885169948000256
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4695084525150011392
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[16])))
	if q != 0 {
		goto e
	}
	W = Fn10115(m, 795984)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(W)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	av = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ax
	Fn9394(m, b+272, b+144, 2518584, b+128)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
f:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+360))
	r = 2
	Fn9120(m, b+336, r)
	a = m.M
	L = *(*float64)(unsafe.Add(a, uint32(b)+336))
	k = d + base.I32_trunc_sat_f64_u(L)
	Y = 49987
	*(*uint16)(unsafe.Add(a, uint32(k)+16)) = uint16(Y)
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = 4694885169948000256
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4695084937466871808
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(r)
	s = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[17])))
	if s != 0 {
		goto g
	}
	Z = Fn10115(m, 796024)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(Z)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	az = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aB
	Fn9394(m, b+272, b+112, 2518656, b+96)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
h:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+344))
	t = 2
	Fn9120(m, b+320, t)
	a = m.M
	N = *(*float64)(unsafe.Add(a, uint32(b)+320))
	l = d + base.I32_trunc_sat_f64_u(N)
	ab = 49987
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(ab)
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = 4694885169948000256
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4695084937466871808
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(t)
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[18])))
	if u != 0 {
		goto i
	}
	ac = Fn10115(m, 796056)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(ac)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	aD = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
	Fn9394(m, b+272, b+80, 2518728, b+64)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
j:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+328))
	v = 4
	Fn9120(m, b+304, v)
	a = m.M
	O = *(*float64)(unsafe.Add(a, uint32(b)+304))
	e = d + base.I32_trunc_sat_f64_u(O)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(aC)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(au)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(ay)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(aG)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = K
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = J
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = L
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = N
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(v)
	w = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[19])))
	if w != 0 {
		goto k
	}
	ae = Fn10115(m, 796088)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(ae)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	aH = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aJ
	Fn9394(m, b+272, b+48, 2518800, b+32)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
l:
	g = d + h
	F = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(F)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = O
	if uint32(base.I32_wrap_i64(F)) < 3 {
		goto m
	}
	Fn10056(m, h)
	a = m.M
m:
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[6]))
	ai = Fn10113(m, ah+6586, ag)
	a = m.M
	aj = 6
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(aj)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = base.F64_convert_i32_u(ai)
	Fn10056(m, h)
	a = m.M
	x = 28
	Fn9120(m, b+272, x)
	a = m.M
	aK = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aL
	aP = *(*float64)(unsafe.Add(a, uint32(b)+368))
	c = d + base.I32_trunc_sat_f64_u(aP)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4695086036978499584
	G = 4695085968259022848
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = G
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 4694703544370987008
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 4695086174417453056
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 4694781815854989312
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 4694781884574466048
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 4694782022013419520
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 4694477800889909248
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 4694782159452372992
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -4340410372432116925
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 4694450656696598528
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = 4694451137732935680
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = 4694782228171849728
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = -1010580541
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = 4694782296891326464
	ak = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(ak)
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = 4694782365610803200
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = 4695086311856406528
	y = 17347
	*(*uint16)(unsafe.Add(a, uint32(c)+93)) = uint16(y)
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = 4695086518014836736
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = 4695086655453790208
	al = 67
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(al)
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = 4695086792892743680
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = 4695086930331697152
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = 4695087136490127360
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = 4695087342648557568
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = 4695087548806987776
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = 4695087754965417984
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = 4695088029843324928
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = 4846791580151137091
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = 4695088373440708608
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = 4695088579599138816
	am = 17219
	*(*uint16)(unsafe.Add(a, uint32(c)+232)) = uint16(am)
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = 4694548032195133440
	*(*uint16)(unsafe.Add(a, uint32(c)+234)) = uint16(y)
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = G
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(x)
	z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[20])))
	if z != 0 {
		goto n
	}
	an = Fn10115(m, 796464)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(an)
	H = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	aM = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = aO
	Fn9394(m, b+272, b+16, 2518872, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
o:
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+368))
	I = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*uint8)(unsafe.Add(a, uint32(g)+48)) = uint8(I)
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = aQ
	if uint32(base.I32_wrap_i64(I)) < 3 {
		goto p
	}
	Fn10056(m, h)
	a = m.M
p:
	ap = *(*int32)(unsafe.Add(a, _consts[6]))
	aq = Fn10113(m, ap+6587, h)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(aq)
	m.G0 = b + 2432
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(o)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(q)
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(s)
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(u)
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(w)
	goto l
n:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(z)
	goto o
}
func Fn2436(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var P, b, Q, R, h, n, d, i, S, o, T, U, p, j, V, q int32
	var W, X, r, k, Y, s, Z, aa, t, l, ab, u, ac, ad, v, e int32
	var w, ae, af, g, ag, ah, ai, aj, x, c, ak, al, am, an, ao, y int32
	var ap, aq, ar, as int32
	var f, z, at, au, av, aw, A, ax, ay, az, aA, B, aB, aC, aD, aE int64
	var C, aF, aG, aH, aI, D, aJ, aK, aL, E, aM, aN, F, G, H, aO int64
	var aP, aQ, I int64
	var J, K, L, N, O, aR, aS float64
	P = m.G0
	b = P - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(Q-(b+384)) < 131073 {
		goto b
	}
	Fn8678(m, b+384)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	h = Fn10114(m, l1, 3)
	a = m.M
	n = 2
	Fn9120(m, b+368, n)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	J = *(*float64)(unsafe.Add(a, uint32(b)+368))
	i = d + base.I32_trunc_sat_f64_u(J)
	S = 50115
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(S)
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = 4695406338459566080
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4695406269740089344
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(n)
	o = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[21])))
	if o != 0 {
		goto c
	}
	T = Fn10115(m, 833440)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(T)
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z
	at = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = av
	Fn9394(m, b+272, b+176, 2529096, b+160)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
d:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+376))
	p = 2
	Fn9120(m, b+352, p)
	a = m.M
	K = *(*float64)(unsafe.Add(a, uint32(b)+352))
	j = d + base.I32_trunc_sat_f64_u(K)
	V = 50115
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(V)
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = 4695406338459566080
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4694832187231436800
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[22])))
	if q != 0 {
		goto e
	}
	W = Fn10115(m, 833472)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(W)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	ax = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = az
	Fn9394(m, b+272, b+144, 2529168, b+128)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
f:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+360))
	r = 2
	Fn9120(m, b+336, r)
	a = m.M
	L = *(*float64)(unsafe.Add(a, uint32(b)+336))
	k = d + base.I32_trunc_sat_f64_u(L)
	Y = 50115
	*(*uint16)(unsafe.Add(a, uint32(k)+16)) = uint16(Y)
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = 4695406338459566080
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4695406956934856704
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(r)
	s = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[23])))
	if s != 0 {
		goto g
	}
	Z = Fn10115(m, 833512)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(Z)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	aB = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aD
	Fn9394(m, b+272, b+112, 2529240, b+96)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
h:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+344))
	t = 2
	Fn9120(m, b+320, t)
	a = m.M
	N = *(*float64)(unsafe.Add(a, uint32(b)+320))
	l = d + base.I32_trunc_sat_f64_u(N)
	ab = 50115
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(ab)
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = 4695406338459566080
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4695406956934856704
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(t)
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[24])))
	if u != 0 {
		goto i
	}
	ac = Fn10115(m, 833544)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(ac)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	aF = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aH
	Fn9394(m, b+272, b+80, 2529312, b+64)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
j:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+328))
	v = 4
	Fn9120(m, b+304, v)
	a = m.M
	O = *(*float64)(unsafe.Add(a, uint32(b)+304))
	e = d + base.I32_trunc_sat_f64_u(O)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(aE)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(aw)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(aA)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(aI)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = K
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = J
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = L
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = N
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(v)
	w = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[25])))
	if w != 0 {
		goto k
	}
	ae = Fn10115(m, 833576)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(ae)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aL
	Fn9394(m, b+272, b+48, 2529384, b+32)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
l:
	g = d + h
	E = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(E)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = O
	if uint32(base.I32_wrap_i64(E)) < 3 {
		goto m
	}
	Fn10056(m, h)
	a = m.M
m:
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[6]))
	ai = Fn10113(m, ah+6696, ag)
	a = m.M
	aj = 6
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(aj)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = base.F64_convert_i32_u(ai)
	Fn10056(m, h)
	a = m.M
	x = 28
	Fn9120(m, b+272, x)
	a = m.M
	aM = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aN
	aR = *(*float64)(unsafe.Add(a, uint32(b)+368))
	c = d + base.I32_trunc_sat_f64_u(aR)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4695408537482821632
	F = 4695408262604914688
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = F
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 4694703544370987008
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 4694453680353574912
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 4694781815854989312
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 4694781884574466048
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 4694782022013419520
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 4694477800889909248
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 4694782159452372992
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -4340410370284633277
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 4694450656696598528
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = 4694451137732935680
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = 4694782228171849728
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = -1010580541
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = 4694782296891326464
	ak = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(ak)
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = 4694782365610803200
	G = 4695408881080205312
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = G
	al = 50115
	*(*uint16)(unsafe.Add(a, uint32(c)+93)) = uint16(al)
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = 4695409018519158784
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = G
	am = 67
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(am)
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = 4695409224677588992
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = 4695409430836019200
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = 4695409705713926144
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = 4695409980591833088
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = 4695410118030786560
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = 4695410255469740032
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = 4695410736506077184
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = 4846932867395339203
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = 4695411080103460864
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = 4695411286261891072
	an = 17219
	*(*uint16)(unsafe.Add(a, uint32(c)+232)) = uint16(an)
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = 4694548032195133440
	ao = 17347
	*(*uint16)(unsafe.Add(a, uint32(c)+234)) = uint16(ao)
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = F
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(x)
	y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[26])))
	if y != 0 {
		goto n
	}
	ap = Fn10115(m, 834040)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(ap)
	H = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	aO = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = aQ
	Fn9394(m, b+272, b+16, 2529456, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
o:
	aS = *(*float64)(unsafe.Add(a, uint32(b)+368))
	I = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*uint8)(unsafe.Add(a, uint32(g)+48)) = uint8(I)
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = aS
	if uint32(base.I32_wrap_i64(I)) < 3 {
		goto p
	}
	Fn10056(m, h)
	a = m.M
p:
	ar = *(*int32)(unsafe.Add(a, _consts[6]))
	as = Fn10113(m, ar+6697, h)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(as)
	m.G0 = b + 2432
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(o)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(q)
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(s)
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(u)
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(w)
	goto l
n:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(y)
	goto o
}
func Fn2447(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ad, b, ae, af, ag, B, C, D, k, E, d, ah, F, ai, aj, e int32
	var ak, al, am, an, ao, ap int32
	var f, G, H, p, aq, ar, q, as, I, at, au, av, aw, ax, J, ay int64
	var r, s, az, t, aA, l, K, L, N, aB, u, n, O, P, Q, aC int64
	var v, R, S, T, aD, w, aE, aF, aG, aH, aI, aJ, aK, aL, aM, x int64
	var aN, o, U, V, W, aO, y, X, Y, Z, aP, z, aa, ab, ac, aQ int64
	var A, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int64
	var g, a3, a4, a5, a6, h, c, a7, i, j float64
	ad = m.G0
	b = ad - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(ae-(b+448)) < 131073 {
		goto h
	}
	Fn8678(m, b+448)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
h:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f
	G = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.I32_wrap_i64(G) == 0 {
		goto o
	}
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	p = G
	k = ag
p:
	aq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ar
	g = *(*float64)(unsafe.Add(a, uint32(l4)))
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	E = 3
	Fn9120(m, b+400, E)
	a = m.M
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+400))
	d = k + base.I32_trunc_sat_f64_u(a3)
	ah = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ah)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(q)
	as = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(as)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681486864849305600
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = a4
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(E)
	F = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[27])))
	if F != 0 {
		goto q
	}
	ai = Fn10115(m, 179256)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(ai)
	I = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = I
	at = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = av
	Fn9394(m, b+352, b+192, 2165280, b+176)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
r:
	e = k + l1
	a5 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a5
	aw = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ax
	J = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = J
	ay = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ay
	Fn10157(m, b+352, b+160, 98232, 2765472)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	az = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = az
	a6 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = r
	Fn10157(m, b+352, b+144, 127048, 2765544)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = t
	aA = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aA
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = l
	h = *(*float64)(unsafe.Add(a, uint32(b)+400))
	K = t + -1
	if 3 < uint64(K) {
		goto b
	}
	switch base.I32_wrap_i64(K) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto s
	}
	L = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(L) {
		goto t
	}
	N = L
u:
	u = N
i:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = u
	c = *(*float64)(unsafe.Add(a, uint32(b)+432))
	n = *(*int64)(unsafe.Add(a, uint32(b)+440))
	O = n + -1
	if 3 < uint64(O) {
		goto c
	}
	switch base.I32_wrap_i64(O) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto v
	}
	P = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(P) {
		goto w
	}
	Q = P
x:
	v = Q
j:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = -536561674227640
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = v
	R = q + -1
	if 3 < uint64(R) {
		goto d
	}
	switch base.I32_wrap_i64(R) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto y
	}
	S = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(S) {
		goto z
	}
	T = S
A:
	w = T
k:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = w
	aE = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aJ
	Fn9895(m, b+352, b+128, b+112, b+96, 5, b+280)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aK
	a7 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a7
	aL = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aM
	Fn10157(m, b+352, b+80, 132024, 2765616)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = x
	aN = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aN
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = o
	i = *(*float64)(unsafe.Add(a, uint32(b)+400))
	U = x + -1
	if 3 < uint64(U) {
		goto e
	}
	switch base.I32_wrap_i64(U) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto B
	}
	V = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(V) {
		goto C
	}
	W = V
D:
	y = W
l:
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = y
	X = n + -1
	if 3 < uint64(X) {
		goto f
	}
	switch base.I32_wrap_i64(X) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto E
	}
	Y = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(Y) {
		goto F
	}
	Z = Y
G:
	z = Z
m:
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = -536561674222664
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = z
	j = *(*float64)(unsafe.Add(a, uint32(l5)))
	aa = p + -1
	if 3 < uint64(aa) {
		goto g
	}
	switch base.I32_wrap_i64(aa) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto H
	}
	ab = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(ab) {
		goto I
	}
	ac = ab
J:
	A = ac
n:
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = A
	aR = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aW
	Fn9895(m, b+352, b+64, b+48, b+32, 5, b+208)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ap == 0 {
		goto K
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a0
	Fn10004(m, l0, b+16, b)
	a = m.M
L:
	m.G0 = b + 2496
	return
a:
	return
o:
	H = 72
	B = 0
	C = Fn10106(m, B, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = H
	*(*float64)(unsafe.Add(a, uint32(l5))) = base.F64_convert_i32_u(C)
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(C+D))) = B
	p = H
	k = D
	goto p
q:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(F)
	goto r
b:
	u = t<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto i
s:
	if base.F64_ge(h, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto b
	}
M:
	aB = Fn9997(m, h)
	a = m.M
	u = aB
	goto i
t:
	N = 9221120237041090560
	goto u
c:
	v = n<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto j
v:
	if base.F64_ge(c, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
N:
	aC = Fn9997(m, c)
	a = m.M
	v = aC
	goto j
w:
	Q = 9221120237041090560
	goto x
d:
	w = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto k
y:
	if base.F64_ge(g, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto d
	}
O:
	aD = Fn9997(m, g)
	a = m.M
	w = aD
	goto k
z:
	T = 9221120237041090560
	goto A
e:
	y = x<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto l
B:
	if base.F64_ge(i, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto e
	}
P:
	aO = Fn9997(m, i)
	a = m.M
	y = aO
	goto l
C:
	W = 9221120237041090560
	goto D
f:
	z = n<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto m
E:
	if base.F64_ge(c, float64(0)) == 0 {
		goto Q
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
Q:
	aP = Fn9997(m, c)
	a = m.M
	z = aP
	goto m
F:
	Z = 9221120237041090560
	goto G
g:
	A = p<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto n
H:
	if base.F64_ge(j, float64(0)) == 0 {
		goto R
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto g
	}
R:
	aQ = Fn9997(m, j)
	a = m.M
	A = aQ
	goto n
I:
	ac = 9221120237041090560
	goto J
K:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a2
	goto L
}
func Fn2475(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var O, b, P, Q, h, n, d, i, R, o, S, T, p, j, U, q int32
	var V, W, r, k, X, s, Y, Z, t, l, aa, u, ab, ac, v, e int32
	var w, ad, ae, g, af, ag, ah, ai, x, c, y, aj, ak, al, z, am int32
	var an, ao, ap int32
	var f, A, aq, ar, as, at, B, au, av, aw, ax, C, ay, az, aA, aB int64
	var D, aC, aD, aE, aF, E, aG, aH, aI, F, aJ, aK, G, aL, aM, aN int64
	var H int64
	var I, J, K, L, N, aO, aP float64
	O = m.G0
	b = O - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(P-(b+384)) < 131073 {
		goto b
	}
	Fn8678(m, b+384)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	h = Fn10114(m, l1, 3)
	a = m.M
	n = 2
	Fn9120(m, b+368, n)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	I = *(*float64)(unsafe.Add(a, uint32(b)+368))
	i = d + base.I32_trunc_sat_f64_u(I)
	R = 49987
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(R)
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = 4694843938261958656
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4694843800823005184
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(n)
	o = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[28])))
	if o != 0 {
		goto c
	}
	S = Fn10115(m, 767968)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(S)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = A
	aq = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	Fn9394(m, b+272, b+176, 2510232, b+160)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
d:
	at = *(*int64)(unsafe.Add(a, uint32(b)+376))
	p = 2
	Fn9120(m, b+352, p)
	a = m.M
	J = *(*float64)(unsafe.Add(a, uint32(b)+352))
	j = d + base.I32_trunc_sat_f64_u(J)
	U = 49987
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(U)
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = 4694843938261958656
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4694844281859342336
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[29])))
	if q != 0 {
		goto e
	}
	V = Fn10115(m, 768016)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(V)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	au = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aw
	Fn9394(m, b+272, b+144, 2510304, b+128)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
f:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+360))
	r = 2
	Fn9120(m, b+336, r)
	a = m.M
	K = *(*float64)(unsafe.Add(a, uint32(b)+336))
	k = d + base.I32_trunc_sat_f64_u(K)
	X = 49987
	*(*uint16)(unsafe.Add(a, uint32(k)+16)) = uint16(X)
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = 4694843938261958656
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4694844694176202752
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(r)
	s = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
	if s != 0 {
		goto g
	}
	Y = Fn10115(m, 768064)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(Y)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	ay = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aA
	Fn9394(m, b+272, b+112, 2510376, b+96)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
h:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+344))
	t = 2
	Fn9120(m, b+320, t)
	a = m.M
	L = *(*float64)(unsafe.Add(a, uint32(b)+320))
	l = d + base.I32_trunc_sat_f64_u(L)
	aa = 49987
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(aa)
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = 4694843938261958656
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4694844694176202752
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(t)
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31])))
	if u != 0 {
		goto i
	}
	ab = Fn10115(m, 768096)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(ab)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	aC = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	Fn9394(m, b+272, b+80, 2510448, b+64)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
j:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+328))
	v = 4
	Fn9120(m, b+304, v)
	a = m.M
	N = *(*float64)(unsafe.Add(a, uint32(b)+304))
	e = d + base.I32_trunc_sat_f64_u(N)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(aB)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(at)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(ax)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(aF)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = J
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = I
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = K
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = L
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(v)
	w = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[32])))
	if w != 0 {
		goto k
	}
	ad = Fn10115(m, 768128)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(ad)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	aG = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aI
	Fn9394(m, b+272, b+48, 2510520, b+32)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
l:
	g = d + h
	F = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(F)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = N
	if uint32(base.I32_wrap_i64(F)) < 3 {
		goto m
	}
	Fn10056(m, h)
	a = m.M
m:
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[6]))
	ah = Fn10113(m, ag+6493, af)
	a = m.M
	ai = 6
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(ai)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = base.F64_convert_i32_u(ah)
	Fn10056(m, h)
	a = m.M
	x = 28
	Fn9120(m, b+272, x)
	a = m.M
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aK
	aO = *(*float64)(unsafe.Add(a, uint32(b)+368))
	c = d + base.I32_trunc_sat_f64_u(aO)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4694846549602074624
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4694846343443644416
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 4694703544370987008
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 4694453680353574912
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 4694781815854989312
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 4694781884574466048
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 4694782022013419520
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 4694477800889909248
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 4694782159452372992
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -4340410370284600381
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 4694450656696598528
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = 4694451137732935680
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = 4694782228171849728
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = -1010580541
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = 4694782296891326464
	y = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(y)
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = 4694782365610803200
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = 4694846755760504832
	aj = 17347
	*(*uint16)(unsafe.Add(a, uint32(c)+93)) = uint16(aj)
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = 4694847236796841984
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = 4694847442955272192
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(y)
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = 4694847786552655872
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = 4694847992711086080
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = 4694848130150039552
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = 4694848267588993024
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = 4694848405027946496
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = 4694848542466899968
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = 4694849229661667328
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = 4846932869551211331
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = 4694849985575911424
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = 4694850466612248576
	ak = 17219
	*(*uint16)(unsafe.Add(a, uint32(c)+232)) = uint16(ak)
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = 4694548032195133440
	al = 50115
	*(*uint16)(unsafe.Add(a, uint32(c)+234)) = uint16(al)
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = 4694850741490155520
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(x)
	z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[33])))
	if z != 0 {
		goto n
	}
	am = Fn10115(m, 768768)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(am)
	G = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	aL = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = aN
	Fn9394(m, b+272, b+16, 2510592, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
o:
	aP = *(*float64)(unsafe.Add(a, uint32(b)+368))
	H = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*uint8)(unsafe.Add(a, uint32(g)+48)) = uint8(H)
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = aP
	if uint32(base.I32_wrap_i64(H)) < 3 {
		goto p
	}
	Fn10056(m, h)
	a = m.M
p:
	ao = *(*int32)(unsafe.Add(a, _consts[6]))
	ap = Fn10113(m, ao+6494, h)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(ap)
	m.G0 = b + 2432
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(o)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(q)
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(s)
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(u)
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(w)
	goto l
n:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(z)
	goto o
}
func Fn2528(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, b, R, S, h, n, d, i, T, o, U, V, p, j, W, q int32
	var X, Y, r, k, Z, s, aa, ab, t, l, ac, u, ad, ae, v, e int32
	var w, af, ag, g, ah, ai, aj, ak, x, c, y, z, al, A, am, an int32
	var ao, ap int32
	var f, B, aq, ar, as, at, C, au, av, aw, ax, D, ay, az, aA, aB int64
	var E, aC, aD, aE, aF, F, aG, aH, aI, G, aJ, aK, H, I, aL, aM int64
	var aN, J int64
	var K, L, N, O, P, aO, aP float64
	Q = m.G0
	b = Q - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(R-(b+384)) < 131073 {
		goto b
	}
	Fn8678(m, b+384)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	h = Fn10114(m, l1, 3)
	a = m.M
	n = 2
	Fn9120(m, b+368, n)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	K = *(*float64)(unsafe.Add(a, uint32(b)+368))
	i = d + base.I32_trunc_sat_f64_u(K)
	T = 17347
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(T)
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = 4694797827493068800
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4695174272786628608
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(n)
	o = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[34])))
	if o != 0 {
		goto c
	}
	U = Fn10115(m, 806424)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(U)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	aq = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	Fn9394(m, b+272, b+176, 2522328, b+160)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
d:
	at = *(*int64)(unsafe.Add(a, uint32(b)+376))
	p = 2
	Fn9120(m, b+352, p)
	a = m.M
	L = *(*float64)(unsafe.Add(a, uint32(b)+352))
	j = d + base.I32_trunc_sat_f64_u(L)
	W = 17347
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(W)
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = 4694797827493068800
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4694798308529405952
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[35])))
	if q != 0 {
		goto e
	}
	X = Fn10115(m, 806456)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(X)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	au = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aw
	Fn9394(m, b+272, b+144, 2522400, b+128)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
f:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+360))
	r = 2
	Fn9120(m, b+336, r)
	a = m.M
	N = *(*float64)(unsafe.Add(a, uint32(b)+336))
	k = d + base.I32_trunc_sat_f64_u(N)
	Z = 17347
	*(*uint16)(unsafe.Add(a, uint32(k)+16)) = uint16(Z)
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = 4694797827493068800
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4695174891261919232
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(r)
	s = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36])))
	if s != 0 {
		goto g
	}
	aa = Fn10115(m, 806504)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(aa)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	ay = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aA
	Fn9394(m, b+272, b+112, 2522472, b+96)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
h:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+344))
	t = 2
	Fn9120(m, b+320, t)
	a = m.M
	O = *(*float64)(unsafe.Add(a, uint32(b)+320))
	l = d + base.I32_trunc_sat_f64_u(O)
	ac = 17347
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(ac)
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = 4694797827493068800
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4695174891261919232
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(t)
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[37])))
	if u != 0 {
		goto i
	}
	ad = Fn10115(m, 806536)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(ad)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	aC = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	Fn9394(m, b+272, b+80, 2522544, b+64)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
j:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+328))
	v = 4
	Fn9120(m, b+304, v)
	a = m.M
	P = *(*float64)(unsafe.Add(a, uint32(b)+304))
	e = d + base.I32_trunc_sat_f64_u(P)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(aB)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(at)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(ax)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(aF)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = L
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = K
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = N
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = O
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(v)
	w = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[38])))
	if w != 0 {
		goto k
	}
	af = Fn10115(m, 806568)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(af)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	aG = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aI
	Fn9394(m, b+272, b+48, 2522616, b+32)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
l:
	g = d + h
	G = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(G)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = P
	if uint32(base.I32_wrap_i64(G)) < 3 {
		goto m
	}
	Fn10056(m, h)
	a = m.M
m:
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[6]))
	aj = Fn10113(m, ai+6619, ah)
	a = m.M
	ak = 6
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(ak)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = base.F64_convert_i32_u(aj)
	Fn10056(m, h)
	a = m.M
	x = 28
	Fn9120(m, b+272, x)
	a = m.M
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aK
	aO = *(*float64)(unsafe.Add(a, uint32(b)+368))
	c = d + base.I32_trunc_sat_f64_u(aO)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4695176403090407424
	H = 4695176265651453952
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = H
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 4694703544370987008
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 4694453680353574912
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 4694781815854989312
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 4694781884574466048
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 4694782022013419520
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 4694477800889909248
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 4694782159452372992
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -4340410370284600381
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 4694450656696598528
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = 4694451137732935680
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = 4694782228171849728
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = -1010580541
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = 4694782296891326464
	y = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(y)
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = 4694782365610803200
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = 4695176540529360896
	z = 17347
	*(*uint16)(unsafe.Add(a, uint32(c)+93)) = uint16(z)
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = 4695176815407267840
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = 4695176952846221312
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(y)
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = 4695177159004651520
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = 4695177296443604992
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = 4695177571321511936
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = 4695177846199418880
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = 4695177983638372352
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = 4695178121077325824
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = 4695178533394186240
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = 4846932867395339075
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = 4695179014430523392
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = 4695179151869476864
	*(*uint16)(unsafe.Add(a, uint32(c)+232)) = uint16(z)
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = 4694548032195133440
	al = 50115
	*(*uint16)(unsafe.Add(a, uint32(c)+234)) = uint16(al)
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = H
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(x)
	A = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[39])))
	if A != 0 {
		goto n
	}
	am = Fn10115(m, 807016)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(am)
	I = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	aL = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = aN
	Fn9394(m, b+272, b+16, 2522688, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
o:
	aP = *(*float64)(unsafe.Add(a, uint32(b)+368))
	J = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*uint8)(unsafe.Add(a, uint32(g)+48)) = uint8(J)
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = aP
	if uint32(base.I32_wrap_i64(J)) < 3 {
		goto p
	}
	Fn10056(m, h)
	a = m.M
p:
	ao = *(*int32)(unsafe.Add(a, _consts[6]))
	ap = Fn10113(m, ao+6620, h)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(ap)
	m.G0 = b + 2432
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(o)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(q)
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(s)
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(u)
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(w)
	goto l
n:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(A)
	goto o
}
func Fn2627(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var R, b, S, T, h, o, d, i, U, p, V, W, q, j, X, r int32
	var Y, Z, s, k, aa, t, ab, ac, u, l, ad, v, ae, af, w, e int32
	var x, ag, ah, g, ai, aj, ak, al, y, c, z, n, A, am, an, ao int32
	var ap int32
	var f, B, aq, ar, as, at, C, au, av, aw, ax, D, ay, az, aA, aB int64
	var E, aC, aD, aE, aF, F, aG, aH, aI, G, aJ, aK, H, I, J, aL int64
	var aM, aN, K int64
	var L, N, O, P, Q, aO, aP float64
	R = m.G0
	b = R - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(S-(b+384)) < 131073 {
		goto b
	}
	Fn8678(m, b+384)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	h = Fn10114(m, l1, 3)
	a = m.M
	o = 2
	Fn9120(m, b+368, o)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	L = *(*float64)(unsafe.Add(a, uint32(b)+368))
	i = d + base.I32_trunc_sat_f64_u(L)
	U = 50115
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(U)
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = 4694831774914576384
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4694831637475622912
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[40])))
	if p != 0 {
		goto c
	}
	V = Fn10115(m, 766560)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(V)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	aq = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	Fn9394(m, b+272, b+176, 2509800, b+160)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
d:
	at = *(*int64)(unsafe.Add(a, uint32(b)+376))
	q = 2
	Fn9120(m, b+352, q)
	a = m.M
	N = *(*float64)(unsafe.Add(a, uint32(b)+352))
	j = d + base.I32_trunc_sat_f64_u(N)
	X = 50115
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(X)
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = 4694831774914576384
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4694832187231436800
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(q)
	r = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[41])))
	if r != 0 {
		goto e
	}
	Y = Fn10115(m, 766608)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(Y)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	au = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aw
	Fn9394(m, b+272, b+144, 2509872, b+128)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
f:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+360))
	s = 2
	Fn9120(m, b+336, s)
	a = m.M
	O = *(*float64)(unsafe.Add(a, uint32(b)+336))
	k = d + base.I32_trunc_sat_f64_u(O)
	aa = 50115
	*(*uint16)(unsafe.Add(a, uint32(k)+16)) = uint16(aa)
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = 4694831774914576384
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4683735366128107520
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(s)
	t = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[42])))
	if t != 0 {
		goto g
	}
	ab = Fn10115(m, 766640)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(ab)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	ay = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aA
	Fn9394(m, b+272, b+112, 2509944, b+96)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
h:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+344))
	u = 2
	Fn9120(m, b+320, u)
	a = m.M
	P = *(*float64)(unsafe.Add(a, uint32(b)+320))
	l = d + base.I32_trunc_sat_f64_u(P)
	ad = 50115
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(ad)
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = 4694831774914576384
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4683735366128107520
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(u)
	v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[43])))
	if v != 0 {
		goto i
	}
	ae = Fn10115(m, 766672)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(ae)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	aC = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	Fn9394(m, b+272, b+80, 2510016, b+64)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
j:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+328))
	w = 4
	Fn9120(m, b+304, w)
	a = m.M
	Q = *(*float64)(unsafe.Add(a, uint32(b)+304))
	e = d + base.I32_trunc_sat_f64_u(Q)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(aB)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(at)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(ax)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(aF)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = N
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = L
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = O
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = P
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(w)
	x = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44])))
	if x != 0 {
		goto k
	}
	ag = Fn10115(m, 766704)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(ag)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	aG = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aI
	Fn9394(m, b+272, b+48, 2510088, b+32)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
l:
	g = d + h
	G = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(G)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = Q
	if uint32(base.I32_wrap_i64(G)) < 3 {
		goto m
	}
	Fn10056(m, h)
	a = m.M
m:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[6]))
	ak = Fn10113(m, aj+6488, ai)
	a = m.M
	al = 6
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(al)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = base.F64_convert_i32_u(ak)
	Fn10056(m, h)
	a = m.M
	y = 28
	Fn9120(m, b+272, y)
	a = m.M
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aK
	aO = *(*float64)(unsafe.Add(a, uint32(b)+368))
	c = d + base.I32_trunc_sat_f64_u(aO)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4694833699059924992
	H = 4694833561620971520
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = H
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 4694703544370987008
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 4694453680353574912
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 4694781815854989312
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 4694781884574466048
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 4694782022013419520
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 4694477800889909248
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 4694782159452372992
	I = -4340410370284600381
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = I
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 4694450656696598528
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = 4694451137732935680
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = 4694782228171849728
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = -1010580541
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = 4694782296891326464
	z = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(z)
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = 4694782365610803200
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = 4694833905218355200
	n = 50115
	*(*uint16)(unsafe.Add(a, uint32(c)+93)) = uint16(n)
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = 4694834111376785408
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = 4694834248815738880
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(z)
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = 4694834386254692352
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = 4694834523693645824
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = 4694834661132599296
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = 4694834798571552768
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = 4694834936010506240
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = 4694835073449459712
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = 4694835348327366656
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = I
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = 4694835691924750336
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = 4694835829363703808
	*(*uint16)(unsafe.Add(a, uint32(c)+232)) = uint16(n)
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = 4694548032195133440
	*(*uint16)(unsafe.Add(a, uint32(c)+234)) = uint16(n)
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = H
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(y)
	A = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[45])))
	if A != 0 {
		goto n
	}
	am = Fn10115(m, 767032)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(am)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	aL = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = aN
	Fn9394(m, b+272, b+16, 2510160, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
o:
	aP = *(*float64)(unsafe.Add(a, uint32(b)+368))
	K = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*uint8)(unsafe.Add(a, uint32(g)+48)) = uint8(K)
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = aP
	if uint32(base.I32_wrap_i64(K)) < 3 {
		goto p
	}
	Fn10056(m, h)
	a = m.M
p:
	ao = *(*int32)(unsafe.Add(a, _consts[6]))
	ap = Fn10113(m, ao+6489, h)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(ap)
	m.G0 = b + 2432
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(p)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(r)
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(t)
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(v)
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(x)
	goto l
n:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(A)
	goto o
}
func Fn2672(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, b, R, S, h, o, d, i, T, p, U, V, q, j, W, r int32
	var X, Y, s, k, Z, t, aa, ab, u, l, ac, v, ad, ae, w, e int32
	var x, af, ag, g, ah, ai, aj, ak, y, c, z, n, A, al, am, an int32
	var ao int32
	var f, B, ap, aq, ar, as, C, at, au, av, aw, D, ax, ay, az, aA int64
	var E, aB, aC, aD, aE, F, aF, aG, aH, G, aI, aJ, H, I, aK, aL int64
	var aM, J int64
	var K, L, N, O, P, aN, aO float64
	Q = m.G0
	b = Q - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(R-(b+384)) < 131073 {
		goto b
	}
	Fn8678(m, b+384)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	h = Fn10114(m, l1, 3)
	a = m.M
	o = 2
	Fn9120(m, b+368, o)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	K = *(*float64)(unsafe.Add(a, uint32(b)+368))
	i = d + base.I32_trunc_sat_f64_u(K)
	T = 50115
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(T)
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = 4695267731274989568
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4695267593836036096
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[46])))
	if p != 0 {
		goto c
	}
	U = Fn10115(m, 817312)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(U)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	ap = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ar
	Fn9394(m, b+272, b+176, 2525208, b+160)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
d:
	as = *(*int64)(unsafe.Add(a, uint32(b)+376))
	q = 2
	Fn9120(m, b+352, q)
	a = m.M
	L = *(*float64)(unsafe.Add(a, uint32(b)+352))
	j = d + base.I32_trunc_sat_f64_u(L)
	W = 50115
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(W)
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = 4695267731274989568
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4694832187231436800
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(q)
	r = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[47])))
	if r != 0 {
		goto e
	}
	X = Fn10115(m, 817344)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(X)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	at = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = av
	Fn9394(m, b+272, b+144, 2525280, b+128)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
f:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+360))
	s = 2
	Fn9120(m, b+336, s)
	a = m.M
	N = *(*float64)(unsafe.Add(a, uint32(b)+336))
	k = d + base.I32_trunc_sat_f64_u(N)
	Z = 50115
	*(*uint16)(unsafe.Add(a, uint32(k)+16)) = uint16(Z)
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = 4695268418469756928
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4694862836118061056
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(s)
	t = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[48])))
	if t != 0 {
		goto g
	}
	aa = Fn10115(m, 817400)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(aa)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	ax = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = az
	Fn9394(m, b+272, b+112, 2525352, b+96)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
h:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+344))
	u = 2
	Fn9120(m, b+320, u)
	a = m.M
	O = *(*float64)(unsafe.Add(a, uint32(b)+320))
	l = d + base.I32_trunc_sat_f64_u(O)
	ac = 50115
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(ac)
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = 4695268418469756928
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4694862836118061056
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(u)
	v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[49])))
	if v != 0 {
		goto i
	}
	ad = Fn10115(m, 817432)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(ad)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	aB = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aD
	Fn9394(m, b+272, b+80, 2525424, b+64)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
j:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+328))
	w = 4
	Fn9120(m, b+304, w)
	a = m.M
	P = *(*float64)(unsafe.Add(a, uint32(b)+304))
	e = d + base.I32_trunc_sat_f64_u(P)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(aA)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(as)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(aw)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(aE)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = L
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = K
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = N
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = O
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(w)
	x = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[50])))
	if x != 0 {
		goto k
	}
	af = Fn10115(m, 817464)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(af)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	aF = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aH
	Fn9394(m, b+272, b+48, 2525496, b+32)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
l:
	g = d + h
	G = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(G)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = P
	if uint32(base.I32_wrap_i64(G)) < 3 {
		goto m
	}
	Fn10056(m, h)
	a = m.M
m:
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[6]))
	aj = Fn10113(m, ai+6650, ah)
	a = m.M
	ak = 6
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(ak)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = base.F64_convert_i32_u(aj)
	Fn10056(m, h)
	a = m.M
	y = 28
	Fn9120(m, b+272, y)
	a = m.M
	aI = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aJ
	aN = *(*float64)(unsafe.Add(a, uint32(b)+368))
	c = d + base.I32_trunc_sat_f64_u(aN)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4695270067737198592
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4695269861578768384
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 4694703544370987008
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 4694453680353574912
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 4694781815854989312
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 4694781884574466048
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 4694782022013419520
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 4694477800889909248
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 4694782159452372992
	H = -4340410370284600381
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = H
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 4694450656696598528
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = 4694451137732935680
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = 4694782228171849728
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = -1010580541
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = 4694782296891326464
	z = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(z)
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = 4694782365610803200
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = 4695270205176152064
	n = 50115
	*(*uint16)(unsafe.Add(a, uint32(c)+93)) = uint16(n)
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = 4695270411334582272
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = 4695270548773535744
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(z)
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = 4695270686212489216
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = 4695270892370919424
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = 4695271098529349632
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = 4694864966421839872
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = 4694865172580270080
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = 4695271304687779840
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = 4695271510846210048
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = H
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = 4695271785724116992
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = 4694865997213990912
	*(*uint16)(unsafe.Add(a, uint32(c)+232)) = uint16(n)
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = 4694548032195133440
	*(*uint16)(unsafe.Add(a, uint32(c)+234)) = uint16(n)
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = 4695271923163070464
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(y)
	A = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[51])))
	if A != 0 {
		goto n
	}
	al = Fn10115(m, 817800)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(al)
	I = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	aK = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = aM
	Fn9394(m, b+272, b+16, 2525568, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
o:
	aO = *(*float64)(unsafe.Add(a, uint32(b)+368))
	J = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*uint8)(unsafe.Add(a, uint32(g)+48)) = uint8(J)
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = aO
	if uint32(base.I32_wrap_i64(J)) < 3 {
		goto p
	}
	Fn10056(m, h)
	a = m.M
p:
	an = *(*int32)(unsafe.Add(a, _consts[6]))
	ao = Fn10113(m, an+6651, h)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(ao)
	m.G0 = b + 2432
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(p)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(r)
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(t)
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(v)
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(x)
	goto l
n:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(A)
	goto o
}
func Fn2733(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var R, b, S, T, h, o, d, i, U, p, V, W, q, j, X, r int32
	var Y, Z, s, k, aa, t, ab, ac, u, l, ad, v, ae, af, w, e int32
	var x, ag, ah, g, ai, aj, ak, al, y, c, z, n, A, am, an, ao int32
	var ap int32
	var f, B, aq, ar, as, at, C, au, av, aw, ax, D, ay, az, aA, aB int64
	var E, aC, aD, aE, aF, F, aG, aH, aI, G, aJ, aK, H, I, J, aL int64
	var aM, aN, K int64
	var L, N, O, P, Q, aO, aP float64
	R = m.G0
	b = R - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(S-(b+384)) < 131073 {
		goto b
	}
	Fn8678(m, b+384)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	h = Fn10114(m, l1, 3)
	a = m.M
	o = 2
	Fn9120(m, b+368, o)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	L = *(*float64)(unsafe.Add(a, uint32(b)+368))
	i = d + base.I32_trunc_sat_f64_u(L)
	U = 50115
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(U)
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = 4695022608901472256
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4695022471462518784
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[52])))
	if p != 0 {
		goto c
	}
	V = Fn10115(m, 788776)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(V)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	aq = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	Fn9394(m, b+272, b+176, 2516712, b+160)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
d:
	at = *(*int64)(unsafe.Add(a, uint32(b)+376))
	q = 2
	Fn9120(m, b+352, q)
	a = m.M
	N = *(*float64)(unsafe.Add(a, uint32(b)+352))
	j = d + base.I32_trunc_sat_f64_u(N)
	X = 50115
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(X)
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = 4695022608901472256
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4686654569499852800
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(q)
	r = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[53])))
	if r != 0 {
		goto e
	}
	Y = Fn10115(m, 788808)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(Y)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	au = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aw
	Fn9394(m, b+272, b+144, 2516784, b+128)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
f:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+360))
	s = 2
	Fn9120(m, b+336, s)
	a = m.M
	O = *(*float64)(unsafe.Add(a, uint32(b)+336))
	k = d + base.I32_trunc_sat_f64_u(O)
	aa = 50115
	*(*uint16)(unsafe.Add(a, uint32(k)+16)) = uint16(aa)
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = 4695022608901472256
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4695023296096239616
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(s)
	t = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[54])))
	if t != 0 {
		goto g
	}
	ab = Fn10115(m, 788856)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(ab)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	ay = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aA
	Fn9394(m, b+272, b+112, 2516856, b+96)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
h:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+344))
	u = 2
	Fn9120(m, b+320, u)
	a = m.M
	P = *(*float64)(unsafe.Add(a, uint32(b)+320))
	l = d + base.I32_trunc_sat_f64_u(P)
	ad = 50115
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(ad)
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = 4695022608901472256
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4695023296096239616
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(u)
	v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[55])))
	if v != 0 {
		goto i
	}
	ae = Fn10115(m, 788888)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(ae)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	aC = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	Fn9394(m, b+272, b+80, 2516928, b+64)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
j:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+328))
	w = 4
	Fn9120(m, b+304, w)
	a = m.M
	Q = *(*float64)(unsafe.Add(a, uint32(b)+304))
	e = d + base.I32_trunc_sat_f64_u(Q)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(aB)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(at)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(ax)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(aF)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = N
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = L
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = O
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = P
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(w)
	x = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[56])))
	if x != 0 {
		goto k
	}
	ag = Fn10115(m, 788920)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(ag)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	aG = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aI
	Fn9394(m, b+272, b+48, 2517000, b+32)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
l:
	g = d + h
	G = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(G)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = Q
	if uint32(base.I32_wrap_i64(G)) < 3 {
		goto m
	}
	Fn10056(m, h)
	a = m.M
m:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[6]))
	ak = Fn10113(m, aj+6565, ai)
	a = m.M
	al = 6
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(al)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = base.F64_convert_i32_u(ak)
	Fn10056(m, h)
	a = m.M
	y = 28
	Fn9120(m, b+272, y)
	a = m.M
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aK
	aO = *(*float64)(unsafe.Add(a, uint32(b)+368))
	c = d + base.I32_trunc_sat_f64_u(aO)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4695024670485774336
	H = 4676459347931299840
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = H
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 4694703544370987008
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 4694453680353574912
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 4694781815854989312
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 4694781884574466048
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 4694782022013419520
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 4694477800889909248
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 4694782159452372992
	I = -4340410370284600381
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = I
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 4694450656696598528
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = 4694451137732935680
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = 4694782228171849728
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = -1010580541
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = 4694782296891326464
	z = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(z)
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = 4694782365610803200
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = 4695024876644204544
	n = 50115
	*(*uint16)(unsafe.Add(a, uint32(c)+93)) = uint16(n)
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = 4694834111376785408
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = 4695025082802634752
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(z)
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = 4695025220241588224
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = 4695025357680541696
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = 4695025563838971904
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = 4695025769997402112
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = 4695025976155832320
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = 4695026182314262528
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = 4695026457192169472
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = I
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = 4695026732070076416
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = 4695026869509029888
	*(*uint16)(unsafe.Add(a, uint32(c)+232)) = uint16(n)
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = 4694548032195133440
	*(*uint16)(unsafe.Add(a, uint32(c)+234)) = uint16(n)
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = H
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(y)
	A = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[57])))
	if A != 0 {
		goto n
	}
	am = Fn10115(m, 789272)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(am)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	aL = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = aN
	Fn9394(m, b+272, b+16, 2517072, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
o:
	aP = *(*float64)(unsafe.Add(a, uint32(b)+368))
	K = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*uint8)(unsafe.Add(a, uint32(g)+48)) = uint8(K)
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = aP
	if uint32(base.I32_wrap_i64(K)) < 3 {
		goto p
	}
	Fn10056(m, h)
	a = m.M
p:
	ao = *(*int32)(unsafe.Add(a, _consts[6]))
	ap = Fn10113(m, ao+6566, h)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(ap)
	m.G0 = b + 2432
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(p)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(r)
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(t)
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(v)
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(x)
	goto l
n:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(A)
	goto o
}
func Fn2783(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var R, b, S, T, h, o, d, i, U, p, V, W, q, j, X, r int32
	var Y, Z, s, k, aa, t, ab, ac, u, l, ad, v, ae, af, w, e int32
	var x, ag, ah, g, ai, aj, ak, al, y, c, z, n, A, am, an, ao int32
	var ap int32
	var f, B, aq, ar, as, at, C, au, av, aw, ax, D, ay, az, aA, aB int64
	var E, aC, aD, aE, aF, F, aG, aH, aI, G, aJ, aK, H, I, J, aL int64
	var aM, aN, K int64
	var L, N, O, P, Q, aO, aP float64
	R = m.G0
	b = R - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(S-(b+384)) < 131073 {
		goto b
	}
	Fn8678(m, b+384)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	h = Fn10114(m, l1, 3)
	a = m.M
	o = 2
	Fn9120(m, b+368, o)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	L = *(*float64)(unsafe.Add(a, uint32(b)+368))
	i = d + base.I32_trunc_sat_f64_u(L)
	U = 50115
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(U)
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = 4694953889424736256
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4694953751985782784
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[58])))
	if p != 0 {
		goto c
	}
	V = Fn10115(m, 782136)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(V)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	aq = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	Fn9394(m, b+272, b+176, 2514552, b+160)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
d:
	at = *(*int64)(unsafe.Add(a, uint32(b)+376))
	q = 2
	Fn9120(m, b+352, q)
	a = m.M
	N = *(*float64)(unsafe.Add(a, uint32(b)+352))
	j = d + base.I32_trunc_sat_f64_u(N)
	X = 50115
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(X)
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = 4694953889424736256
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4694954301741596672
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(q)
	r = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[59])))
	if r != 0 {
		goto e
	}
	Y = Fn10115(m, 782168)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(Y)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	au = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aw
	Fn9394(m, b+272, b+144, 2514624, b+128)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
f:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+360))
	s = 2
	Fn9120(m, b+336, s)
	a = m.M
	O = *(*float64)(unsafe.Add(a, uint32(b)+336))
	k = d + base.I32_trunc_sat_f64_u(O)
	aa = 50115
	*(*uint16)(unsafe.Add(a, uint32(k)+16)) = uint16(aa)
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = 4694953889424736256
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4694954714058457088
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(s)
	t = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[60])))
	if t != 0 {
		goto g
	}
	ab = Fn10115(m, 782200)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(ab)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	ay = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aA
	Fn9394(m, b+272, b+112, 2514696, b+96)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
h:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+344))
	u = 2
	Fn9120(m, b+320, u)
	a = m.M
	P = *(*float64)(unsafe.Add(a, uint32(b)+320))
	l = d + base.I32_trunc_sat_f64_u(P)
	ad = 50115
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(ad)
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = 4694953889424736256
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4694954714058457088
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(u)
	v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[61])))
	if v != 0 {
		goto i
	}
	ae = Fn10115(m, 782232)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(ae)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	aC = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	Fn9394(m, b+272, b+80, 2514768, b+64)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
j:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+328))
	w = 4
	Fn9120(m, b+304, w)
	a = m.M
	Q = *(*float64)(unsafe.Add(a, uint32(b)+304))
	e = d + base.I32_trunc_sat_f64_u(Q)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(aB)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(at)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(ax)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(aF)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = N
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = L
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = O
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = P
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(w)
	x = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[62])))
	if x != 0 {
		goto k
	}
	ag = Fn10115(m, 782264)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(ag)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	aG = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aI
	Fn9394(m, b+272, b+48, 2514840, b+32)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
l:
	g = d + h
	G = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(G)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = Q
	if uint32(base.I32_wrap_i64(G)) < 3 {
		goto m
	}
	Fn10056(m, h)
	a = m.M
m:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[6]))
	ak = Fn10113(m, aj+6540, ai)
	a = m.M
	al = 6
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(al)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = base.F64_convert_i32_u(ak)
	Fn10056(m, h)
	a = m.M
	y = 28
	Fn9120(m, b+272, y)
	a = m.M
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aK
	aO = *(*float64)(unsafe.Add(a, uint32(b)+368))
	c = d + base.I32_trunc_sat_f64_u(aO)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4694967221003223040
	H = 4694956088447991808
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = H
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 4694703544370987008
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 4694453680353574912
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 4694781815854989312
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 4694781884574466048
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 4694782022013419520
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 4694477800889909248
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 4694782159452372992
	I = -4340410370284600381
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = I
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 4694450656696598528
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = 4694451137732935680
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = 4694782228171849728
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = -1010580541
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = 4694782296891326464
	z = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(z)
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = 4694782365610803200
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = 4694967427161653248
	n = 50115
	*(*uint16)(unsafe.Add(a, uint32(c)+93)) = uint16(n)
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = 4694956638203805696
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = 4694956775642759168
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(z)
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = 4694956913081712640
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = 4694957050520666112
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = 4694957187959619584
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = 4694957325398573056
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = 4694957462837526528
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = 4694957600276480000
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = 4694957875154386944
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = I
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = 4694958150032293888
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = 4694958287471247360
	*(*uint16)(unsafe.Add(a, uint32(c)+232)) = uint16(n)
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = 4694548032195133440
	*(*uint16)(unsafe.Add(a, uint32(c)+234)) = uint16(n)
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = H
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(y)
	A = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[63])))
	if A != 0 {
		goto n
	}
	am = Fn10115(m, 782360)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(am)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	aL = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = aN
	Fn9394(m, b+272, b+16, 2514912, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
o:
	aP = *(*float64)(unsafe.Add(a, uint32(b)+368))
	K = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*uint8)(unsafe.Add(a, uint32(g)+48)) = uint8(K)
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = aP
	if uint32(base.I32_wrap_i64(K)) < 3 {
		goto p
	}
	Fn10056(m, h)
	a = m.M
p:
	ao = *(*int32)(unsafe.Add(a, _consts[6]))
	ap = Fn10113(m, ao+6541, h)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(ap)
	m.G0 = b + 2432
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(p)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(r)
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(t)
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(v)
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(x)
	goto l
n:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(A)
	goto o
}
func Fn2830(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var R, b, S, T, h, o, d, i, U, p, V, W, q, j, X, r int32
	var Y, Z, s, k, aa, t, ab, ac, u, l, ad, v, ae, af, w, e int32
	var x, ag, ah, g, ai, aj, ak, al, y, c, z, n, A, am, an, ao int32
	var ap int32
	var f, B, aq, ar, as, at, C, au, av, aw, ax, D, ay, az, aA, aB int64
	var E, aC, aD, aE, aF, F, aG, aH, aI, G, aJ, aK, H, I, J, aL int64
	var aM, aN, K int64
	var L, N, O, P, Q, aO, aP float64
	R = m.G0
	b = R - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(S-(b+384)) < 131073 {
		goto b
	}
	Fn8678(m, b+384)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	h = Fn10114(m, l1, 3)
	a = m.M
	o = 2
	Fn9120(m, b+368, o)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	L = *(*float64)(unsafe.Add(a, uint32(b)+368))
	i = d + base.I32_trunc_sat_f64_u(L)
	U = 50115
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(U)
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = 4694999244279382016
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4694986737334616064
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[64])))
	if p != 0 {
		goto c
	}
	V = Fn10115(m, 786056)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(V)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	aq = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	Fn9394(m, b+272, b+176, 2515848, b+160)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
d:
	at = *(*int64)(unsafe.Add(a, uint32(b)+376))
	q = 2
	Fn9120(m, b+352, q)
	a = m.M
	N = *(*float64)(unsafe.Add(a, uint32(b)+352))
	j = d + base.I32_trunc_sat_f64_u(N)
	X = 50115
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(X)
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = 4694999244279382016
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4686654569499852800
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(q)
	r = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[65])))
	if r != 0 {
		goto e
	}
	Y = Fn10115(m, 786088)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(Y)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	au = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aw
	Fn9394(m, b+272, b+144, 2515920, b+128)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
f:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+360))
	s = 2
	Fn9120(m, b+336, s)
	a = m.M
	O = *(*float64)(unsafe.Add(a, uint32(b)+336))
	k = d + base.I32_trunc_sat_f64_u(O)
	aa = 50115
	*(*uint16)(unsafe.Add(a, uint32(k)+16)) = uint16(aa)
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = 4694999244279382016
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4694999931474149376
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(s)
	t = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[66])))
	if t != 0 {
		goto g
	}
	ab = Fn10115(m, 786128)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(ab)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	ay = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aA
	Fn9394(m, b+272, b+112, 2515992, b+96)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
h:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+344))
	u = 2
	Fn9120(m, b+320, u)
	a = m.M
	P = *(*float64)(unsafe.Add(a, uint32(b)+320))
	l = d + base.I32_trunc_sat_f64_u(P)
	ad = 50115
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(ad)
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = 4694999244279382016
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4694999931474149376
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(u)
	v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[67])))
	if v != 0 {
		goto i
	}
	ae = Fn10115(m, 786160)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(ae)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	aC = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	Fn9394(m, b+272, b+80, 2516064, b+64)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
j:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+328))
	w = 4
	Fn9120(m, b+304, w)
	a = m.M
	Q = *(*float64)(unsafe.Add(a, uint32(b)+304))
	e = d + base.I32_trunc_sat_f64_u(Q)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(aB)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(at)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(ax)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(aF)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = N
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = L
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = O
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = P
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(w)
	x = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[68])))
	if x != 0 {
		goto k
	}
	ag = Fn10115(m, 786192)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(ag)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	aG = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aI
	Fn9394(m, b+272, b+48, 2516136, b+32)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
l:
	g = d + h
	G = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(G)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = Q
	if uint32(base.I32_wrap_i64(G)) < 3 {
		goto m
	}
	Fn10056(m, h)
	a = m.M
m:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[6]))
	ak = Fn10113(m, aj+6555, ai)
	a = m.M
	al = 6
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(al)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = base.F64_convert_i32_u(ak)
	Fn10056(m, h)
	a = m.M
	y = 28
	Fn9120(m, b+272, y)
	a = m.M
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aK
	aO = *(*float64)(unsafe.Add(a, uint32(b)+368))
	c = d + base.I32_trunc_sat_f64_u(aO)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4695000962266300416
	H = 4676459347931299840
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = H
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 4694703544370987008
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 4694453680353574912
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 4694781815854989312
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 4694781884574466048
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 4694782022013419520
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 4694477800889909248
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 4694782159452372992
	I = -4340410370284600381
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = I
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 4694450656696598528
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = 4694451137732935680
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = 4694782228171849728
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = -1010580541
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = 4694782296891326464
	z = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(z)
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = 4694782365610803200
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = 4695001099705253888
	n = 50115
	*(*uint16)(unsafe.Add(a, uint32(c)+93)) = uint16(n)
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = 4695001374583160832
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = 4695001580741591040
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(z)
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = 4695001786900021248
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = 4695001993058451456
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = 4695002130497404928
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = 4695002267936358400
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = 4695002474094788608
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = 4695002680253218816
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = 4695002955131125760
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = I
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = 4695003298728509440
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = 4695003436167462912
	*(*uint16)(unsafe.Add(a, uint32(c)+232)) = uint16(n)
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = 4694548032195133440
	*(*uint16)(unsafe.Add(a, uint32(c)+234)) = uint16(n)
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = H
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(y)
	A = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[69])))
	if A != 0 {
		goto n
	}
	am = Fn10115(m, 786544)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(am)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	aL = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = aN
	Fn9394(m, b+272, b+16, 2516208, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
o:
	aP = *(*float64)(unsafe.Add(a, uint32(b)+368))
	K = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*uint8)(unsafe.Add(a, uint32(g)+48)) = uint8(K)
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = aP
	if uint32(base.I32_wrap_i64(K)) < 3 {
		goto p
	}
	Fn10056(m, h)
	a = m.M
p:
	ao = *(*int32)(unsafe.Add(a, _consts[6]))
	ap = Fn10113(m, ao+6556, h)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(ap)
	m.G0 = b + 2432
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(p)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(r)
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(t)
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(v)
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(x)
	goto l
n:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(A)
	goto o
}
func Fn2913(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var G, b, H, I, J, K, L, N, f, e, O, P, Q, R, n, S int32
	var o, T, U, V, W, X, k, p, c, Y, q, r, Z, aa, ab, ac int32
	var ad, ae, g, h, s, t, af, ag, ah, ai int32
	var d, aj, ak, l, al, am, an, ao, ap, aq, ar, as, at, au, av, aw int64
	var ax, u, ay, v, az, aA, aB, aC, aD, aE, aF, i, aG, w, j, aH int64
	var aI, aJ, aK, x, aL, aM, y, aN, z, aO, aP, A, aQ, aR, aS, aT int64
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, B, a3, a4, a5, a6, a7, a8 int64
	var a9, ba, bb, bc, bd, C int64
	var be, D, bf, bg, bh, bi, bj, bk, bl, bm, bn, E, F, bo float64
	G = m.G0
	b = G - 2704
	m.G0 = b
	if 33030144 <= uint32(b+640) {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(H-(b+640)) < 131073 {
		goto c
	}
	Fn8678(m, b+640)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
c:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ak
	Fn10157(m, b+608, b+416, 3152, 5535600)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = l
	al = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = al
	switch base.I32_wrap_i64(l) + -11 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = av
	Fn10157(m, b+2688, b+368, 293344, 5535672)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ax
d:
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	e = f + l1
	be = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = be
	u = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = u
	ay = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ay
	Fn10157(m, b+2688, b+352, 724936, 5535744)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	v = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = D
	az = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if az != 1 {
		goto e
	}
	if v != 1 {
		goto e
	}
	bf = *(*float64)(unsafe.Add(a, uint32(b)+608))
	if base.F64_le(bf, D) == 0 {
		goto f
	}
b:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	m.G0 = b + 2704
	return
a:
	return
i:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ar
	Fn8796(m, b+2688, b+400)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = at
	goto d
j:
	am = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = an
	Fn8760(m, b+2688, b+384)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ap
	goto d
g:
	Fn10017(m, 42, 97192)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aF
	Fn10157(m, b+2688, b+304, 710344, 5535816)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = i
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aG
	if i == 0 {
		goto g
	}
	bg = *(*float64)(unsafe.Add(a, uint32(b)+608))
	n = base.I32_trunc_sat_f64_u(bg)
	if i != 7 {
		goto k
	}
	if n == 0 {
		goto g
	}
k:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	o = f + S
	bh = *(*float64)(unsafe.Add(a, uint32(o)+uint32(_consts[70])))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bh
	w = int64(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[71]))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = w
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = j
	aH = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aJ
	Fn9870(m, b+2688, b+288, b+272, b+256)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	bi = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	bj = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bj
	x = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = x
	aL = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aL
	Fn10157(m, b+2688, b+240, 724936, 5535888)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	bk = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	bl = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = bl
	y = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = y
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	bm = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = y
	aN = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aN
	bn = *(*float64)(unsafe.Add(a, uint32(b)+624))
	Fn10157(m, b+528, b+224, 721672, 5535960)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if 1 < uint64(z+-1) {
		goto l
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+528))
	F = float64(0)
	k = base.F64_gt(E, F) | base.F64_lt(E, F) ^ 1
h:
	p = 7
	Fn9120(m, b+512, p)
	a = m.M
	bo = *(*float64)(unsafe.Add(a, uint32(b)+512))
	c = f + base.I32_trunc_sat_f64_u(bo)
	*(*uint8)(unsafe.Add(a, uint32(c)+21)) = uint8(V)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aK)
	Y = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(Y)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(aM)
	q = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(c)+22)) = uint8(q)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4694671040058490880
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = bi
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = bk
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = bn
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = bm
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = base.F64_convert_i32_u(k)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(p)
	r = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[72])))
	if r != 0 {
		goto m
	}
	Z = Fn10115(m, 749432)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(Z)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aS
	Fn9394(m, b+2688, b+192, 2493456, b+176)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
n:
	if base.I32_wrap_i64(i) != 72 {
		goto o
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f+n)+12))
	if ab == 0 {
		goto p
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aU
	Fn10157(m, b+496, b+96, 111680, 5536032)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a0
	Fn9870(m, b+2688, b+80, b+64, b+48)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
e:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aD
	P = Fn10149(m, b+336, b+320)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P < 1 {
		goto b
	}
	goto f
l:
	if base.B2i32(z == 0) != 0 {
		k = 1
		goto h
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aP
	X = Fn10003(m, b+208)
	a = m.M
	k = base.B2i32(X == 0)
	goto h
m:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(r)
	goto n
o:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a7
	Fn10157(m, b+480, b+160, 111680, 6296424)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bd
	Fn9870(m, b+2688, b+144, b+128, b+112)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
p:
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	g = Fn10049(m, ae, 72)
	a = m.M
	h = f + g
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	s = 16
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g + s
	t = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a2
	Fn10109(m, g, t, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(g)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b))) = a5
	Fn9301(m, b+2688, b+s, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3212(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ae, b, af, ag, x, c, h, ah, i, o, ai, y, z, A, aj, ak int32
	var al, B, j, am, k, p, an, C, D, E, ao, ap, aq, ar, F, as int32
	var at, G, au, av, aw, H, ax, ay, q, az, aA, aB, I, J, aC, r int32
	var d, aD, aE, aF, aG, K, L, aH, aI, aJ, aK, N, aL, aM, aN, aO int64
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int64
	var a5, a6, a7, a8, e, O, l, a9, ba, s, bb, bc, bd, t, be, bf int64
	var bg, P, Q, bh, bi, bj, bk, R, bl, bm int64
	var bn, bo, u, S, T, bp, bq, br, bs, bt, v, bu, bv, g, bw, U float64
	var V, W, X, bx, by, f, Y, w, Z, aa, ab, ac, ad, n float64
	ae = m.G0
	b = ae - 2528
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(af-(b+480)) < 131073 {
		goto f
	}
	Fn8678(m, b+480)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
f:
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
	x = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bn = *(*float64)(unsafe.Add(a, uint32(l2)))
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aD == 7 {
		goto o
	}
	h = x
p:
	if h == 0 {
		i = x
		goto q
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = ah
q:
	if i == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[74])))
	if int32(uint32(o)>>16) != i {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	y = c + ai
	z = o & 65535
	A = z << 3
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aE
	bo = *(*float64)(unsafe.Add(a, uint32(y+A+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = bo
r:
	K = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = K
	aH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aK
	Fn9909(m, b+352, b+288, b+272, b+256)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if 1 < uint64(N+-1) {
		goto s
	}
	u = float64(0)
	S = *(*float64)(unsafe.Add(a, uint32(b)+352))
	if base.F64_gt(S, u)|base.F64_lt(S, u) == 1 {
		goto h
	}
	n = u
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = n
	m.G0 = b + 2528
	return
a:
	return
o:
	h = base.I32_trunc_sat_f64_u(bn)
	goto p
g:
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aG
	Fn9162(m, b+368, b+304, 45304, 3080184)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto r
h:
	B = 0
	bp = *(*float64)(unsafe.Add(a, uint32(l2)))
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aN == 7 {
		goto t
	}
	j = B
u:
	if j == 0 {
		k = B
		goto v
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = am
v:
	if k == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[75])))
	if int32(uint32(p)>>16) != k {
		goto i
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	C = c + an
	D = p & 65535
	E = D << 3
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(C+D+E&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aO
	bq = *(*float64)(unsafe.Add(a, uint32(C+E+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = bq
w:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aU
	ap = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if ap != 72 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 1
	br = *(*float64)(unsafe.Add(a, uint32(l4)))
	aq = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(br))))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(aq)
	F = 1
y:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if aY != 1 {
		goto j
	}
	if F == 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
	bs = *(*float64)(unsafe.Add(a, uint32(b)+416))
	bt = *(*float64)(unsafe.Add(a, uint32(b)+400))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_add(bs, bt)
z:
	at = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if at != 195 {
		goto b
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if a3 != 1 {
		goto b
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+384))
	if base.F64_ge(v, float64(0)) == 0 {
		goto b
	}
	bu = *(*float64)(unsafe.Add(a, uint32(b)+432))
	G = c + base.I32_trunc_sat_f64_u(bu)
	au = *(*int32)(unsafe.Add(a, uint32(G)))
	if base.F64_lt(v, base.F64_convert_i32_s(au)) == 0 {
		goto b
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(G+base.I32_trunc_sat_f64_u(v))+4)))
	e = 1
	g = base.F64_convert_i32_u(av)
A:
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = g
	H = c + l1
	bw = *(*float64)(unsafe.Add(a, uint32(H)+728))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	O = int64(*(*uint8)(unsafe.Add(a, uint32(H)+736)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = O
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	ba = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ba
	Fn9870(m, b+368, b+128, b+112, b+96)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	bb = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bb
	if 1 < uint64(s+-1) {
		goto B
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+400))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) != 1 {
		goto d
	}
k:
	t = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = t
	be = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = be
	if 1 < uint64(t+-1) {
		goto C
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+400))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) != 1 {
		goto e
	}
l:
	R = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if 1 < uint64(R+-1) {
		goto D
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+384))
	ad = float64(0)
	r = base.F64_gt(ac, ad) | base.F64_lt(ac, ad) ^ 1
m:
	n = base.F64_convert_i32_u(r)
	goto c
s:
	T = float64(0)
	if N == 0 {
		n = T
		goto c
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aM
	al = Fn10003(m, b+240)
	a = m.M
	if al == 0 {
		n = T
		goto c
	}
	goto h
t:
	j = base.I32_trunc_sat_f64_u(bp)
	goto u
i:
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aQ
	Fn9162(m, b+368, b+224, 45304, 3080256)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto w
x:
	aV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aW
	Fn9872(m, b+400, b+208)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+408))
	F = base.B2i32(aX == 1)
	goto y
j:
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a2
	Fn9558(m, b+384, b+192, b+176)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto z
b:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a7
	Fn9869(m, b+368, b+160, b+144)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	bv = *(*float64)(unsafe.Add(a, uint32(b)+368))
	e = a8
	g = bv
	goto A
d:
	if e != 1 {
		goto E
	}
	q = base.F64_eq(g, float64(92))
n:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(q)
	goto k
B:
	if s == 0 {
		goto d
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bd
	ay = Fn10003(m, b+80)
	a = m.M
	if ay != 0 {
		goto k
	}
	goto d
E:
	if base.I32_wrap_i64(e) != 1 {
		q = 0
		goto n
	}
	q = base.B2i32(base.I32_trunc_sat_f64_u(g) == 92)
	goto n
e:
	if base.I32_wrap_i64(e) != 4 {
		goto F
	}
	P = 4679099275349590016
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = P
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Q
	bh = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	Fn9070(m, b+368, 6, b+32, b+16)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bx = *(*float64)(unsafe.Add(a, uint32(b)+368))
	aa = bx
G:
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 2
	if base.F64_eq(aa, float64(55296)) != 0 {
		goto H
	}
	ab = float64(0)
I:
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = ab
	goto l
C:
	if t == 0 {
		goto e
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bg
	az = Fn10003(m, b+64)
	a = m.M
	if az != 0 {
		goto l
	}
	goto e
F:
	if e == 1 {
		f = g
		goto J
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bk
	Fn9067(m, b+368, b+48)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	by = *(*float64)(unsafe.Add(a, uint32(b)+368))
	f = by
J:
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto K
	}
	J = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
L:
	aa = base.F64_convert_i32_u(J & 64512)
	goto G
K:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		I = 0
		goto M
	}
	Y = float64(4.294967296e+09)
	w = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), Y)), f)
	if base.F64_lt(w, float64(0)) != 0 {
		goto N
	}
	Z = w
O:
	I = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Z))
M:
	J = I
	goto L
N:
	Z = base.F64_add(w, Y)
	goto O
H:
	ab = float64(1)
	goto I
D:
	if base.B2i32(R == 0) != 0 {
		r = 1
		goto m
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b))) = bm
	aC = Fn10003(m, b)
	a = m.M
	r = base.B2i32(aC == 0)
	goto m
}
func Fn3435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var H, b, I, J, f, d, e, o, p, K, L, N, O, q, j, P int32
	var Q, R, S, T, g, h, r, U, V, W, X, Y, Z, aa, ab, ac int32
	var ad, ae, af, ag, s, ah, ai, t, aj, ak int32
	var c, u, v, w, al, am, an, ao, ap, aq, ar, as, at, au, av, aw int64
	var ax, i, ay, x, y, az, aA, aB, aC, aD, aE, aF, aG, z, aH, aI int64
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, k, aW, aX int64
	var aY, aZ, a0, A, B, l, a1, a2, a3, a4, a5, C, D, n, a6, a7 int64
	var a8, a9, ba, bb, bc, E int64
	var bd, be, bf, bg, F, G, bh, bi float64
	H = m.G0
	b = H - 2640
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(I-(b+592)) < 131073 {
		goto c
	}
	Fn8678(m, b+592)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
c:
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
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	d = Fn10114(m, l1, 2)
	a = m.M
	e = f + d
	bd = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = bd
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(u)
	if uint32(base.I32_wrap_i64(u)) < 3 {
		goto g
	}
	Fn10056(m, d)
	a = m.M
g:
	be = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = be
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(v)
	if uint32(base.I32_wrap_i64(v)) < 3 {
		goto h
	}
	Fn10056(m, d)
	a = m.M
h:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 37
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(o)
	p = f + o
	w = int64(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[76]))))
	bf = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[77])))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = w
	al = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = al
	Fn10157(m, b+544, b+400, 127168, 5545824)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = at
	Fn9876(m, b+432, b+384, b+368, b+352, b+336)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = av
	Fn10157(m, b+576, b+320, 721928, 5545896)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ax
	Fn10157(m, b+560, b+304, 747752, 5545968)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = i
	ay = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ay
	if i == 0 {
		goto d
	}
	bg = *(*float64)(unsafe.Add(a, uint32(b)+544))
	q = base.I32_trunc_sat_f64_u(bg)
	if i != 7 {
		goto i
	}
	if q == 0 {
		goto d
	}
i:
	j = *(*int32)(unsafe.Add(a, _consts[6]))
	P = Fn10113(m, j+6122, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(P)
	if base.I32_wrap_i64(i) != 72 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f+q)+12))
	if Q == 0 {
		goto k
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = x
	Fn10157(m, b+464, b+224, 111680, 5546688)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aE
	Fn9870(m, b+496, b+208, b+192, b+176)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
l:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aL
m:
	aU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aV
	Fn10157(m, b+432, b+112, 137896, 5546760)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = k
	aW = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aW
	if 1 < uint64(k+-1) {
		goto n
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+576))
	G = float64(0)
	if base.F64_gt(F, G)|base.F64_lt(F, G) == 1 {
		goto e
	}
f:
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a5
	Fn10157(m, b+432, b+48, 721928, 5547984)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	Fn10157(m, b+432, b+32, 721656, 5548056)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = n
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a6
	if n == 0 {
		goto o
	}
	if n != 7 {
		goto b
	}
	bi = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if base.I32_trunc_sat_f64_u(bi) != 0 {
		goto b
	}
o:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a8
	s = 0
	ah = Fn10113(m, j+6124, s)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(ah)
	ai = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if ai == s {
		goto p
	}
	t = 5548128
q:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b))) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bc
	Fn9166(m, b+480, b+16, 721656, b, t, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
b:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	m.G0 = b + 2640
	return
a:
	return
p:
	Fn10017(m, 42, 96824)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn10017(m, 42, 97192)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aN
	Fn10157(m, b+448, b+288, 111680, 6297504)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aT
	Fn9870(m, b+512, b+272, b+256, b+240)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto m
k:
	T = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	g = Fn10049(m, T, 72)
	a = m.M
	h = f + g
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g + 16
	r = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	aF = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aG
	Fn10109(m, g, r, b+160)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(g)
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	aH = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aJ
	Fn9301(m, b+496, b+144, b+128)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto l
e:
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a0
	Fn10157(m, b+432, b+80, 721928, 5546832)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	Fn10157(m, b+432, b+64, 721656, 5546904)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = l
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a1
	if l == 0 {
		goto r
	}
	if l != 7 {
		goto b
	}
	bh = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if base.I32_trunc_sat_f64_u(bh) != 0 {
		goto b
	}
r:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a3
	ab = Fn10113(m, j+6123, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(ab)
	ac = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if ac == 0 {
		goto s
	}
	t = 5547912
	goto q
n:
	if k == 0 {
		goto f
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aY
	Y = Fn10003(m, b+96)
	a = m.M
	if Y == 0 {
		goto f
	}
	goto e
s:
	Fn10017(m, 42, 96824)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4451(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var O, b, P, Q, R, S, T, U, V, f, g, W, X, Y, Z, k int32
	var l, e, aa, ab, r, ac, ad, s, d, ae, af, t, ag, ah, ai, aj int32
	var ak int32
	var c, al, am, an, ao, ap, aq, ar, as, at, au, n, u, v, h, w int64
	var av, aw, ax, ay, az, aA, aB, aC, x, aD, aE, aF, y, aG, aH, aI int64
	var aJ, aK, z, A, B, o, aL, C, aM, aN, aO, aP, aQ, D, E, aR int64
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, F, G, H, I int64
	var i, j, a4 int64
	var a5, J, a6, a7, a8, a9, K, ba, L, N, bb, bc, bd, p, q float64
	O = m.G0
	b = O - 2736
	m.G0 = b
	if 33030144 <= uint32(b+688) {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(P-(b+688)) < 131073 {
		goto b
	}
	Fn8678(m, b+688)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c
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
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = am
	Fn10157(m, b+656, b+384, 139696, 5904888)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ao
	S = Fn10129(m, b+368, 48096, 6)
	a = m.M
	if S != 0 {
		goto e
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aq
	Fn10157(m, b+640, b+352, 139696, 5904960)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = as
	U = Fn10129(m, b+336, 135696, 8)
	a = m.M
	if U == 0 {
		goto c
	}
e:
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = au
	Fn10157(m, b+512, b+320, 607976, 5905032)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = n
	u = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = n
	if base.I32_wrap_i64(n) != 7 {
		goto f
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.I32_trunc_sat_f64_u(a5) == 0 {
		goto c
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 37
	J = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = J
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	g = f + l1
	v = int64(*(*uint8)(unsafe.Add(a, uint32(g)+256)))
	a6 = *(*float64)(unsafe.Add(a, uint32(g)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = v
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = h
	a7 = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[78])))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = a7
	w = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[79]))))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = v
	av = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	ay = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aw
	Fn9876(m, b+592, b+304, b+288, b+272, b+256)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aC
	Fn9900(m, b+624, b+240, b+224)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = J
	x = int64(*(*uint8)(unsafe.Add(a, uint32(g)+1120)))
	a8 = *(*float64)(unsafe.Add(a, uint32(g)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = x
	aD = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aD
	Fn10157(m, b+512, b+208, 487464, 5905104)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 2
	aF = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aF
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+512))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = a9
	y = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = y
	K = float64(1)
	ba = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.I32_trunc_sat_f64_u(ba) != 0 {
		goto g
	}
	L = float64(0)
h:
	if base.I32_wrap_i64(y) != 0 {
		goto i
	}
	N = L
j:
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = N
	aG = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if aG&4294967167 != 67 {
		goto k
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aI
l:
	z = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = A
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4695707467206623232
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = B
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = o
	k = 3
	Fn10143(m, b+512, k, b+448)
	a = m.M
	aL = *(*int64)(unsafe.Add(a, uint32(b)+520))
	bb = *(*float64)(unsafe.Add(a, uint32(b)+512))
	l = Fn10106(m, 0, 2)
	a = m.M
	Fn9120(m, b+544, k)
	a = m.M
	bc = *(*float64)(unsafe.Add(a, uint32(b)+544))
	e = f + base.I32_trunc_sat_f64_u(bc)
	aa = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(aa)
	ab = 1799
	*(*uint16)(unsafe.Add(a, uint32(e)+17)) = uint16(ab)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4688354277037441024
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = o
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(k)
	r = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[80])))
	if r != 0 {
		goto m
	}
	ac = Fn10115(m, 868544)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(ac)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	aM = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aO
	Fn9394(m, b+512, b+176, 2581008, b+160)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
n:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aQ
	Fn10112(m, l, 0, b+144)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+l))) = 1
	s = 4
	Fn9120(m, b+528, s)
	a = m.M
	bd = *(*float64)(unsafe.Add(a, uint32(b)+528))
	d = f + base.I32_trunc_sat_f64_u(bd)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aL)
	ae = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(ae)
	af = 1864
	*(*uint16)(unsafe.Add(a, uint32(d)+18)) = uint16(af)
	D = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = D
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = bb
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = base.F64_convert_i32_u(l)
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = D
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(s)
	t = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[81])))
	if t != 0 {
		goto o
	}
	ag = Fn10115(m, 868584)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(ag)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = E
	aR = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aT
	Fn9394(m, b+512, b+128, 2581080, b+112)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
p:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a1
	Fn9876(m, b+512, b+96, b+80, b+64, b+48)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a3
	Fn10157(m, b+512, b+32, 130624, 5905176)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = G
	H = 4683505568197902336
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = H
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = I
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	Fn9900(m, b+512, b+16, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if i == 0 {
		goto q
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if i != 7 {
		j = i
		q = p
		goto d
	}
	if base.I32_trunc_sat_f64_u(p) != 0 {
		j = i
		q = p
		goto d
	}
q:
	j = 7
	q = float64(0)
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = q
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = j
r:
	m.G0 = b + 2736
	return
a:
	return
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto r
g:
	L = K
	goto h
i:
	N = K
	goto j
k:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aK
	Fn9072(m, b+512, b+192)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto l
m:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(r)
	goto n
o:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(t)
	goto p
}
func Fn4596(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var T, b, U, V, s, c, e, W, f, n, X, t, u, v, Y, Z int32
	var aa, ab, w, g, ac, h, o, ad, x, y, z, ae, af, ag, ah, ai int32
	var A, aj, ak, al, B, i, am, j, p, an, C, D, E, ao, ap, aq int32
	var ar, as, k, l, F, G, at, au, av, aw, ax int32
	var d, ay, az, aA, aB, H, I, aC, aD, J, aE, aF, aG, aH, aI, aJ int64
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, K, L, N, aT, aU, aV, aW int64
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, O, a6, a7, a8, q, r, a9 int64
	var ba, bb, bc, bd, be, P, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int64
	var bp, Q int64
	var bq, br, R, S, bs, bt, bu, bv, bw, bx float64
	T = m.G0
	b = T - 2624
	m.G0 = b
	if 33030144 <= uint32(b+544) {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(U-(b+544)) < 131073 {
		goto d
	}
	Fn8678(m, b+544)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
d:
	d = 0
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
	s = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bq = *(*float64)(unsafe.Add(a, uint32(l1)))
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ay == 7 {
		goto i
	}
	e = s
j:
	if e == 0 {
		f = s
		goto k
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = W
k:
	if f == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[82])))
	if int32(uint32(n)>>16) != f {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	t = c + X
	u = n & 65535
	v = u << 3
	az = int64(*(*uint8)(unsafe.Add(a, uint32(t+u+v&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = az
	br = *(*float64)(unsafe.Add(a, uint32(t+v+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = br
l:
	H = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = H
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aD
	Fn9889(m, b+432, b+368, b+352)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if 1 < uint64(J+-1) {
		goto m
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+432))
	S = float64(0)
	if base.F64_gt(R, S)|base.F64_lt(R, S) != 1 {
		goto c
	}
b:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	m.G0 = b + 2624
	return
a:
	return
i:
	e = base.I32_trunc_sat_f64_u(bq)
	goto j
e:
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aB
	Fn9162(m, b+2608, b+384, 431176, 3699168)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto l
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
	Fn10017(m, 42, 96824)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ab == 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = 4607182418800017408
	w = 0
	bs = *(*float64)(unsafe.Add(a, uint32(l1)))
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aG == 7 {
		goto p
	}
	g = w
q:
	if g == 0 {
		h = w
		goto r
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = ac
r:
	if h == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[83])))
	if int32(uint32(o)>>16) != h {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	x = c + ad
	y = o & 65535
	z = y << 3
	*(*int64)(unsafe.Add(a, uint32(x+z+o&65528)+8)) = 4607182418800017408
	ae = 2
	*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))) = uint8(ae)
s:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aO
	Fn10157(m, b+512, b+288, 431216, 3699312)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aQ
	Fn9067(m, b+528, b+272)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aS
	bt = *(*float64)(unsafe.Add(a, uint32(b)+528))
	K = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if base.I32_wrap_i64(K) != 4 {
		goto t
	}
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = L
	N = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = L
	Fn9085(m, b+480, b+256)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+488))
	A = base.B2i32(aT == 1)
u:
	if K != 1 {
		goto g
	}
	if A == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 1
	bu = *(*float64)(unsafe.Add(a, uint32(b)+480))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_add(bt, bu)
v:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if ak == 0 {
		goto n
	}
	aY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a1
	Fn9166(m, b+2608, b+208, 431216, b+192, 3699384, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	B = 0
	bv = *(*float64)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a2 == 7 {
		goto w
	}
	i = B
x:
	if i == 0 {
		j = B
		goto y
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = am
y:
	if j == 0 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[84])))
	if int32(uint32(p)>>16) != j {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	C = c + an
	D = p & 65535
	E = D << 3
	a3 = int64(*(*uint8)(unsafe.Add(a, uint32(C+D+E&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = a3
	bw = *(*float64)(unsafe.Add(a, uint32(C+E+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = bw
z:
	O = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = O
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a6
	if base.I32_wrap_i64(O) != 72 {
		goto A
	}
	bx = *(*float64)(unsafe.Add(a, uint32(b)+528))
	ap = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bx))+12))
	if ap == 0 {
		goto B
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a8
	Fn10157(m, b+2608, b+96, 111680, 3699528)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = r
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bc
	Fn9870(m, b+496, b+80, b+64, b+48)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
m:
	if J == 0 {
		goto c
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aF
	aa = Fn10003(m, b+336)
	a = m.M
	if aa != 0 {
		goto b
	}
	goto c
p:
	g = base.I32_trunc_sat_f64_u(bs)
	goto q
f:
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aK
	Fn9166(m, b+2608, b+320, 431200, b+304, 3699240, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto s
t:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = 4607182418800017408
	A = 1
	goto u
g:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aX
	Fn9558(m, b+464, b+240, b+224)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto v
w:
	i = base.I32_trunc_sat_f64_u(bv)
	goto x
h:
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a5
	Fn9162(m, b+2608, b+176, 431176, 3699456)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto z
A:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bj
	Fn10157(m, b+448, b+160, 111680, 6213408)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bp
	Fn9870(m, b+2608, b+144, b+128, b+112)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
B:
	as = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	k = Fn10049(m, as, 72)
	a = m.M
	l = c + k
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	F = 16
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = k + F
	G = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = G
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = be
	Fn10109(m, k, G, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(k)
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	bf = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b))) = bh
	Fn9301(m, b+496, b+F, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4775(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var J, b, K, L, o, c, e, N, f, i, O, p, q, r, P, Q int32
	var R, S, s, g, T, h, j, U, t, u, v, V, W, X, k, Y int32
	var w, Z, aa, ab, ac int32
	var d, ad, ae, af, ag, l, ah, ai, aj, x, ak, al, y, am, an, ao int64
	var ap, aq, ar, z, A, n, as, at, au, B, av, aw, ax, C, D, ay int64
	var az, aA, aB, aC, aD, aE, aF int64
	var aG, aH, aI, E, F, G, aJ, aK, H, I, aL float64
	J = m.G0
	b = J - 2384
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(K-(b+320)) < 131073 {
		goto e
	}
	Fn8678(m, b+320)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	o = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aG = *(*float64)(unsafe.Add(a, uint32(l2)))
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ad == 7 {
		goto j
	}
	e = o
k:
	if e == 0 {
		f = o
		goto l
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = N
l:
	if f == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[85])))
	if int32(uint32(i)>>16) != f {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	p = c + O
	q = i & 65535
	r = q << 3
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = ae
	aH = *(*float64)(unsafe.Add(a, uint32(p+r+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = aH
m:
	l = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = l
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ah
	if l == 0 {
		goto g
	}
	if l != 7 {
		goto n
	}
	aI = *(*float64)(unsafe.Add(a, uint32(b)+304))
	if base.I32_trunc_sat_f64_u(aI) == 0 {
		goto g
	}
n:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aj
	Fn10157(m, b+288, b+192, 97528, 3184152)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+288))
	x = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if x != 1 {
		goto o
	}
	if base.F64_ne(E, float64(127)) != 0 {
		goto b
	}
c:
	s = 0
	aJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ao == 7 {
		goto p
	}
	g = s
q:
	if g == 0 {
		h = s
		goto r
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = T
r:
	if h == 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[86])))
	if int32(uint32(j)>>16) != h {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	t = c + U
	u = j & 65535
	v = u << 3
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(t+u+v&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = ap
	aK = *(*float64)(unsafe.Add(a, uint32(t+v+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = aK
s:
	z = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	Fn10157(m, b+2368, b+16, 263592, 3184296)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	as = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = as
	if 1 < uint64(n+-1) {
		goto t
	}
	H = *(*float64)(unsafe.Add(a, uint32(b)+288))
	I = float64(0)
	k = base.F64_gt(H, I) | base.F64_lt(H, I) ^ 1
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(k)
u:
	m.G0 = b + 2384
	return
a:
	return
j:
	e = base.I32_trunc_sat_f64_u(aG)
	goto k
f:
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ag
	Fn9162(m, b+2368, b+208, 245536, 3184080)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto m
d:
	w = c + l1
	B = int64(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	aL = *(*float64)(unsafe.Add(a, uint32(w)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = B
	av = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = av
	Fn10157(m, b+272, b+144, 376, 3184368)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ax
	Fn8763(m, b+240, b+128)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = C
	D = 4688548340839743488
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	ay = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aB
	Fn9218(m, b+256, b+112, b+96, b+80)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aF
	Fn9881(m, l0, b+64, b+48)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto u
g:
	Fn10017(m, 42, 96968)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = al
	Fn4772(m, b+2368, b+176)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	if 1 < uint64(y+-1) {
		goto v
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	G = float64(0)
	if base.F64_gt(F, G)|base.F64_lt(F, G) == 1 {
		goto c
	}
	goto d
o:
	if base.I32_wrap_i64(x) != 1 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(E) == 127 {
		goto c
	}
	goto b
v:
	if y == 0 {
		goto d
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = an
	S = Fn10003(m, b+160)
	a = m.M
	if S == 0 {
		goto d
	}
	goto c
p:
	g = base.I32_trunc_sat_f64_u(aJ)
	goto q
h:
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ar
	Fn9162(m, b+2368, b+32, 245536, 3184224)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto s
t:
	if base.B2i32(n == 0) != 0 {
		k = 1
		goto i
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = au
	X = Fn10003(m, b)
	a = m.M
	k = base.B2i32(X == 0)
	goto i
}
func Fn5040(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var z, b, A, B, C, D, d, E, F, G, H, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, V, W, X int32
	var c, Y, Z, g, h, e, aa, ab, ac, ad, i, ae, af, j, f, ag int64
	var ah, ai, aj, ak, k, al, am, an, l, ao, ap, n, o, aq, ar, as int64
	var at, p, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int64
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int64
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int64
	var be, bf, bg, bh, bi, bj, q int64
	var bk, bl, r, s, bm, bn, t, u, v, w, x, y float64
	z = m.G0
	b = z - 2944
	m.G0 = b
	if 33030144 <= uint32(b+896) {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(A-(b+896)) < 131073 {
		goto f
	}
	Fn8678(m, b+896)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
f:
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
	Y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = Z
	Fn10157(m, b+864, b+640, 3152, 4371288)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	bk = *(*float64)(unsafe.Add(a, uint32(b)+864))
	g = *(*int64)(unsafe.Add(a, uint32(b)+872))
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	d = D + l1
	h = int64(*(*uint8)(unsafe.Add(a, uint32(d)+240)))
	bl = *(*float64)(unsafe.Add(a, uint32(d)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = bl
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = h
	aa = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = g
	Fn9876(m, b+736, b+624, b+608, b+592, b+576)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if 1 < uint64(i+-1) {
		goto j
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+736))
	s = float64(0)
	if base.F64_gt(r, s)|base.F64_lt(r, s) == 1 {
		goto g
	}
b:
	o = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if 1 < uint64(o+-1) {
		goto k
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+880))
	w = float64(0)
	if base.F64_gt(v, w)|base.F64_lt(v, w) == 1 {
		goto h
	}
c:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	m.G0 = b + 2944
	return
a:
	return
g:
	j = int64(*(*uint8)(unsafe.Add(a, uint32(d)+256)))
	bm = *(*float64)(unsafe.Add(a, uint32(d)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = bm
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = f
	ag = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ak
	Fn9876(m, b+688, b+544, b+528, b+512, b+496)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = int64(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = k
	bn = *(*float64)(unsafe.Add(a, uint32(d)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = bn
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = k
	Fn9878(m, b+672, b+480, b+464)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(l+-1) {
		goto l
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+672))
	u = float64(0)
	if base.F64_gt(t, u)|base.F64_lt(t, u) != 1 {
		goto d
	}
	goto b
j:
	if i == 0 {
		goto b
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = af
	F = Fn10003(m, b+560)
	a = m.M
	if F == 0 {
		goto b
	}
	goto g
d:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = n
	goto b
l:
	if l == 0 {
		goto d
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ap
	I = Fn10003(m, b+448)
	a = m.M
	if I != 0 {
		goto b
	}
	goto d
h:
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K != 6 {
		goto m
	}
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = at
	Fn8778(m, b+656, b+272)
	a = m.M
	p = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if 1 < uint64(p+-1) {
		goto n
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+656))
	y = float64(0)
	if base.F64_gt(x, y)|base.F64_lt(x, y) == 1 {
		goto e
	}
i:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a7
	Fn10157(m, b+848, b+96, 3152, 4371576)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a9
	Fn10157(m, b+832, b+80, 130592, 4371648)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bj
	Fn9933(m, b+864, b+64, b+48, b+32, b+16, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto c
k:
	if o == 0 {
		goto c
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ar
	J = Fn10003(m, b+432)
	a = m.M
	if J == 0 {
		goto c
	}
	goto h
m:
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aP
	Fn10157(m, b+784, b+416, 96720, 6246888)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aR
	Fn10157(m, b+768, b+400, 3152, 6246960)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aT
	Fn10157(m, b+752, b+384, 130592, 6247032)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aZ
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a5
	Fn9924(m, b+688, b+368, b+352, b+336, b+320, b+304, b+288)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto c
e:
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ax
	Fn10157(m, b+848, b+240, 96720, 4371360)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = az
	Fn10157(m, b+816, b+224, 3152, 4371432)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aB
	Fn10157(m, b+800, b+208, 130592, 4371504)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l5)))
	aI = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aH
	aK = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aN
	Fn9924(m, b+864, b+192, b+176, b+160, b+144, b+128, b+112)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto c
n:
	if p == 0 {
		goto i
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = av
	L = Fn10003(m, b+256)
	a = m.M
	if L == 0 {
		goto i
	}
	goto e
	goto e
}
func Fn5244(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var G, b, H, I, J, K, L, N, f, e, O, P, Q, R, n, S int32
	var o, T, U, V, W, X, k, p, c, Y, q, r, Z, aa, ab, ac int32
	var ad, ae, g, h, s, t, af, ag, ah, ai int32
	var d, aj, ak, l, al, am, an, ao, ap, aq, ar, as, at, au, av, aw int64
	var ax, u, ay, v, az, aA, aB, aC, aD, aE, aF, i, aG, w, j, aH int64
	var aI, aJ, aK, x, aL, aM, y, aN, z, aO, aP, A, aQ, aR, aS, aT int64
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, B, a3, a4, a5, a6, a7, a8 int64
	var a9, ba, bb, bc, bd, C int64
	var be, D, bf, bg, bh, bi, bj, bk, bl, bm, bn, E, F, bo float64
	G = m.G0
	b = G - 2704
	m.G0 = b
	if 33030144 <= uint32(b+640) {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(H-(b+640)) < 131073 {
		goto c
	}
	Fn8678(m, b+640)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
c:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ak
	Fn10157(m, b+608, b+416, 3152, 5537544)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = l
	al = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = al
	switch base.I32_wrap_i64(l) + -11 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = av
	Fn10157(m, b+2688, b+368, 293344, 5537616)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ax
d:
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	e = f + l1
	be = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = be
	u = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = u
	ay = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ay
	Fn10157(m, b+2688, b+352, 725136, 5537688)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	v = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = D
	az = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if az != 1 {
		goto e
	}
	if v != 1 {
		goto e
	}
	bf = *(*float64)(unsafe.Add(a, uint32(b)+608))
	if base.F64_ge(bf, D) == 0 {
		goto f
	}
b:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	m.G0 = b + 2704
	return
a:
	return
i:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ar
	Fn8796(m, b+2688, b+400)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = at
	goto d
j:
	am = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = an
	Fn8760(m, b+2688, b+384)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ap
	goto d
g:
	Fn10017(m, 42, 97192)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aF
	Fn10157(m, b+2688, b+304, 710344, 5537760)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = i
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aG
	if i == 0 {
		goto g
	}
	bg = *(*float64)(unsafe.Add(a, uint32(b)+608))
	n = base.I32_trunc_sat_f64_u(bg)
	if i != 7 {
		goto k
	}
	if n == 0 {
		goto g
	}
k:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	o = f + S
	bh = *(*float64)(unsafe.Add(a, uint32(o)+uint32(_consts[70])))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bh
	w = int64(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[71]))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = w
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = j
	aH = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aJ
	Fn9870(m, b+2688, b+288, b+272, b+256)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	bi = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	bj = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bj
	x = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = x
	aL = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aL
	Fn10157(m, b+2688, b+240, 725136, 5537832)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	bk = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	bl = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = bl
	y = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = y
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	bm = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = y
	aN = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aN
	bn = *(*float64)(unsafe.Add(a, uint32(b)+624))
	Fn10157(m, b+528, b+224, 721672, 5537904)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if 1 < uint64(z+-1) {
		goto l
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+528))
	F = float64(0)
	k = base.F64_gt(E, F) | base.F64_lt(E, F) ^ 1
h:
	p = 7
	Fn9120(m, b+512, p)
	a = m.M
	bo = *(*float64)(unsafe.Add(a, uint32(b)+512))
	c = f + base.I32_trunc_sat_f64_u(bo)
	*(*uint8)(unsafe.Add(a, uint32(c)+21)) = uint8(V)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aK)
	Y = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(Y)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(aM)
	q = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(c)+22)) = uint8(q)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4694672758045409280
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = bi
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = bk
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = bn
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = bm
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = base.F64_convert_i32_u(k)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(p)
	r = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[87])))
	if r != 0 {
		goto m
	}
	Z = Fn10115(m, 749504)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(Z)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aS
	Fn9394(m, b+2688, b+192, 2493528, b+176)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
n:
	if base.I32_wrap_i64(i) != 72 {
		goto o
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f+n)+12))
	if ab == 0 {
		goto p
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aU
	Fn10157(m, b+496, b+96, 111680, 5537976)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a0
	Fn9870(m, b+2688, b+80, b+64, b+48)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
e:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aD
	P = Fn10149(m, b+336, b+320)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if uint32(P) < 2 {
		goto b
	}
	goto f
l:
	if base.B2i32(z == 0) != 0 {
		k = 1
		goto h
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aP
	X = Fn10003(m, b+208)
	a = m.M
	k = base.B2i32(X == 0)
	goto h
m:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(r)
	goto n
o:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a7
	Fn10157(m, b+480, b+160, 111680, 6296568)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bd
	Fn9870(m, b+2688, b+144, b+128, b+112)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
p:
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	g = Fn10049(m, ae, 72)
	a = m.M
	h = f + g
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	s = 16
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g + s
	t = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a2
	Fn10109(m, g, t, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(g)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b))) = a5
	Fn9301(m, b+2688, b+s, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5380(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var w, ak, b, x, p, y, al, am, z, an, A, B, ao, ap, C, q int32
	var r, j, D, aq, ar, E, as, F, at, G, H, c, I, au, J, k int32
	var o, av, g, K, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, L, N, s, O, P, aM, t, aN, aO, aP, aQ, aR int32
	var aS int32
	var Q, f, d, e, aT, aU, aV, R, S, aW, aX, aY, aZ, a0, T, a1 int64
	var a2, U, V, a3, a4, a5, a6, a7, a8, a9, ba, W, X, Y, Z, aa int64
	var h, u, ab, ac, ad, ae, af, i, v, ag, ah, bb, bc, bd, be, bf int64
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv int64
	var bw, bx int64
	var by, bz, ai, aj, l, n float64
	_, _, _, _, _ = an, ap, aq, aP, aR
	w = 0
	Q = 0
	ak = m.G0
	b = ak - 2560
	m.G0 = b
	x = -1
	f = Q
	d = Q
	p = w
	y = w
m:
	if x == 1 {
		c = p
		I = y
		goto f
	}
	if 33030144 <= uint32(b+480) {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(al-(b+480)) < 131073 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = p
	Fn8678(m, b+480)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
g:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e
	aT = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if aT&4294967167 != 67 {
		goto n
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(l7))) = aV
	R = 0
	*(*int64)(unsafe.Add(a, uint32(l6))) = R
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = R
n:
	z = l6 + 8
	an = 0
	A = *(*int32)(unsafe.Add(a, _consts[88]))
	B = A + 1
	*(*int32)(unsafe.Add(a, _consts[88])) = B
	ao = *(*int32)(unsafe.Add(a, _consts[89]))
	if A < ao {
		F = B
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = z
	ap = 0
	C = *(*int32)(unsafe.Add(a, _consts[88]))
	q = *(*int32)(unsafe.Add(a, _consts[89]))
	if C <= q {
		D = q
		goto o
	}
	r = q
p:
	if r != 0 {
		goto q
	}
	j = 8
r:
	if j < C {
		r = j
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[89])) = j
	D = j
o:
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[90]))
	E = Fn8674(m, ar, D*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[90])) = E
	if E != 0 {
		goto s
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 2560
	return
t:
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, _consts[88])) = aS + -1
	goto b
u:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bx
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, _consts[88])) = aQ + -1
	goto b
a:
	aL = int32(m.ExcTag)
	bt = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aL == 0 {
		goto v
	}
	m.ExcPending = 1
w:
	return
f:
	if I != 0 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = c
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	J = au + l1
	S = int64(*(*uint8)(unsafe.Add(a, uint32(J)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = S
	by = *(*float64)(unsafe.Add(a, uint32(J)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = S
	aW = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aW
	k = b + 352
	o = b + 248
	av = m.G0
	g = av - 48
	m.G0 = g
	K = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if K == 6 {
		goto y
	}
	if K != 33 {
		goto z
	}
	aX = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aY
	Fn8721(m, g+32, g+16)
	a = m.M
	aZ = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g))) = a0
	Fn8779(m, k, g)
	a = m.M
i:
	m.G0 = g + 48
	T = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if 1 < uint64(T+-1) {
		goto A
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+352))
	aj = float64(0)
	if base.F64_gt(ai, aj)|base.F64_lt(ai, aj) != 1 {
		goto c
	}
B:
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = c
	Fn9120(m, b+448, 8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = c
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a6
	Fn10157(m, b+432, b+216, 376, 4214760)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = c
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ba
	Fn9306(m, b+336, b+200, b+184)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	l = *(*float64)(unsafe.Add(a, uint32(l4)))
	W = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	X = W + -1
	if 3 < uint64(X) {
		goto d
	}
	switch base.I32_wrap_i64(X) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto C
	}
	Y = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(Y) {
		goto D
	}
	Z = Y
E:
	h = f
	u = Z
j:
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = u
	n = *(*float64)(unsafe.Add(a, uint32(l6)))
	ab = *(*int64)(unsafe.Add(a, uint32(c)))
	ac = ab + -1
	if 3 < uint64(ac) {
		goto e
	}
	switch base.I32_wrap_i64(ac) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto F
	}
	ad = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(ad) {
		goto G
	}
	ae = ad
H:
	i = d
	v = ae
k:
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = c
	ag = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ah
	bb = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ag
	Fn9895(m, b+416, b+168, b+152, b+136, 2, b+320)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = c
	bd = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = be
	Fn10157(m, b+400, b+120, 468200, 4214832)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = c
	bf = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bm
	Fn9876(m, b+384, b+104, b+88, b+72, b+56)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = c
	bn = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bo
	Fn10157(m, b+368, b+40, 312776, 4214904)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aK == 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = c
	bp = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bs
	Fn10004(m, l0, b+24, b+8)
	a = m.M
	goto t
h:
	at = *(*int32)(unsafe.Add(a, _consts[90]))
	G = at + F*164 + -164
	H = b + 300
	if H == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	c = z
	I = 0
	goto f
s:
	as = *(*int32)(unsafe.Add(a, _consts[88]))
	F = as
	goto h
q:
	j = r << 1
	goto r
I:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, _consts[88])) = aC + -1
	aD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aD == aB {
		goto J
	}
	U = 7
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = U
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = V
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a4
	Fn10004(m, l0, b+280, b+264)
	a = m.M
	goto b
y:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	aw = *(*int32)(unsafe.Add(a, _consts[0]))
	bz = *(*float64)(unsafe.Add(a, uint32(o)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+base.I32_trunc_sat_f64_u(bz))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+uint32(_consts[91]))))
	*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_convert_i32_u(int32(uint32(ay)>>4) & 1)
	goto i
z:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	goto i
c:
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = c
	Fn10017(m, 42, 243456)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	if T == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = c
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a2
	az = Fn10003(m, b+232)
	a = m.M
	if az != 0 {
		goto B
	}
	goto c
J:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
d:
	h = f
	u = W<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto j
C:
	if base.F64_ge(l, float64(0)) == 0 {
		goto K
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto d
	}
K:
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = c
	aa = Fn9997(m, l)
	a = m.M
	h = aa
	u = aa
	goto j
D:
	Z = 9221120237041090560
	goto E
e:
	i = d
	v = ab<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto k
F:
	if base.F64_ge(n, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto e
	}
L:
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2556)) = c
	af = Fn9997(m, n)
	a = m.M
	i = af
	v = af
	goto k
G:
	ae = 9221120237041090560
	goto H
v:
	L = int32(bt)
	m.G0 = b
	N = *(*int32)(unsafe.Add(a, uint32(L+4)))
	s = *(*int32)(unsafe.Add(a, uint32(L)))
	O = b + 300
	P = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if P == 0 {
		goto l
	}
	if O == 0 {
		goto l
	}
	aM = *(*int32)(unsafe.Add(a, uint32(s)))
	if aM == O {
		goto M
	}
	t = 0
N:
	if t != 0 {
		aN = *(*int32)(unsafe.Add(a, uint32(b)+2556))
		bu = *(*int64)(unsafe.Add(a, uint32(b)+2544))
		bv = *(*int64)(unsafe.Add(a, uint32(b)+2536))
		x = t
		f = bu
		d = bv
		p = aN
		y = N
		goto m
	}
	Fn66(m, s, N)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	t = P
	goto N
}
func Fn7530(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ag, b, ah, ai, aj, y, c, e, ak, f, p, al, z, A, B, am int32
	var an, ao, ap, C, g, aq, h, q, ar, D, E, F, as, at, G, au int32
	var av, H, i, aw, j, r, ax, I, J, K, ay, az, L, k, aA, l int32
	var s, aB, N, O, P, aC, aD, Q, n, aE, o, t, aF, R, S, T int32
	var aG, aH, aI, aJ int32
	var d, aK, aL, aM, aN, aO, aP, aQ, aR, U, V, aS, aT, aU, aV, aW int64
	var aX, aY, aZ, a0, a1, a2, a3, W, X, Y, a4, a5, a6, a7, a8, a9 int64
	var ba, bb, bc, bd, be, Z, bf, aa, bg, bh, ab, bi, bj, bk, bl, u int64
	var v, ac, ad, bm, bn, bo, bp, bq, br, w, x, ae, af, bs, bt, bu int64
	var bv int64
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG float64
	ag = m.G0
	b = ag - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, _consts[8]))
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
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aL
	Fn9907(m, b+496, b+352)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aN
	y = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bw = *(*float64)(unsafe.Add(a, uint32(l2)))
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aO == 7 {
		goto i
	}
	e = y
j:
	if e == 0 {
		f = y
		goto k
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = ak
k:
	if f == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[92])))
	if int32(uint32(p)>>16) != f {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	z = c + al
	A = p & 65535
	B = A << 3
	aP = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aP
	bx = *(*float64)(unsafe.Add(a, uint32(z+B+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = bx
l:
	U = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = U
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aT
	Fn9881(m, b+464, b+320, b+304)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if ao == 0 {
		goto m
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aX
	Fn9166(m, b+416, b+288, 133880, b+272, 3261192, 1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aZ
	C = 0
	by = *(*float64)(unsafe.Add(a, uint32(l2)))
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a0 == 7 {
		goto n
	}
	g = C
o:
	if g == 0 {
		h = C
		goto p
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = aq
p:
	if h == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[93])))
	if int32(uint32(q)>>16) != h {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	D = c + ar
	E = q & 65535
	F = E << 3
	a1 = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a1
	bz = *(*float64)(unsafe.Add(a, uint32(D+F+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = bz
q:
	W = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = W
	at = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	G = c + at
	bA = *(*float64)(unsafe.Add(a, uint32(G)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bA
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(G)+320)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Y
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a4
	Fn10157(m, b+432, b+240, 246024, 3261336)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a7
	Fn9870(m, b+416, b+224, b+208, b+192)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	H = 0
	bB = *(*float64)(unsafe.Add(a, uint32(l2)))
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bb == 7 {
		goto r
	}
	i = H
s:
	if i == 0 {
		j = H
		goto t
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aw
t:
	if j == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[94])))
	if int32(uint32(r)>>16) != j {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	I = c + ax
	J = r & 65535
	K = J << 3
	bc = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bc
	bC = *(*float64)(unsafe.Add(a, uint32(I+K+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = bC
u:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Z
	bf = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bf
	if base.I32_wrap_i64(Z) == 0 {
		goto v
	}
	aa = 2
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aa
	bg = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bh
	ab = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aa
	Fn9166(m, b+480, b+160, 263568, b+144, 3261480, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	L = 0
	bD = *(*float64)(unsafe.Add(a, uint32(l2)))
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bi == 7 {
		goto w
	}
	k = L
x:
	if k == 0 {
		l = L
		goto y
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aA
y:
	if l == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[95])))
	if int32(uint32(s)>>16) != l {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	N = c + aB
	O = s & 65535
	P = O << 3
	bj = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bj
	bE = *(*float64)(unsafe.Add(a, uint32(N+P+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = bE
z:
	u = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = u
	ac = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ac
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = v
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	Fn9870(m, b+416, b+112, b+96, b+80)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Q = 0
	bF = *(*float64)(unsafe.Add(a, uint32(l2)))
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bo == 7 {
		goto A
	}
	n = Q
B:
	if n == 0 {
		o = Q
		goto C
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = aE
C:
	if o == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[96])))
	if int32(uint32(t)>>16) != o {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	R = c + aF
	S = t & 65535
	T = S << 3
	bp = int64(*(*uint8)(unsafe.Add(a, uint32(R+S+T&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bp
	bG = *(*float64)(unsafe.Add(a, uint32(R+T+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = bG
h:
	w = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = x
	ae = 4681899181709721600
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ae
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bv
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	aH = m.ExcPending
	if aH == 0 {
		m.G0 = b + 2560
		return
	}
a:
	return
i:
	e = base.I32_trunc_sat_f64_u(bw)
	goto j
c:
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aR
	Fn9162(m, b+416, b+336, 277096, 3261120)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto l
v:
	Fn10017(m, 42, 96824)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn10017(m, 42, 96824)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	g = base.I32_trunc_sat_f64_u(by)
	goto o
d:
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a3
	Fn9162(m, b+416, b+256, 289144, 3261264)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto q
r:
	i = base.I32_trunc_sat_f64_u(bB)
	goto s
e:
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = be
	Fn9162(m, b+416, b+176, 245536, 3261408)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto u
w:
	k = base.I32_trunc_sat_f64_u(bD)
	goto x
f:
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bl
	Fn9162(m, b+416, b+128, 268080, 3261552)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto z
A:
	n = base.I32_trunc_sat_f64_u(bF)
	goto B
g:
	bq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = br
	Fn9162(m, b+416, b+64, 245008, 3261624)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn7699(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var R, b, S, T, h, o, d, i, U, p, V, W, q, j, X, r int32
	var Y, Z, s, k, aa, t, ab, ac, u, l, ad, v, ae, af, w, e int32
	var x, ag, ah, g, ai, aj, ak, al, y, c, z, n, A, am, an, ao int32
	var ap int32
	var f, B, aq, ar, as, at, C, au, av, aw, ax, D, ay, az, aA, aB int64
	var E, aC, aD, aE, aF, F, aG, aH, aI, G, aJ, aK, H, I, J, aL int64
	var aM, aN, K int64
	var L, N, O, P, Q, aO, aP float64
	R = m.G0
	b = R - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(S-(b+384)) < 131073 {
		goto b
	}
	Fn8678(m, b+384)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	h = Fn10114(m, l1, 3)
	a = m.M
	o = 2
	Fn9120(m, b+368, o)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	L = *(*float64)(unsafe.Add(a, uint32(b)+368))
	i = d + base.I32_trunc_sat_f64_u(L)
	U = 50115
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(U)
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = 4694873556356431872
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4694873418917478400
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[97])))
	if p != 0 {
		goto c
	}
	V = Fn10115(m, 771424)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(V)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	aq = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	Fn9394(m, b+272, b+176, 2511168, b+160)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
d:
	at = *(*int64)(unsafe.Add(a, uint32(b)+376))
	q = 2
	Fn9120(m, b+352, q)
	a = m.M
	N = *(*float64)(unsafe.Add(a, uint32(b)+352))
	j = d + base.I32_trunc_sat_f64_u(N)
	X = 50115
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(X)
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = 4694873556356431872
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4694873968673292288
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(q)
	r = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[98])))
	if r != 0 {
		goto e
	}
	Y = Fn10115(m, 771472)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(Y)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	au = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aw
	Fn9394(m, b+272, b+144, 2511240, b+128)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
f:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+360))
	s = 2
	Fn9120(m, b+336, s)
	a = m.M
	O = *(*float64)(unsafe.Add(a, uint32(b)+336))
	k = d + base.I32_trunc_sat_f64_u(O)
	aa = 50115
	*(*uint16)(unsafe.Add(a, uint32(k)+16)) = uint16(aa)
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = 4694873556356431872
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4694874380990152704
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(s)
	t = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[99])))
	if t != 0 {
		goto g
	}
	ab = Fn10115(m, 771520)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(ab)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	ay = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aA
	Fn9394(m, b+272, b+112, 2511312, b+96)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
h:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+344))
	u = 2
	Fn9120(m, b+320, u)
	a = m.M
	P = *(*float64)(unsafe.Add(a, uint32(b)+320))
	l = d + base.I32_trunc_sat_f64_u(P)
	ad = 50115
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(ad)
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = 4694873556356431872
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4694874380990152704
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(u)
	v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[100])))
	if v != 0 {
		goto i
	}
	ae = Fn10115(m, 771552)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(ae)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	aC = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	Fn9394(m, b+272, b+80, 2511384, b+64)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
j:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+328))
	w = 4
	Fn9120(m, b+304, w)
	a = m.M
	Q = *(*float64)(unsafe.Add(a, uint32(b)+304))
	e = d + base.I32_trunc_sat_f64_u(Q)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(aB)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(at)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(ax)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(aF)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = N
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = L
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = O
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = P
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(w)
	x = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[101])))
	if x != 0 {
		goto k
	}
	ag = Fn10115(m, 771584)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(ag)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	aG = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aI
	Fn9394(m, b+272, b+48, 2511456, b+32)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
l:
	g = d + h
	G = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(G)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = Q
	if uint32(base.I32_wrap_i64(G)) < 3 {
		goto m
	}
	Fn10056(m, h)
	a = m.M
m:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[6]))
	ak = Fn10113(m, aj+6504, ai)
	a = m.M
	al = 6
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(al)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = base.F64_convert_i32_u(ak)
	Fn10056(m, h)
	a = m.M
	y = 28
	Fn9120(m, b+272, y)
	a = m.M
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aK
	aO = *(*float64)(unsafe.Add(a, uint32(b)+368))
	c = d + base.I32_trunc_sat_f64_u(aO)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4694875686660210688
	H = 4694875549221257216
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = H
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 4694703544370987008
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 4694875892818640896
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 4694781815854989312
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 4694781884574466048
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 4694782022013419520
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 4694477800889909248
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 4694782159452372992
	I = -4340410370284600381
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = I
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 4694450656696598528
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = 4694451137732935680
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = 4694782228171849728
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = -1010580541
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = 4694782296891326464
	z = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(z)
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = 4694782365610803200
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = 4694876030257594368
	n = 50115
	*(*uint16)(unsafe.Add(a, uint32(c)+93)) = uint16(n)
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = 4694876305135501312
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = 4694876442574454784
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(z)
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = 4694876580013408256
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = 4694876717452361728
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = 4694876854891315200
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = 4694876992330268672
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = 4694877129769222144
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = 4694877267208175616
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = 4694877542086082560
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = I
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = 4694877816963989504
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = 4694877954402942976
	*(*uint16)(unsafe.Add(a, uint32(c)+232)) = uint16(n)
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = 4694548032195133440
	*(*uint16)(unsafe.Add(a, uint32(c)+234)) = uint16(n)
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = H
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(y)
	A = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[102])))
	if A != 0 {
		goto n
	}
	am = Fn10115(m, 771936)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(am)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	aL = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = aN
	Fn9394(m, b+272, b+16, 2511528, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
o:
	aP = *(*float64)(unsafe.Add(a, uint32(b)+368))
	K = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*uint8)(unsafe.Add(a, uint32(g)+48)) = uint8(K)
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = aP
	if uint32(base.I32_wrap_i64(K)) < 3 {
		goto p
	}
	Fn10056(m, h)
	a = m.M
p:
	ao = *(*int32)(unsafe.Add(a, _consts[6]))
	ap = Fn10113(m, ao+6505, h)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(ap)
	m.G0 = b + 2432
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(p)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(r)
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(t)
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(v)
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(x)
	goto l
n:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(A)
	goto o
}
func Fn7758(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var R, b, S, T, h, o, d, i, U, p, V, W, q, j, X, r int32
	var Y, Z, s, k, aa, t, ab, ac, u, l, ad, v, ae, af, w, e int32
	var x, ag, ah, g, ai, aj, ak, al, y, c, z, n, A, am, an, ao int32
	var ap int32
	var f, B, aq, ar, as, at, C, au, av, aw, ax, D, ay, az, aA, aB int64
	var E, aC, aD, aE, aF, F, aG, aH, aI, G, aJ, aK, H, I, J, aL int64
	var aM, aN, K int64
	var L, N, O, P, Q, aO, aP float64
	R = m.G0
	b = R - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(S-(b+384)) < 131073 {
		goto b
	}
	Fn8678(m, b+384)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	h = Fn10114(m, l1, 3)
	a = m.M
	o = 2
	Fn9120(m, b+368, o)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	L = *(*float64)(unsafe.Add(a, uint32(b)+368))
	i = d + base.I32_trunc_sat_f64_u(L)
	U = 50115
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(U)
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = 4695164239743025152
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4694860499655852032
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[103])))
	if p != 0 {
		goto c
	}
	V = Fn10115(m, 805256)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(V)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	aq = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	Fn9394(m, b+272, b+176, 2521896, b+160)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
d:
	at = *(*int64)(unsafe.Add(a, uint32(b)+376))
	q = 2
	Fn9120(m, b+352, q)
	a = m.M
	N = *(*float64)(unsafe.Add(a, uint32(b)+352))
	j = d + base.I32_trunc_sat_f64_u(N)
	X = 50115
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(X)
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = 4695164239743025152
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4694832187231436800
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(q)
	r = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[104])))
	if r != 0 {
		goto e
	}
	Y = Fn10115(m, 805288)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(Y)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	au = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aw
	Fn9394(m, b+272, b+144, 2521968, b+128)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
f:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+360))
	s = 2
	Fn9120(m, b+336, s)
	a = m.M
	O = *(*float64)(unsafe.Add(a, uint32(b)+336))
	k = d + base.I32_trunc_sat_f64_u(O)
	aa = 50115
	*(*uint16)(unsafe.Add(a, uint32(k)+16)) = uint16(aa)
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = 4695164858218315776
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4694861255570096128
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(s)
	t = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[105])))
	if t != 0 {
		goto g
	}
	ab = Fn10115(m, 805336)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(ab)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	ay = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aA
	Fn9394(m, b+272, b+112, 2522040, b+96)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
h:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+344))
	u = 2
	Fn9120(m, b+320, u)
	a = m.M
	P = *(*float64)(unsafe.Add(a, uint32(b)+320))
	l = d + base.I32_trunc_sat_f64_u(P)
	ad = 50115
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(ad)
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = 4695164858218315776
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4694861255570096128
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(u)
	v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[106])))
	if v != 0 {
		goto i
	}
	ae = Fn10115(m, 805368)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(ae)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	aC = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	Fn9394(m, b+272, b+80, 2522112, b+64)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
j:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+328))
	w = 4
	Fn9120(m, b+304, w)
	a = m.M
	Q = *(*float64)(unsafe.Add(a, uint32(b)+304))
	e = d + base.I32_trunc_sat_f64_u(Q)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(aB)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(at)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(ax)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(aF)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = N
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = L
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = O
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = P
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(w)
	x = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[107])))
	if x != 0 {
		goto k
	}
	ag = Fn10115(m, 805400)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(ag)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	aG = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aI
	Fn9394(m, b+272, b+48, 2522184, b+32)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
l:
	g = d + h
	G = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(G)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = Q
	if uint32(base.I32_wrap_i64(G)) < 3 {
		goto m
	}
	Fn10056(m, h)
	a = m.M
m:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[6]))
	ak = Fn10113(m, aj+6614, ai)
	a = m.M
	al = 6
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(al)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = base.F64_convert_i32_u(ak)
	Fn10056(m, h)
	a = m.M
	y = 28
	Fn9120(m, b+272, y)
	a = m.M
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aK
	aO = *(*float64)(unsafe.Add(a, uint32(b)+368))
	c = d + base.I32_trunc_sat_f64_u(aO)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4695166026449420288
	H = 4676459347931299840
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = H
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 4694703544370987008
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 4694453680353574912
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 4694781815854989312
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 4694781884574466048
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 4694782022013419520
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 4694477800889909248
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 4694782159452372992
	I = -4340410370284600381
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = I
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 4694450656696598528
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = 4694451137732935680
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = 4694782228171849728
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = -1010580541
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = 4694782296891326464
	z = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(z)
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = 4694782365610803200
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = 4695166232607850496
	n = 50115
	*(*uint16)(unsafe.Add(a, uint32(c)+93)) = uint16(n)
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = 4694864210507595776
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = 4695166507485757440
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(z)
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = 4695166713644187648
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = 4694864691543932928
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = 4694864828982886400
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = 4695166851083141120
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = 4695166988522094592
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = 4695167125961048064
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = 4695167400838955008
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = I
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = 4694865859775037440
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = 4694865997213990912
	*(*uint16)(unsafe.Add(a, uint32(c)+232)) = uint16(n)
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = 4694548032195133440
	*(*uint16)(unsafe.Add(a, uint32(c)+234)) = uint16(n)
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = H
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(y)
	A = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[108])))
	if A != 0 {
		goto n
	}
	am = Fn10115(m, 805648)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(am)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	aL = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = aN
	Fn9394(m, b+272, b+16, 2522256, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
o:
	aP = *(*float64)(unsafe.Add(a, uint32(b)+368))
	K = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*uint8)(unsafe.Add(a, uint32(g)+48)) = uint8(K)
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = aP
	if uint32(base.I32_wrap_i64(K)) < 3 {
		goto p
	}
	Fn10056(m, h)
	a = m.M
p:
	ao = *(*int32)(unsafe.Add(a, _consts[6]))
	ap = Fn10113(m, ao+6615, h)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(ap)
	m.G0 = b + 2432
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(p)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(r)
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(t)
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(v)
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(x)
	goto l
n:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(A)
	goto o
}
func Fn7804(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var R, b, S, T, h, o, d, i, U, p, V, W, q, j, X, r int32
	var Y, Z, s, k, aa, t, ab, ac, u, l, ad, v, ae, af, w, e int32
	var x, ag, ah, g, ai, aj, ak, al, y, c, z, n, A, am, an, ao int32
	var ap int32
	var f, B, aq, ar, as, at, C, au, av, aw, ax, D, ay, az, aA, aB int64
	var E, aC, aD, aE, aF, F, aG, aH, aI, G, aJ, aK, H, I, J, aL int64
	var aM, aN, K int64
	var L, N, O, P, Q, aO, aP float64
	R = m.G0
	b = R - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(S-(b+384)) < 131073 {
		goto b
	}
	Fn8678(m, b+384)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	h = Fn10114(m, l1, 3)
	a = m.M
	o = 2
	Fn9120(m, b+368, o)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	L = *(*float64)(unsafe.Add(a, uint32(b)+368))
	i = d + base.I32_trunc_sat_f64_u(L)
	U = 50115
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(U)
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = 4695143349022097408
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4695143211583143936
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[109])))
	if p != 0 {
		goto c
	}
	V = Fn10115(m, 802832)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(V)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	aq = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	Fn9394(m, b+272, b+176, 2521032, b+160)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
d:
	at = *(*int64)(unsafe.Add(a, uint32(b)+376))
	q = 2
	Fn9120(m, b+352, q)
	a = m.M
	N = *(*float64)(unsafe.Add(a, uint32(b)+352))
	j = d + base.I32_trunc_sat_f64_u(N)
	X = 50115
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(X)
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = 4695143349022097408
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4695143761338957824
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(q)
	r = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[110])))
	if r != 0 {
		goto e
	}
	Y = Fn10115(m, 802872)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(Y)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	au = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aw
	Fn9394(m, b+272, b+144, 2521104, b+128)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
f:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+360))
	s = 2
	Fn9120(m, b+336, s)
	a = m.M
	O = *(*float64)(unsafe.Add(a, uint32(b)+336))
	k = d + base.I32_trunc_sat_f64_u(O)
	aa = 50115
	*(*uint16)(unsafe.Add(a, uint32(k)+16)) = uint16(aa)
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = 4695143349022097408
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4695007009580253184
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(s)
	t = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[111])))
	if t != 0 {
		goto g
	}
	ab = Fn10115(m, 802904)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(ab)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	ay = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aA
	Fn9394(m, b+272, b+112, 2521176, b+96)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
h:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+344))
	u = 2
	Fn9120(m, b+320, u)
	a = m.M
	P = *(*float64)(unsafe.Add(a, uint32(b)+320))
	l = d + base.I32_trunc_sat_f64_u(P)
	ad = 50115
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(ad)
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = 4695143349022097408
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4695007009580253184
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(u)
	v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[112])))
	if v != 0 {
		goto i
	}
	ae = Fn10115(m, 802936)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(ae)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	aC = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	Fn9394(m, b+272, b+80, 2521248, b+64)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
j:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+328))
	w = 4
	Fn9120(m, b+304, w)
	a = m.M
	Q = *(*float64)(unsafe.Add(a, uint32(b)+304))
	e = d + base.I32_trunc_sat_f64_u(Q)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(aB)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(at)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(ax)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(aF)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = N
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = L
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = O
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = P
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(w)
	x = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[113])))
	if x != 0 {
		goto k
	}
	ag = Fn10115(m, 802968)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(ag)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	aG = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aI
	Fn9394(m, b+272, b+48, 2521320, b+32)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
l:
	g = d + h
	G = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(G)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = Q
	if uint32(base.I32_wrap_i64(G)) < 3 {
		goto m
	}
	Fn10056(m, h)
	a = m.M
m:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[6]))
	ak = Fn10113(m, aj+6604, ai)
	a = m.M
	al = 6
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(al)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = base.F64_convert_i32_u(ak)
	Fn10056(m, h)
	a = m.M
	y = 28
	Fn9120(m, b+272, y)
	a = m.M
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aK
	aO = *(*float64)(unsafe.Add(a, uint32(b)+368))
	c = d + base.I32_trunc_sat_f64_u(aO)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4695145204447969280
	H = 4676459347931299840
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = H
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 4694703544370987008
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 4694453680353574912
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 4694781815854989312
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 4694781884574466048
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 4694782022013419520
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 4694477800889909248
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 4694782159452372992
	I = -4340410370284600381
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = I
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 4694450656696598528
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = 4694451137732935680
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = 4694782228171849728
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = -1010580541
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = 4694782296891326464
	z = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(z)
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = 4694782365610803200
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = 4695145341886922752
	n = 50115
	*(*uint16)(unsafe.Add(a, uint32(c)+93)) = uint16(n)
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = 4695145548045352960
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = 4695145685484306432
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(z)
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = 4695145822923259904
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = 4695001993058451456
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = 4695002130497404928
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = 4695145960362213376
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = 4695146097801166848
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = 4695146235240120320
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = 4695146510118027264
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = I
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = 4695003298728509440
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = 4695146784995934208
	*(*uint16)(unsafe.Add(a, uint32(c)+232)) = uint16(n)
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = 4694548032195133440
	*(*uint16)(unsafe.Add(a, uint32(c)+234)) = uint16(n)
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = H
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(y)
	A = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[114])))
	if A != 0 {
		goto n
	}
	am = Fn10115(m, 803232)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(am)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	aL = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = aN
	Fn9394(m, b+272, b+16, 2521392, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
o:
	aP = *(*float64)(unsafe.Add(a, uint32(b)+368))
	K = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*uint8)(unsafe.Add(a, uint32(g)+48)) = uint8(K)
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = aP
	if uint32(base.I32_wrap_i64(K)) < 3 {
		goto p
	}
	Fn10056(m, h)
	a = m.M
p:
	ao = *(*int32)(unsafe.Add(a, _consts[6]))
	ap = Fn10113(m, ao+6605, h)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(ap)
	m.G0 = b + 2432
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(p)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(r)
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(t)
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(v)
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(x)
	goto l
n:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(A)
	goto o
}
func Fn8441(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var P, b, Q, R, h, n, d, i, S, o, T, U, p, j, V, q int32
	var W, X, r, k, Y, s, Z, aa, t, l, ab, u, ac, ad, v, e int32
	var w, ae, af, g, ag, ah, ai, aj, x, c, ak, al, am, y, z, an int32
	var ao, ap, aq int32
	var f, A, ar, as, at, au, B, av, aw, ax, ay, C, az, aA, aB, aC int64
	var D, aD, aE, aF, aG, E, aH, aI, aJ, F, aK, aL, G, H, aM, aN int64
	var aO, I int64
	var J, K, L, N, O, aP, aQ float64
	P = m.G0
	b = P - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(Q-(b+384)) < 131073 {
		goto b
	}
	Fn8678(m, b+384)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	h = Fn10114(m, l1, 3)
	a = m.M
	n = 2
	Fn9120(m, b+368, n)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	J = *(*float64)(unsafe.Add(a, uint32(b)+368))
	i = d + base.I32_trunc_sat_f64_u(J)
	S = 17219
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(S)
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = 4695297074491555840
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4695296868333125632
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(n)
	o = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[115])))
	if o != 0 {
		goto c
	}
	T = Fn10115(m, 820728)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(T)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = A
	ar = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = at
	Fn9394(m, b+272, b+176, 2526072, b+160)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
d:
	au = *(*int64)(unsafe.Add(a, uint32(b)+376))
	p = 2
	Fn9120(m, b+352, p)
	a = m.M
	K = *(*float64)(unsafe.Add(a, uint32(b)+352))
	j = d + base.I32_trunc_sat_f64_u(K)
	V = 17219
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(V)
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = 4695297074491555840
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4695297486808416256
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[116])))
	if q != 0 {
		goto e
	}
	W = Fn10115(m, 820776)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(W)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	av = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ax
	Fn9394(m, b+272, b+144, 2526144, b+128)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
f:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+360))
	r = 2
	Fn9120(m, b+336, r)
	a = m.M
	L = *(*float64)(unsafe.Add(a, uint32(b)+336))
	k = d + base.I32_trunc_sat_f64_u(L)
	Y = 17219
	*(*uint16)(unsafe.Add(a, uint32(k)+16)) = uint16(Y)
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = 4695297074491555840
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4695297899125276672
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(r)
	s = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[117])))
	if s != 0 {
		goto g
	}
	Z = Fn10115(m, 820824)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(Z)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	az = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aB
	Fn9394(m, b+272, b+112, 2526216, b+96)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
h:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+344))
	t = 2
	Fn9120(m, b+320, t)
	a = m.M
	N = *(*float64)(unsafe.Add(a, uint32(b)+320))
	l = d + base.I32_trunc_sat_f64_u(N)
	ab = 17219
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(ab)
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = 4695297074491555840
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4695297899125276672
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(t)
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[118])))
	if u != 0 {
		goto i
	}
	ac = Fn10115(m, 820856)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(ac)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	aD = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
	Fn9394(m, b+272, b+80, 2526288, b+64)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
j:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+328))
	v = 4
	Fn9120(m, b+304, v)
	a = m.M
	O = *(*float64)(unsafe.Add(a, uint32(b)+304))
	e = d + base.I32_trunc_sat_f64_u(O)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(aC)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(au)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(ay)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(aG)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = K
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = J
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = L
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = N
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(v)
	w = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[119])))
	if w != 0 {
		goto k
	}
	ae = Fn10115(m, 820888)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(ae)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	aH = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aJ
	Fn9394(m, b+272, b+48, 2526360, b+32)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
l:
	g = d + h
	F = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(F)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = O
	if uint32(base.I32_wrap_i64(F)) < 3 {
		goto m
	}
	Fn10056(m, h)
	a = m.M
m:
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[6]))
	ai = Fn10113(m, ah+6660, ag)
	a = m.M
	aj = 6
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(aj)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = base.F64_convert_i32_u(ai)
	Fn10056(m, h)
	a = m.M
	x = 28
	Fn9120(m, b+272, x)
	a = m.M
	aK = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aL
	aP = *(*float64)(unsafe.Add(a, uint32(b)+368))
	c = d + base.I32_trunc_sat_f64_u(aP)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4695300441745915904
	G = 4695300166868008960
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = G
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 4694703544370987008
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 4695300716623822848
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 4694781815854989312
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 4694781884574466048
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 4694782022013419520
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 4694477800889909248
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 4694782159452372992
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -4340410372432116925
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 4694450656696598528
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = 4694451137732935680
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = 4694782228171849728
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = -1010580541
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = 4694782296891326464
	ak = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(ak)
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = 4694782365610803200
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = 4695300854062776320
	al = 17347
	*(*uint16)(unsafe.Add(a, uint32(c)+93)) = uint16(al)
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = 4695301197660160000
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = 4695301472538066944
	am = 67
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(am)
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = 4695301747415973888
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = 4695302091013357568
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = 4695302365891264512
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = 4695302640769171456
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = 4695302984366555136
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = 4695303327963938816
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = 4695303671561322496
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = 4846791580151137091
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = 4695304221317136384
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = 4695304564914520064
	y = 17219
	*(*uint16)(unsafe.Add(a, uint32(c)+232)) = uint16(y)
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = 4695305183389810688
	*(*uint16)(unsafe.Add(a, uint32(c)+234)) = uint16(y)
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = G
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(x)
	z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[120])))
	if z != 0 {
		goto n
	}
	an = Fn10115(m, 821680)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(an)
	H = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	aM = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = aO
	Fn9394(m, b+272, b+16, 2526432, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
o:
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+368))
	I = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*uint8)(unsafe.Add(a, uint32(g)+48)) = uint8(I)
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = aQ
	if uint32(base.I32_wrap_i64(I)) < 3 {
		goto p
	}
	Fn10056(m, h)
	a = m.M
p:
	ap = *(*int32)(unsafe.Add(a, _consts[6]))
	aq = Fn10113(m, ap+6661, h)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(aq)
	m.G0 = b + 2432
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(o)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(q)
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(s)
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(u)
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(w)
	goto l
n:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(z)
	goto o
}
func Fn8488(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var P, b, Q, R, h, n, d, i, S, o, T, U, p, j, V, q int32
	var W, X, r, k, Y, s, Z, aa, t, l, ab, u, ac, ad, v, e int32
	var w, ae, af, g, ag, ah, ai, aj, x, c, ak, y, al, am, z, an int32
	var ao, ap, aq int32
	var f, A, ar, as, at, au, B, av, aw, ax, ay, C, az, aA, aB, aC int64
	var D, aD, aE, aF, aG, E, aH, aI, aJ, F, aK, aL, G, H, aM, aN int64
	var aO, I int64
	var J, K, L, N, O, aP, aQ float64
	P = m.G0
	b = P - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(Q-(b+384)) < 131073 {
		goto b
	}
	Fn8678(m, b+384)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	h = Fn10114(m, l1, 3)
	a = m.M
	n = 2
	Fn9120(m, b+368, n)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	J = *(*float64)(unsafe.Add(a, uint32(b)+368))
	i = d + base.I32_trunc_sat_f64_u(J)
	S = 17219
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(S)
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = 4695065696013385728
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4695065489854955520
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(n)
	o = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[121])))
	if o != 0 {
		goto c
	}
	T = Fn10115(m, 793792)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(T)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = A
	ar = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = at
	Fn9394(m, b+272, b+176, 2518080, b+160)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
d:
	au = *(*int64)(unsafe.Add(a, uint32(b)+376))
	p = 2
	Fn9120(m, b+352, p)
	a = m.M
	K = *(*float64)(unsafe.Add(a, uint32(b)+352))
	j = d + base.I32_trunc_sat_f64_u(K)
	V = 17219
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(V)
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = 4695065696013385728
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4695066108330246144
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[122])))
	if q != 0 {
		goto e
	}
	W = Fn10115(m, 793832)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(W)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	av = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ax
	Fn9394(m, b+272, b+144, 2518152, b+128)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
f:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+360))
	r = 2
	Fn9120(m, b+336, r)
	a = m.M
	L = *(*float64)(unsafe.Add(a, uint32(b)+336))
	k = d + base.I32_trunc_sat_f64_u(L)
	Y = 17219
	*(*uint16)(unsafe.Add(a, uint32(k)+16)) = uint16(Y)
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = 4695065696013385728
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4695066451927629824
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(r)
	s = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[123])))
	if s != 0 {
		goto g
	}
	Z = Fn10115(m, 793880)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(Z)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	az = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aB
	Fn9394(m, b+272, b+112, 2518224, b+96)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
h:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+344))
	t = 2
	Fn9120(m, b+320, t)
	a = m.M
	N = *(*float64)(unsafe.Add(a, uint32(b)+320))
	l = d + base.I32_trunc_sat_f64_u(N)
	ab = 17219
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(ab)
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = 4695065696013385728
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4695066451927629824
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(t)
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[124])))
	if u != 0 {
		goto i
	}
	ac = Fn10115(m, 793912)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(ac)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	aD = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
	Fn9394(m, b+272, b+80, 2518296, b+64)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
j:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+328))
	v = 4
	Fn9120(m, b+304, v)
	a = m.M
	O = *(*float64)(unsafe.Add(a, uint32(b)+304))
	e = d + base.I32_trunc_sat_f64_u(O)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(aC)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(au)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(ay)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(aG)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = K
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = J
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = L
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = N
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(v)
	w = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[125])))
	if w != 0 {
		goto k
	}
	ae = Fn10115(m, 793944)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(ae)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	aH = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aJ
	Fn9394(m, b+272, b+48, 2518368, b+32)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
l:
	g = d + h
	F = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(F)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = O
	if uint32(base.I32_wrap_i64(F)) < 3 {
		goto m
	}
	Fn10056(m, h)
	a = m.M
m:
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[6]))
	ai = Fn10113(m, ah+6580, ag)
	a = m.M
	aj = 6
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(aj)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = base.F64_convert_i32_u(ai)
	Fn10056(m, h)
	a = m.M
	x = 28
	Fn9120(m, b+272, x)
	a = m.M
	aK = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aL
	aP = *(*float64)(unsafe.Add(a, uint32(b)+368))
	c = d + base.I32_trunc_sat_f64_u(aP)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4695068925828792320
	G = 4695068650950885376
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = G
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 4694703544370987008
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 4695069269426176000
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 4694781815854989312
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 4694781884574466048
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 4694782022013419520
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 4694477800889909248
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 4694782159452372992
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -4340410372432116925
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 4694450656696598528
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = 4694451137732935680
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = 4694782228171849728
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = -1010580541
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = 4694782296891326464
	ak = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(ak)
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = 4694782365610803200
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = 4695069544304082944
	y = 17347
	*(*uint16)(unsafe.Add(a, uint32(c)+93)) = uint16(y)
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = 4695070025340420096
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = 4695070368937803776
	al = 67
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(al)
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = 4695070575096233984
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = 4695070781254664192
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = 4695071056132571136
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = 4695071331010478080
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = 4695071674607861760
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = 4695072018205245440
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = 4695072430522105856
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = 4846791580151137091
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = 4695072911558443008
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = 4695073186436349952
	am = 17219
	*(*uint16)(unsafe.Add(a, uint32(c)+232)) = uint16(am)
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = 4694548032195133440
	*(*uint16)(unsafe.Add(a, uint32(c)+234)) = uint16(y)
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = G
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(x)
	z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[126])))
	if z != 0 {
		goto n
	}
	an = Fn10115(m, 794672)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(an)
	H = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	aM = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = aO
	Fn9394(m, b+272, b+16, 2518440, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
o:
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+368))
	I = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*uint8)(unsafe.Add(a, uint32(g)+48)) = uint8(I)
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = aQ
	if uint32(base.I32_wrap_i64(I)) < 3 {
		goto p
	}
	Fn10056(m, h)
	a = m.M
p:
	ap = *(*int32)(unsafe.Add(a, _consts[6]))
	aq = Fn10113(m, ap+6581, h)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(aq)
	m.G0 = b + 2432
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(o)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(q)
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(s)
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(u)
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(w)
	goto l
n:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(z)
	goto o
}
func Fn8534(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var R, b, S, T, h, o, d, i, U, p, V, W, q, j, X, r int32
	var Y, Z, s, k, aa, t, ab, ac, u, l, ad, v, ae, af, w, e int32
	var x, ag, ah, g, ai, aj, ak, al, y, c, z, n, A, am, an, ao int32
	var ap int32
	var f, B, aq, ar, as, at, C, au, av, aw, ax, D, ay, az, aA, aB int64
	var E, aC, aD, aE, aF, F, aG, aH, aI, G, aJ, aK, H, I, J, aL int64
	var aM, aN, K int64
	var L, N, O, P, Q, aO, aP float64
	R = m.G0
	b = R - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(S-(b+384)) < 131073 {
		goto b
	}
	Fn8678(m, b+384)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	h = Fn10114(m, l1, 3)
	a = m.M
	o = 2
	Fn9120(m, b+368, o)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	L = *(*float64)(unsafe.Add(a, uint32(b)+368))
	i = d + base.I32_trunc_sat_f64_u(L)
	U = 17347
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(U)
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = 4694797827493068800
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4694797690054115328
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[127])))
	if p != 0 {
		goto c
	}
	V = Fn10115(m, 762616)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(V)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	aq = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	Fn9394(m, b+272, b+176, 2508648, b+160)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
d:
	at = *(*int64)(unsafe.Add(a, uint32(b)+376))
	q = 2
	Fn9120(m, b+352, q)
	a = m.M
	N = *(*float64)(unsafe.Add(a, uint32(b)+352))
	j = d + base.I32_trunc_sat_f64_u(N)
	X = 17347
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(X)
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = 4694797827493068800
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4694798308529405952
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(q)
	r = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[128])))
	if r != 0 {
		goto e
	}
	Y = Fn10115(m, 762656)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(Y)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	au = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aw
	Fn9394(m, b+272, b+144, 2508720, b+128)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
f:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+360))
	s = 2
	Fn9120(m, b+336, s)
	a = m.M
	O = *(*float64)(unsafe.Add(a, uint32(b)+336))
	k = d + base.I32_trunc_sat_f64_u(O)
	aa = 17347
	*(*uint16)(unsafe.Add(a, uint32(k)+16)) = uint16(aa)
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = 4694797827493068800
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4693781741310050304
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(s)
	t = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[129])))
	if t != 0 {
		goto g
	}
	ab = Fn10115(m, 762688)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(ab)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	ay = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aA
	Fn9394(m, b+272, b+112, 2508792, b+96)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
h:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+344))
	u = 2
	Fn9120(m, b+320, u)
	a = m.M
	P = *(*float64)(unsafe.Add(a, uint32(b)+320))
	l = d + base.I32_trunc_sat_f64_u(P)
	ad = 17347
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(ad)
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = 4694797827493068800
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4693781741310050304
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(u)
	v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[130])))
	if v != 0 {
		goto i
	}
	ae = Fn10115(m, 762720)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(ae)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	aC = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	Fn9394(m, b+272, b+80, 2508864, b+64)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
j:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+328))
	w = 4
	Fn9120(m, b+304, w)
	a = m.M
	Q = *(*float64)(unsafe.Add(a, uint32(b)+304))
	e = d + base.I32_trunc_sat_f64_u(Q)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(aB)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(at)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(ax)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(aF)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = N
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = L
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = O
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = P
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(w)
	x = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[131])))
	if x != 0 {
		goto k
	}
	ag = Fn10115(m, 762752)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(ag)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	aG = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aI
	Fn9394(m, b+272, b+48, 2508936, b+32)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
l:
	g = d + h
	G = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(G)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = Q
	if uint32(base.I32_wrap_i64(G)) < 3 {
		goto m
	}
	Fn10056(m, h)
	a = m.M
m:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[6]))
	ak = Fn10113(m, aj+6477, ai)
	a = m.M
	al = 6
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(al)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = base.F64_convert_i32_u(ak)
	Fn10056(m, h)
	a = m.M
	y = 28
	Fn9120(m, b+272, y)
	a = m.M
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aK
	aO = *(*float64)(unsafe.Add(a, uint32(b)+368))
	c = d + base.I32_trunc_sat_f64_u(aO)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4694799614199463936
	H = 4676459347931299840
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = H
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 4694703544370987008
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 4694453680353574912
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 4694781815854989312
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 4694781884574466048
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 4694782022013419520
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 4694477800889909248
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 4694782159452372992
	I = -4340410370284600381
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = I
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 4694450656696598528
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = 4694451137732935680
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = 4694782228171849728
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = -1010580541
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = 4694782296891326464
	z = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(z)
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = 4694782365610803200
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = 4694799820357894144
	n = 50115
	*(*uint16)(unsafe.Add(a, uint32(c)+93)) = uint16(n)
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = 4694799957796847616
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = 4694800095235801088
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(z)
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = 4694800232674754560
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = 4694800370113708032
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = 4694800507552661504
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = 4694800644991614976
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = 4694800782430568448
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = 4694800919869521920
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = 4694801194747428864
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = I
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = 4694801469625335808
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = 4694801607064289280
	*(*uint16)(unsafe.Add(a, uint32(c)+232)) = uint16(n)
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = 4694548032195133440
	*(*uint16)(unsafe.Add(a, uint32(c)+234)) = uint16(n)
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = H
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(y)
	A = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[132])))
	if A != 0 {
		goto n
	}
	am = Fn10115(m, 763048)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(am)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	aL = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = aN
	Fn9394(m, b+272, b+16, 2509008, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
o:
	aP = *(*float64)(unsafe.Add(a, uint32(b)+368))
	K = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*uint8)(unsafe.Add(a, uint32(g)+48)) = uint8(K)
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = aP
	if uint32(base.I32_wrap_i64(K)) < 3 {
		goto p
	}
	Fn10056(m, h)
	a = m.M
p:
	ao = *(*int32)(unsafe.Add(a, _consts[6]))
	ap = Fn10113(m, ao+6478, h)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(ap)
	m.G0 = b + 2432
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(p)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(r)
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(t)
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(v)
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(x)
	goto l
n:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(A)
	goto o
}
func Fn8585(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, b, R, S, h, n, d, i, T, o, U, V, p, j, W, q int32
	var X, Y, r, k, Z, s, aa, ab, t, l, ac, u, ad, ae, v, e int32
	var w, af, ag, g, ah, ai, aj, ak, x, c, y, z, al, A, am, an int32
	var ao, ap int32
	var f, B, aq, ar, as, at, C, au, av, aw, ax, D, ay, az, aA, aB int64
	var E, aC, aD, aE, aF, F, aG, aH, aI, G, aJ, aK, H, I, aL, aM int64
	var aN, J int64
	var K, L, N, O, P, aO, aP float64
	Q = m.G0
	b = Q - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(R-(b+384)) < 131073 {
		goto b
	}
	Fn8678(m, b+384)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	h = Fn10114(m, l1, 3)
	a = m.M
	n = 2
	Fn9120(m, b+368, n)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	K = *(*float64)(unsafe.Add(a, uint32(b)+368))
	i = d + base.I32_trunc_sat_f64_u(K)
	T = 50115
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(T)
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = 4695253575062781952
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4695253437623828480
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(n)
	o = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[133])))
	if o != 0 {
		goto c
	}
	U = Fn10115(m, 815664)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(U)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	aq = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	Fn9394(m, b+272, b+176, 2524776, b+160)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
d:
	at = *(*int64)(unsafe.Add(a, uint32(b)+376))
	p = 2
	Fn9120(m, b+352, p)
	a = m.M
	L = *(*float64)(unsafe.Add(a, uint32(b)+352))
	j = d + base.I32_trunc_sat_f64_u(L)
	W = 50115
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(W)
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = 4695253575062781952
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4695253987379642368
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[134])))
	if q != 0 {
		goto e
	}
	X = Fn10115(m, 815712)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(X)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	au = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aw
	Fn9394(m, b+272, b+144, 2524848, b+128)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
f:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+360))
	r = 2
	Fn9120(m, b+336, r)
	a = m.M
	N = *(*float64)(unsafe.Add(a, uint32(b)+336))
	k = d + base.I32_trunc_sat_f64_u(N)
	Z = 50115
	*(*uint16)(unsafe.Add(a, uint32(k)+16)) = uint16(Z)
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = 4695253575062781952
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4695254399696502784
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(r)
	s = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[135])))
	if s != 0 {
		goto g
	}
	aa = Fn10115(m, 815760)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(aa)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	ay = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aA
	Fn9394(m, b+272, b+112, 2524920, b+96)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
h:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+344))
	t = 2
	Fn9120(m, b+320, t)
	a = m.M
	O = *(*float64)(unsafe.Add(a, uint32(b)+320))
	l = d + base.I32_trunc_sat_f64_u(O)
	ac = 50115
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(ac)
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = 4695253575062781952
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4695254399696502784
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(t)
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[136])))
	if u != 0 {
		goto i
	}
	ad = Fn10115(m, 815792)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(ad)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	aC = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	Fn9394(m, b+272, b+80, 2524992, b+64)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
j:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+328))
	v = 4
	Fn9120(m, b+304, v)
	a = m.M
	P = *(*float64)(unsafe.Add(a, uint32(b)+304))
	e = d + base.I32_trunc_sat_f64_u(P)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(aB)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(at)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(ax)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(aF)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = L
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = K
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = N
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = O
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(v)
	w = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[137])))
	if w != 0 {
		goto k
	}
	af = Fn10115(m, 815824)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(af)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	aG = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aI
	Fn9394(m, b+272, b+48, 2525064, b+32)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
l:
	g = d + h
	G = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(G)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = P
	if uint32(base.I32_wrap_i64(G)) < 3 {
		goto m
	}
	Fn10056(m, h)
	a = m.M
m:
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[6]))
	aj = Fn10113(m, ai+6645, ah)
	a = m.M
	ak = 6
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(ak)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = base.F64_convert_i32_u(aj)
	Fn10056(m, h)
	a = m.M
	x = 28
	Fn9120(m, b+272, x)
	a = m.M
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aK
	aO = *(*float64)(unsafe.Add(a, uint32(b)+368))
	c = d + base.I32_trunc_sat_f64_u(aO)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4695255911524990976
	H = 4695255842805514240
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = H
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 4694703544370987008
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 4694453680353574912
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 4694781815854989312
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 4694781884574466048
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 4694782022013419520
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 4694477800889909248
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 4694782159452372992
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -4340410370284633149
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 4694450656696598528
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = 4694451137732935680
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = 4694782228171849728
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = -1010580541
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = 4694782296891326464
	y = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(y)
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = 4694782365610803200
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = 4695256255122374656
	z = 17347
	*(*uint16)(unsafe.Add(a, uint32(c)+93)) = uint16(z)
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = 4695155924686340096
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = 4695256598719758336
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(y)
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = 4695256804878188544
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = 4695256942317142016
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = 4695257079756095488
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = 4695257217195048960
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = 4695257354634002432
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = 4695257492072955904
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = 4695257698231386112
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = -4340410370284600509
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = 4695257973109293056
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = 4695258110548246528
	*(*uint16)(unsafe.Add(a, uint32(c)+232)) = uint16(z)
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = 4694548032195133440
	al = 50115
	*(*uint16)(unsafe.Add(a, uint32(c)+234)) = uint16(al)
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = H
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(x)
	A = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[138])))
	if A != 0 {
		goto n
	}
	am = Fn10115(m, 816208)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(am)
	I = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	aL = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = aN
	Fn9394(m, b+272, b+16, 2525136, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
o:
	aP = *(*float64)(unsafe.Add(a, uint32(b)+368))
	J = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*uint8)(unsafe.Add(a, uint32(g)+48)) = uint8(J)
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = aP
	if uint32(base.I32_wrap_i64(J)) < 3 {
		goto p
	}
	Fn10056(m, h)
	a = m.M
p:
	ao = *(*int32)(unsafe.Add(a, _consts[6]))
	ap = Fn10113(m, ao+6646, h)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(ap)
	m.G0 = b + 2432
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(o)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(q)
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(s)
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(u)
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(w)
	goto l
n:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(A)
	goto o
}
func Fn8632(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, b, R, S, h, o, d, i, T, p, U, V, q, j, W, r int32
	var X, Y, s, k, Z, t, aa, ab, u, l, ac, v, ad, ae, w, e int32
	var x, af, ag, g, ah, ai, aj, ak, y, c, z, n, A, al, am, an int32
	var ao int32
	var f, B, ap, aq, ar, as, C, at, au, av, aw, D, ax, ay, az, aA int64
	var E, aB, aC, aD, aE, F, aF, aG, aH, G, aI, aJ, H, I, aK, aL int64
	var aM, J int64
	var K, L, N, O, P, aN, aO float64
	Q = m.G0
	b = Q - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(R-(b+384)) < 131073 {
		goto b
	}
	Fn8678(m, b+384)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	h = Fn10114(m, l1, 3)
	a = m.M
	o = 2
	Fn9120(m, b+368, o)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	K = *(*float64)(unsafe.Add(a, uint32(b)+368))
	i = d + base.I32_trunc_sat_f64_u(K)
	T = 50115
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(T)
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = 4695222788737204224
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4694906679144218624
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[139])))
	if p != 0 {
		goto c
	}
	U = Fn10115(m, 812072)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(U)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	ap = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ar
	Fn9394(m, b+272, b+176, 2523624, b+160)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
d:
	as = *(*int64)(unsafe.Add(a, uint32(b)+376))
	q = 2
	Fn9120(m, b+352, q)
	a = m.M
	L = *(*float64)(unsafe.Add(a, uint32(b)+352))
	j = d + base.I32_trunc_sat_f64_u(L)
	W = 50115
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(W)
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = 4695222788737204224
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4694832187231436800
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(q)
	r = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[140])))
	if r != 0 {
		goto e
	}
	X = Fn10115(m, 812104)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(X)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	at = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = av
	Fn9394(m, b+272, b+144, 2523696, b+128)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
f:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+360))
	s = 2
	Fn9120(m, b+336, s)
	a = m.M
	N = *(*float64)(unsafe.Add(a, uint32(b)+336))
	k = d + base.I32_trunc_sat_f64_u(N)
	Z = 50115
	*(*uint16)(unsafe.Add(a, uint32(k)+16)) = uint16(Z)
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = 4695222788737204224
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4695223407212494848
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(s)
	t = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[141])))
	if t != 0 {
		goto g
	}
	aa = Fn10115(m, 812152)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(aa)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	ax = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = az
	Fn9394(m, b+272, b+112, 2523768, b+96)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
h:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+344))
	u = 2
	Fn9120(m, b+320, u)
	a = m.M
	O = *(*float64)(unsafe.Add(a, uint32(b)+320))
	l = d + base.I32_trunc_sat_f64_u(O)
	ac = 50115
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(ac)
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = 4695222788737204224
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4695223407212494848
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(u)
	v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[142])))
	if v != 0 {
		goto i
	}
	ad = Fn10115(m, 812184)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(ad)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	aB = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aD
	Fn9394(m, b+272, b+80, 2523840, b+64)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
j:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+328))
	w = 4
	Fn9120(m, b+304, w)
	a = m.M
	P = *(*float64)(unsafe.Add(a, uint32(b)+304))
	e = d + base.I32_trunc_sat_f64_u(P)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(aA)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(as)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(aw)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(aE)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = L
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = K
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = N
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = O
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(w)
	x = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[143])))
	if x != 0 {
		goto k
	}
	af = Fn10115(m, 812216)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(af)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	aF = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aH
	Fn9394(m, b+272, b+48, 2523912, b+32)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
l:
	g = d + h
	G = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(G)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = P
	if uint32(base.I32_wrap_i64(G)) < 3 {
		goto m
	}
	Fn10056(m, h)
	a = m.M
m:
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[6]))
	aj = Fn10113(m, ai+6634, ah)
	a = m.M
	ak = 6
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(ak)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = base.F64_convert_i32_u(aj)
	Fn10056(m, h)
	a = m.M
	y = 28
	Fn9120(m, b+272, y)
	a = m.M
	aI = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aJ
	aN = *(*float64)(unsafe.Add(a, uint32(b)+368))
	c = d + base.I32_trunc_sat_f64_u(aN)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4695224644163076096
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4695224506724122624
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 4694703544370987008
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 4694453680353574912
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 4694781815854989312
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 4694781884574466048
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 4694782022013419520
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 4694477800889909248
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 4694782159452372992
	H = -4340410370284600381
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = H
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 4694450656696598528
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = 4694451137732935680
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = 4694782228171849728
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = -1010580541
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = 4694782296891326464
	z = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(z)
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = 4694782365610803200
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = 4695224850321506304
	n = 50115
	*(*uint16)(unsafe.Add(a, uint32(c)+93)) = uint16(n)
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = 4694834111376785408
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = 4694834248815738880
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(z)
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = 4695225056479936512
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = 4695225193918889984
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = 4695225400077320192
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = 4695225606235750400
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = 4695225812394180608
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = 4695226018552610816
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = 4695226293430517760
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = H
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = 4695226568308424704
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = 4694835829363703808
	*(*uint16)(unsafe.Add(a, uint32(c)+232)) = uint16(n)
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = 4694548032195133440
	*(*uint16)(unsafe.Add(a, uint32(c)+234)) = uint16(n)
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = 4694833561620971520
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(y)
	A = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[144])))
	if A != 0 {
		goto n
	}
	al = Fn10115(m, 812520)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(al)
	I = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	aK = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = aM
	Fn9394(m, b+272, b+16, 2523984, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
o:
	aO = *(*float64)(unsafe.Add(a, uint32(b)+368))
	J = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*uint8)(unsafe.Add(a, uint32(g)+48)) = uint8(J)
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = aO
	if uint32(base.I32_wrap_i64(J)) < 3 {
		goto p
	}
	Fn10056(m, h)
	a = m.M
p:
	an = *(*int32)(unsafe.Add(a, _consts[6]))
	ao = Fn10113(m, an+6635, h)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(ao)
	m.G0 = b + 2432
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(p)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(r)
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(t)
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(v)
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(x)
	goto l
n:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(A)
	goto o
}
