package p255

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p254"
	"unsafe"
)

func Fn922(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, b, O, P, h, d, i, Q, R, o, S, T, j, U, V, p int32
	var W, X, k, Y, Z, q, aa, ab, l, ac, ad, r, ae, af, s, e int32
	var t, ag, ah, g, ai, aj, ak, al, u, c, v, n, w, am, an, ao int32
	var ap int32
	var f, x, aq, ar, as, at, y, au, av, aw, ax, z, ay, az, aA, aB int64
	var A, aC, aD, aE, aF, B, aG, aH, aI, C, aJ, aK, D, E, F, aL int64
	var aM, aN, G int64
	var H, I, J, K, L, aO, aP float64
	N = m.G0
	b = N - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(O-(b+384)) < 131073 {
		goto b
	}
	Fn8678(m, b+384)
	a = m.M
	P = m.ExcPending
	if P != 0 {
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
	Fn9120(m, b+368, 2)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	H = *(*float64)(unsafe.Add(a, uint32(b)+368))
	i = d + base.I32_trunc_sat_f64_u(H)
	Q = 195
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(Q)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4695153794382561280
	R = 1
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(R)
	o = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[1])))
	if o != 0 {
		goto c
	}
	S = Fn10115(m, 804048)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(S)
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = x
	aq = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	Fn9394(m, b+272, b+176, 2521464, b+160)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
d:
	at = *(*int64)(unsafe.Add(a, uint32(b)+376))
	Fn9120(m, b+352, 2)
	a = m.M
	I = *(*float64)(unsafe.Add(a, uint32(b)+352))
	j = d + base.I32_trunc_sat_f64_u(I)
	U = 195
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(U)
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4694832187231436800
	V = 1
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(V)
	p = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[2])))
	if p != 0 {
		goto e
	}
	W = Fn10115(m, 804072)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(W)
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	au = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aw
	Fn9394(m, b+272, b+144, 2521536, b+128)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
f:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+360))
	Fn9120(m, b+336, 2)
	a = m.M
	J = *(*float64)(unsafe.Add(a, uint32(b)+336))
	k = d + base.I32_trunc_sat_f64_u(J)
	Y = 195
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(Y)
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4695154344138375168
	Z = 1
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(Z)
	q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[3])))
	if q != 0 {
		goto g
	}
	aa = Fn10115(m, 804112)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(aa)
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	ay = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aA
	Fn9394(m, b+272, b+112, 2521608, b+96)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
h:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+344))
	Fn9120(m, b+320, 2)
	a = m.M
	K = *(*float64)(unsafe.Add(a, uint32(b)+320))
	l = d + base.I32_trunc_sat_f64_u(K)
	ac = 195
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(ac)
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4695154344138375168
	ad = 1
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(ad)
	r = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[4])))
	if r != 0 {
		goto i
	}
	ae = Fn10115(m, 804136)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(ae)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	aC = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	Fn9394(m, b+272, b+80, 2521680, b+64)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
j:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+328))
	s = 4
	Fn9120(m, b+304, s)
	a = m.M
	L = *(*float64)(unsafe.Add(a, uint32(b)+304))
	e = d + base.I32_trunc_sat_f64_u(L)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(aB)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(at)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(ax)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(aF)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = I
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = H
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = J
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = K
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(s)
	t = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[5])))
	if t != 0 {
		goto k
	}
	ag = Fn10115(m, 804160)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(ag)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	aG = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aI
	Fn9394(m, b+272, b+48, 2521752, b+32)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
l:
	g = d + h
	C = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(C)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = L
	if uint32(base.I32_wrap_i64(C)) < 3 {
		goto m
	}
	Fn10056(m, h)
	a = m.M
m:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[6]))
	ak = Fn10113(m, aj+6609, ai)
	a = m.M
	al = 6
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(al)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = base.F64_convert_i32_u(ak)
	Fn10056(m, h)
	a = m.M
	u = 28
	Fn9120(m, b+272, u)
	a = m.M
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aK
	aO = *(*float64)(unsafe.Add(a, uint32(b)+368))
	c = d + base.I32_trunc_sat_f64_u(aO)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4695155581088956416
	D = 4695155443650002944
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = D
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 4694703544370987008
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 4694453680353574912
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 4694781815854989312
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 4694781884574466048
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 4694782022013419520
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 4694477800889909248
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 4694782159452372992
	E = -4340410370284600381
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 4694450656696598528
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = 4694451137732935680
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = 4694782228171849728
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = -1010580541
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = 4694782296891326464
	v = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(v)
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = 4694782365610803200
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = 4695155718527909888
	n = 50115
	*(*uint16)(unsafe.Add(a, uint32(c)+93)) = uint16(n)
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = 4695155924686340096
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = 4695156062125293568
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(v)
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = 4695156199564247040
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = 4695156337003200512
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = 4695156474442153984
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = 4695156611881107456
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = 4695156749320060928
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = 4695156886759014400
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = 4695157161636921344
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = E
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = 4694801469625335808
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = 4694865997213990912
	*(*uint16)(unsafe.Add(a, uint32(c)+232)) = uint16(n)
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = 4694548032195133440
	*(*uint16)(unsafe.Add(a, uint32(c)+234)) = uint16(n)
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = D
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(u)
	w = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[7])))
	if w != 0 {
		goto n
	}
	am = Fn10115(m, 804456)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(am)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	aL = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = aN
	Fn9394(m, b+272, b+16, 2521824, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
o:
	aP = *(*float64)(unsafe.Add(a, uint32(b)+368))
	G = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*uint8)(unsafe.Add(a, uint32(g)+48)) = uint8(G)
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = aP
	if uint32(base.I32_wrap_i64(G)) < 3 {
		goto p
	}
	Fn10056(m, h)
	a = m.M
p:
	ao = *(*int32)(unsafe.Add(a, _consts[6]))
	ap = Fn10113(m, ao+6610, h)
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
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(p)
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(q)
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(r)
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(t)
	goto l
n:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(w)
	goto o
}
func Fn940(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var Z, b, aa, ab, r, c, f, ac, g, l, ad, s, t, u, ae, af int32
	var ag, ah, v, w, x, y, h, ai, i, n, aj, z, A, B, ak, al int32
	var C, j, am, k, o, an, D, E, F, ao, ap, aq, ar, G, as, at int32
	var au, av int32
	var d, aw, ax, ay, az, H, I, aA, aB, J, K, L, aC, aD, aE, aF int64
	var aG, aH, aI, aJ, N, O, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int64
	var aU, aV, aW, aX, aY, aZ, P, Q, a0, a1, a2, a3, a4, a5, a6, a7 int64
	var a8, a9, ba, bb, R, bc, bd, be, S, T, bf, bg, bh, bi, bj, bk int64
	var bl, bm, bn, bo, bp, bq, br, bs, U int64
	var bt, bu, bv, e, V, p, W, X, q, Y, bw, bx, by, bz, bA float64
	Z = m.G0
	b = Z - 2688
	m.G0 = b
	if 33030144 <= uint32(b+640) {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(aa-(b+640)) < 131073 {
		goto b
	}
	Fn8678(m, b+640)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
	r = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bt = *(*float64)(unsafe.Add(a, uint32(l2)))
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aw == 7 {
		goto g
	}
	f = r
h:
	if f == 0 {
		g = r
		goto i
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = ac
i:
	if g == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[9])))
	if int32(uint32(l)>>16) != g {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	s = c + ad
	t = l & 65535
	u = t << 3
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ax
	bu = *(*float64)(unsafe.Add(a, uint32(s+u+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = bu
j:
	H = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = H
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aB
	Fn9881(m, b+624, b+464, b+448)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if base.I32_wrap_i64(J) != 4 {
		goto k
	}
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = K
	L = 4656722014701092864
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = L
	aC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = K
	Fn9070(m, b+608, 6, b+416, b+400)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	bv = *(*float64)(unsafe.Add(a, uint32(b)+608))
	q = bv
l:
	Y = float64(0)
	if base.F64_gt(q, Y)|base.F64_lt(q, Y) != 1 {
		goto m
	}
	y = 0
	bw = *(*float64)(unsafe.Add(a, uint32(l2)))
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aG == 7 {
		goto n
	}
	h = y
o:
	if h == 0 {
		i = y
		goto p
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = ai
p:
	if i == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[10])))
	if int32(uint32(n)>>16) != i {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	z = c + aj
	A = n & 65535
	B = A << 3
	aH = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aH
	bx = *(*float64)(unsafe.Add(a, uint32(z+B+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = bx
q:
	N = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = O
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	aM = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aK
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aT
	Fn9924(m, b+544, b+368, b+352, b+336, b+320, b+304, b+288)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aV
	C = 0
	by = *(*float64)(unsafe.Add(a, uint32(l2)))
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aW == 7 {
		goto r
	}
	j = C
s:
	if j == 0 {
		k = C
		goto t
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = am
t:
	if k == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[11])))
	if int32(uint32(o)>>16) != k {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	D = c + an
	E = o & 65535
	F = E << 3
	aX = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aX
	bz = *(*float64)(unsafe.Add(a, uint32(D+F+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = bz
f:
	P = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Q
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a0
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a5
	Fn9876(m, b+544, b+256, b+240, b+224, b+208)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a7
	Fn10157(m, b+592, b+192, 262064, 2987952)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bb
	Fn9887(m, b+544, b+176, b+160)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
u:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
	m.G0 = b + 2688
	return
a:
	return
g:
	f = base.I32_trunc_sat_f64_u(bt)
	goto h
c:
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = az
	Fn9162(m, b+544, b+480, 261408, 2987736)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto j
k:
	if J == 1 {
		v = l4
		goto v
	}
	aE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aF
	Fn9067(m, b+544, b+432)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	v = b + 544
v:
	e = *(*float64)(unsafe.Add(a, uint32(v)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto w
	}
	x = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
x:
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 1
	X = base.F64_convert_i32_u(x & 2048)
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = X
	q = X
	goto l
w:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		w = 0
		goto y
	}
	V = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), V)), e)
	if base.F64_lt(p, float64(0)) != 0 {
		goto z
	}
	W = p
A:
	w = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(W))
y:
	x = w
	goto x
z:
	W = base.F64_add(p, V)
	goto A
m:
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(l1)
	G = c + l1
	R = int64(*(*uint8)(unsafe.Add(a, uint32(G)+544)))
	bA = *(*float64)(unsafe.Add(a, uint32(G)+536))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = R
	bc = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bc
	Fn10157(m, b+576, b+144, 376, 2988024)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = be
	Fn8763(m, b+512, b+128)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = S
	T = 4688234017953153024
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = S
	bf = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bi
	Fn9218(m, b+560, b+112, b+96, b+80)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bs
	Fn9933(m, b+544, b+64, b+48, b+32, b+16, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto u
n:
	h = base.I32_trunc_sat_f64_u(bw)
	goto o
d:
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aJ
	Fn9162(m, b+544, b+384, 261776, 2987808)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto q
r:
	j = base.I32_trunc_sat_f64_u(by)
	goto s
e:
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aZ
	Fn9162(m, b+544, b+272, 261808, 2987880)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn1316(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var G, b, H, I, J, K, L, N, h, O, P, Q, R, S, T, U int32
	var V, p, q, c, r, i, W, X, Y, s, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj int32
	var g, ak, al, t, u, am, an, ao, ap, aq, ar, d, as, at, au, j int64
	var av, aw, ax, ay, az, aA, e, aB, k, v, aC, aD, l, aE, aF, aG int64
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, w, aU, aV int64
	var x, y, aW, aX, aY, aZ, z, a0, A, a1, a2, B, C, a3, a4, a5 int64
	var a6, a7, a8, a9, ba, D, E, bb, bc int64
	var bd, f, be, bf, n, bg, bh, F, bi, o, bj, bk, bl float64
	_ = S
	G = m.G0
	b = G - 2624
	m.G0 = b
	if 33030144 <= uint32(b+544) {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(H-(b+544)) < 131073 {
		goto g
	}
	Fn8678(m, b+544)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
g:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = g
	J = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if J != 0 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l4))) = 0
n:
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = al
	Fn10157(m, b+2608, b+368, 268408, 5509608)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+2616))
	if L != 2 {
		goto h
	}
	bd = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	if base.I32_trunc_sat_f64_u(bd) != 1 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if N == 0 {
		goto o
	}
	t = 2
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = t
	u = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = an
	Fn10004(m, l0, b+16, b)
	a = m.M
b:
	m.G0 = b + 2624
	return
a:
	return
h:
	ao = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ap
	h = *(*int32)(unsafe.Add(a, _consts[0]))
p:
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ar
	d = *(*int64)(unsafe.Add(a, uint32(b)+536))
	f = *(*float64)(unsafe.Add(a, uint32(b)+528))
	Fn10157(m, b+512, b+352, 710344, 5509680)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if P != 72 {
		goto q
	}
	be = *(*float64)(unsafe.Add(a, uint32(b)+512))
	Q = *(*int32)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(be))))
	n = base.F64_convert_i32_u(Q)
	j = 1
r:
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = d
	S = base.B2i32(d != 1)
	if d != 1 {
		goto i
	}
	if j != 1 {
		goto i
	}
	if base.F64_lt(f, n) != 0 {
		goto j
	}
s:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aj == 0 {
		goto t
	}
	D = 2
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = D
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = D
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bc
	Fn10004(m, l0, b+288, b+272)
	a = m.M
	goto b
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
q:
	as = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = at
	Fn9872(m, b+2608, b+336)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	bf = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	n = bf
	j = au
	goto r
j:
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aA
	Fn10157(m, b+496, b+256, 710344, 5509752)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if p != 72 {
		goto u
	}
	if d != 1 {
		goto d
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto k
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto k
	}
	c = base.I32_trunc_sat_f64_u(f)
v:
	if 2147483646 < uint32(c) {
		goto l
	}
	if base.F64_ne(f, base.F64_convert_i32_u(c)) != 0 {
		goto l
	}
	bg = *(*float64)(unsafe.Add(a, uint32(b)+496))
	r = base.I32_trunc_sat_f64_u(bg)
	i = h + r
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(W) <= uint32(c) {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(X) <= uint32(c) {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e = *(*int64)(unsafe.Add(a, uint32(h+Y+c<<3)))
	if e == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(e) {
		goto w
	}
	o = base.F64_reinterpret_i64(e)
	l = 1
m:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = o
e:
	w = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if w == 0 {
		goto f
	}
	if w != 7 {
		goto x
	}
	bj = *(*float64)(unsafe.Add(a, uint32(b)+480))
	if base.I32_trunc_sat_f64_u(bj) == 0 {
		goto f
	}
x:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aV
	Fn10157(m, b+2608, b+128, 123656, 5509824)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+2616))
	if ae != 2 {
		goto f
	}
	bk = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	if base.I32_trunc_sat_f64_u(bk) == 1 {
		goto y
	}
f:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if af == 0 {
		goto z
	}
	x = 2
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = x
	y = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aX
	Fn10004(m, l0, b+48, b+32)
	a = m.M
	goto b
i:
	av = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ay
	T = Fn10149(m, b+320, b+304)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != -1 {
		goto s
	}
	goto j
d:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aR
	Fn9878(m, b+2608, b+208, b+192)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aT
	goto e
u:
	if p&-129 != 67 {
		goto d
	}
	if d != 1 {
		goto d
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aL
	Fn9060(m, b+2608, b+240, b+224)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aN
	goto e
k:
	if base.F64_gt(f, float64(0)) != 0 {
		goto A
	}
	q = 0
B:
	c = q
	goto v
A:
	q = -1
	goto B
l:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aH
	Fn9878(m, b+480, b+176, b+160)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto e
c:
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(r)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = v
	aC = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aC
	Fn9424(m, b+2608, b+144, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	bi = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	o = bi
	l = aD
	goto m
w:
	if e&4398046511104 == 0 {
		goto C
	}
	s = b + 2608
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(s))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	bh = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	F = bh
	k = aB
D:
	if base.I32_wrap_i64(k) != 0 {
		o = F
		l = k
		goto m
	}
	goto c
C:
	F = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	k = int64(uint64(e)>>43) & 255
	goto D
y:
	if base.I32_wrap_i64(d) == 1 {
		A = d
		goto E
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aZ
	Fn9067(m, b+2608, b+112)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = z
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a0
	A = z & 4294967295
E:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a2
	if base.I32_wrap_i64(A) != 4 {
		goto F
	}
	B = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = B
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	Fn9085(m, b+416, b+96)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a6
	Fn9070(m, b+2608, 0, b+80, b+64)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a8
G:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ba
	goto p
z:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
F:
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 1
	bl = *(*float64)(unsafe.Add(a, uint32(b)+480))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_add(bl, float64(1))
	goto G
t:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
}
func Fn1482(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ab, b, ac, ad, u, c, e, ae, f, o, af, v, w, x, ag, ah int32
	var ai, aj, y, g, ak, h, p, al, z, A, B, am, an, ao, C, i int32
	var ap, j, q, aq, D, E, F, ar, G, as, H, k, at, l, r, au int32
	var I, J, K, av, aw, ax, n, ay, L, az, aA, aB, aC int32
	var d, aD, aE, aF, aG, s, aH, aI, aJ, N, O, P, aK, aL, aM, aN int64
	var aO, aP, Q, R, t, aQ, aR, aS, aT, aU, aV, aW, aX, aY, S, aZ int64
	var a0, a1, a2, a3, T, U, a4, a5, a6, V, a7, a8, a9, ba, bb, bc int64
	var bd, be, bf, bg, bh, bi, bj, W int64
	var bk, bl, bm, X, Y, bn, bo, Z, aa, bp, bq, br, bs, bt, bu, bv float64
	ab = m.G0
	b = ab - 2512
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(ac-(b+448)) < 131073 {
		goto c
	}
	Fn8678(m, b+448)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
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
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	u = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bk = *(*float64)(unsafe.Add(a, uint32(l2)))
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aD == 7 {
		goto k
	}
	e = u
l:
	if e == 0 {
		f = u
		goto m
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = ae
m:
	if f == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[12])))
	if int32(uint32(o)>>16) != f {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	v = c + af
	w = o & 65535
	x = w << 3
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = aE
	bl = *(*float64)(unsafe.Add(a, uint32(v+x+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = bl
n:
	s = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = s
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aH
	if s == 0 {
		goto e
	}
	if s != 7 {
		goto o
	}
	bm = *(*float64)(unsafe.Add(a, uint32(b)+432))
	if base.I32_trunc_sat_f64_u(bm) == 0 {
		goto e
	}
o:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aJ
	Fn10157(m, b+400, b+272, 97528, 3069024)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = N
	Fn1480(m, b+2496, b+256)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	if 1 < uint64(P+-1) {
		goto p
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) == 1 {
		goto f
	}
b:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	m.G0 = b + 2512
	return
a:
	return
k:
	e = base.I32_trunc_sat_f64_u(bk)
	goto l
d:
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aG
	Fn9162(m, b+2496, b+288, 245536, 3068952)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto n
e:
	Fn10017(m, 42, 96968)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	y = 0
	bn = *(*float64)(unsafe.Add(a, uint32(l2)))
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aM == 7 {
		goto q
	}
	g = y
r:
	if g == 0 {
		h = y
		goto s
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = ak
s:
	if h == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[13])))
	if int32(uint32(p)>>16) != h {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	z = c + al
	A = p & 65535
	B = A << 3
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = aN
	bo = *(*float64)(unsafe.Add(a, uint32(z+B+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = bo
t:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Q
	Fn10157(m, b+2496, b+208, 263592, 3069168)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = t
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aQ
	if 1 < uint64(t+-1) {
		goto u
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+400))
	aa = float64(0)
	if base.F64_gt(Z, aa)|base.F64_lt(Z, aa) == 1 {
		goto h
	}
	goto b
p:
	if P == 0 {
		goto b
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aL
	aj = Fn10003(m, b+240)
	a = m.M
	if aj == 0 {
		goto b
	}
	goto f
q:
	g = base.I32_trunc_sat_f64_u(bn)
	goto r
g:
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aP
	Fn9162(m, b+2496, b+224, 245536, 3069096)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto t
h:
	C = 0
	bp = *(*float64)(unsafe.Add(a, uint32(l2)))
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aT == 7 {
		goto v
	}
	i = C
w:
	if i == 0 {
		j = C
		goto x
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = ap
x:
	if j == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[14])))
	if int32(uint32(q)>>16) != j {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	D = c + aq
	E = q & 65535
	F = E << 3
	aU = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = aU
	bq = *(*float64)(unsafe.Add(a, uint32(D+F+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = bq
y:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aY
	G = c + l1
	br = *(*float64)(unsafe.Add(a, uint32(G)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = br
	S = int64(*(*uint8)(unsafe.Add(a, uint32(G)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = S
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aZ
	Fn10157(m, b+368, b+160, 235656, 3069312)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	H = 0
	bs = *(*float64)(unsafe.Add(a, uint32(l2)))
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a0 == 7 {
		goto z
	}
	k = H
A:
	if k == 0 {
		l = H
		goto B
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = at
B:
	if l == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[15])))
	if int32(uint32(r)>>16) != l {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	I = c + au
	J = r & 65535
	K = J << 3
	a1 = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = a1
	bt = *(*float64)(unsafe.Add(a, uint32(I+K+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = bt
C:
	T = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = T
	Fn10157(m, b+336, b+128, 262944, 3069456)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a5
	Fn1481(m, b+2496, l1, b+112)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bu = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	Fn9120(m, b+320, 2)
	a = m.M
	bv = *(*float64)(unsafe.Add(a, uint32(b)+320))
	n = c + base.I32_trunc_sat_f64_u(bv)
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(a6)
	*(*float64)(unsafe.Add(a, uint32(n)+24)) = bu
	ay = 1
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(ay)
	L = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[16])))
	if L != 0 {
		goto D
	}
	az = Fn10115(m, 266536)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(az)
	V = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = V
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a9
	Fn9394(m, b+2496, b+96, 2212944, b+80)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
E:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bd = *(*int64)(unsafe.Add(a, uint32(l2)))
	be = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bc
	bi = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = bj
	Fn9933(m, b+2496, b+64, b+48, b+32, b+16, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
u:
	if t == 0 {
		goto b
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aS
	ao = Fn10003(m, b+192)
	a = m.M
	if ao == 0 {
		goto b
	}
	goto h
v:
	i = base.I32_trunc_sat_f64_u(bp)
	goto w
i:
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aW
	Fn9162(m, b+2496, b+176, 245448, 3069240)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto y
z:
	k = base.I32_trunc_sat_f64_u(bs)
	goto A
j:
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a3
	Fn9162(m, b+2496, b+144, 245536, 3069384)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto C
D:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(L)
	goto E
}
func Fn1520(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var P, b, Q, R, o, c, e, S, f, k, T, p, q, r, U, V int32
	var W, s, g, X, h, l, Y, t, u, v, Z, aa, ab, w, i, ac int32
	var j, n, ad, x, y, z, ae, af, ag, A, ah, ai, aj, ak, al, am int32
	var an int32
	var d, ao, ap, aq, ar, B, C, as, at, au, av, aw, ax, ay, az, aA int64
	var aB, aC, aD, aE, aF, aG, aH, D, E, aI, aJ, aK, aL, aM, aN, aO int64
	var aP, F, G, aQ, aR, H, I, aS, aT, aU, aV, J, aW, aX, K, aY int64
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be int64
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, L int64
	var bs, bt, bu, bv, bw, bx, by, N, O float64
	P = m.G0
	b = P - 2640
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(Q-(b+592)) < 131073 {
		goto b
	}
	Fn8678(m, b+592)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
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
	o = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bs = *(*float64)(unsafe.Add(a, uint32(l3)))
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ao == 7 {
		goto i
	}
	e = o
j:
	if e == 0 {
		f = o
		goto k
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = S
k:
	if f == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[17])))
	if int32(uint32(k)>>16) != f {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	p = c + T
	q = k & 65535
	r = q << 3
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ap
	bt = *(*float64)(unsafe.Add(a, uint32(p+r+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = bt
l:
	B = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = B
	as = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = at
	Fn10157(m, b+544, b+448, 129200, 3801912)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	ay = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aw
	Fn9870(m, b+496, b+432, b+416, b+400)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	s = 0
	bu = *(*float64)(unsafe.Add(a, uint32(l3)))
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aA == 7 {
		goto m
	}
	g = s
n:
	if g == 0 {
		h = s
		goto o
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = X
o:
	if h == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[18])))
	if int32(uint32(l)>>16) != h {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	t = c + Y
	u = l & 65535
	v = u << 3
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(t+u+v&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aB
	bv = *(*float64)(unsafe.Add(a, uint32(t+v+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = bv
p:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aH
	Fn10157(m, b+496, b+368, 132536, 3802056)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = E
	aI = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aK
	Fn9870(m, b+496, b+352, b+336, b+320)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	w = 0
	bw = *(*float64)(unsafe.Add(a, uint32(l3)))
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aM == 7 {
		goto q
	}
	i = w
r:
	if i == 0 {
		j = w
		goto s
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = ac
s:
	if j == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[19])))
	if int32(uint32(n)>>16) != j {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	x = c + ad
	y = n & 65535
	z = y << 3
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aN
	bx = *(*float64)(unsafe.Add(a, uint32(x+z+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = bx
t:
	F = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = F
	aQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aR
	Fn10157(m, b+496, b+288, 127936, 3802200)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = I
	aS = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aU
	Fn9870(m, b+496, b+272, b+256, b+240)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	A = c + l1
	J = int64(*(*uint8)(unsafe.Add(a, uint32(A)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = J
	by = *(*float64)(unsafe.Add(a, uint32(A)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = by
	if J != 6 {
		goto u
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aX
	Fn8778(m, b+480, b+144)
	a = m.M
	K = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if 1 < uint64(K+-1) {
		goto v
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+480))
	O = float64(0)
	if base.F64_gt(N, O)|base.F64_lt(N, O) == 1 {
		goto f
	}
g:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bp
	Fn9870(m, b+496, b+32, b+16, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
h:
	an = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if an == 0 {
		goto w
	}
	bq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = br
x:
	m.G0 = b + 2640
	return
a:
	return
i:
	e = base.I32_trunc_sat_f64_u(bs)
	goto j
c:
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ar
	Fn9162(m, b+496, b+464, 443768, 3801840)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto l
m:
	g = base.I32_trunc_sat_f64_u(bu)
	goto n
d:
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aD
	Fn9162(m, b+496, b+384, 443768, 3801984)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto p
q:
	i = base.I32_trunc_sat_f64_u(bw)
	goto r
e:
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aP
	Fn9162(m, b+496, b+304, 443768, 3802128)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto t
u:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bb
	Fn10157(m, b+512, b+224, 96720, 6217440)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bj
	Fn9876(m, b+560, b+208, b+192, b+176, b+160)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto h
f:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a1
	Fn10157(m, b+528, b+112, 96720, 3802776)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a9
	Fn9876(m, b+496, b+96, b+80, b+64, b+48)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto h
v:
	if K == 0 {
		goto g
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aZ
	ah = Fn10003(m, b+128)
	a = m.M
	if ah == 0 {
		goto g
	}
	goto f
w:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
	goto x
}
func Fn1654(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var O, b, P, Q, R, S, p, c, d, T, e, i, U, q, r, s int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, t, f, af, g, j, ag int32
	var u, v, w, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var h, au, av, x, aw, ax, y, ay, az, aA, aB, aC, aD, aE, aF, k int64
	var l, z, A, aG, aH, aI, aJ, B, C, aK, aL, aM, aN, aO, aP, D int64
	var E, F, G, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, n int64
	var o, H, I, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, J int64
	var K, be, bf, bg, bh, bi, bj, L, N, bk, bl int64
	var bm, bn, bo, bp float64
	O = m.G0
	b = O - 2656
	m.G0 = b
	if 33030144 <= uint32(b+608) {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(P-(b+608)) < 131073 {
		goto b
	}
	Fn8678(m, b+608)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = av
	Fn10157(m, b+576, b+448, 3152, 2961240)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	x = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = x
	aw = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ax
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = y
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = y
	Fn8736(m, b+544, b+432, b+416)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aB
	p = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bm = *(*float64)(unsafe.Add(a, uint32(l1)))
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aC == 7 {
		goto f
	}
	d = p
g:
	if d == 0 {
		e = p
		goto h
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = T
h:
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[20])))
	if int32(uint32(i)>>16) != e {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	q = c + U
	r = i & 65535
	s = r << 3
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aD
	bn = *(*float64)(unsafe.Add(a, uint32(q+s+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bn
i:
	k = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = k
	z = 4683955818209476608
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = z
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = l
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = A
	aI = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aJ
	Fn9876(m, b+512, b+384, b+368, b+352, b+336)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = C
	Fn10157(m, b+560, b+320, 207456, 2961384)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aL
	Fn10157(m, b+544, b+304, 151256, 2961456)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+584))
	if Z == 0 {
		goto j
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aP
	Fn9166(m, b+512, b+288, 151256, b+272, 2961528, 1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = E
	Fn10157(m, b+512, b+256, 207456, 2961600)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = F
	Fn10157(m, b+512, b+240, 244480, 2961672)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aR
	ad = *(*int32)(unsafe.Add(a, uint32(b)+584))
	if ad == 0 {
		goto k
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aV
	Fn9166(m, b+512, b+224, 3152, b+208, 2961744, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aX
	t = 0
	bo = *(*float64)(unsafe.Add(a, uint32(l1)))
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aY == 7 {
		goto l
	}
	f = t
m:
	if f == 0 {
		g = t
		goto n
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = af
n:
	if g == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[21])))
	if int32(uint32(j)>>16) != g {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	u = c + ag
	v = j & 65535
	w = v << 3
	aZ = int64(*(*uint8)(unsafe.Add(a, uint32(u+v+w&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aZ
	bp = *(*float64)(unsafe.Add(a, uint32(u+w+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bp
e:
	n = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = o
	H = 4681793628593455104
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = H
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = o
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = I
	Fn9876(m, l0, b+176, b+160, b+144, b+128)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aj == 0 {
		goto o
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a9
	Fn9166(m, b+512, b+112, 133880, b+96, 2961888, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bd
	Fn10157(m, b+512, b+80, 207456, 2961960)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	Fn10157(m, b+512, b+64, 211256, 2962032)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bf
	an = *(*int32)(unsafe.Add(a, uint32(b)+584))
	if an == 0 {
		goto p
	}
	bg = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bj
	Fn9166(m, b+512, b+48, 181432, b+32, 2962104, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	L = 4686368146720817152
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = L
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = N
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	bk = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bl
	Fn8736(m, b+512, b+16, b)
	a = m.M
	ap = m.ExcPending
	if ap == 0 {
		m.G0 = b + 2656
		return
	}
a:
	return
f:
	d = base.I32_trunc_sat_f64_u(bm)
	goto g
c:
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aF
	Fn9162(m, b+512, b+400, 244464, 2961312)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto i
p:
	Fn10017(m, 42, 96824)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn10017(m, 42, 96824)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn10017(m, 42, 96824)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn10017(m, 42, 96824)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	f = base.I32_trunc_sat_f64_u(bo)
	goto m
d:
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a1
	Fn9162(m, b+512, b+192, 244464, 2961816)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn2213(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var W, b, X, Y, Z, k, l, d, aa, n, c, ab, r, h, ac, s int32
	var ad, ae, af, ag, ah, ai, aj, ak, o, al, p, am, an, t, ao, ap int32
	var e, u, aq, ar, as, v, w, at, au, av, aw, ax, ay, az, aA, aB int64
	var aC, aD, x, aE, aF, aG, y, aH, aI, aJ, aK, aL, z, q, A, i int64
	var B, C, D, E, F, G, H, f, I, J, K, j, aM, aN, L, N int64
	var aO, aP, O, P, Q, R, S, g, T, aQ, aR, U, V int64
	var aS, aT, aU, aV, aW float64
	W = m.G0
	b = W - 2816
	m.G0 = b
	if 33030144 <= uint32(b+768) {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(X-(b+768)) < 131073 {
		goto b
	}
	Fn8678(m, b+768)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e
	Z = 0
	k = *(*int32)(unsafe.Add(a, _consts[6]))
	l = 6
	d = Fn10114(m, Z, l)
	a = m.M
	aa = Fn10113(m, k+342, d)
	a = m.M
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	c = d + n
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = base.F64_convert_i32_u(aa)
	Fn10056(m, d)
	a = m.M
	ab = Fn10113(m, k+343, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = base.F64_convert_i32_u(ab)
	Fn10056(m, d)
	a = m.M
	r = 2
	Fn9120(m, b+736, r)
	a = m.M
	aS = *(*float64)(unsafe.Add(a, uint32(b)+736))
	h = n + base.I32_trunc_sat_f64_u(aS)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4607182418800017408
	ac = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(ac)
	s = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[22])))
	if s != 0 {
		goto c
	}
	ad = Fn10115(m, 112632)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(ad)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = u
	aq = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = as
	Fn9394(m, b+752, b+448, 2100984, b+432)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
d:
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = v
	w = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = w
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = v
	av = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aw
	Fn9304(m, b+752, b+416, b+400, b+384)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ax
	aT = *(*float64)(unsafe.Add(a, uint32(c)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = aT
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ag == 0 {
		goto e
	}
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aB
	Fn9166(m, b+624, b+368, 112656, b+352, 2693328, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aD
	ai = Fn10113(m, k+344, d)
	a = m.M
	x = 6
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(ai)
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = x
	Fn9166(m, b+752, b+336, 112680, b+320, 2693472, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	y = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = y
	aU = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = aU
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = y
	Fn9166(m, b+624, b+304, 112704, b+288, 2693544, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aL
	z = 4682483022384070656
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = z
	q = 67
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = 4682610565732892672
	A = 4672772685443366912
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = A
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = q
	o = b + 624
	Fn9234(m, o, b+272, b+256)
	a = m.M
	B = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = C
	D = 4672774884466622464
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = B
	Fn9234(m, o, b+240, b+224)
	a = m.M
	E = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = F
	G = 4680774381314506752
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = G
	H = 6
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = H
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = f
	I = 7
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f
	Fn9511(m, o, b+208, b+192, b+176, b+160)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aV = *(*float64)(unsafe.Add(a, uint32(b)+624))
	J = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(J)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = aV
	if uint32(base.I32_wrap_i64(J)) < 3 {
		goto f
	}
	Fn10056(m, d)
	a = m.M
f:
	K = 4672772685443366912
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = K
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
	aM = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aN
	p = b + 624
	Fn9234(m, p, b+144, b+128)
	a = m.M
	L = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	aO = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aP
	Fn9234(m, p, b+112, b+96)
	a = m.M
	O = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = P
	Q = 4672774884466622464
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = O
	Fn9234(m, b+672, b+80, b+64)
	a = m.M
	R = 4680774381314506752
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = R
	S = 6
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = S
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = g
	T = 7
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aR
	Fn9511(m, p, b+48, b+32, b+16, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	aW = *(*float64)(unsafe.Add(a, uint32(b)+624))
	U = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(U)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = aW
	if uint32(base.I32_wrap_i64(U)) < 3 {
		goto g
	}
	Fn10056(m, d)
	a = m.M
g:
	an = Fn10115(m, 115728)
	a = m.M
	t = 72
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(t)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_convert_i32_u(an)
	Fn10056(m, d)
	a = m.M
	ao = Fn10115(m, 120688)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(t)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = base.F64_convert_i32_u(ao)
	Fn10056(m, d)
	a = m.M
	V = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
	m.G0 = b + 2816
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(s)
	goto d
e:
	Fn10017(m, 42, 96824)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2311(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var Y, b, Z, aa, A, o, c, ab, ac, B, ad, ae, e, af, ag, ah int32
	var ai, aj, ak int32
	var g, al, am, p, an, C, ao, ap, aq, ar, as, D, at, q, r, au int64
	var s, av, k, E, F, G, aw, t, l, H, I, J, ax, u, K, L int64
	var N, ay, v, az, aA, aB, aC, aD, aE, aF, aG, aH, w, aI, n, O int64
	var P, Q, aJ, x, R, S, T, aK, y, U, V, W, X, aL, z, aM int64
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int64
	var f, aY, aZ, a0, a1, h, d, a2, i, j float64
	Y = m.G0
	b = Y - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, _consts[8]))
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
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = g
	al = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = am
	f = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	A = 4
	Fn9120(m, b+400, A)
	a = m.M
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	aY = *(*float64)(unsafe.Add(a, uint32(b)+400))
	c = o + base.I32_trunc_sat_f64_u(aY)
	an = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(an)
	ab = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(p)
	ac = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(ac)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681815618826010624
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = aZ
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = g
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(A)
	B = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[23])))
	if B != 0 {
		goto o
	}
	ad = Fn10115(m, 187576)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(ad)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	ao = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aq
	Fn9394(m, b+352, b+192, 2173992, b+176)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
p:
	e = o + l1
	a0 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a0
	ar = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = as
	D = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	at = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = at
	Fn10157(m, b+352, b+160, 103016, 2801040)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	au = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = au
	a1 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	Fn10157(m, b+352, b+144, 163968, 2801112)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	av = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = av
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	h = *(*float64)(unsafe.Add(a, uint32(b)+400))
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
	F = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(F) {
		goto r
	}
	G = F
s:
	t = G
i:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	d = *(*float64)(unsafe.Add(a, uint32(b)+432))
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
	I = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(I) {
		goto u
	}
	J = I
v:
	u = J
j:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = -536561674190720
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
	az = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aE
	Fn9895(m, b+352, b+128, b+112, b+96, 5, b+280)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aF
	a2 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a2
	aG = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aH
	Fn10157(m, b+352, b+80, 163984, 2801184)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = w
	aI = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aI
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	i = *(*float64)(unsafe.Add(a, uint32(b)+400))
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
	P = base.I64_reinterpret_f64(i)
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
	S = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(S) {
		goto D
	}
	T = S
E:
	y = T
m:
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = -536561674190704
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = y
	j = *(*float64)(unsafe.Add(a, uint32(l5)))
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
	W = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(W) {
		goto G
	}
	X = W
H:
	z = X
n:
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	aM = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aR
	Fn9895(m, b+352, b+64, b+48, b+32, 5, b+208)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ak == 0 {
		goto I
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aV
	Fn10004(m, l0, b+16, b)
	a = m.M
J:
	m.G0 = b + 2496
	return
a:
	return
o:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(B)
	goto p
b:
	t = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto i
q:
	if base.F64_ge(h, float64(0)) == 0 {
		goto K
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto b
	}
K:
	aw = Fn9997(m, h)
	a = m.M
	t = aw
	goto i
r:
	G = 9221120237041090560
	goto s
c:
	u = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto j
t:
	if base.F64_ge(d, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
L:
	ax = Fn9997(m, d)
	a = m.M
	u = ax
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
	ay = Fn9997(m, f)
	a = m.M
	v = ay
	goto k
x:
	N = 9221120237041090560
	goto y
e:
	x = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto l
z:
	if base.F64_ge(i, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto e
	}
N:
	aJ = Fn9997(m, i)
	a = m.M
	x = aJ
	goto l
A:
	Q = 9221120237041090560
	goto B
f:
	y = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto m
C:
	if base.F64_ge(d, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto f
	}
O:
	aK = Fn9997(m, d)
	a = m.M
	y = aK
	goto m
D:
	T = 9221120237041090560
	goto E
g:
	z = U<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto n
F:
	if base.F64_ge(j, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto g
	}
P:
	aL = Fn9997(m, j)
	a = m.M
	z = aL
	goto n
G:
	X = 9221120237041090560
	goto H
I:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aX
	goto J
}
func Fn2476(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var W, b, X, Y, Z, k, l, d, aa, n, c, ab, r, h, ac, s int32
	var ad, ae, af, ag, ah, ai, aj, ak, o, al, p, am, an, t, ao, ap int32
	var e, u, aq, ar, as, v, w, at, au, av, aw, ax, ay, az, aA, aB int64
	var aC, aD, x, aE, aF, aG, y, aH, aI, aJ, aK, aL, z, q, A, i int64
	var B, C, D, E, F, G, H, f, I, J, K, j, aM, aN, L, N int64
	var aO, aP, O, P, Q, R, S, g, T, aQ, aR, U, V int64
	var aS, aT, aU, aV, aW float64
	W = m.G0
	b = W - 2816
	m.G0 = b
	if 33030144 <= uint32(b+768) {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(X-(b+768)) < 131073 {
		goto b
	}
	Fn8678(m, b+768)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e
	Z = 0
	k = *(*int32)(unsafe.Add(a, _consts[6]))
	l = 6
	d = Fn10114(m, Z, l)
	a = m.M
	aa = Fn10113(m, k+4875, d)
	a = m.M
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	c = d + n
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = base.F64_convert_i32_u(aa)
	Fn10056(m, d)
	a = m.M
	ab = Fn10113(m, k+4876, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = base.F64_convert_i32_u(ab)
	Fn10056(m, d)
	a = m.M
	r = 2
	Fn9120(m, b+736, r)
	a = m.M
	aS = *(*float64)(unsafe.Add(a, uint32(b)+736))
	h = n + base.I32_trunc_sat_f64_u(aS)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4607182418800017408
	ac = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(ac)
	s = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[24])))
	if s != 0 {
		goto c
	}
	ad = Fn10115(m, 541848)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(ad)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = u
	aq = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = as
	Fn9394(m, b+752, b+448, 2332320, b+432)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
d:
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = v
	w = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = w
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = v
	av = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aw
	Fn9304(m, b+752, b+416, b+400, b+384)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ax
	aT = *(*float64)(unsafe.Add(a, uint32(c)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = aT
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ag == 0 {
		goto e
	}
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aB
	Fn9166(m, b+624, b+368, 112656, b+352, 4479864, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aD
	ai = Fn10113(m, k+4877, d)
	a = m.M
	x = 6
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(ai)
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = x
	Fn9166(m, b+752, b+336, 112680, b+320, 4480008, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	y = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = y
	aU = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = aU
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = y
	Fn9166(m, b+624, b+304, 112704, b+288, 4480080, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aL
	z = 4692901857129922560
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = z
	q = 67
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = 4692917868768002048
	A = 4672772685443366912
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = A
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = q
	o = b + 624
	Fn9234(m, o, b+272, b+256)
	a = m.M
	B = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = C
	D = 4672774884466622464
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = B
	Fn9234(m, o, b+240, b+224)
	a = m.M
	E = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = F
	G = 4680774381314506752
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = G
	H = 6
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = H
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = f
	I = 7
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f
	Fn9511(m, o, b+208, b+192, b+176, b+160)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aV = *(*float64)(unsafe.Add(a, uint32(b)+624))
	J = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(J)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = aV
	if uint32(base.I32_wrap_i64(J)) < 3 {
		goto f
	}
	Fn10056(m, d)
	a = m.M
f:
	K = 4672772685443366912
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = K
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
	aM = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aN
	p = b + 624
	Fn9234(m, p, b+144, b+128)
	a = m.M
	L = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	aO = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aP
	Fn9234(m, p, b+112, b+96)
	a = m.M
	O = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = P
	Q = 4672774884466622464
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = O
	Fn9234(m, b+672, b+80, b+64)
	a = m.M
	R = 4680774381314506752
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = R
	S = 6
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = S
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = g
	T = 7
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aR
	Fn9511(m, p, b+48, b+32, b+16, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	aW = *(*float64)(unsafe.Add(a, uint32(b)+624))
	U = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(U)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = aW
	if uint32(base.I32_wrap_i64(U)) < 3 {
		goto g
	}
	Fn10056(m, d)
	a = m.M
g:
	an = Fn10115(m, 544872)
	a = m.M
	t = 72
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(t)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_convert_i32_u(an)
	Fn10056(m, d)
	a = m.M
	ao = Fn10115(m, 549672)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(t)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = base.F64_convert_i32_u(ao)
	Fn10056(m, d)
	a = m.M
	V = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
	m.G0 = b + 2816
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(s)
	goto d
e:
	Fn10017(m, 42, 96824)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2685(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var J, b, K, L, g, N, O, P, e, Q, R, S, T, U, V, W int32
	var X, h, Y, i, Z, j, aa, ab, ac, k, ad, ae, af, ag, ah, l int32
	var ai, aj, ak, n, al, am int32
	var c, o, p, an, ao, ap, aq, ar, q, as, r, at, au, av, aw, ax int64
	var ay, az, aA, aB, s, t, u, v, aC, aD, aE, aF, aG, aH, f, w int64
	var aI, aJ, aK, aL, aM, x, aN, aO, aP, aQ, aR, y, aS, z, A, aT int64
	var aU, aV, aW, B, C, D, E, d, F, aX, aY, G, aZ, a0, a1, a2 int64
	var a3, a4, a5, H, a6, a7, a8, a9, ba, bb, bc int64
	var bd, be, bf, I, bg, bh, bi, bj, bk, bl float64
	J = m.G0
	b = J - 2880
	m.G0 = b
	if 33030144 <= uint32(b+752) {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(K-(b+752)) < 131073 {
		goto c
	}
	Fn8678(m, b+752)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
c:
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
	o = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	g = base.I32_wrap_i64(o)
	switch g + -1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
	if g&-129 != 67 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	h = X + l1
	bg = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[27])))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = bg
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = f
	w = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[28]))))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	aI = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aM
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
b:
	m.G0 = b + 2880
	return
a:
	return
d:
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	n = ak + l1
	bl = *(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[25])))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = bl
	H = int64(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[26]))))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = H
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a6
	Fn10157(m, b+720, b+480, 186552, 5294328)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bc
	Fn9870(m, l0, b+464, b+448, b+432)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
g:
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	l = ah + l1
	bk = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[25])))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = bk
	G = int64(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[26]))))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = G
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aZ
	Fn10157(m, b+720, b+576, 179296, 5294400)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a5
	Fn9870(m, l0, b+560, b+544, b+528)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
f:
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = 0
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = p
	an = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if an != p {
		goto i
	}
	bd = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_lt(bd, float64(0)) == 0 {
		goto d
	}
j:
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	e = P + l1
	be = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[25])))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = be
	q = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[26]))))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = q
	as = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = as
	Fn10157(m, b+720, b+416, 195712, 5294184)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	bf = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[25])))
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = bf
	r = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[26]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = r
	at = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = at
	Fn10157(m, b+688, b+400, 186552, 5294256)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = av
	Fn9067(m, b+2848, b+384)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	T = *(*int32)(unsafe.Add(a, uint32(b)+2856))
	if T != 4 {
		goto k
	}
	Fn9010(m, b+672, 1, float64(0), I)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
l:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aB
	Fn9870(m, b+656, b+368, b+352, b+336)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = s
	t = 4663697316467703808
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = t
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = u
	v = 2
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = s
	aC = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = u
	Fn9933(m, l0, b+320, b+304, b+288, b+272, b+256)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
i:
	ao = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ar
	N = Fn10149(m, b+512, b+496)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != -1 {
		goto d
	}
	goto j
k:
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_neg(I)
	goto l
h:
	bh = *(*float64)(unsafe.Add(a, uint32(l4)))
	i = base.I32_trunc_sat_f64_u(bh)
	if o&4294967295 != 7 {
		goto m
	}
	if i != 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	j = Z + l1
	bi = *(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[25])))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = bi
	x = int64(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[26]))))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	aN = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aN
	Fn10157(m, b+720, b+96, 186200, 5294472)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aR
	Fn9881(m, l0, b+80, b+64)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
e:
	B = 4694232334919008256
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = B
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = C
	D = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = D
	E = 6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = E
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	F = 7
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	Fn9118(m, b+2864, b+176, b+160, b+144, b+128)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aY
	Fn10015(m, b+112)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if g|i != 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	k = ac + l1
	y = int64(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[26]))))
	bj = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[25])))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = y
	aS = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aS
	Fn10157(m, b+704, b+240, 183536, 5294544)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = z
	A = 4647925921678884864
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = z
	aT = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aW
	Fn9870(m, l0, b+224, b+208, b+192)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3231(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Z, b, aa, ab, d, t, ac, u, n, v, w, x, e, ad, ae, af int32
	var y, ag, ah, ai, aj, z, i, ak, A, al, am, an, q, ao, B, o int32
	var ap, aq, ar, C, p, D, E, r, as, at, j, F, G, au, av, aw int32
	var H, I, J, K, L, ax, N, O, ay, az, aA int32
	var h, aB, aC, P, aD, aE, aF, f, aG, aH, aI, aJ, aK, aL, aM, aN int64
	var aO, aP, aQ, aR, aS, aT, aU, aV, Q, R, aW, S, aX, aY, aZ, a0 int64
	var a1, T, a2, a3, a4, U, a5, a6, a7, a8, a9, ba, bb, bc, bd, be int64
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu int64
	var bv, bw, bx int64
	var by, bz, c, V, bA, k, bB, g, l, bC, bD, W, s, X, Y float64
	Z = m.G0
	b = Z - 2544
	m.G0 = b
	if 33030144 <= uint32(b+496) {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(aa-(b+496)) < 131073 {
		goto f
	}
	Fn8678(m, b+496)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
f:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = h
	Fn9120(m, b+480, 2)
	a = m.M
	aB = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aC
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 37
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	t = d + l1
	by = *(*float64)(unsafe.Add(a, uint32(t)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = by
	P = int64(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = P
	aD = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aD
	Fn9551(m, b+464, b+336)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	bz = *(*float64)(unsafe.Add(a, uint32(b)+464))
	u = base.I32_trunc_sat_f64_u(bz)
	n = d + u
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	if v == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+472))
	c = float64(0)
m:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = c
	aE = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aF
	if w != 72 {
		goto n
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto h
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto h
	}
	e = base.I32_trunc_sat_f64_u(c)
o:
	if 2147483646 < uint32(e) {
		goto i
	}
	if base.F64_ne(c, base.F64_convert_i32_u(e)) != 0 {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(ad) <= uint32(e) {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(ae) <= uint32(e) {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)+4))
	f = *(*int64)(unsafe.Add(a, uint32(d+af+e<<3)))
	if f == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(f) {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f
d:
	R = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = R
	aW = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aW
	if base.I32_wrap_i64(R) != 0 {
		goto q
	}
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(u)
	S = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = S
	aX = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aX
	Fn9424(m, b+416, b+224, e)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
q:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aZ
e:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a1
	z = 2
	Fn9120(m, b+400, z)
	a = m.M
	V = *(*float64)(unsafe.Add(a, uint32(b)+400))
	i = d + base.I32_trunc_sat_f64_u(V)
	ak = 1793
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(ak)
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = -4616189618054758400
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(z)
	A = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[29])))
	if A != 0 {
		goto r
	}
	al = Fn10115(m, 582928)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(al)
	T = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = T
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a4
	Fn9394(m, b+384, b+208, 2340024, b+192)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
s:
	U = int64(*(*uint32)(unsafe.Add(a, uint32(b)+488)))
	an = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if an != 1 {
		goto t
	}
	q = base.I32_wrap_i64(U)
	if q == 72 {
		goto u
	}
	if q == 81 {
		goto v
	}
	if q != 0 {
		goto w
	}
	Fn10017(m, 42, 96824)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
x:
	Fn10017(m, 42, 96824)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.G0 = b + 2544
	return
c:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = Q
	goto d
n:
	if w&-129 != 67 {
		goto y
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aN
	Fn9060(m, b+384, b+288, b+272)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aP
	goto e
h:
	if base.F64_gt(c, float64(0)) != 0 {
		goto z
	}
	x = 0
A:
	e = x
	goto o
z:
	x = -1
	goto A
i:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aJ
	Fn9878(m, b+432, b+256, b+240)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto e
p:
	if f&4398046511104 != 0 {
		y = b + 384
		*(*int64)(unsafe.Add(a, uint32(y)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(y))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto d
y:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aT
	Fn9878(m, b+384, b+320, b+304)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aV
	goto e
r:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(A)
	goto s
b:
	Y = base.F64_add(c, float64(1))
	if base.F64_lt(Y, base.F64_convert_i32_u(v)) != 0 {
		c = Y
		goto m
	}
	goto g
t:
	if U == 0 {
		goto x
	}
	bs = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bx
	Fn9292(m, b+384, b+176, b+160, b+144)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
w:
	bm = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b))) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = br
	Fn9292(m, b+384, b+32, b+16, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
v:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if bd == 1 {
		g = V
		goto B
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if aq != 1 {
		goto C
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bf
D:
	bB = *(*float64)(unsafe.Add(a, uint32(b)+384))
	g = bB
B:
	l = *(*float64)(unsafe.Add(a, uint32(b)+416))
	if base.F64_gt(l, float64(-1)) == 0 {
		goto j
	}
	if base.F64_lt(l, float64(4.294967296e+09)) == 0 {
		goto j
	}
	p = base.I32_trunc_sat_f64_u(l)
E:
	if base.F64_ne(l, base.F64_convert_i32_u(p)) != 0 {
		goto b
	}
	bC = *(*float64)(unsafe.Add(a, uint32(b)+480))
	D = d + base.I32_trunc_sat_f64_u(bC)
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if E != -1 {
		L = E
		goto F
	}
	bi = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bj
	r = b + 112
	as = 0
	at = m.G0
	j = at - 16
	m.G0 = j
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	bD = *(*float64)(unsafe.Add(a, uint32(r)))
	G = F + base.I32_trunc_sat_f64_u(bD)
	au = *(*int32)(unsafe.Add(a, uint32(G)+4))
	av = *(*int32)(unsafe.Add(a, uint32(G)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(au-av+F)))
	if aw&2147483647 == 2147483646 {
		K = as
		goto G
	}
	bk = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(j))) = bl
	H = Fn9061(m, j)
	a = m.M
	I = 0
	if I < H {
		goto H
	}
	J = I
I:
	K = J
G:
	m.G0 = j + 16
	L = K
F:
	if uint32(L) <= uint32(p) {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto J
	}
	O = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
K:
	*(*uint8)(unsafe.Add(a, uint32(d+ax+p)+4)) = uint8(O)
	goto b
u:
	bA = *(*float64)(unsafe.Add(a, uint32(b)+480))
	k = *(*float64)(unsafe.Add(a, uint32(b)+416))
	if base.F64_gt(k, float64(-1)) == 0 {
		goto k
	}
	if base.F64_lt(k, float64(4.294967296e+09)) == 0 {
		goto k
	}
	o = base.I32_trunc_sat_f64_u(k)
L:
	if 2147483646 < uint32(o) {
		goto l
	}
	if base.F64_ne(k, base.F64_convert_i32_u(o)) != 0 {
		goto l
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a6
	Fn10112(m, base.I32_trunc_sat_f64_u(bA), o, b+48)
	a = m.M
	goto b
k:
	if base.F64_gt(k, float64(0)) != 0 {
		goto M
	}
	B = 0
N:
	o = B
	goto L
M:
	B = -1
	goto N
l:
	a7 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bc
	Fn9292(m, b+384, b+96, b+80, b+64)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
C:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bh
	Fn9062(m, b+384, b+128)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto D
j:
	if base.F64_gt(l, float64(0)) != 0 {
		goto O
	}
	C = 0
P:
	p = C
	goto E
O:
	C = -1
	goto P
H:
	J = H
	goto I
J:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		N = 0
		goto Q
	}
	W = float64(4.294967296e+09)
	s = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), W)), g)
	if base.F64_lt(s, float64(0)) != 0 {
		goto R
	}
	X = s
S:
	N = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(X))
Q:
	O = N
	goto K
R:
	X = base.F64_add(s, W)
	goto S
}
func Fn3407(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var N, b, O, P, h, e, Q, R, S, T, U, V, W, X, l, i int32
	var d, n, Y, Z, o, aa, j, ab, ac, ad, p, ae, af, ag, k, ah int32
	var ai, aj, ak, al, am, an int32
	var c, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC int64
	var q, r, s, aD, aE, t, u, aF, aG, aH, aI, f, aJ, aK, aL, g int64
	var v, w, aM, aN, aO, aP, aQ, x, y, aR, z, aS, aT, aU, aV, aW int64
	var A, B, C, D, aX, aY, E, aZ, a0, F, a1, a2, a3, a4, a5, G int64
	var a6, a7, a8, a9, ba, H int64
	var bb, bc, bd, be, bf, I, J, bg, K, L, bh, bi float64
	N = m.G0
	b = N - 2624
	m.G0 = b
	if 33030144 <= uint32(b+576) {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(O-(b+576)) < 131073 {
		goto j
	}
	Fn8678(m, b+576)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
j:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	e = h + l1
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	bb = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aq
	Fn10157(m, b+528, b+368, 214592, 5460000)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if R != 9 {
		goto m
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = as
	Fn8799(m, b+512, b+336)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
n:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ay
	Fn10157(m, b+496, b+320, 3152, 5460144)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aC
	Fn9900(m, b+560, b+304, b+288)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if q == 0 {
		goto b
	}
	if q != 7 {
		goto o
	}
	bc = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if base.I32_trunc_sat_f64_u(bc) == 0 {
		goto b
	}
o:
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = r
	s = 4684288695354785792
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = s
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = r
	Fn9900(m, b+480, b+272, b+256)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = t
	bd = *(*float64)(unsafe.Add(a, uint32(b)+480))
	u = int64(*(*uint32)(unsafe.Add(a, uint32(b)+488)))
	if u == 72 {
		goto p
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aG
	Fn9115(m, b+544, b+240)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aI
	Fn10116(m, b+224)
	a = m.M
p:
	l = base.I32_trunc_sat_f64_u(bd)
	i = h + l
	d = 0
k:
	if u != 72 {
		goto q
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	if n <= d {
		goto c
	}
	if uint32(n) <= uint32(d) {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(Y) <= uint32(d) {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)+4))
	f = *(*int64)(unsafe.Add(a, uint32(h+Z+d<<3)))
	if f == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(f) {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = f
e:
	y = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = y
	aR = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aR
	if base.I32_wrap_i64(y) != 0 {
		goto s
	}
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(l)
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z
	aS = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aS
	Fn9424(m, b+448, b+160, d)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aU
s:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aW
	k = d + 1
t:
	A = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = A
	Fn10157(m, b+448, b+144, 104688, 5460216)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	aX = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aY
	Fn9881(m, b+384, b+128, b+112)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if 1 < uint64(E+-1) {
		goto u
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+384))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) == 1 {
		goto f
	}
l:
	bi = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bi
	G = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = G
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b))) = ba
	Fn4529(m, b+448, am, b+32, b+16, b)
	a = m.M
	an = m.ExcPending
	if an == 0 {
		d = k
		goto k
	}
a:
	return
m:
	at = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = au
	Fn10157(m, b+448, b+352, 46288, 5460072)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aw
	goto n
b:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	m.G0 = b + 2624
	return
d:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = x
	goto e
c:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if aO != 0 {
		goto v
	}
	bg = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if base.I32_trunc_sat_f64_u(bg) == 0 {
		goto b
	}
v:
	Fn10117(m)
	a = m.M
	aP = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aQ
	Fn9116(m, b+448, b+176)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
q:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aK
	Fn9207(m, b+448, b+208)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+456))
	be = *(*float64)(unsafe.Add(a, uint32(b)+448))
	bf = *(*float64)(unsafe.Add(a, uint32(b)+544))
	j = h + base.I32_trunc_sat_f64_u(bf)
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(ab) < 3 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(ac) <= 2 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)+4))
	g = *(*int64)(unsafe.Add(a, uint32(h+ad)+16))
	if g == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(g) {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = g
h:
	w = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if 1 < uint64(w+-1) {
		goto x
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+400))
	J = float64(0)
	if base.F64_gt(I, J)|base.F64_lt(I, J) != 1 {
		goto i
	}
	goto c
r:
	if f&4398046511104 != 0 {
		o = b + 448
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto e
g:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = v
	goto h
w:
	if g&4398046511104 != 0 {
		p = b + 400
		*(*int64)(unsafe.Add(a, uint32(p)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(p))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto h
i:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aL
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = be
	k = d
	goto t
x:
	if w == 0 {
		goto i
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aN
	ae = Fn10003(m, b+192)
	a = m.M
	if ae != 0 {
		goto c
	}
	goto i
f:
	bh = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bh
	F = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = F
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a5
	Fn3406(m, b+448, ak, b+80, b+64, b+48)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	d = k
	goto k
u:
	if E == 0 {
		goto l
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a0
	aj = Fn10003(m, b+96)
	a = m.M
	if aj == 0 {
		goto l
	}
	goto f
	goto f
}
func Fn3671(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var W, b, X, Y, r, Z, aa, j, g, ab, s, t, ac, ad, u, ae int32
	var af, v, w, c, ag, ah, x, ai, aj, ak, al, am, l, an, ao, ap int32
	var aq, ar, as, at, au, av, aw int32
	var d, ax, ay, az, aA, y, z, aB, aC, aD, A, aE, aF, aG, k, B int64
	var C, D, aH, n, o, E, F, G, H, aI, p, aJ, aK, aL, aM, aN int64
	var aO, I, aP, aQ, aR, aS, aT, aU, aV, aW, J, K, L, aX, aY, aZ int64
	var a0, a1, a2, a3, a4, a5, a6, N, O, e, P, Q, R, S, a7, a8 int64
	var h, a9, i, f, ba, q, T, U, V float64
	W = m.G0
	b = W - 2688
	m.G0 = b
	if 33030144 <= uint32(b+624) {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(X-(b+624)) < 131073 {
		goto e
	}
	Fn8678(m, b+624)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	r = Fn10114(m, l1, 1)
	a = m.M
	ax = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ay
	Fn10157(m, b+608, b+304, 3152, 2727888)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aA
	Fn10157(m, b+592, b+288, 151256, 2727960)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+600))
	h = *(*float64)(unsafe.Add(a, uint32(b)+592))
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	g = r + j
	ab = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(ab)
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 37
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(s)
	t = j + s
	z = int64(*(*uint8)(unsafe.Add(a, uint32(t)+112)))
	a9 = *(*float64)(unsafe.Add(a, uint32(t)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = z
	aB = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aB
	Fn10157(m, b+560, b+272, 125800, 2728032)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aD
	ad = 0
	u = *(*int32)(unsafe.Add(a, _consts[6]))
	ae = Fn10113(m, u+447, r)
	a = m.M
	af = Fn10113(m, u+446, ad)
	a = m.M
	v = 7
	Fn9120(m, b+528, v)
	a = m.M
	i = *(*float64)(unsafe.Add(a, uint32(b)+528))
	w = base.I32_trunc_sat_f64_u(i)
	c = j + w
	ag = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(ag)
	ah = 1542
	*(*uint16)(unsafe.Add(a, uint32(c)+17)) = uint16(ah)
	*(*int32)(unsafe.Add(a, uint32(c)+19)) = 101058054
	f = base.F64_convert_i32_u(af)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_convert_i32_u(ae)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = f
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = f
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = f
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = f
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(v)
	x = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[30])))
	if x != 0 {
		goto m
	}
	ai = Fn10115(m, 151344)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(ai)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = A
	aE = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aG
	Fn9394(m, b+2672, b+256, 2131296, b+240)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
n:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = -536561674228848
	B = y + -1
	if 3 < uint64(B) {
		goto b
	}
	switch base.I32_wrap_i64(B) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto o
	}
	C = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(C) {
		goto p
	}
	D = C
q:
	n = D
f:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = o
	E = *(*int64)(unsafe.Add(a, uint32(b)+536))
	F = E + -1
	if 3 < uint64(F) {
		goto c
	}
	switch base.I32_wrap_i64(F) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto r
	}
	G = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(G) {
		goto s
	}
	H = G
t:
	p = H
g:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = p
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aO
	Fn9895(m, b+576, b+224, b+208, b+192, 6, b+400)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if I == 0 {
		goto h
	}
	if I != 7 {
		goto u
	}
	ba = *(*float64)(unsafe.Add(a, uint32(b)+576))
	if base.I32_trunc_sat_f64_u(ba) == 0 {
		goto h
	}
u:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aQ
	Fn10157(m, b+512, b+176, 126080, 2728104)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aS
	Fn10157(m, b+496, b+160, 126088, 2728176)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	q = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = base.I64_extend_i32_u(l) & 255
	if 1 < uint32((l+-1)&255) {
		goto v
	}
	T = float64(0)
	if base.F64_gt(q, T)|base.F64_lt(q, T) == 1 {
		goto i
	}
j:
	O = 6
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = O
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e
	P = 7
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = P
	Q = 4684442626982674432
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Q
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	S = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	Fn9118(m, b+384, b+64, b+48, b+32, b+16)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b))) = a8
	Fn10015(m, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
m:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(x)
	goto n
b:
	n = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto f
o:
	if base.F64_ge(h, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto b
	}
w:
	aH = Fn9997(m, h)
	a = m.M
	n = aH
	goto f
p:
	D = 9221120237041090560
	goto q
c:
	p = E<<43 | base.I64_extend_i32_u(w) | -2251799813685248
	goto g
r:
	if base.F64_ge(i, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto c
	}
x:
	aI = Fn9997(m, i)
	a = m.M
	p = aI
	goto g
s:
	H = 9221120237041090560
	goto t
k:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if ar == 0 {
		goto y
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a4
	Fn9166(m, b+544, b+96, 151264, b+80, 2728320, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if at == 0 {
		goto z
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a6
A:
	m.G0 = b + 2688
	return
d:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a0
	goto k
h:
	Fn10017(m, 42, 96968)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aW
	Fn10157(m, b+2672, b+128, 3152, 2728248)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = J
	L = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if 1 < uint64(L+-1) {
		goto B
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+496))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) == 1 {
		goto l
	}
	goto d
v:
	if l&255 == 0 {
		goto j
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aU
	an = Fn10003(m, b+144)
	a = m.M
	if an == 0 {
		goto j
	}
	goto i
l:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = 0
	goto k
B:
	if L == 0 {
		goto d
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aY
	ap = Fn10003(m, b+112)
	a = m.M
	if ap == 0 {
		goto d
	}
	goto l
y:
	Fn10017(m, 42, 96824)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	goto A
}
func Fn4244(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var T, b, U, V, t, c, e, W, f, p, X, u, v, w, Y, Z int32
	var aa, x, g, ab, h, q, ac, y, z, A, ad, ae, af, ag, ah, i int32
	var j, B, ai, aj, ak, C, k, al, l, r, am, D, E, F, an, ao int32
	var ap, aq, ar, n, o, G, H, as, at, au int32
	var d, av, aw, ax, ay, s, az, aA, aB, I, aC, aD, aE, aF, aG, aH int64
	var J, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, K, aT, aU, aV int64
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, L, a8, a9, ba int64
	var bb, bc, bd, be, bf, bg, bh, bi, N, bj, bk, bl, bm, bn, bo, bp int64
	var bq, br, bs, bt, O int64
	var bu, bv, P, Q, R, S, bw, bx, by, bz, bA, bB float64
	T = m.G0
	b = T - 2592
	m.G0 = b
	if 33030144 <= uint32(b+544) {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(U-(b+544)) < 131073 {
		goto c
	}
	Fn8678(m, b+544)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	t = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bu = *(*float64)(unsafe.Add(a, uint32(l1)))
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if av == 7 {
		goto j
	}
	e = t
k:
	if e == 0 {
		f = t
		goto l
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = W
l:
	if f == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[31])))
	if int32(uint32(p)>>16) != f {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	u = c + X
	v = p & 65535
	w = v << 3
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(u+v+w&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aw
	bv = *(*float64)(unsafe.Add(a, uint32(u+w+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bv
m:
	s = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = s
	az = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = az
	if 1 < uint64(s+-1) {
		goto n
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+528))
	Q = float64(0)
	if base.F64_gt(P, Q)|base.F64_lt(P, Q) == 1 {
		goto e
	}
b:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	m.G0 = b + 2592
	return
a:
	return
j:
	e = base.I32_trunc_sat_f64_u(bu)
	goto k
d:
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ay
	Fn9162(m, b+464, b+416, 441984, 4183296)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto m
e:
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(I+-1) {
		goto o
	}
	R = *(*float64)(unsafe.Add(a, uint32(l3)))
	S = float64(0)
	if base.F64_gt(R, S)|base.F64_lt(R, S) == 1 {
		goto f
	}
g:
	C = 0
	bz = *(*float64)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a4 == 7 {
		goto p
	}
	k = C
q:
	if k == 0 {
		l = C
		goto r
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = al
r:
	if l == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[32])))
	if int32(uint32(r)>>16) != l {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	D = c + am
	E = r & 65535
	F = E << 3
	a5 = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a5
	bA = *(*float64)(unsafe.Add(a, uint32(D+F+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bA
s:
	L = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = L
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a8
	if base.I32_wrap_i64(L) != 72 {
		goto t
	}
	bB = *(*float64)(unsafe.Add(a, uint32(b)+512))
	ao = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bB))+12))
	if ao == 0 {
		goto u
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ba
	Fn10157(m, b+496, b+96, 111680, 4183584)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bg
	Fn9870(m, b+464, b+80, b+64, b+48)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
n:
	if s == 0 {
		goto b
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aB
	Z = Fn10003(m, b+400)
	a = m.M
	if Z == 0 {
		goto b
	}
	goto e
f:
	x = 0
	bw = *(*float64)(unsafe.Add(a, uint32(l1)))
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aE == 7 {
		goto v
	}
	g = x
w:
	if g == 0 {
		h = x
		goto x
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = ab
x:
	if h == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[33])))
	if int32(uint32(q)>>16) != h {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	y = c + ac
	z = q & 65535
	A = z << 3
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aF
	bx = *(*float64)(unsafe.Add(a, uint32(y+A+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bx
y:
	J = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = J
	aI = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aI
	if base.I32_wrap_i64(J) != 72 {
		goto z
	}
	by = *(*float64)(unsafe.Add(a, uint32(b)+512))
	ae = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(by))+12))
	if ae == 0 {
		goto A
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aK
	Fn10157(m, b+496, b+288, 111680, 4183440)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aQ
	Fn9870(m, b+464, b+272, b+256, b+240)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
o:
	if I == 0 {
		goto g
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aD
	aa = Fn10003(m, b+384)
	a = m.M
	if aa == 0 {
		goto g
	}
	goto f
v:
	g = base.I32_trunc_sat_f64_u(bw)
	goto w
i:
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aH
	Fn9162(m, b+464, b+368, 441984, 4183368)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto y
z:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aX
	Fn10157(m, b+480, b+352, 111680, 6235872)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a3
	Fn9870(m, b+464, b+336, b+320, b+304)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
A:
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	i = Fn10049(m, ah, 72)
	a = m.M
	j = c + i
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = i + 16
	B = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = B
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aS
	Fn10109(m, i, B, b+224)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(i)
	K = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = K
	aT = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aV
	Fn9301(m, b+464, b+208, b+192)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
p:
	k = base.I32_trunc_sat_f64_u(bz)
	goto q
h:
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a7
	Fn9162(m, b+464, b+176, 464968, 4183512)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto s
t:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bn
	Fn10157(m, b+480, b+160, 111680, 6235944)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bt
	Fn9870(m, b+464, b+144, b+128, b+112)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
u:
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	n = Fn10049(m, ar, 72)
	a = m.M
	o = c + n
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	G = 16
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = n + G
	H = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bi
	Fn10109(m, n, H, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(n)
	N = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	bj = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b))) = bl
	Fn9301(m, b+464, b+G, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4481(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var H, a, I, J, K, L, N, O, P, n, o, Q, R, S, T, U int32
	var e, V, W, X, Y, f, Z, aa, ab, ac, ad, g, ae, af, ag, h int32
	var ah int32
	var c, ai, aj, ak, al, am, an, ao, ap, p, aq, ar, as, at, au, av int64
	var aw, ax, ay, az, aA, aB, q, aC, aD, r, aE, aF, aG, aH, aI, aJ int64
	var aK, aL, aM, aN, aO, s, i, aP, aQ, aR, aS, aT, t, aU, aV, aW int64
	var aX, aY, aZ, a0, u, j, a1, a2, a3, a4, a5, k, a6, a7, a8, a9 int64
	var ba, bb, bc, bd int64
	var v, w, x, y, d, z, A, B, C, D, E, F, l, G float64
	H = m.G0
	a = H - 2480
	m.G0 = a
	if 33030144 <= uint32(a+416) {
		goto e
	}
	I = *(*int32)(unsafe.Add(b, _consts[8]))
	if uint32(I-(a+416)) < 131073 {
		goto e
	}
	Fn8678(m, a+416)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = c
	ai = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aj
	Fn10157(m, a+400, a+336, 471712, 4299288)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(b, uint32(a)+408))
	switch L + -11 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
	ao = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ap
	Fn10157(m, a+2464, a+288, 293344, 4299360)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
f:
	v = *(*float64)(unsafe.Add(b, uint32(a)+2464))
	p = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	if p != 1 {
		goto s
	}
	n = base.F64_eq(v, float64(0))
	if n != 0 {
		goto g
	}
	if n != 0 {
		goto t
	}
	w = float64(0)
u:
	d = w
b:
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+384)) = d
	z = float64(0)
	if base.F64_gt(d, z)|base.F64_lt(d, z) != 1 {
		goto v
	}
	aC = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aD
	Fn10157(m, a+2464, a+208, 473552, 4299576)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = r
	aE = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aE
	switch base.I32_wrap_i64(r) + -11 {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
	aL = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aM
	Fn10157(m, a+2464, a+160, 293344, 4299648)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = aO
h:
	A = *(*float64)(unsafe.Add(b, uint32(a)+352))
	s = *(*int64)(unsafe.Add(b, uint32(a)+360))
	if s != 1 {
		goto y
	}
	f = base.F64_eq(A, float64(0))
i:
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+384)) = base.F64_convert_i32_u(f)
v:
	i = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = i
	aP = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aP
	if 1 < uint64(i+-1) {
		goto z
	}
	B = *(*float64)(unsafe.Add(b, uint32(a)+384))
	C = float64(0)
	if base.F64_gt(B, C)|base.F64_lt(B, C) == 1 {
		goto j
	}
c:
	j = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = j
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = a1
	if 1 < uint64(j+-1) {
		goto A
	}
	E = *(*float64)(unsafe.Add(b, uint32(a)+368))
	F = float64(0)
	if base.F64_gt(E, F)|base.F64_lt(E, F) == 1 {
		goto k
	}
d:
	ah = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if ah == 0 {
		goto B
	}
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bb
	Fn10004(m, l0, a+16, a)
	b = m.M
C:
	m.G0 = a + 2480
	return
a:
	return
q:
	am = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = an
	Fn8796(m, a+2464, a+320)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto f
r:
	ak = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = al
	Fn8760(m, a+2464, a+304)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto f
g:
	aq = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = ar
	Fn10157(m, a+384, a+272, 471728, 4299432)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(b, uint32(a)+392))
	switch R + -11 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
	ay = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = az
	Fn10157(m, a+2464, a+224, 293344, 4299504)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aB
l:
	y = *(*float64)(unsafe.Add(b, uint32(a)+368))
	q = *(*int64)(unsafe.Add(b, uint32(a)+376))
	if q != 1 {
		goto F
	}
	e = base.F64_eq(y, float64(0))
m:
	d = base.F64_convert_i32_u(e)
	goto b
s:
	if base.I32_wrap_i64(p) != 1 {
		d = float64(0)
		goto b
	}
	o = base.I32_trunc_sat_f64_u(v)
	if o == 0 {
		goto g
	}
	if o != 0 {
		goto G
	}
	x = float64(1)
H:
	d = x
	goto b
t:
	w = float64(1)
	goto u
G:
	x = float64(0)
	goto H
D:
	au = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = av
	Fn8796(m, a+2464, a+256)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = ax
	goto l
E:
	as = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = at
	Fn8760(m, a+368, a+240)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto l
F:
	if base.I32_wrap_i64(q) != 1 {
		e = 0
		goto m
	}
	e = base.B2i32(base.I32_trunc_sat_f64_u(y) == 0)
	goto m
w:
	aH = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aI
	Fn8796(m, a+2464, a+192)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = aK
	goto h
x:
	aF = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aG
	Fn8760(m, a+352, a+176)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto h
y:
	if base.I32_wrap_i64(s) != 1 {
		f = 0
		goto i
	}
	f = base.B2i32(base.I32_trunc_sat_f64_u(A) == 0)
	goto i
j:
	aS = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aT
	Fn10157(m, a+2464, a+128, 473568, 4299720)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = t
	aU = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = aU
	switch base.I32_wrap_i64(t) + -11 {
	case 0:
		goto I
	case 1:
		goto J
	default:
	}
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = a0
	Fn10157(m, a+2464, a+80, 293344, 4299792)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
n:
	D = *(*float64)(unsafe.Add(b, uint32(a)+2464))
	u = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	if u != 1 {
		goto K
	}
	g = base.F64_eq(D, float64(0))
o:
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+368)) = base.F64_convert_i32_u(g)
	goto c
z:
	if i == 0 {
		goto c
	}
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aR
	Z = Fn10003(m, a+144)
	b = m.M
	if Z == 0 {
		goto c
	}
	goto j
I:
	aX = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aY
	Fn8796(m, a+2464, a+112)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto n
J:
	aV = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aW
	Fn8760(m, a+2464, a+96)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto n
K:
	if base.I32_wrap_i64(u) != 1 {
		g = 0
		goto o
	}
	g = base.B2i32(base.I32_trunc_sat_f64_u(D) == 0)
	goto o
k:
	a4 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = a5
	Fn10157(m, a+2464, a+48, 473592, 4299864)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	l = *(*float64)(unsafe.Add(b, uint32(a)+2464))
	k = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = k
	*(*float64)(unsafe.Add(b, uint32(a)+2464)) = l
	if 1 < uint64(k+-1) {
		goto L
	}
	G = float64(0)
	h = base.F64_gt(l, G) | base.F64_lt(l, G) ^ 1
p:
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+352)) = base.F64_convert_i32_u(h)
	goto d
A:
	if j == 0 {
		goto d
	}
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = a3
	ae = Fn10003(m, a+64)
	b = m.M
	if ae == 0 {
		goto d
	}
	goto k
L:
	if base.B2i32(k == 0) != 0 {
		h = 1
		goto p
	}
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = a7
	ag = Fn10003(m, a+32)
	b = m.M
	h = base.B2i32(ag == 0)
	goto p
B:
	bc = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(l0))) = bd
	goto C
}
func Fn4637(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, b, F, G, H, I, j, g, J, e, d, K, h, L, n, N int32
	var O, P, Q, R, S, o, T, U, V, W, X, Y, Z, aa, ab, ac int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, p int32
	var c, k, f, l, q, aI, aJ, aK, aL, aM int32
	var r, s, aN, aO, aP, t, u, aQ, aR, aS, aT, aU, aV, aW, aX, aY int64
	var v, i, aZ, w, x, y, z, a0, a1, a2, A, a3, a4, a5, a6, B int64
	var a7, a8, a9, ba, C, D, bb, bc float64
	_ = H
	E = m.G0
	b = E - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(F-(b+336)) < 131073 {
		goto b
	}
	Fn8678(m, b+336)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[6]))
	j = 2
	g = Fn10114(m, l1, j)
	a = m.M
	J = Fn10113(m, I+1160, g)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	d = g + e
	K = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(K)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = base.F64_convert_i32_u(J)
	Fn10056(m, g)
	a = m.M
	Fn9120(m, b+304, j)
	a = m.M
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+304))
	h = e + base.I32_trunc_sat_f64_u(a7)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4607182418800017408
	L = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(L)
	n = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[35])))
	if n != 0 {
		goto c
	}
	N = Fn10115(m, 212648)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(N)
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	aN = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aP
	Fn9394(m, b+320, b+192, 2190336, b+176)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
d:
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	u = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = u
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	aS = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aT
	Fn9304(m, b+320, b+160, b+144, b+128)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	aU = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aU
	a8 = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = a8
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q == 0 {
		goto e
	}
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aY
	Fn9166(m, b+240, b+112, 6328, b+96, 2932800, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	o = e + S
	v = int64(*(*uint8)(unsafe.Add(a, uint32(o)+160)))
	a9 = *(*float64)(unsafe.Add(a, uint32(o)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = v
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aZ
	Fn9881(m, b+240, b+80, b+64)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	ba = *(*float64)(unsafe.Add(a, uint32(b)+240))
	w = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = ba
	if uint32(base.I32_wrap_i64(w)) < 3 {
		goto f
	}
	Fn10056(m, g)
	a = m.M
f:
	U = Fn10115(m, 212696)
	a = m.M
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = x
	C = base.F64_convert_i32_u(U)
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = C
	V = Fn10115(m, 212720)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = x
	D = base.F64_convert_i32_u(V)
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = D
	W = Fn10115(m, 212744)
	a = m.M
	X = Fn10115(m, 212768)
	a = m.M
	Y = Fn10115(m, 212792)
	a = m.M
	Z = Fn10115(m, 212816)
	a = m.M
	aa = Fn10115(m, 212840)
	a = m.M
	ab = Fn10115(m, 212864)
	a = m.M
	ac = Fn10115(m, 212888)
	a = m.M
	ad = Fn10115(m, 212912)
	a = m.M
	ae = Fn10115(m, 212936)
	a = m.M
	af = Fn10115(m, 212960)
	a = m.M
	ag = Fn10115(m, 212984)
	a = m.M
	ah = Fn10115(m, 213008)
	a = m.M
	ai = Fn10115(m, 213032)
	a = m.M
	aj = Fn10115(m, 213056)
	a = m.M
	ak = Fn10115(m, 213080)
	a = m.M
	al = Fn10115(m, 213104)
	a = m.M
	am = Fn10115(m, 213128)
	a = m.M
	an = Fn10115(m, 213152)
	a = m.M
	ao = Fn10115(m, 213176)
	a = m.M
	ap = Fn10115(m, 213200)
	a = m.M
	aq = Fn10115(m, 213224)
	a = m.M
	ar = Fn10115(m, 213256)
	a = m.M
	as = Fn10115(m, 213288)
	a = m.M
	at = Fn10115(m, 213312)
	a = m.M
	au = Fn10115(m, 213336)
	a = m.M
	av = Fn10115(m, 213360)
	a = m.M
	aw = Fn10115(m, 213384)
	a = m.M
	ax = Fn10115(m, 213408)
	a = m.M
	ay = Fn10115(m, 213432)
	a = m.M
	az = Fn10115(m, 213456)
	a = m.M
	aA = Fn10115(m, 213480)
	a = m.M
	aB = Fn10115(m, 213504)
	a = m.M
	aC = Fn10115(m, 213528)
	a = m.M
	aD = Fn10115(m, 213552)
	a = m.M
	aE = Fn10115(m, 213576)
	a = m.M
	aF = Fn10115(m, 213600)
	a = m.M
	aG = Fn10115(m, 213624)
	a = m.M
	aH = Fn10115(m, 213648)
	a = m.M
	p = 40
	Fn9120(m, b+288, p)
	a = m.M
	bb = *(*float64)(unsafe.Add(a, uint32(b)+288))
	c = e + base.I32_trunc_sat_f64_u(bb)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = D
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = C
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = base.F64_convert_i32_u(W)
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = base.F64_convert_i32_u(X)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = base.F64_convert_i32_u(Y)
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = base.F64_convert_i32_u(Z)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = base.F64_convert_i32_u(aa)
	*(*float64)(unsafe.Add(a, uint32(c)+80)) = base.F64_convert_i32_u(ab)
	*(*float64)(unsafe.Add(a, uint32(c)+96)) = base.F64_convert_i32_u(ac)
	y = 5208492444341520456
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = y
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = base.F64_convert_i32_u(ad)
	*(*float64)(unsafe.Add(a, uint32(c)+112)) = base.F64_convert_i32_u(ae)
	*(*float64)(unsafe.Add(a, uint32(c)+120)) = base.F64_convert_i32_u(af)
	k = 1212696648
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = k
	*(*float64)(unsafe.Add(a, uint32(c)+128)) = base.F64_convert_i32_u(ag)
	f = 72
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(c)+136)) = base.F64_convert_i32_u(ah)
	*(*float64)(unsafe.Add(a, uint32(c)+144)) = base.F64_convert_i32_u(ai)
	l = 18504
	*(*uint16)(unsafe.Add(a, uint32(c)+93)) = uint16(l)
	*(*float64)(unsafe.Add(a, uint32(c)+152)) = base.F64_convert_i32_u(aj)
	*(*float64)(unsafe.Add(a, uint32(c)+168)) = base.F64_convert_i32_u(ak)
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(c)+176)) = base.F64_convert_i32_u(al)
	*(*float64)(unsafe.Add(a, uint32(c)+184)) = base.F64_convert_i32_u(am)
	*(*float64)(unsafe.Add(a, uint32(c)+192)) = base.F64_convert_i32_u(an)
	*(*float64)(unsafe.Add(a, uint32(c)+200)) = base.F64_convert_i32_u(ao)
	*(*float64)(unsafe.Add(a, uint32(c)+208)) = base.F64_convert_i32_u(ap)
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = y
	*(*float64)(unsafe.Add(a, uint32(c)+216)) = base.F64_convert_i32_u(aq)
	*(*float64)(unsafe.Add(a, uint32(c)+224)) = base.F64_convert_i32_u(ar)
	*(*float64)(unsafe.Add(a, uint32(c)+240)) = base.F64_convert_i32_u(as)
	*(*float64)(unsafe.Add(a, uint32(c)+248)) = base.F64_convert_i32_u(at)
	*(*uint16)(unsafe.Add(a, uint32(c)+232)) = uint16(l)
	*(*float64)(unsafe.Add(a, uint32(c)+256)) = base.F64_convert_i32_u(au)
	*(*uint8)(unsafe.Add(a, uint32(c)+234)) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(c)+264)) = base.F64_convert_i32_u(av)
	*(*float64)(unsafe.Add(a, uint32(c)+272)) = base.F64_convert_i32_u(aw)
	*(*int32)(unsafe.Add(a, uint32(c)+235)) = k
	*(*float64)(unsafe.Add(a, uint32(c)+280)) = base.F64_convert_i32_u(ax)
	*(*float64)(unsafe.Add(a, uint32(c)+288)) = base.F64_convert_i32_u(ay)
	*(*float64)(unsafe.Add(a, uint32(c)+296)) = base.F64_convert_i32_u(az)
	*(*float64)(unsafe.Add(a, uint32(c)+312)) = base.F64_convert_i32_u(aA)
	*(*uint8)(unsafe.Add(a, uint32(c)+239)) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(c)+320)) = base.F64_convert_i32_u(aB)
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = k
	*(*float64)(unsafe.Add(a, uint32(c)+328)) = base.F64_convert_i32_u(aC)
	*(*float64)(unsafe.Add(a, uint32(c)+336)) = base.F64_convert_i32_u(aD)
	*(*float64)(unsafe.Add(a, uint32(c)+344)) = base.F64_convert_i32_u(aE)
	*(*float64)(unsafe.Add(a, uint32(c)+352)) = base.F64_convert_i32_u(aF)
	*(*uint16)(unsafe.Add(a, uint32(c)+308)) = uint16(l)
	*(*float64)(unsafe.Add(a, uint32(c)+360)) = base.F64_convert_i32_u(aG)
	*(*uint8)(unsafe.Add(a, uint32(c)+310)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(c)+311)) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(c)+368)) = base.F64_convert_i32_u(aH)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[36])))
	if q != 0 {
		goto g
	}
	aI = Fn10115(m, 213672)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(aI)
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a2
	Fn9394(m, b+240, b+48, 2190408, b+32)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
h:
	A = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = A
	bc = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = bc
	if A == 0 {
		goto i
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a6
	Fn9166(m, b+240, b+16, 212688, b, 2932872, 1)
	a = m.M
	aK = m.ExcPending
	if aK == 0 {
		B = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
		*(*int64)(unsafe.Add(a, uint32(l0))) = B
		m.G0 = b + 2384
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(n)
	goto d
i:
	Fn10017(m, 42, 96824)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 96824)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(q)
	goto h
}
func Fn4874(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ai, b, aj, ak, t, c, d, al, e, o, am, u, v, w, an, ao int32
	var x, f, ap, g, p, aq, y, z, A, ar, as, B, h, at, i, q int32
	var au, C, D, E, av, aw, ax, F, j, ay, k, r, az, G, H, I int32
	var aA, aB, aC, J, l, aD, n, s, aE, K, L, N, aF, aG, aH int32
	var O, aI, aJ, aK, aL, P, Q, R, S, aM, aN, aO, aP, aQ, aR, T int64
	var U, V, W, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int64
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, X, Y, Z, aa, ab int64
	var ac, bg, bh, bi, bj, bk, bl, bm, bn, ad, ae, af, ag, bo, bp, bq int64
	var br, ah int64
	var bs, bt, bu, bv, bw, bx, by, bz, bA, bB float64
	ai = m.G0
	b = ai - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(aj-(b+512)) < 131073 {
		goto b
	}
	Fn8678(m, b+512)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
b:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = O
	t = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bs = *(*float64)(unsafe.Add(a, uint32(l2)))
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aI == 7 {
		goto h
	}
	d = t
i:
	if d == 0 {
		e = t
		goto j
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = al
j:
	if e == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[37])))
	if int32(uint32(o)>>16) != e {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	u = c + am
	v = o & 65535
	w = v << 3
	aJ = int64(*(*uint8)(unsafe.Add(a, uint32(u+v+w&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aJ
	bt = *(*float64)(unsafe.Add(a, uint32(u+w+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bt
k:
	P = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = Q
	R = 4633641066610819072
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = R
	S = 1
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = P
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aM
	Fn9870(m, b+464, b+352, b+336, b+320)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	x = 0
	bu = *(*float64)(unsafe.Add(a, uint32(l2)))
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aO == 7 {
		goto l
	}
	f = x
m:
	if f == 0 {
		g = x
		goto n
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = ap
n:
	if g == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[38])))
	if int32(uint32(p)>>16) != g {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	y = c + aq
	z = p & 65535
	A = z << 3
	aP = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aP
	bv = *(*float64)(unsafe.Add(a, uint32(y+A+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bv
o:
	T = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = U
	V = 4631811479262199808
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = V
	W = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = T
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aS
	Fn9870(m, b+464, b+288, b+272, b+256)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	B = 0
	bw = *(*float64)(unsafe.Add(a, uint32(l2)))
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aU == 7 {
		goto p
	}
	h = B
q:
	if h == 0 {
		i = B
		goto r
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = at
r:
	if i == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[39])))
	if int32(uint32(q)>>16) != i {
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	C = c + au
	D = q & 65535
	E = D << 3
	aV = int64(*(*uint8)(unsafe.Add(a, uint32(C+D+E&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aV
	bx = *(*float64)(unsafe.Add(a, uint32(C+E+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bx
s:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a1
	Fn10157(m, b+480, b+224, 368, 3971976)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a4
	Fn9870(m, b+464, b+208, b+192, b+176)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	F = 0
	by = *(*float64)(unsafe.Add(a, uint32(l2)))
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a8 == 7 {
		goto t
	}
	j = F
u:
	if j == 0 {
		k = F
		goto v
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = ay
v:
	if k == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[40])))
	if int32(uint32(r)>>16) != k {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	G = c + az
	H = r & 65535
	I = H << 3
	a9 = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a9
	bz = *(*float64)(unsafe.Add(a, uint32(G+I+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bz
w:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bf
	Fn10157(m, b+464, b+144, 128032, 3972120)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = Y
	Z = 4683535255011852288
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Z
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aa
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ab
	ac = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ac
	bg = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	Fn9933(m, b+464, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	J = 0
	bA = *(*float64)(unsafe.Add(a, uint32(l2)))
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bk == 7 {
		goto x
	}
	l = J
y:
	if l == 0 {
		n = J
		goto z
	}
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = aD
z:
	if n == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[41])))
	if int32(uint32(s)>>16) != n {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	K = c + aE
	L = s & 65535
	N = L << 3
	bl = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bl
	bB = *(*float64)(unsafe.Add(a, uint32(K+N+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bB
A:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ae
	af = 4633922541587529728
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = af
	ag = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ad
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = af
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bo
	Fn9870(m, b+464, b+32, b+16, b)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aH == 0 {
		goto B
	}
	bq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = br
C:
	m.G0 = b + 2560
	return
a:
	return
h:
	d = base.I32_trunc_sat_f64_u(bs)
	goto i
c:
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aL
	Fn9162(m, b+464, b+368, 444056, 3971760)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto k
l:
	f = base.I32_trunc_sat_f64_u(bu)
	goto m
d:
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aR
	Fn9162(m, b+464, b+304, 444056, 3971832)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto o
p:
	h = base.I32_trunc_sat_f64_u(bw)
	goto q
e:
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aX
	Fn9162(m, b+464, b+240, 443768, 3971904)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto s
t:
	j = base.I32_trunc_sat_f64_u(by)
	goto u
f:
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bb
	Fn9162(m, b+464, b+160, 442120, 3972048)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto w
x:
	l = base.I32_trunc_sat_f64_u(bA)
	goto y
g:
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bn
	Fn9162(m, b+464, b+48, 444056, 3972192)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto A
B:
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(l0))) = ah
	goto C
}
func Fn5167(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, b, v, w, x, y, k, d, e, z, f, g, A, l, n, o int32
	var B, p, C, D, E, q, F, G, H, I, J, r, K, L, N, O int32
	var P int32
	var c, Q, R, S, T, U, V, W, X, h, Y, Z, aa, ab, ac, ad int64
	var i, s, t, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int64
	var ar, as, at, au, av, j float64
	u = m.G0
	b = u - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(v-(b+288)) < 131073 {
		goto c
	}
	Fn8678(m, b+288)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if x != 81 {
		goto h
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	Fn9177(m, b+272, b+144)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
i:
	h = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if h == 0 {
		goto d
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+272))
	p = base.I32_trunc_sat_f64_u(at)
	if h != 7 {
		goto j
	}
	if p == 0 {
		goto d
	}
j:
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Z
	Fn10157(m, b+240, b+128, 125312, 3750720)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ab
	Fn9067(m, b+256, b+112)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ad
	au = *(*float64)(unsafe.Add(a, uint32(b)+256))
	i = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if base.I32_wrap_i64(i) != 4 {
		goto k
	}
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	t = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	Fn9085(m, b+224, b+96)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+232))
	q = base.B2i32(ae == 1)
l:
	if i != 1 {
		goto e
	}
	if q == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 1
	av = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_add(au, av)
m:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if G == 0 {
		goto n
	}
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = am
	Fn9166(m, b+192, b+48, 125312, b+32, 3750792, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if base.I32_wrap_i64(h) != 195 {
		goto b
	}
	if i != 1 {
		goto b
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+256))
	if base.F64_ge(j, float64(0)) == 0 {
		goto b
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	r = J + p
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	if base.F64_lt(j, base.F64_convert_i32_s(K)) == I {
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(r+base.I32_trunc_sat_f64_u(j))+4)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(L)
f:
	m.G0 = b + 2336
	return
a:
	return
h:
	k = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	ar = *(*float64)(unsafe.Add(a, uint32(l1)))
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if S == 7 {
		goto o
	}
	e = k
p:
	if e == 0 {
		f = k
		goto q
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = z
q:
	if f == 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[42])))
	if int32(uint32(g)>>16) != f {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	l = d + A
	n = g & 65535
	o = n << 3
	T = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = T
	as = *(*float64)(unsafe.Add(a, uint32(l+o+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = as
r:
	W = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = X
	goto i
o:
	e = base.I32_trunc_sat_f64_u(ar)
	goto p
g:
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = V
	Fn9162(m, b+192, b+160, 436512, 3750648)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto r
n:
	Fn10017(m, 42, 96824)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn10017(m, 42, 97192)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = 4607182418800017408
	q = 1
	goto l
e:
	af = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	Fn9558(m, b+208, b+80, b+64)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto m
b:
	an = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	Fn9869(m, l0, b+16, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn5263(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var Q, b, R, S, k, T, U, V, t, u, l, W, X, Y, Z, aa int32
	var v, c, ab, ac, ad, w, ae, af, ag, ah, ai, aj, ak, al, am, an int32
	var ao, ap int32
	var e, aq, ar, as, at, n, x, au, av, aw, ax, ay, y, az, aA, z int64
	var aB, A, B, C, aC, aD, aE, aF, aG, aH, o, aI, d, aJ, p, D int64
	var aK, aL, q, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int64
	var aZ, a0, a1, a2, E, g, h, a3, a4, F, G, a5, a6, H, a7, a8 int64
	var a9, ba, bb, bc, bd, be, bf, I, J, bg, bh, bi, bj, K, L, bk int64
	var bl, N int64
	var bm, bn, r, bo, bp, f, bq, O, br, s, i, j, P, bs float64
	Q = m.G0
	b = Q - 2560
	m.G0 = b
	if 33030144 <= uint32(b+496) {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(R-(b+496)) < 131073 {
		goto g
	}
	Fn8678(m, b+496)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
g:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k != 72 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	bm = *(*float64)(unsafe.Add(a, uint32(l3)))
	U = *(*int32)(unsafe.Add(a, uint32(T+base.I32_trunc_sat_f64_u(bm))))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(U)
n:
	as = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = at
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	bn = *(*float64)(unsafe.Add(a, uint32(l3)))
	u = base.I32_trunc_sat_f64_u(bn)
	l = t + u
	r = float64(0)
	n = 7
o:
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = 0
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = x
	au = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if au != x {
		goto p
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+464))
	if base.F64_gt(bo, float64(0)) != 0 {
		goto h
	}
	j = r
	h = n
d:
	if base.I32_wrap_i64(h) != 7 {
		goto q
	}
	if base.I32_trunc_sat_f64_u(j) == 0 {
		goto b
	}
q:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a4
	Fn10157(m, b+2544, b+144, 128016, 2992632)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = F
	a5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a6
	Fn10157(m, b+2544, b+128, 128016, 2992704)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	H = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = P
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if a7 != 1 {
		goto i
	}
	if H != 1 {
		goto i
	}
	bs = *(*float64)(unsafe.Add(a, uint32(b)+448))
	if base.F64_gt(bs, P) != 0 {
		goto b
	}
r:
	bi = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bj
	Fn10157(m, b+2544, b+80, 134080, 2993064)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = L
	bk = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	Fn5260(m, b+2544, b+64, b+48)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
s:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	m.G0 = b + 2560
	return
a:
	return
m:
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ar
	Fn9872(m, b+448, b+368)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto n
t:
	j = i
	h = g
	goto d
h:
	y = int64(*(*uint32)(unsafe.Add(a, uint32(b)+472)))
	if y == 1 {
		A = y
		goto u
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aA
	Fn9067(m, b+2544, b+320)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = z
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aB
	A = z & 4294967295
u:
	if base.I32_wrap_i64(A) != 4 {
		goto v
	}
	B = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = B
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = C
	Fn9085(m, b+416, b+304)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aF
	Fn9070(m, b+2544, 1, b+288, b+272)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aH
w:
	o = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = o
	aI = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aI
	if k != 72 {
		goto x
	}
	if o != 1 {
		goto e
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+448))
	if base.F64_gt(f, float64(-1)) == 0 {
		goto j
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto j
	}
	c = base.I32_trunc_sat_f64_u(f)
y:
	if 2147483646 < uint32(c) {
		goto k
	}
	if base.F64_ne(f, base.F64_convert_i32_u(c)) != 0 {
		goto k
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(ab) <= uint32(c) {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(ac) <= uint32(c) {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d = *(*int64)(unsafe.Add(a, uint32(t+ad+c<<3)))
	if d == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(d) {
		goto z
	}
	s = base.F64_reinterpret_i64(d)
	q = 1
l:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = s
f:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a2
	E = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = E
	i = *(*float64)(unsafe.Add(a, uint32(b)+480))
	g = E & 4294967295
	if g != 7 {
		j = i
		h = g
		goto d
	}
	if base.I32_trunc_sat_f64_u(i) == 0 {
		r = i
		n = g
		goto o
	}
	goto t
p:
	av = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ay
	W = Fn10149(m, b+352, b+336)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 1 {
		j = r
		h = n
		goto d
	}
	goto h
v:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 1
	bp = *(*float64)(unsafe.Add(a, uint32(b)+464))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_add(bp, float64(-1))
	goto w
e:
	aW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aZ
	Fn9878(m, b+2544, b+224, b+208)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a1
	goto f
x:
	if k&-129 != 67 {
		goto e
	}
	if o != 1 {
		goto e
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aT
	Fn9060(m, b+2544, b+256, b+240)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aV
	goto f
j:
	if base.F64_gt(f, float64(0)) != 0 {
		goto A
	}
	v = 0
B:
	c = v
	goto y
A:
	v = -1
	goto B
k:
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aP
	Fn9878(m, b+432, b+192, b+176)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto f
c:
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(u)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	aK = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aK
	Fn9424(m, b+2544, b+160, c)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	br = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	s = br
	q = aL
	goto l
z:
	if d&4398046511104 == 0 {
		goto C
	}
	w = b + 2544
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(w))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	bq = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	O = bq
	p = aJ
D:
	if base.I32_wrap_i64(p) != 0 {
		s = O
		q = p
		goto l
	}
	goto c
C:
	O = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	p = int64(uint64(d)>>43) & 255
	goto D
b:
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bf
	Fn10157(m, b+2544, b+32, 134080, 2992992)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = J
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bh
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn5262(m, b+2544, b+16, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto s
i:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bb
	ak = Fn10149(m, b+112, b+96)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 1 {
		goto r
	}
	goto b
	goto b
}
func Fn5301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var J, a, K, L, N, O, P, Q, R, S, h, d, i, T, U, V int32
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, c, ai, j, aj int32
	var ak int32
	var k, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, l int64
	var n, az, aA, aB, aC, o, aD, aE, aF, p, aG, aH, aI, q, r, s int64
	var t, u, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, v, w, aU int64
	var aV, x, aW, aX, aY, aZ, y, z, a0, a1, a2, a3, e, f, A, B int64
	var a4, a5, a6, a7, a8, a9, C, D, ba, bb, E, bc, bd, F, be, bf int64
	var bg, bh, bi int64
	var g, G, H, I, bj float64
	J = m.G0
	a = J - 2896
	m.G0 = a
	if 33030144 <= uint32(a+848) {
		goto b
	}
	K = *(*int32)(unsafe.Add(b, _consts[8]))
	if uint32(K-(a+848)) < 131073 {
		goto b
	}
	Fn8678(m, a+848)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = k
	al = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = al
	am = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = am
	Fn10157(m, a+832, a+560, 594824, 4554744)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = ao
	Fn10157(m, a+816, a+544, 596736, 4554816)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = aq
	Fn10157(m, a+800, a+528, 268120, 4554888)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = au
	Fn5302(m, a+784, l1, a+512, a+496)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = ay
	Fn10157(m, a+768, a+480, 594824, 4557264)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = l
	n = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = l
	az = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = aA
	Fn10157(m, a+752, a+464, 430656, 4557336)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	h = 0
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	i = Fn10106(m, h, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+i))) = h
	aB = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aC
	Fn10157(m, a+736, a+448, 263232, 4557408)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	g = base.F64_convert_i32_u(i)
	*(*float64)(unsafe.Add(b, uint32(a)+672)) = g
	o = 72
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = o
	aD = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aF
	Fn9212(m, a+768, a+432, a+416)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+656)) = g
	p = 72
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = p
	aG = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aI
	Fn9212(m, a+768, a+400, a+384)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+720)) = g
	q = 72
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = q
	r = 4680770533023809536
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = r
	s = 6
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = s
	t = 0
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = t
	u = 7
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = q
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = aJ
	Fn9121(m, a+704, a+368, a+352, a+336)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aR
	Fn3500(m, a+768, l1, a+320, a+304, a+288, a+272)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aT
	Fn10157(m, a+608, a+256, 596896, 4557480)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = v
	aU = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aV
	Fn9881(m, a+592, a+240, a+224)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+600))
	if 1 < uint64(x+-1) {
		goto e
	}
	G = *(*float64)(unsafe.Add(b, uint32(a)+592))
	H = float64(0)
	if base.F64_gt(G, H)|base.F64_lt(G, H) == 1 {
		goto c
	}
d:
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = a9
	Fn10157(m, a+608, a+64, 220952, 4557768)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = C
	ba = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bb
	Fn9881(m, a+608, a+48, a+32)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = E
	I = *(*float64)(unsafe.Add(b, uint32(a)+608))
	*(*float64)(unsafe.Add(b, uint32(a)+832)) = I
	Fn9120(m, a+608, 2)
	b = m.M
	bc = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = bd
	bj = *(*float64)(unsafe.Add(b, uint32(a)+816))
	c = d + base.I32_trunc_sat_f64_u(bj)
	*(*uint8)(unsafe.Add(b, uint32(c)+16)) = uint8(E)
	*(*float64)(unsafe.Add(b, uint32(c)+24)) = I
	ai = 1
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(ai)
	j = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[43])))
	if j != 0 {
		goto f
	}
	aj = Fn10115(m, 596936)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+576)) = base.F64_convert_i32_u(aj)
	F = 72
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = F
	be = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a))) = bg
	Fn9394(m, a+608, a+16, 2350680, a)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
g:
	bh = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(l0))) = bi
h:
	m.G0 = a + 2896
	return
a:
	return
c:
	aY = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aZ
	Fn10157(m, a+608, a+192, 596912, 4557552)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = y
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = a1
	Fn9881(m, a+688, a+176, a+160)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = a3
	Fn10157(m, a+608, a+144, 262976, 4557624)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = e
	f = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = e
	Fn10157(m, a+608, a+128, 221328, 4557696)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = A
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = a7
	Fn9870(m, a+608, a+112, a+96, a+80)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	goto h
e:
	if x == 0 {
		goto d
	}
	aW = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aX
	aa = Fn10003(m, a+208)
	b = m.M
	if aa == 0 {
		goto d
	}
	goto c
f:
	*(*uint16)(unsafe.Add(b, uint32(c)+6)) = uint16(j)
	goto g
}
func Fn5531(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ad, b, ae, af, v, c, e, ag, f, n, ah, w, x, y, ai, aj int32
	var z, ak, al, o, A, B, C, am, g, p, an, D, E, F, ao, ap int32
	var aq, ar, as, at, G, h, au, i, q, av, H, I, J, aw, ax, K int32
	var j, ay, k, r, az, L, N, O, aA, aB, l int32
	var d, aC, aD, aE, aF, P, Q, aG, aH, R, aI, aJ, aK, aL, aM, aN int64
	var aO, aP, aQ, aR, aS, aT, S, T, aU, aV, U, aW, aX, aY, aZ, a0 int64
	var a1, V, W, s, t, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, X int64
	var Y, bc, bd, be, bf, bg, bh, Z, aa, bi, bj, bk, bl, bm, bn int64
	var bo, bp, bq, br, u, bs, ab, ac, bt, bu, bv, bw float64
	ad = m.G0
	b = ad - 2576
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(ae-(b+528)) < 131073 {
		goto b
	}
	Fn8678(m, b+528)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	v = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bo = *(*float64)(unsafe.Add(a, uint32(l2)))
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aC == 7 {
		goto k
	}
	e = v
l:
	if e == 0 {
		f = v
		goto m
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = ag
m:
	if f == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[44])))
	if int32(uint32(n)>>16) != f {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	w = c + ah
	x = n & 65535
	y = x << 3
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aD
	bp = *(*float64)(unsafe.Add(a, uint32(w+y+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = bp
n:
	P = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = P
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aH
	Fn9900(m, b+512, b+272, b+256)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = R
	aI = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aI
	z = b + 512
	if base.I32_wrap_i64(R) != 0 {
		l = z
		goto d
	}
	bq = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.I32_trunc_sat_f64_u(bq) != 0 {
		l = z
		goto d
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aK
	Fn5521(m, b+496, l1, b+240)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aM
	Fn10157(m, b+464, b+224, 3152, 6002664)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	br = *(*float64)(unsafe.Add(a, uint32(l2)))
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aQ == 7 {
		goto o
	}
	o = 0
p:
	A = c + o
	B = b + 320
	u = float64(0)
q:
	C = 0
	if o == C {
		g = C
		goto r
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(A)+6)))
	g = am
r:
	if g == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+6002736+g<<2&28)))
	if int32(uint32(p)>>16) != g {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(A)+12))
	D = c + an
	E = p & 65535
	F = E << 3
	aR = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aR
	bs = *(*float64)(unsafe.Add(a, uint32(D+F+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = bs
s:
	S = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = S
	aU = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aV
	Fn9886(m, b+384, b+192, b+176)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if 1 < uint64(U+-1) {
		goto t
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+384))
	ac = float64(0)
	if base.F64_gt(ab, ac)|base.F64_lt(ab, ac) == 1 {
		goto f
	}
g:
	G = 0
	bt = *(*float64)(unsafe.Add(a, uint32(l2)))
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a8 == 7 {
		goto u
	}
	h = G
v:
	if h == 0 {
		i = G
		goto w
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = au
w:
	if i == 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[45])))
	if int32(uint32(q)>>16) != i {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	H = c + av
	I = q & 65535
	J = I << 3
	a9 = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a9
	bu = *(*float64)(unsafe.Add(a, uint32(H+J+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = bu
x:
	X = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	bc = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bd
	Fn9887(m, b+400, b+80, b+64)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	K = 0
	bv = *(*float64)(unsafe.Add(a, uint32(l2)))
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if be == 7 {
		goto y
	}
	j = K
z:
	if j == 0 {
		k = K
		goto A
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = ay
A:
	if k == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[46])))
	if int32(uint32(r)>>16) != k {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	L = c + az
	N = r & 65535
	O = N << 3
	bf = int64(*(*uint8)(unsafe.Add(a, uint32(L+N+O&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bf
	bw = *(*float64)(unsafe.Add(a, uint32(L+O+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = bw
j:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	bi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bj = *(*int64)(unsafe.Add(a, uint32(l3)))
	bk = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b))) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bi
	Fn9901(m, b+400, b+32, b+16, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	l = b + 480
d:
	bm = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bn
	m.G0 = b + 2576
	return
a:
	return
k:
	e = base.I32_trunc_sat_f64_u(bo)
	goto l
c:
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aF
	Fn9162(m, b+400, b+288, 883184, 6002592)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto n
o:
	o = base.I32_trunc_sat_f64_u(br)
	goto p
e:
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aT
	Fn9162(m, b+400, b+208, 694648, 6002736)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto s
f:
	if aP&4294967167 != 67 {
		goto B
	}
	aY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aZ
C:
	V = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = W
	*(*int64)(unsafe.Add(a, uint32(B))) = W
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = V
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = s
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = u
	Fn10143(m, b+448, 5, b+304)
	a = m.M
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a3
	Fn5521(m, b+432, l1, b+128)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a5
	Fn10157(m, b+416, b+112, 3152, 6002808)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a7
	u = base.F64_add(u, float64(1))
	goto q
t:
	if U == 0 {
		goto g
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aX
	aq = Fn10003(m, b+160)
	a = m.M
	if aq == 0 {
		goto g
	}
	goto f
B:
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a1
	Fn9072(m, b+400, b+144)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto C
u:
	h = base.I32_trunc_sat_f64_u(bt)
	goto v
h:
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bb
	Fn9162(m, b+400, b+96, 694648, 6002880)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto x
y:
	j = base.I32_trunc_sat_f64_u(bv)
	goto z
i:
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bh
	Fn9162(m, b+400, b+48, 883184, 6002952)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn5635(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ab, b, ac, ad, ae, q, j, af, ag, f, k, ah, c, r, ai, aj int32
	var ak, al, am, an, ao, g, l, ap, d, s, aq, ar, as, at, t, au int32
	var av, aw, ax, u, v, ay, az, aA, aB, aC, aD int32
	var e, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS int64
	var w, aT, aU, aV, aW, aX, aY, aZ, a0, x, y, z, A, a1, n, B int64
	var C, D, E, a2, o, F, G, a3, a4, a5, a6, H, a7, a8, a9, ba int64
	var bb, I, bc, bd, be, bf, bg, bh, J, K, bi, bj, L, N, bk, bl int64
	var O, P, bm, bn, bo, bp, bq, br, Q, bs, bt, bu, R, bv, bw, bx int64
	var S, T, U, V, W, by int64
	var bz, bA, X, Y, h, i, bB, bC, Z, aa, p float64
	ab = m.G0
	b = ab - 2816
	m.G0 = b
	if 33030144 <= uint32(b+768) {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(ac-(b+768)) < 131073 {
		goto e
	}
	Fn8678(m, b+768)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
e:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = e
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aF
	Fn5633(m, b+752, l1, b+472)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(l1)
	aG = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aH
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	j = q + l1
	aI = int64(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[47]))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aI
	bz = *(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[48])))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bz
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aK
	Fn10157(m, b+672, b+456, 316048, 5273160)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aM
	Fn10157(m, b+656, b+440, 641632, 5273232)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aO
	f = b + 608
	k = b + 424
	ah = m.G0
	c = ah - 48
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if r == 6 {
		goto m
	}
	if r != 33 {
		goto n
	}
	aP = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aQ
	Fn8721(m, c+32, c+16)
	a = m.M
	aR = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = aS
	Fn8779(m, f, c)
	a = m.M
f:
	m.G0 = c + 48
	w = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if 1 < uint64(w+-1) {
		goto o
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+608))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) == 1 {
		goto g
	}
h:
	Fn10017(m, 42, 243456)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
m:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	bA = *(*float64)(unsafe.Add(a, uint32(k)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+base.I32_trunc_sat_f64_u(bA))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[49]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(ak)>>4) & 1)
	goto f
n:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto f
g:
	Fn9120(m, b+640, 4)
	a = m.M
	aV = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aW
	Fn10157(m, b+624, b+392, 376, 5273304)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a0
	Fn9306(m, b+592, b+376, b+360)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+688))
	x = *(*int64)(unsafe.Add(a, uint32(b)+696))
	y = x + -1
	if 3 < uint64(y) {
		goto b
	}
	switch base.I32_wrap_i64(y) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto p
	}
	z = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(z) {
		goto q
	}
	A = z
r:
	n = A
i:
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = n
	i = *(*float64)(unsafe.Add(a, uint32(b)+656))
	B = *(*int64)(unsafe.Add(a, uint32(b)+664))
	C = B + -1
	if 3 < uint64(C) {
		goto c
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto s
	}
	D = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(D) {
		goto t
	}
	E = D
u:
	o = E
j:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = o
	F = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = G
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = G
	Fn9895(m, b+736, b+344, b+328, b+312, 2, b+576)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a6
	bB = *(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[50])))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = bB
	H = int64(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[51]))))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = H
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a7
	g = b + 560
	l = b + 296
	ap = m.G0
	d = ap - 48
	m.G0 = d
	s = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if s == 6 {
		goto v
	}
	if s != 33 {
		goto w
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = a9
	Fn8721(m, d+32, d+16)
	a = m.M
	ba = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = bb
	Fn8779(m, g, d)
	a = m.M
k:
	m.G0 = d + 48
	I = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if 1 < uint64(I+-1) {
		goto x
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+560))
	aa = float64(0)
	if base.F64_gt(Z, aa)|base.F64_lt(Z, aa) == 1 {
		goto d
	}
l:
	Fn10017(m, 42, 243456)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if w == 0 {
		goto h
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aU
	al = Fn10003(m, b+408)
	a = m.M
	if al == 0 {
		goto h
	}
	goto g
b:
	n = x<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto i
p:
	if base.F64_ge(h, float64(0)) == 0 {
		goto y
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto b
	}
y:
	a1 = Fn9997(m, h)
	a = m.M
	n = a1
	goto i
q:
	A = 9221120237041090560
	goto r
c:
	o = B<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto j
s:
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto c
	}
z:
	a2 = Fn9997(m, i)
	a = m.M
	o = a2
	goto j
t:
	E = 9221120237041090560
	goto u
v:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	bC = *(*float64)(unsafe.Add(a, uint32(l)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+base.I32_trunc_sat_f64_u(bC))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+uint32(_consts[49]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(as)>>4) & 1)
	goto k
w:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto k
d:
	t = b + 592
	Fn9120(m, t, 4)
	a = m.M
	be = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bh
	Fn10157(m, t, b+264, 376, 5273952)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = K
	bi = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = J
	Fn9306(m, b+592, b+248, b+232)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = -2251799813685248
	L = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = N
	bk = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	Fn9895(m, b+592, b+216, b+200, b+184, 0, b+552)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = P
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	bo = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bp
	Fn5636(m, b+592, l1, b+168, b+152, b+136)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	u = 0
	v = Fn10106(m, u, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q+v))) = u
	bq = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = br
	Fn10157(m, b+720, b+120, 261248, 5274024)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	p = base.F64_convert_i32_u(v)
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = p
	Q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	bs = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bu
	Fn9212(m, b+592, b+104, b+88)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+520)) = p
	R = 72
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = R
	bv = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bx
	Fn9212(m, b+592, b+72, b+56)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = p
	S = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = S
	T = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = T
	U = 6
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = U
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = V
	W = 7
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	by = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = by
	Fn8869(m, l0, b+40, b+24, b+8)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	m.G0 = b + 2816
	return
x:
	if I == 0 {
		goto l
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bd
	at = Fn10003(m, b+280)
	a = m.M
	if at == 0 {
		goto l
	}
	goto d
	goto d
}
func Fn5690(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var T, a, U, V, W, X, Y, Z, h, aa, l, ab, ac, ad, ae, n int32
	var af, ag, ah, ai, d, aj, ak, al, am, an, ao int32
	var c, ap, aq, ar, as, at, au, av, aw, o, ax, ay, i, az, aA, aB int64
	var p, q, j, r, e, s, t, aC, aD, u, v, w, x, aE, aF, aG int64
	var aH, y, z, aI, aJ, A, aK, aL, B, aM, aN, aO, aP, C, aQ, D int64
	var E, f, F, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, G, a1, a2 int64
	var a3, a4, H, I, g, a5, a6, a7, a8, J, K, a9, ba, L int64
	var N, O, bb, P, Q, bc, k, bd, be, R, S, bf, bg float64
	T = m.G0
	a = T - 2752
	m.G0 = a
	if 33030144 <= uint32(a+704) {
		goto e
	}
	U = *(*int32)(unsafe.Add(b, _consts[8]))
	if uint32(U-(a+704)) < 131073 {
		goto e
	}
	Fn8678(m, a+704)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = c
	ap = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = aq
	Fn10157(m, a+672, a+464, 183536, 6034056)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = as
	Fn10157(m, a+656, a+448, 111736, 6034128)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = at
	au = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aw
	Fn9900(m, a+688, a+432, a+416)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+696))
	if 1 < uint64(o+-1) {
		goto i
	}
	N = *(*float64)(unsafe.Add(b, uint32(a)+688))
	O = float64(0)
	if base.F64_gt(N, O)|base.F64_lt(N, O) == 1 {
		goto f
	}
b:
	L = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = L
	*(*int64)(unsafe.Add(b, uint32(l0))) = L
	m.G0 = a + 2752
	return
a:
	return
f:
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = i
	az = *(*int64)(unsafe.Add(b, uint32(a)+696))
	h = base.I32_wrap_i64(az)
	if uint32(h+-80) < 12 {
		e = i
		goto d
	}
	if h == 72 {
		e = 0
		goto d
	}
	if h == 195 {
		e = 0
		goto d
	}
	aA = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = aB
	Fn9115(m, a+560, a+384)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = p
	Fn10116(m, a+368)
	b = m.M
	bb = *(*float64)(unsafe.Add(b, uint32(a)+672))
	l = base.I32_trunc_sat_f64_u(bb)
	j = *(*int64)(unsafe.Add(b, uint32(a)+680))
	r = j & 4294967295
	if r != 0 {
		goto g
	}
	if l != 0 {
		goto g
	}
	e = j
d:
	s = 0
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = s
	t = 1
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = t
	aC = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = t
	Fn9878(m, a+560, a+320, a+304)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = v
	w = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = w
	x = 1
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = u
	aE = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = aF
	Fn9878(m, a+624, a+288, a+272)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	n = 0
	A = e
j:
	if A != 0 {
		goto k
	}
	if n == 0 {
		goto l
	}
k:
	Fn10117(m)
	b = m.M
	aK = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aL
	Fn9116(m, a+560, a+256)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
l:
	B = *(*int64)(unsafe.Add(b, uint32(a)+632))
	if 1 < uint64(B+-1) {
		goto m
	}
	P = *(*float64)(unsafe.Add(b, uint32(a)+624))
	Q = float64(0)
	if base.F64_gt(P, Q)|base.F64_lt(P, Q) == 1 {
		goto h
	}
	goto b
i:
	if o == 0 {
		goto b
	}
	ax = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = ay
	Z = Fn10003(m, a+400)
	b = m.M
	if Z == 0 {
		goto b
	}
	goto f
g:
	aG = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = aH
	Fn9207(m, a+560, a+352)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = y
	aI = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aJ
	Fn9207(m, a+624, a+336)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	n = base.B2i32(r == 0) | base.B2i32(l != 0)
	A = j
	goto j
h:
	aO = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aP
	Fn10157(m, a+560, a+224, 368, 6034200)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = C
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = aQ
	if base.I32_wrap_i64(C) != 7 {
		goto b
	}
	bc = *(*float64)(unsafe.Add(b, uint32(a)+672))
	if base.I32_trunc_sat_f64_u(bc) != 0 {
		goto b
	}
	D = 37
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = D
	k = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(b, uint32(a)+672)) = k
	ai = *(*int32)(unsafe.Add(b, _consts[0]))
	d = ai + l1
	E = int64(*(*uint8)(unsafe.Add(b, uint32(d)+256)))
	bd = *(*float64)(unsafe.Add(b, uint32(d)+248))
	*(*float64)(unsafe.Add(b, uint32(a)+656)) = bd
	*(*float64)(unsafe.Add(b, uint32(a)+624)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = E
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = f
	be = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[52])))
	*(*float64)(unsafe.Add(b, uint32(a)+608)) = be
	F = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[53]))))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = E
	aR = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = f
	aS = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	aT = *(*int64)(unsafe.Add(b, uint32(l2)))
	aU = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = aS
	Fn9876(m, a+592, a+208, a+192, a+176, a+160)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aW
	Fn10157(m, a+576, a+144, 111736, 6034272)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = a0
	Fn9886(m, a+496, a+128, a+112)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+504))
	if 1 < uint64(G+-1) {
		goto n
	}
	R = *(*float64)(unsafe.Add(b, uint32(a)+496))
	S = float64(0)
	if base.F64_gt(R, S)|base.F64_lt(R, S) != 1 {
		goto c
	}
	goto b
m:
	if B == 0 {
		goto b
	}
	aM = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aN
	ag = Fn10003(m, a+240)
	b = m.M
	if ag == 0 {
		goto b
	}
	goto h
c:
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = 37
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = a4
	*(*float64)(unsafe.Add(b, uint32(a)+656)) = k
	H = int64(*(*uint8)(unsafe.Add(b, uint32(d)+256)))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = H
	bf = *(*float64)(unsafe.Add(b, uint32(d)+248))
	*(*float64)(unsafe.Add(b, uint32(a)+624)) = bf
	I = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[54]))))
	bg = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[55])))
	*(*float64)(unsafe.Add(b, uint32(a)+592)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = H
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = g
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	a6 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = I
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = a8
	Fn9876(m, a+560, a+80, a+64, a+48, a+32)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = K
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ba
	*(*int64)(unsafe.Add(b, uint32(a))) = K
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = J
	Fn5685(m, a+560, l1, a+16, a)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
n:
	if G == 0 {
		goto c
	}
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = a2
	am = Fn10003(m, a+96)
	b = m.M
	if am != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn5706(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, b, B, C, k, l, f, g, D, d, n, E, F, G, H, I int32
	var J, K, L, N, O, P, o, Q, R, S, p, T, U, V, W, X int32
	var Y, Z, aa, ab, ac, ad, ae int32
	var c, q, af, ag, ah, ai, aj, r, ak, al, am, an, ao, ap, aq, ar int64
	var s, t, as, at, au, av, aw, ax, e, u, ay, az, aA, aB, aC, j int64
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, h, aN, aO, aP, aQ, aR int64
	var aS, aT, aU, aV, aW, v, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int64
	var a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, i, bj, bk, bl int64
	var bm, bn, bo, bp, bq int64
	var br, bs, w, x, bt, y, z float64
	A = m.G0
	b = A - 2848
	m.G0 = b
	if 33030144 <= uint32(b+800) {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(B-(b+800)) < 131073 {
		goto d
	}
	Fn8678(m, b+800)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 37
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	l = k + l1
	q = int64(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[56]))))
	br = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[57])))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = q
	af = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = af
	f = b + 672
	g = b + 552
	D = m.G0
	d = D - 48
	m.G0 = d
	n = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if n == 6 {
		goto k
	}
	if n != 33 {
		goto l
	}
	ag = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ah
	Fn8721(m, d+32, d+16)
	a = m.M
	ai = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = aj
	Fn8779(m, f, d)
	a = m.M
e:
	m.G0 = d + 48
	r = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(r+-1) {
		goto m
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+672))
	x = float64(0)
	if base.F64_gt(w, x)|base.F64_lt(w, x) == 1 {
		goto f
	}
g:
	Fn10017(m, 42, 243456)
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
k:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	bs = *(*float64)(unsafe.Add(a, uint32(g)))
	F = *(*int32)(unsafe.Add(a, uint32(E+base.I32_trunc_sat_f64_u(bs))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[49]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(G)>>4) & 1)
	goto e
l:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto e
f:
	Fn9120(m, l0, 4)
	a = m.M
	am = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = an
	Fn10157(m, b+736, b+520, 376, 5011656)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ar
	Fn9306(m, b+656, b+504, b+488)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = -2251799813685248
	s = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = t
	as = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	at = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = as
	Fn9895(m, b+784, b+472, b+456, b+440, 0, b+648)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ax
	Fn5807(m, b+656, l1, b+424, b+408)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[6]))
	O = Fn10113(m, N+8379, l1)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(O)
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e
	u = 6
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e
	ay = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aC
	Fn5604(m, b+768, b+392, l1, b+376, b+360, b+344, b+328)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if j == 0 {
		goto h
	}
	bt = *(*float64)(unsafe.Add(a, uint32(b)+768))
	o = base.I32_trunc_sat_f64_u(bt)
	if j != 7 {
		goto n
	}
	if o == 0 {
		goto h
	}
n:
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[6]))
	S = Fn10113(m, R+8372, Q)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(S)
	p = base.I32_wrap_i64(j)
	if p == 81 {
		goto o
	}
	if p != 72 {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, uint32(k+o)+12))
	if T == 0 {
		goto q
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aE
	Fn10157(m, b+704, b+168, 97256, 5042256)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aK
	Fn9870(m, b+656, b+152, b+136, b+120)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aM
r:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aU
i:
	m.G0 = b + 2848
	return
m:
	if r == 0 {
		goto g
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = al
	H = Fn10003(m, b+536)
	a = m.M
	if H == 0 {
		goto g
	}
	goto f
j:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bq
	goto i
b:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = i
	bj = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	Fn9106(m, b+656, b+216, b+200, b+184)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bo
	goto j
h:
	Fn10017(m, 42, 97192)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ba
	Fn10157(m, b+688, b+56, 97256, 6277488)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bg
	Fn9870(m, b+656, b+40, b+24, b+8)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bi
	goto i
o:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aW
	Fn8778(m, b+584, b+312)
	a = m.M
	v = *(*int64)(unsafe.Add(a, uint32(b)+592))
	if 1 < uint64(v+-1) {
		goto s
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+584))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) == 1 {
		goto c
	}
	goto b
q:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = h
	aN = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h
	Fn8733(m, b+656, b+104, b+88, b+72)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aS
	goto r
c:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a0
	Fn10157(m, b+704, b+280, 97256, 5042328)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a6
	Fn9870(m, b+656, b+264, b+248, b+232)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = a8
	goto j
s:
	if v == 0 {
		goto b
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aY
	X = Fn10003(m, b+296)
	a = m.M
	if X == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn5886(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var N, b, O, P, Q, R, S, T, U, V, o, p, i, f, s, W int32
	var X, t, d, Y, u, Z, aa, ab, ac, v, g, w, ad, ae, x, h int32
	var y, af, ag, ah, k, l, z, ai, A, e, aj, B, ak, al, j int32
	var c, am, an, ao, ap, aq, ar, as, at, q, C, au, av, D, E, aw int64
	var ax, ay, az, aA, aB, aC, F, aD, aE, aF, aG, aH, aI, G, aJ, aK int64
	var aL, aM, aN, H, I, aO, aP, aQ, aR, aS, J, aT, aU, aV, aW, aX int64
	var aY, aZ, K, a0, a1, a2, a3, a4, n, a5, a6, a7, L, a8, a9, ba int64
	var bb, bc int64
	var bd, be, bf, bg, bh, bi, bj, bk, r, bl, bm, bn, bo, bp float64
	N = m.G0
	b = N - 2672
	m.G0 = b
	if 33030144 <= uint32(b+624) {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(O-(b+624)) < 131073 {
		goto c
	}
	Fn8678(m, b+624)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
c:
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
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = an
	Fn10157(m, b+592, b+352, 183536, 5172360)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ap
	Fn10157(m, b+576, b+336, 111736, 5172432)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = at
	Fn9900(m, b+608, b+320, b+304)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	C = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if C == q {
		goto e
	}
	if C != 7 {
		goto d
	}
	bd = *(*float64)(unsafe.Add(a, uint32(b)+608))
	if base.I32_trunc_sat_f64_u(bd) != 0 {
		goto d
	}
e:
	au = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = av
	Fn10157(m, b+480, b+96, 183536, 5172504)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = D
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ax
	Fn10157(m, b+480, b+80, 593160, 5172576)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+488))
	be = *(*float64)(unsafe.Add(a, uint32(b)+480))
	V = 0
	o = 2
	p = Fn10106(m, V, o)
	a = m.M
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aA
	bf = *(*float64)(unsafe.Add(a, uint32(l3)))
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	Fn9120(m, b+544, o)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	bg = *(*float64)(unsafe.Add(a, uint32(b)+544))
	f = i + base.I32_trunc_sat_f64_u(bg)
	bh = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = bh
	aC = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(aC)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(aB)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = bf
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(o)
	s = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[58])))
	if s != 0 {
		goto f
	}
	W = Fn10115(m, 680192)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(W)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	aD = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aF
	Fn9394(m, b+480, b+64, 2437224, b+48)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
g:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aH
	Fn10112(m, p, 0, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+p))) = 1
	t = 3
	Fn9120(m, b+512, t)
	a = m.M
	bi = *(*float64)(unsafe.Add(a, uint32(b)+512))
	d = i + base.I32_trunc_sat_f64_u(bi)
	bj = *(*float64)(unsafe.Add(a, uint32(b)+576))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = bj
	aI = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(ay)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aI)
	Y = 72
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(Y)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = be
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = base.F64_convert_i32_u(p)
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(t)
	u = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[59])))
	if u != 0 {
		goto h
	}
	Z = Fn10115(m, 680224)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(Z)
	G = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b))) = aL
	Fn9394(m, b+480, b+16, 2437296, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	j = b + 512
b:
	bb = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bc
	m.G0 = b + 2672
	return
a:
	return
d:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aN
	Fn10157(m, b+480, b+288, 183536, 5172648)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = H
	aO = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aP
	Fn10157(m, b+480, b+272, 593160, 5172720)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	bk = *(*float64)(unsafe.Add(a, uint32(b)+480))
	v = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	w = Fn10106(m, v, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+w))) = v
	aR = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aS
	Fn10157(m, b+560, b+256, 430584, 5172792)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	r = base.F64_convert_i32_u(w)
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = r
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = J
	aT = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aV
	Fn9212(m, b+480, b+240, b+224)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aX
	bl = *(*float64)(unsafe.Add(a, uint32(l2)))
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	x = 2
	Fn9120(m, b+528, x)
	a = m.M
	bm = *(*float64)(unsafe.Add(a, uint32(b)+528))
	h = g + base.I32_trunc_sat_f64_u(bm)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(aY)
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = bl
	bn = *(*float64)(unsafe.Add(a, uint32(b)+544))
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = bn
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(aZ)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(x)
	y = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[60])))
	if y != 0 {
		goto i
	}
	af = Fn10115(m, 680264)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(af)
	K = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = K
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a2
	Fn9394(m, b+480, b+208, 2437368, b+192)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
j:
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	k = Fn10049(m, ah, 72)
	a = m.M
	l = g + k
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = k + 16
	z = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = z
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a4
	Fn10109(m, k, z, b+176)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(k)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a6
	Fn9301(m, b+480, b+160, b+144)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	A = 3
	Fn9120(m, b+496, A)
	a = m.M
	bo = *(*float64)(unsafe.Add(a, uint32(b)+496))
	e = g + base.I32_trunc_sat_f64_u(bo)
	bp = *(*float64)(unsafe.Add(a, uint32(b)+576))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = bp
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(aQ)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(a7)
	aj = 72
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(aj)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = bk
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = r
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(A)
	B = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[61])))
	if B != 0 {
		goto k
	}
	ak = Fn10115(m, 680296)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(ak)
	L = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ba
	Fn9394(m, b+480, b+128, 2437440, b+112)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	j = b + 496
	goto b
f:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(s)
	goto g
h:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(u)
	j = b + 512
	goto b
i:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(y)
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(B)
	j = b + 496
	goto b
}
func Fn6917(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, b, I, J, g, c, K, L, N, O, P, Q, k, R, l, h int32
	var S, n, T, U, V, o, W, X, p, e, Y, Z, q, aa, ab, ac int32
	var ad, ae, af, ag, ah, r, f, ai, s, aj, ak, al int32
	var d, t, u, v, am, an, ao, w, ap, aq, x, y, ar, as, at, au int64
	var av, i, aw, ax, ay, az, aA, aB, aC, z, aD, aE, aF, aG, aH, j int64
	var aI, aJ, aK, aL, aM, aN, aO, A, aP, aQ, aR, aS, aT, aU, aV, B int64
	var aW, C, D, aX, aY, E, aZ, a0, a1 int64
	var a2, a3, a4, a5, a6, a7, a8, F, a9, ba, bb, G, bc, bd, be, bf float64
	var bg, bh, bi, bj, bk float64
	H = m.G0
	b = H - 2736
	m.G0 = b
	if 33030144 <= uint32(b+688) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(I-(b+688)) < 131073 {
		goto b
	}
	Fn8678(m, b+688)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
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
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	c = g + l1
	t = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	a2 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = t
	u = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	a3 = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = a3
	v = int64(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	a4 = *(*float64)(unsafe.Add(a, uint32(c)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = u
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	am = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = t
	an = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = v
	ao = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ao
	Fn4004(m, b+672, K, b+368, b+352, b+336)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if w == 0 {
		goto c
	}
	if w != 7 {
		goto d
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.I32_trunc_sat_f64_u(a5) == 0 {
		goto c
	}
d:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aq
	Fn10157(m, b+480, b+320, 3152, 4564176)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = a6
	x = *(*int64)(unsafe.Add(a, uint32(b)+488))
	y = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	a7 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = x
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = x
	ar = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = y
	as = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = as
	Fn6915(m, b+560, O, b+304, b+288)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	at = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	a8 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 37
	F = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = F
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	k = g + Q
	au = int64(*(*uint8)(unsafe.Add(a, uint32(k)+1616)))
	a9 = *(*float64)(unsafe.Add(a, uint32(k)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = au
	Fn9120(m, b+592, 2)
	a = m.M
	av = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
	ba = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(l0))) = ba
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = i
	aw = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aB
	Fn9876(m, b+480, b+272, b+256, b+240, b+224)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	bb = *(*float64)(unsafe.Add(a, uint32(b)+480))
	aC = *(*int64)(unsafe.Add(a, uint32(b)+488))
	l = 2
	Fn9120(m, b+544, l)
	a = m.M
	G = *(*float64)(unsafe.Add(a, uint32(b)+544))
	h = g + base.I32_trunc_sat_f64_u(G)
	S = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(S)
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(aC)
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = bb
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4693357261102252032
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(l)
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[62])))
	if n != 0 {
		goto e
	}
	T = Fn10115(m, 599192)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(T)
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = z
	aD = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aF
	Fn9394(m, b+480, b+208, 2353560, b+192)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
f:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	o = g + V
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(o)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aG
	bc = *(*float64)(unsafe.Add(a, uint32(o)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = bc
	aH = *(*int64)(unsafe.Add(a, uint32(b)+552))
	Fn9120(m, b+512, 2)
	a = m.M
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	aI = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aN
	Fn9876(m, b+480, b+176, b+160, b+144, b+128)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	bd = *(*float64)(unsafe.Add(a, uint32(b)+480))
	aO = *(*int64)(unsafe.Add(a, uint32(b)+488))
	be = *(*float64)(unsafe.Add(a, uint32(c)+24))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	p = 5
	Fn9120(m, b+496, p)
	a = m.M
	bf = *(*float64)(unsafe.Add(a, uint32(b)+496))
	e = g + base.I32_trunc_sat_f64_u(bf)
	Y = 7
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(Y)
	Z = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(aH)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(aO)
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(X)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = G
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4693360284759228416
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = bd
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = 0
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = be
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[63])))
	if q != 0 {
		goto g
	}
	aa = Fn10115(m, 599224)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(aa)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	aP = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aR
	Fn9394(m, b+480, b+112, 2353632, b+96)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
h:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	aS = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aV
	Fn6915(m, b+480, ac, b+80, b+64)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	bg = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = bg
	B = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	aW = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aW
	Fn10157(m, b+640, b+48, 111736, 4564248)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = C
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = D
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	aX = *(*int64)(unsafe.Add(a, uint32(b)+648))
	bh = *(*float64)(unsafe.Add(a, uint32(b)+640))
	Fn3499(m, b+608, af, b+32)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 37
	bi = *(*float64)(unsafe.Add(a, uint32(c)+24))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	r = 5
	Fn9120(m, l0, r)
	a = m.M
	bj = *(*float64)(unsafe.Add(a, uint32(l0)))
	f = g + base.I32_trunc_sat_f64_u(bj)
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 4693384474015039488
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4686656218767294464
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = bh
	ai = 50115
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(ai)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(aX)
	bk = *(*float64)(unsafe.Add(a, uint32(b)+608))
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = bk
	aY = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(aY)
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(ah)
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = bi
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(r)
	s = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[64])))
	if s != 0 {
		goto i
	}
	aj = Fn10115(m, 599280)
	a = m.M
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(aj)
	aZ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b))) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	Fn9394(m, b+480, b+16, 2353704, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
j:
	m.G0 = b + 2736
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(n)
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(q)
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(s)
	goto j
}
func Fn6935(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var Y, b, Z, aa, A, o, c, ab, ac, B, ad, ae, e, af, ag, ah int32
	var ai, aj, ak int32
	var g, al, am, p, an, C, ao, ap, aq, ar, as, D, at, q, r, au int64
	var s, av, k, E, F, G, aw, t, l, H, I, J, ax, u, K, L int64
	var N, ay, v, az, aA, aB, aC, aD, aE, aF, aG, aH, w, aI, n, O int64
	var P, Q, aJ, x, R, S, T, aK, y, U, V, W, X, aL, z, aM int64
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int64
	var f, aY, aZ, a0, a1, h, d, a2, i, j float64
	Y = m.G0
	b = Y - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, _consts[8]))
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
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = g
	al = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = am
	f = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	A = 4
	Fn9120(m, b+400, A)
	a = m.M
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	aY = *(*float64)(unsafe.Add(a, uint32(b)+400))
	c = o + base.I32_trunc_sat_f64_u(aY)
	an = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(an)
	ab = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(p)
	ac = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(ac)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681627602337660928
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = aZ
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = g
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(A)
	B = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[65])))
	if B != 0 {
		goto o
	}
	ad = Fn10115(m, 191144)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(ad)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	ao = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aq
	Fn9394(m, b+352, b+192, 2177592, b+176)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
p:
	e = o + l1
	a0 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a0
	ar = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = as
	D = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	at = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = at
	Fn10157(m, b+352, b+160, 100280, 2814936)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	au = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = au
	a1 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	Fn10157(m, b+352, b+144, 111736, 2815008)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	av = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = av
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	h = *(*float64)(unsafe.Add(a, uint32(b)+400))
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
	F = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(F) {
		goto r
	}
	G = F
s:
	t = G
i:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	d = *(*float64)(unsafe.Add(a, uint32(b)+432))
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
	I = base.I64_reinterpret_f64(d)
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
	az = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aE
	Fn9895(m, b+352, b+128, b+112, b+96, 5, b+280)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aF
	a2 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a2
	aG = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aH
	Fn10157(m, b+352, b+80, 176264, 2815080)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = w
	aI = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aI
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	i = *(*float64)(unsafe.Add(a, uint32(b)+400))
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
	P = base.I64_reinterpret_f64(i)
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
	S = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(S) {
		goto D
	}
	T = S
E:
	y = T
m:
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = -536561674178424
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = y
	j = *(*float64)(unsafe.Add(a, uint32(l5)))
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
	W = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(W) {
		goto G
	}
	X = W
H:
	z = X
n:
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	aM = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aR
	Fn9895(m, b+352, b+64, b+48, b+32, 5, b+208)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ak == 0 {
		goto I
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aV
	Fn10004(m, l0, b+16, b)
	a = m.M
J:
	m.G0 = b + 2496
	return
a:
	return
o:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(B)
	goto p
b:
	t = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto i
q:
	if base.F64_ge(h, float64(0)) == 0 {
		goto K
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto b
	}
K:
	aw = Fn9997(m, h)
	a = m.M
	t = aw
	goto i
r:
	G = 9221120237041090560
	goto s
c:
	u = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto j
t:
	if base.F64_ge(d, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
L:
	ax = Fn9997(m, d)
	a = m.M
	u = ax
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
	ay = Fn9997(m, f)
	a = m.M
	v = ay
	goto k
x:
	N = 9221120237041090560
	goto y
e:
	x = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto l
z:
	if base.F64_ge(i, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto e
	}
N:
	aJ = Fn9997(m, i)
	a = m.M
	x = aJ
	goto l
A:
	Q = 9221120237041090560
	goto B
f:
	y = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto m
C:
	if base.F64_ge(d, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto f
	}
O:
	aK = Fn9997(m, d)
	a = m.M
	y = aK
	goto m
D:
	T = 9221120237041090560
	goto E
g:
	z = U<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto n
F:
	if base.F64_ge(j, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto g
	}
P:
	aL = Fn9997(m, j)
	a = m.M
	z = aL
	goto n
G:
	X = 9221120237041090560
	goto H
I:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aX
	goto J
}
func Fn7445(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var O, b, P, Q, R, S, T, l, U, n, h, V, W, d, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, o, i, am int32
	var an, e int32
	var c, ao, ap, p, q, r, s, aq, ar, t, u, as, at, au, av, aw int64
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, v int64
	var w, aM, aN, j, aO, aP, aQ, aR, aS, x, y, aT, aU, k, aV, aW int64
	var aX, aY, aZ, z, A, B, C, a0, a1, a2, a3, a4, a5, a6, a7, a8 int64
	var a9 int64
	var D, E, f, F, g, G, H, I, J, K, L, N float64
	O = m.G0
	b = O - 2624
	m.G0 = b
	if 33030144 <= uint32(b+576) {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(P-(b+576)) < 131073 {
		goto f
	}
	Fn8678(m, b+576)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
f:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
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
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ap
	Fn10157(m, b+544, b+416, 214592, 5398296)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = p
	Fn10157(m, b+432, b+400, 97528, 5398368)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	T = Fn10129(m, b+384, 102208, 10)
	a = m.M
	if T == 0 {
		f = float64(0)
		goto i
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ar
	l = 368
	Fn10157(m, l0, b+l, l, 5398440)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	D = *(*float64)(unsafe.Add(a, uint32(l0)))
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	E = *(*float64)(unsafe.Add(a, uint32(l2)))
	u = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if u != 1 {
		goto j
	}
	d = base.B2i32(t == 1) & base.F64_eq(D, E)
b:
	f = base.F64_convert_i32_s(d)
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	F = float64(0)
	if base.F64_gt(f, F)|base.F64_lt(f, F) != 0 {
		goto k
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aB
	Fn10157(m, b+528, b+288, 97528, 5398512)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aD
	Y = Fn10129(m, b+272, 101888, 16)
	a = m.M
	if Y == 0 {
		g = float64(0)
		goto l
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aF
	Fn10157(m, b+512, b+256, 111656, 5398584)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aH
	Fn10157(m, b+496, b+240, 97528, 5398656)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aJ
	ab = Fn10129(m, b+224, 102208, 10)
	a = m.M
	g = base.F64_convert_i32_s(ab)
l:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = g
	G = float64(0)
	if base.F64_gt(g, G)|base.F64_lt(g, G) != 1 {
		goto m
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aL
	Fn10157(m, b+432, b+208, 111656, 5398728)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	Fn10157(m, b+480, b+192, 368, 5398800)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aN
	ae = Fn10129(m, b+176, 630440, 5)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_s(ae)
m:
	j = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = j
	aO = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aO
	if 1 < uint64(j+-1) {
		goto n
	}
	H = *(*float64)(unsafe.Add(a, uint32(b)+512))
	I = float64(0)
	if base.F64_gt(H, I)|base.F64_lt(H, I) == 1 {
		goto g
	}
d:
	k = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = k
	aV = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aV
	if 1 < uint64(k+-1) {
		goto o
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+496))
	K = float64(0)
	if base.F64_gt(J, K)|base.F64_lt(J, K) == 1 {
		goto h
	}
e:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a9
k:
	m.G0 = b + 2624
	return
a:
	return
j:
	n = base.I32_wrap_i64(t)
	h = base.I32_wrap_i64(u)
	if h&-129 != 67 {
		goto p
	}
	if n&-129 == 67 {
		as = *(*int64)(unsafe.Add(a, uint32(l0)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+328)) = as
		at = *(*int64)(unsafe.Add(a, uint32(l0)))
		*(*int64)(unsafe.Add(a, uint32(b)+320)) = at
		au = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b)+304)) = au
		av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+312)) = av
		V = Fn10130(m, b+320, b+304)
		a = m.M
		d = V
		goto b
	}
p:
	if h != n {
		d = 0
		goto b
	}
	if h == 4 {
		aw = *(*int64)(unsafe.Add(a, uint32(l0)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+360)) = aw
		ax = *(*int64)(unsafe.Add(a, uint32(l0)))
		*(*int64)(unsafe.Add(a, uint32(b)+352)) = ax
		ay = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b)+336)) = ay
		az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+344)) = az
		W = Fn10146(m, b+352, b+336)
		a = m.M
		d = base.B2i32(W == 0)
		goto b
	}
	d = base.B2i32(base.I32_trunc_sat_f64_u(D) == base.I32_trunc_sat_f64_u(E))
	goto b
g:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aS
	Fn10157(m, b+432, b+144, 111688, 5398872)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = x
	Fn10157(m, b+464, b+128, 97528, 5398944)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aU
	ai = Fn10129(m, b+112, 102208, 10)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_s(ai)
	goto d
n:
	if j == 0 {
		goto d
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aQ
	af = Fn10003(m, b+160)
	a = m.M
	if af == 0 {
		goto d
	}
	goto g
h:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aZ
	Fn10157(m, b+432, b+80, 111688, 5399016)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	Fn10157(m, b+448, b+64, 368, 5399088)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	L = *(*float64)(unsafe.Add(a, uint32(l2)))
	N = *(*float64)(unsafe.Add(a, uint32(b)+448))
	C = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if C != 1 {
		goto q
	}
	e = base.B2i32(B == 1) & base.F64_eq(N, L)
c:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_s(e)
	goto e
o:
	if k == 0 {
		goto e
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aX
	aj = Fn10003(m, b+96)
	a = m.M
	if aj == 0 {
		goto e
	}
	goto h
q:
	o = base.I32_wrap_i64(B)
	i = base.I32_wrap_i64(C)
	if i&-129 != 67 {
		goto r
	}
	if o&-129 == 67 {
		a0 = *(*int64)(unsafe.Add(a, uint32(b)+456))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = a0
		a1 = *(*int64)(unsafe.Add(a, uint32(b)+448))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = a1
		a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b))) = a2
		a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = a3
		am = Fn10130(m, b+16, b)
		a = m.M
		e = am
		goto c
	}
r:
	if i != o {
		e = 0
		goto c
	}
	if i == 4 {
		a4 = *(*int64)(unsafe.Add(a, uint32(b)+456))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = a4
		a5 = *(*int64)(unsafe.Add(a, uint32(b)+448))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = a5
		a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = a6
		a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = a7
		an = Fn10146(m, b+48, b+32)
		a = m.M
		e = base.B2i32(an == 0)
		goto c
	}
	e = base.B2i32(base.I32_trunc_sat_f64_u(N) == base.I32_trunc_sat_f64_u(L))
	goto c
}
func Fn8176(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var an, b, ao, ap, C, c, h, aq, i, w, ar, D, E, F, as, at int32
	var au, G, j, av, k, x, aw, H, I, J, ax, ay, az, aA, K, aB int32
	var L, aC, N, O, aD, aE, l, P, n, aF, o, y, aG, Q, R, S int32
	var aH, aI, f, z, T, aJ, aK, aL, p, A, aM, U, V, W, aN, aO int32
	var d, aP, aQ, aR, aS, X, Y, Z, aT, aU, aV, aW, aX, aY, aZ, a0 int64
	var aa, ab, a1, a2, a3, a4, ac, ad, a5, a6, a7, a8, a9, ba, bb, bc int64
	var q, ae, af, bd, be, bf, bg, r, bh, bi, bj, bk, B, bl, bm, bn int64
	var g, bo, bp, bq, br, bs, bt, bu, bv, ag, ah, bw, bx, ai int64
	var by, bz, aj, ak, bA, bB, bC, bD, s, t, u, bE, bF, al, am, e float64
	var bG, v, bH float64
	an = m.G0
	b = an - 2464
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(ao-(b+384)) < 131073 {
		goto d
	}
	Fn8678(m, b+384)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	C = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	by = *(*float64)(unsafe.Add(a, uint32(l1)))
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aP == 7 {
		goto m
	}
	h = C
n:
	if h == 0 {
		i = C
		goto o
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = aq
o:
	if i == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[66])))
	if int32(uint32(w)>>16) != i {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	D = c + ar
	E = w & 65535
	F = E << 3
	aQ = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = aQ
	bz = *(*float64)(unsafe.Add(a, uint32(D+F+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = bz
p:
	X = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = X
	Fn10157(m, b+352, b+288, 444824, 4007976)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if 1 < uint64(Z+-1) {
		goto q
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+352))
	ak = float64(0)
	if base.F64_gt(aj, ak)|base.F64_lt(aj, ak) == 1 {
		goto f
	}
b:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai
	m.G0 = b + 2464
	return
a:
	return
m:
	h = base.I32_trunc_sat_f64_u(by)
	goto n
e:
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aS
	Fn9162(m, b+2448, b+304, 444352, 4007904)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto p
f:
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aW
	G = 0
	bA = *(*float64)(unsafe.Add(a, uint32(l1)))
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aX == 7 {
		goto r
	}
	j = G
s:
	if j == 0 {
		k = G
		goto t
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = av
t:
	if k == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[67])))
	if int32(uint32(x)>>16) != k {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	H = c + aw
	I = x & 65535
	J = I << 3
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = aY
	bB = *(*float64)(unsafe.Add(a, uint32(H+J+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = bB
u:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aa
	Fn10157(m, b+336, b+240, 442192, 4008120)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a4
	Fn9881(m, b+320, b+224, b+208)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if base.I32_wrap_i64(ac) == 4 {
		goto h
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if ad&4294967295 == 4 {
		goto h
	}
	if ac == 1 {
		K = b + 368
		goto v
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a6
	Fn9067(m, b+2448, b+192)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	K = b + 2448
v:
	bC = *(*float64)(unsafe.Add(a, uint32(K)))
	if ad == 1 {
		L = b + 320
		goto w
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a8
	Fn9067(m, b+2432, b+176)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	L = b + 2432
w:
	bD = *(*float64)(unsafe.Add(a, uint32(L)))
	t = base.F64_sub(bC, bD)
x:
	N = 1
	af = 1
	if base.F64_gt(t, float64(0)) != 0 {
		l = N
		u = t
		r = af
		goto i
	}
	f = N
	e = t
	g = af
c:
	bG = *(*float64)(unsafe.Add(a, uint32(l1)))
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bo == 7 {
		goto y
	}
	z = 0
z:
	T = c + z
	v = float64(0)
A:
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = e
	if f == 0 {
		goto B
	}
	if base.F64_lt(v, e) == 0 {
		goto b
	}
C:
	if z != 0 {
		goto D
	}
	p = 0
E:
	if p == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+4008264+p<<2&28)))
	if int32(uint32(A)>>16) != p {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(T)+12))
	U = c + aM
	V = A & 65535
	W = V << 3
	bt = int64(*(*uint8)(unsafe.Add(a, uint32(U+V+W&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = bt
	bH = *(*float64)(unsafe.Add(a, uint32(U+W+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = bH
k:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	bw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bx
	Fn9881(m, b+2448, b+16, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	v = base.F64_add(v, float64(1))
	goto A
q:
	if Z == 0 {
		goto b
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aU
	au = Fn10003(m, b+272)
	a = m.M
	if au == 0 {
		goto b
	}
	goto f
r:
	j = base.I32_trunc_sat_f64_u(bA)
	goto s
g:
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a0
	Fn9162(m, b+2448, b+256, 441472, 4008048)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto u
i:
	P = 0
	bE = *(*float64)(unsafe.Add(a, uint32(l1)))
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bh == 7 {
		goto F
	}
	n = P
G:
	if n == 0 {
		o = P
		goto H
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = aF
H:
	if o == 0 {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[68])))
	if int32(uint32(y)>>16) != o {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	Q = c + aG
	R = y & 65535
	S = R << 3
	bi = int64(*(*uint8)(unsafe.Add(a, uint32(Q+R+S&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = bi
	bF = *(*float64)(unsafe.Add(a, uint32(Q+S+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = bF
I:
	B = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = B
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bl
	if 1 < uint64(B+-1) {
		goto J
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+368))
	am = float64(0)
	if base.F64_gt(al, am)|base.F64_lt(al, am) == 1 {
		goto b
	}
	f = l
	e = u
	g = r
	goto c
K:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bg
	O = 0
	aD = Fn10149(m, b+128, b+112)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != 1 {
		f = O
		e = s
		g = q
		goto c
	}
	l = O
	u = s
	r = q
	goto i
h:
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bc
	Fn9070(m, b+2448, 1, b+160, b+144)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	q = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = 0
	ae = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = ae
	if q != ae {
		goto K
	}
	t = s
	goto x
F:
	n = base.I32_trunc_sat_f64_u(bE)
	goto G
l:
	bj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bk
	Fn9162(m, b+2448, b+96, 444976, 4008192)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto I
J:
	if B == 0 {
		f = l
		e = u
		g = r
		goto c
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bn
	aI = Fn10003(m, b+80)
	a = m.M
	if aI != 0 {
		goto b
	}
	f = l
	e = u
	g = r
	goto c
y:
	z = base.I32_trunc_sat_f64_u(bG)
	goto z
B:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bs
	aJ = Fn10149(m, b+64, b+48)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != -1 {
		goto b
	}
	goto C
D:
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(T)+6)))
	p = aL
	goto E
j:
	bu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bv
	Fn9162(m, b+2448, b+32, 448552, 4008264)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn8375(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ac, b, ad, ae, v, c, d, af, e, q, ag, w, x, y, ah, ai int32
	var aj, z, f, ak, g, r, al, A, B, C, am, an, D, h, ao, i int32
	var s, ap, E, F, G, aq, ar, as, H, j, at, k, t, au, I, J int32
	var K, av, aw, L, l, ax, n, u, ay, N, O, P, az, aA, aB, aC int32
	var Q, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int64
	var aS, aT, aU, aV, aW, R, S, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int64
	var a6, a7, a8, T, U, o, p, V, W, a9, ba, bb, bc, bd, be, bf int64
	var bg, X, Y, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, Z, aa, br int64
	var bs, bt, bu, bv, bw, ab int64
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG float64
	ac = m.G0
	b = ac - 2544
	m.G0 = b
	if 33030144 <= uint32(b+496) {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(ad-(b+496)) < 131073 {
		goto b
	}
	Fn8678(m, b+496)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
b:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = Q
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aE
	v = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bx = *(*float64)(unsafe.Add(a, uint32(l2)))
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aF == 7 {
		goto h
	}
	d = v
i:
	if d == 0 {
		e = v
		goto j
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = af
j:
	if e == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[69])))
	if int32(uint32(q)>>16) != e {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	w = c + ag
	x = q & 65535
	y = x << 3
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aG
	by = *(*float64)(unsafe.Add(a, uint32(w+y+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = by
k:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aM
	Fn10157(m, b+448, b+352, 127160, 3798312)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	aR = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aP
	Fn9870(m, b+432, b+336, b+320, b+304)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	z = 0
	bz = *(*float64)(unsafe.Add(a, uint32(l2)))
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aT == 7 {
		goto l
	}
	f = z
m:
	if f == 0 {
		g = z
		goto n
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = ak
n:
	if g == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[70])))
	if int32(uint32(r)>>16) != g {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	A = c + al
	B = r & 65535
	C = B << 3
	aU = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aU
	bA = *(*float64)(unsafe.Add(a, uint32(A+C+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = bA
o:
	R = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = R
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aY
	Fn9881(m, b+432, b+272, b+256)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a0
	D = 0
	bB = *(*float64)(unsafe.Add(a, uint32(l2)))
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a1 == 7 {
		goto p
	}
	h = D
q:
	if h == 0 {
		i = D
		goto r
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = ao
r:
	if i == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[71])))
	if int32(uint32(s)>>16) != i {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	E = c + ap
	F = s & 65535
	G = F << 3
	a2 = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a2
	bC = *(*float64)(unsafe.Add(a, uint32(E+G+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = bC
s:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a8
	Fn10157(m, b+432, b+224, 131160, 3798528)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = U
	o = 2
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = o
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = p
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = o
	W = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = W
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = W
	Fn9924(m, b+432, b+208, b+192, b+176, b+160, b+144, b+128)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	H = 0
	bD = *(*float64)(unsafe.Add(a, uint32(l2)))
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bd == 7 {
		goto t
	}
	j = H
u:
	if j == 0 {
		k = H
		goto v
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = at
v:
	if k == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[72])))
	if int32(uint32(t)>>16) != k {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	I = c + au
	J = t & 65535
	K = J << 3
	be = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = be
	bE = *(*float64)(unsafe.Add(a, uint32(I+K+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = bE
w:
	X = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = X
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bi
	Fn9881(m, b+432, b+96, b+80)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	L = 0
	bF = *(*float64)(unsafe.Add(a, uint32(l2)))
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bj == 7 {
		goto x
	}
	l = L
y:
	if l == 0 {
		n = L
		goto z
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = ax
z:
	if n == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[73])))
	if int32(uint32(u)>>16) != n {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	N = c + ay
	O = u & 65535
	P = O << 3
	bk = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bk
	bG = *(*float64)(unsafe.Add(a, uint32(N+P+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = bG
A:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bq
	Fn10157(m, b+432, b+48, 131176, 3798744)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aa
	br = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bt
	Fn9870(m, b+432, b+32, b+16, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aC == 0 {
		goto B
	}
	bv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bw
C:
	m.G0 = b + 2544
	return
a:
	return
h:
	d = base.I32_trunc_sat_f64_u(bx)
	goto i
c:
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aI
	Fn9162(m, b+432, b+368, 443768, 3798240)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto k
l:
	f = base.I32_trunc_sat_f64_u(bz)
	goto m
d:
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aW
	Fn9162(m, b+432, b+288, 444040, 3798384)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto o
p:
	h = base.I32_trunc_sat_f64_u(bB)
	goto q
e:
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a4
	Fn9162(m, b+432, b+240, 241168, 3798456)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto s
t:
	j = base.I32_trunc_sat_f64_u(bD)
	goto u
f:
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bg
	Fn9162(m, b+432, b+112, 444040, 3798600)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto w
x:
	l = base.I32_trunc_sat_f64_u(bF)
	goto y
g:
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bm
	Fn9162(m, b+432, b+64, 443768, 3798672)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto A
B:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
	goto C
}
func Fn8462(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var R, b, S, T, U, V, e, W, f, c, X, n, g, Y, o, Z int32
	var aa, ab, ac, p, q, ad, ae, r, af, ag, ah, ai, aj, ak, al, am int32
	var an, ao, ap, aq, ar, as, at, k, l, s, au int32
	var d, t, av, aw, ax, u, v, ay, az, aA, aB, w, aC, h, aD, aE int64
	var x, i, aF, y, z, j, aG, A, aH, aI, aJ, aK, aL, aM, aN, B int64
	var C, D, aO, E, aP, aQ, aR, F, aS, aT, aU, aV, G, H, aW, aX int64
	var aY, aZ, a0, a1, I, J, a2, a3, a4, a5, K, a6, a7, a8, a9, ba int64
	var L, N int64
	var bb, bc, bd, be, bf, bg, O, P, Q, bh float64
	_ = U
	R = m.G0
	b = R - 2736
	m.G0 = b
	if 33030144 <= uint32(b+688) {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(S-(b+688)) < 131073 {
		goto c
	}
	Fn8678(m, b+688)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[6]))
	e = Fn10114(m, l1, 4)
	a = m.M
	W = Fn10113(m, V+1150, e)
	a = m.M
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	c = e + f
	X = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(X)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = base.F64_convert_i32_u(W)
	Fn10056(m, e)
	a = m.M
	n = 2
	Fn9120(m, b+656, n)
	a = m.M
	bb = *(*float64)(unsafe.Add(a, uint32(b)+656))
	g = f + base.I32_trunc_sat_f64_u(bb)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(n)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4607182418800017408
	Y = 1
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(Y)
	o = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[74])))
	if o != 0 {
		goto f
	}
	Z = Fn10115(m, 211840)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(Z)
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = t
	av = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ax
	Fn9394(m, b+672, b+432, 2189616, b+416)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
g:
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = u
	v = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = v
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = u
	aA = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aB
	Fn9304(m, b+672, b+400, b+384, b+368)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = w
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aC
	if base.I32_wrap_i64(w) == 0 {
		goto h
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = h
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = h
	Fn9166(m, b+544, b+352, 6328, b+336, 2925816, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = f + p
	x = int64(*(*uint8)(unsafe.Add(a, uint32(q)+336)))
	bc = *(*float64)(unsafe.Add(a, uint32(q)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(p)
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = x
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = i
	aF = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aF
	Fn9881(m, b+544, b+320, b+304)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	bd = *(*float64)(unsafe.Add(a, uint32(b)+544))
	y = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(y)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = bd
	if uint32(base.I32_wrap_i64(y)) < 3 {
		goto i
	}
	Fn10056(m, e)
	a = m.M
i:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	r = f + ae
	z = int64(*(*uint8)(unsafe.Add(a, uint32(r)+560)))
	be = *(*float64)(unsafe.Add(a, uint32(r)+552))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = z
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = j
	aG = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aG
	Fn9881(m, b+544, b+288, b+272)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	bf = *(*float64)(unsafe.Add(a, uint32(b)+544))
	A = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(A)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = bf
	if uint32(base.I32_wrap_i64(A)) < 3 {
		goto j
	}
	Fn10056(m, e)
	a = m.M
j:
	aH = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aH
	bg = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = bg
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ag == 0 {
		goto k
	}
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aL
	Fn9166(m, b+544, b+256, 6328, b+240, 2927760, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aN
	ai = *(*int32)(unsafe.Add(a, _consts[75]))
	if ai != 0 {
		O = float64(87792)
		goto l
	}
	aj = Fn9354(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	O = base.F64_convert_i32_u(aj)
l:
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = O
	B = 6
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = B
	C = 4681382961000480768
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = C
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	aO = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aO
	Fn9303(m, b+544, b+224, b+208, 1865583036)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = E
	aP = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aP
	if base.I32_wrap_i64(E) != 6 {
		goto m
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aR
	Fn8778(m, b+464, b+128)
	a = m.M
	F = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if 1 < uint64(F+-1) {
		goto n
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+464))
	Q = float64(0)
	if base.F64_gt(P, Q)|base.F64_lt(P, Q) == 1 {
		goto b
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 6
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = 4680891479302864896
	at = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	k = Fn10049(m, at, 72)
	a = m.M
	l = f + k
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	s = 16
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = k + s
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(k)
	K = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b))) = ba
	Fn9302(m, b+544, b+32, b+s, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
e:
	bh = *(*float64)(unsafe.Add(a, uint32(b)+544))
	L = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(L)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = bh
	if uint32(base.I32_wrap_i64(L)) < 3 {
		goto o
	}
	Fn10056(m, e)
	a = m.M
o:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	m.G0 = b + 2736
	return
a:
	return
f:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(o)
	goto g
k:
	Fn10017(m, 42, 96824)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn10017(m, 42, 96824)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a1
	Fn10157(m, b+608, b+192, 207472, 6193104)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	I = 6
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = I
	J = 4680891479302864896
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = I
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a5
	Fn9870(m, b+544, b+176, b+160, b+144)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto e
b:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aV
	Fn10157(m, b+624, b+96, 207472, 2927832)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	G = 6
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = G
	H = 4680891479302864896
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	aW = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aZ
	Fn9870(m, b+544, b+80, b+64, b+48)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto e
n:
	if F == 0 {
		goto d
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aT
	am = Fn10003(m, b+112)
	a = m.M
	if am == 0 {
		goto d
	}
	goto b
	goto b
}
func Fn8524(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ab, b, ac, ad, w, c, f, ae, g, p, af, x, y, z, ag, ah int32
	var A, h, ai, i, q, aj, B, C, D, ak, al, E, j, am, k, r int32
	var an, F, G, H, ao, ap, I, l, aq, n, s, ar, J, K, L, as int32
	var at, t, au, av, aw, ax, ay, az, aA int32
	var d, aB, aC, aD, aE, N, O, aF, aG, aH, aI, u, aJ, aK, aL, aM int64
	var aN, aO, aP, P, Q, aQ, aR, aS, aT, aU, aV, R, S, aW, aX, aY int64
	var aZ, a0, a1, a2, a3, T, o, a4, a5, a6, a7, a8, a9, ba, bb, bc int64
	var bd, be, bf, bg, bh, bi, bj, bk, bl, bm, U, e, V, W, X, Y int64
	var bn, bo int64
	var bp, bq, br, bs, bt, Z, aa, bu, bv, bw, bx, v, by float64
	ab = m.G0
	b = ab - 2576
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(ac-(b+528)) < 131073 {
		goto b
	}
	Fn8678(m, b+528)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	w = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bp = *(*float64)(unsafe.Add(a, uint32(l2)))
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aB == 7 {
		goto j
	}
	f = w
k:
	if f == 0 {
		g = w
		goto l
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = ae
l:
	if g == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[76])))
	if int32(uint32(p)>>16) != g {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	x = c + af
	y = p & 65535
	z = y << 3
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aC
	bq = *(*float64)(unsafe.Add(a, uint32(x+z+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = bq
m:
	N = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = N
	br = *(*float64)(unsafe.Add(a, uint32(l5)))
	ah = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(br))))
	if 1 < uint32(ah) {
		t = l4
		goto d
	}
	A = 0
	bs = *(*float64)(unsafe.Add(a, uint32(l2)))
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aF == 7 {
		goto n
	}
	h = A
o:
	if h == 0 {
		i = A
		goto p
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = ai
p:
	if i == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[77])))
	if int32(uint32(q)>>16) != i {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	B = c + aj
	C = q & 65535
	D = C << 3
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(B+C+D&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aG
	bt = *(*float64)(unsafe.Add(a, uint32(B+D+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = bt
q:
	u = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = u
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aJ
	if 1 < uint64(u+-1) {
		goto r
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+480))
	aa = float64(0)
	if base.F64_gt(Z, aa)|base.F64_lt(Z, aa) == 1 {
		goto f
	}
g:
	U = 6
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = U
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e
	V = 7
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = V
	W = 4692129725089316864
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = W
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e
	Y = 4680777130093576192
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e
	Fn9125(m, b+416, b+208, b+192, b+176, b+160)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bo
	Fn10015(m, b+144)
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
j:
	f = base.I32_trunc_sat_f64_u(bp)
	goto k
c:
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aE
	Fn9162(m, b+432, b+320, 487888, 4359480)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto m
d:
	aY = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aZ
	v = float64(0)
s:
	au = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if au != 7 {
		goto t
	}
	by = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.I32_trunc_sat_f64_u(by) == 0 {
		goto u
	}
t:
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a3
	Fn10157(m, b+464, b+128, 3152, 4359912)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = T
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = v
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a4
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = T
	ba = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ba
	Fn9933(m, b+432, b+112, b+96, b+80, b+64, b+48)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = be
	Fn10157(m, b+480, b+32, 5336, 4359984)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bg
	v = base.F64_add(v, float64(1))
	goto s
n:
	h = base.I32_trunc_sat_f64_u(bs)
	goto o
e:
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aI
	Fn9162(m, b+432, b+304, 487888, 4359552)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto q
f:
	E = 0
	bu = *(*float64)(unsafe.Add(a, uint32(l2)))
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aM == 7 {
		goto v
	}
	j = E
w:
	if j == 0 {
		k = E
		goto x
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = am
x:
	if k == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[78])))
	if int32(uint32(r)>>16) != k {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	F = c + an
	G = r & 65535
	H = G << 3
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aN
	bv = *(*float64)(unsafe.Add(a, uint32(F+H+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = bv
y:
	P = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = P
	Fn10157(m, b+448, b+256, 5336, 4359696)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aR
	I = 0
	bw = *(*float64)(unsafe.Add(a, uint32(l2)))
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aS == 7 {
		goto z
	}
	l = I
A:
	if l == 0 {
		n = I
		goto B
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = aq
B:
	if n == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[79])))
	if int32(uint32(s)>>16) != n {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	J = c + ar
	K = s & 65535
	L = K << 3
	aT = int64(*(*uint8)(unsafe.Add(a, uint32(J+K+L&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aT
	bx = *(*float64)(unsafe.Add(a, uint32(J+L+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = bx
C:
	R = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = R
	Fn10157(m, b+432, b+224, 3152, 4359840)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aX
	t = b + 448
	goto d
r:
	if u == 0 {
		goto g
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aL
	al = Fn10003(m, b+288)
	a = m.M
	if al == 0 {
		goto g
	}
	goto f
v:
	j = base.I32_trunc_sat_f64_u(bu)
	goto w
h:
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aP
	Fn9162(m, b+432, b+272, 487888, 4359624)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto y
z:
	l = base.I32_trunc_sat_f64_u(bw)
	goto A
i:
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aV
	Fn9162(m, b+432, b+240, 487888, 4359768)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto C
u:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ay == 0 {
		goto D
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bk
	Fn10004(m, l0, b+16, b)
	a = m.M
E:
	m.G0 = b + 2576
	return
D:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bm
	goto E
}
