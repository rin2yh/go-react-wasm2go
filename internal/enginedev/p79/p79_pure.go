package p79

import (
	base "github.com/rin2yh/goreact/internal/enginedev/base"
	_ "github.com/rin2yh/goreact/internal/enginedev/p78"
	"math"
	"unsafe"
)

func Fn108(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var U, b, r, s, V, W, X, Y, Z, aa, t, j, ab, ac, ad, u int32
	var v, ae, af, w, k, l, e, x, ag, ah, y, ai, z, aj, A, B int32
	var C, ak, al, am, an, ao, ap, aq, ar, as, D, E, n, f, at, au int32
	var av, aw, c, F, ax, g, ay, az, aA, G, H, o, I, J, aB, p int32
	var aC int32
	var d, aD, K, h, aE, aF, aG, aH, L, N, i, aI, aJ, O, P, Q int64
	var R, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int64
	var aY, aZ, S, q, T float64
	_, _, _, _, _ = ad, af, ag, al, ao
	U = m.G0
	b = U - 2464
	m.G0 = b
	r = -1
	s = 0
i:
	if r == 1 {
		C = s
		goto c
	}
	if 33030144 <= uint32(b+400) {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(V-(b+400)) < 131073 {
		goto d
	}
	Fn1437(m, b+400)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	Fn1344(m, b+384, l1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y != 0 {
		goto e
	}
	aY = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(aY) != 0 {
		goto e
	}
	S = float64(0)
	K = 7
j:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = K
	*(*float64)(unsafe.Add(a, uint32(l3))) = S
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = h
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	Fn2485(m, l0, b+200, b+184)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	t = aa + l1
	j = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[2]))))
	q = *(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[3])))
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = base.I64_extend_i32_u(j) & 255
	if 1 < uint32((j+-1)&255) {
		goto k
	}
	T = float64(0)
	if base.F64_gt(q, T)|base.F64_lt(q, T) == 1 {
		goto f
	}
b:
	aO = int64(*(*uint32)(unsafe.Add(a, uint32(b)+392)))
	as = 2
	D = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[5]))))
	n = D * 12
	f = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[6])))
	at = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[7])))
	if uint32(at) <= uint32(f) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[6]))) = f + E
	au = *(*int32)(unsafe.Add(a, _consts[8]))
	av = 72
	*(*uint8)(unsafe.Add(a, uint32(au+int32(uint32(f)>>4)))) = uint8(av)
	c = f
m:
	F = 0
	ax = *(*int32)(unsafe.Add(a, _consts[1]))
	g = ax + c
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	aP = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aQ
	Fn3788(m, c, 0, b+56)
	a = m.M
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aS
	Fn3788(m, c, 1, b+40)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(c)
	if aO != 0 {
		goto n
	}
	Fn3714(m, 42, 85048)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
o:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = b + 2464
	return
a:
	aA = int32(m.ExcTag)
	aX = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aA == 0 {
		goto q
	}
	m.ExcPending = 1
r:
	return
n:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aW
	Fn1569(m, b+224, b+24, 148144, b+8, 1390544, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto p
c:
	if C != 0 {
		goto s
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = i
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = i
	Fn2485(m, b+272, b+104, b+88)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = am + -1
	O = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = O
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	Fn1341(m, b+240, l1, b+72)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
e:
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aZ = *(*float64)(unsafe.Add(a, uint32(l3)))
	S = aZ
	K = aD
	goto j
f:
	L = 2
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = L
	N = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = N
	Fn1341(m, b+304, l1, b+152)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = 0
	u = *(*int32)(unsafe.Add(a, _consts[9]))
	v = u + 1
	*(*int32)(unsafe.Add(a, _consts[9])) = v
	ae = *(*int32)(unsafe.Add(a, _consts[10]))
	if u < ae {
		z = v
		goto g
	}
	af = 0
	w = *(*int32)(unsafe.Add(a, _consts[9]))
	k = *(*int32)(unsafe.Add(a, _consts[10]))
	if w <= k {
		x = k
		goto t
	}
	l = k
u:
	if l != 0 {
		goto v
	}
	e = 8
w:
	if e < w {
		l = e
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = e
	x = e
t:
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[11]))
	y = Fn1433(m, ah, x*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[11])) = y
	if y != 0 {
		goto x
	}
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if j&255 == 0 {
		goto b
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aH
	ab = Fn3700(m, b+168)
	a = m.M
	if ab == 0 {
		goto b
	}
	goto f
g:
	aj = *(*int32)(unsafe.Add(a, _consts[11]))
	A = aj + z*164 + -164
	B = b + 220
	if B == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	C = 0
	goto c
x:
	ai = *(*int32)(unsafe.Add(a, _consts[9]))
	z = ai
	goto g
v:
	e = l << 1
	goto w
y:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = ap + -1
	Q = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Q
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = R
	aK = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aK
	aL = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = R
	Fn1341(m, b+240, l1, b+136)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aN
	Fn3712(m, b+120)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto o
l:
	aw = Fn3716(m, E, 72)
	a = m.M
	c = aw
	goto m
q:
	G = int32(aX)
	m.G0 = b
	H = *(*int32)(unsafe.Add(a, uint32(G+4)))
	o = *(*int32)(unsafe.Add(a, uint32(G)))
	I = b + 220
	J = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if J == 0 {
		goto h
	}
	if I == 0 {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	if aB == I {
		goto z
	}
	p = 0
A:
	if p != 0 {
		goto B
	}
	Fn21(m, o, H)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	r = p
	s = H
	goto i
h:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	p = J
	goto A
}
func Fn291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aa, b, ab, ac, c, t, u, q, i, ad, ae, af, ag, f, ah, v int32
	var ai, w, aj, e, x, j, ak, y, z, r, k, al, am, an, ao, h int32
	var ap, A, l, B, C, aq, D, ar, s, as, E, F, at, au, G, av int32
	var H, I, g, aw, ax, J, ay, az, K, aA, n, aB, aC, aD, L, N int32
	var aE, aF, aG, O, aH int32
	var d, P, Q, aI, aJ, aK, R, S, aL, aM, aN, aO, o, aP, aQ, aR int64
	var aS, aT, aU, T, U, p, aV, aW, aX, aY, aZ, a0 int64
	var a1, V, a2, W, X, a3, a4, Y, Z float64
	aa = m.G0
	b = aa - 2352
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ab-(b+288)) < 131073 {
		goto c
	}
	Fn1437(m, b+288)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
c:
	d = 0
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
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	t = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[5]))))
	q = t * 12
	i = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[6])))
	ad = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[7])))
	if uint32(ad) <= uint32(i) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[6]))) = i + u
	ae = *(*int32)(unsafe.Add(a, _consts[8]))
	af = 37
	*(*uint8)(unsafe.Add(a, uint32(ae+int32(uint32(i)>>4)))) = uint8(af)
	f = i
f:
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ah+f))) = l1
	v = 0
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	w = ai + f + v
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(w)+16)) = uint8(v)
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aj+f)+4)) = 1
	e = c + f
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	j = c + x
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[15]))))
	if ak != 7 {
		goto b
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[18])))
	if base.I32_trunc_sat_f64_u(a1) != 0 {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[5]))))
	r = y * 12
	k = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[6])))
	al = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[7])))
	if uint32(al) <= uint32(k) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[6]))) = k + z
	am = *(*int32)(unsafe.Add(a, _consts[8]))
	an = 72
	*(*uint8)(unsafe.Add(a, uint32(am+int32(uint32(k)>>4)))) = uint8(an)
	h = k
h:
	ap = 0
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	l = A + h
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 4
	B = h + 16
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	base.MemoryFill(m, A+B, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(c+h))) = 0
	V = base.F64_convert_i32_u(h)
	*(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[18]))) = V
	C = 72
	*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[15]))) = uint8(C)
	Fn3743(m, x)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(C)
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = V
	Fn3743(m, f)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	D = c + aq
	ar = 1
	*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[17]))) = uint8(ar)
	*(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[16]))) = 0
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn292(m, b+272, s)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	E = c + s
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+272))
	*(*float64)(unsafe.Add(a, uint32(E)+uint32(_consts[20]))) = a2
	P = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[21]))) = uint8(P)
	if uint32(base.I32_wrap_i64(P)) < 3 {
		goto i
	}
	Fn3743(m, s)
	a = m.M
i:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[22]))
	G = Fn3694(m, at, 6)
	a = m.M
	av = *(*int32)(unsafe.Add(a, _consts[1]))
	H = G + av
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(H))) = au + 489
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 6
	W = base.F64_convert_i32_u(G)
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = W
	I = 3
	Fn1521(m, b+256, I)
	a = m.M
	X = *(*float64)(unsafe.Add(a, uint32(b)+256))
	g = c + base.I32_trunc_sat_f64_u(X)
	aw = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(aw)
	ax = 1536
	*(*uint16)(unsafe.Add(a, uint32(g)+17)) = uint16(ax)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4680835953965662208
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = W
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(I)
	J = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	if J != 0 {
		goto j
	}
	ay = Fn3794(m, 140560)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(ay)
	Q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Q
	aI = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aK
	Fn2030(m, b+2336, b+160, 1061288, b+144)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
k:
	K = c + F
	*(*float64)(unsafe.Add(a, uint32(K)+uint32(_consts[24]))) = X
	R = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[25]))) = uint8(R)
	if uint32(base.I32_wrap_i64(R)) < 3 {
		goto b
	}
	Fn3743(m, F)
	a = m.M
b:
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	n = c + aA
	a3 = *(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[16])))
	S = int64(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[17]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = a3
	if S != 1 {
		goto l
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aM
m:
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+176))
	aC = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[17]))) = uint8(aC)
	*(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[16]))) = base.F64_add(a4, float64(1))
	aD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aD != 32 {
		goto n
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	N = c + L
	o = int64(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[26]))))
	Y = *(*float64)(unsafe.Add(a, uint32(N)+uint32(_consts[27])))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(L)
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = o
	aP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	aS = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b))) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	Fn1909(m, b+2336, b+32, b+16, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
d:
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a0
	m.G0 = b + 2352
	return
a:
	return
e:
	ag = Fn3716(m, u, 37)
	a = m.M
	f = ag
	goto f
g:
	ao = Fn3716(m, z, 72)
	a = m.M
	h = ao
	goto h
j:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(J)
	goto k
l:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aO
	Fn1524(m, b+176, b+128)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto m
n:
	aT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aU
	Fn3826(m, b+272, b+112, 47120, 1672640)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = U
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	O = c + aG
	Z = *(*float64)(unsafe.Add(a, uint32(O)+uint32(_consts[27])))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = Z
	p = int64(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[26]))))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	aV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	aY = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	Fn2479(m, b+2336, b+96, b+80, b+64, b+48)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn302(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var G, b, H, I, J, c, f, r, s, K, t, L, N, i, j, O int32
	var P, Q, R, k, S, T, U, l, V, W, X, Y int32
	var g, u, Z, aa, ab, ac, ad, ae, v, w, af, ag, ah, ai, x, y int64
	var aj, ak, al, am, an, z int64
	var d, h, A, B, ao, C, e, D, n, o, ap, aq, ar, p, E, q float64
	var F float64
	_ = K
	G = m.G0
	b = G - 2224
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(H-(b+160)) < 131073 {
		goto h
	}
	Fn1437(m, b+160)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
h:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	c = J + l1
	d = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[28])))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = base.I64_extend_i32_u(f)
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = d
	h = *(*float64)(unsafe.Add(a, uint32(l2)))
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if u != 1 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 2
	r = base.B2i32(f != 1) | base.F64_ne(h, d)
	if r != 0 {
		goto c
	}
	e = base.F64_convert_i32_u(r)
e:
	D = float64(0)
	if base.F64_gt(e, D)|base.F64_lt(e, D) != 1 {
		goto f
	}
	n = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[28])))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))))
	v = base.I64_extend_i32_u(i)
	if i != 7 {
		goto j
	}
	if base.I32_trunc_sat_f64_u(n) == 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = n
l:
	af = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	Fn1569(m, b+2208, b+64, 5336, b+48, 1162592, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	x = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))) = uint8(x)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))) = ap
	if uint32(base.I32_wrap_i64(x)) < 3 {
		goto f
	}
m:
	Fn3743(m, l1)
	a = m.M
f:
	P = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[30]))) = uint8(P)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[31]))) = 4607182418800017408
	aq = *(*float64)(unsafe.Add(a, uint32(c)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = aq
	y = int64(*(*uint8)(unsafe.Add(a, uint32(c)+912)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	aj = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aj
	Fn3826(m, b+2208, b+32, 85768, 1162664)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+2216))
	if R != 7 {
		goto n
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	if base.I32_trunc_sat_f64_u(ar) == 0 {
		goto o
	}
n:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[32]))))
	p = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[33])))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = base.I64_extend_i32_u(k) & 255
	if 1 < uint32((k+-1)&255) {
		goto p
	}
	E = float64(0)
	if base.F64_gt(p, E)|base.F64_lt(p, E) != 1 {
		goto g
	}
b:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	m.G0 = b + 2224
	return
a:
	return
c:
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ae
	Fn3826(m, b+2208, b+80, 5336, 1162520)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 2
	N = *(*int32)(unsafe.Add(a, uint32(b)+2216))
	ao = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	C = base.F64_convert_i32_u(base.B2i32(N == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ao) == 0))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = C
	e = C
	goto e
i:
	s = base.I32_wrap_i64(u)
	if s&-129 != 67 {
		goto q
	}
	if f&127 == 67 {
		goto r
	}
q:
	if s == f {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 2
	goto c
r:
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ac
	t = Fn3807(m, b+112, b+96)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 2
	if t == 0 {
		goto c
	}
	if t != 0 {
		goto t
	}
	B = float64(1)
u:
	e = B
	goto e
s:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 2
	K = base.B2i32(base.I32_trunc_sat_f64_u(h) != base.I32_trunc_sat_f64_u(d))
	if base.I32_trunc_sat_f64_u(h) != base.I32_trunc_sat_f64_u(d) {
		goto c
	}
	if base.I32_trunc_sat_f64_u(h) != base.I32_trunc_sat_f64_u(d) {
		goto v
	}
	A = float64(0)
w:
	e = A
	goto e
v:
	A = float64(1)
	goto w
t:
	B = float64(0)
	goto u
x:
	Fn3714(m, 42, 85048)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = n
	if i == 0 {
		goto x
	}
	goto l
k:
	o = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))) = o
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))) = uint8(w)
	j = base.I32_wrap_i64(w)
	if !(2 < uint32(j)) {
		*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = uint8(j)
		*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = o
		goto f
	}
	Fn3743(m, l1)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = o
	goto m
o:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[36]))))
	q = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = base.I64_extend_i32_u(l) & 255
	if 1 < uint32((l+-1)&255) {
		goto y
	}
	F = float64(0)
	if base.F64_gt(q, F)|base.F64_lt(q, F) != 1 {
		goto d
	}
	goto b
g:
	T = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[32]))) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[33]))) = 4607182418800017408
	Fn312(m, b+2208, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
p:
	if k&255 == 0 {
		goto g
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	S = Fn3700(m, b+16)
	a = m.M
	if S != 0 {
		goto b
	}
	goto g
d:
	W = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[36]))) = uint8(W)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))) = 4607182418800017408
	Fn312(m, b+2208, l1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
y:
	if l&255 == 0 {
		goto d
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	V = Fn3700(m, b)
	a = m.M
	if V != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn306(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var A, b, B, C, h, i, e, D, E, F, j, G, k, H, l, I int32
	var J, K, L, N, O, P, Q int32
	var d, R, S, c, T, f, n, U, V, g, W, X, Y, Z, aa, ab int64
	var ac, ad, o, p, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int64
	var aq, ar, q, as, at, r, s, au, av, aw, ax, ay, az, t int64
	var aA, aB, u, aC, v, w, x, y, z float64
	A = m.G0
	b = A - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(B-(b+416)) < 131073 {
		goto d
	}
	Fn1437(m, b+416)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	R = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	S = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = S
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	aA = *(*float64)(unsafe.Add(a, uint32(b)+400))
	i = base.I32_trunc_sat_f64_u(aA)
	e = h + i
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(D) < 4 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(E) < 4 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = *(*int64)(unsafe.Add(a, uint32(h+F)+24))
	if c == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(c) {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	l = 1
h:
	if l == 6 {
		goto i
	}
	w = float64(0)
j:
	x = w
k:
	if base.F64_eq(x, float64(0)) != 0 {
		goto l
	}
	aa = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aa
	ab = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ab
	Fn3826(m, b+368, b+208, 84560, 1392776)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ad
	Fn3826(m, b+352, b+192, 84576, 1392848)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = o
	p = 4685670781470900224
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = o
	ae = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ah
	Fn2474(m, b+336, b+176, b+160, b+144)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
l:
	ai = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aj
	Fn299(m, b+400, l1, b+128)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	ap = *(*int64)(unsafe.Add(a, uint32(l6)))
	aq = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ap
	ar = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ao
	Fn307(m, b+384, l1, b+112, b+96, b+80, b+64)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if 1 < uint64(q+-1) {
		goto m
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+384))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) == 1 {
		goto e
	}
c:
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Q == 0 {
		goto n
	}
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = az
o:
	m.G0 = b + 2464
	return
a:
	return
f:
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = g
	k = base.I32_wrap_i64(g)
	if k != 33 {
		l = k
		goto h
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = X
	Fn1906(m, b+304, b+240)
	a = m.M
	Y = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Z
	H = Fn3806(m, b+224, 26696, 8)
	a = m.M
	x = base.F64_convert_i32_s(H)
	goto k
b:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(i)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	U = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = U
	Fn2167(m, b+336, b+256, 3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+344))
	aC = *(*float64)(unsafe.Add(a, uint32(b)+336))
	g = V
	v = aC
	goto f
g:
	if c&4398046511104 == 0 {
		goto p
	}
	j = b + 336
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
	T = *(*int64)(unsafe.Add(a, uint32(b)+344))
	aB = *(*float64)(unsafe.Add(a, uint32(b)+336))
	f = T
	u = aB
q:
	if base.I32_wrap_i64(f) != 0 {
		g = f
		v = u
		goto f
	}
	goto b
p:
	f = int64(uint64(c)>>43) & 255
	u = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto q
i:
	w = float64(1)
	goto j
e:
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = r
	s = 4685688373656944640
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	au = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	aw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ax
	Fn597(m, b+336, l1, b+32, b+16, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto c
m:
	if q == 0 {
		goto c
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = at
	O = Fn3700(m, b+48)
	a = m.M
	if O == 0 {
		goto c
	}
	goto e
n:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	goto o
}
func Fn359(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var v, b, w, x, y, z, d, A, B, C, D, E, F, G, H int32
	var c, e, f, I, J, g, K, L, h, N, O, P, Q, i, j, R int64
	var S, T, U, V, W, X, Y, k, l, Z, aa, ab, ac, ad, ae, n int64
	var o, af, ag, ah, ai, aj, ak, p, al, am, an, ao, ap, aq, q int64
	var ar, as, r, s, t, u float64
	v = m.G0
	b = v - 2528
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(w-(b+480)) < 131073 {
		goto d
	}
	Fn1437(m, b+480)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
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
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e
	f = 4680658382837776384
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
	Fn1888(m, b+384, b+288, b+272)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+384))
	if base.F64_eq(ar, float64(0)) != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 37
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(l1)
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	d = z + l1
	g = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1408)))
	as = *(*float64)(unsafe.Add(a, uint32(d)+1400))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = g
	if g != 6 {
		goto g
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = L
	Fn1937(m, b+352, b+176)
	a = m.M
	h = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if 1 < uint64(h+-1) {
		goto h
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+352))
	s = float64(0)
	if base.F64_gt(r, s)|base.F64_lt(r, s) == 1 {
		goto e
	}
f:
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = n
	o = 4680658382837776384
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = o
	af = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ah
	Fn2474(m, b+432, b+64, b+48, b+32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
i:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ak
j:
	p = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if 1 < uint64(p+-1) {
		goto k
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+448))
	u = float64(0)
	if base.F64_gt(t, u)|base.F64_lt(t, u) == 1 {
		goto c
	}
b:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
l:
	m.G0 = b + 2528
	return
a:
	return
g:
	X = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Y
	Fn3826(m, b+400, b+256, 84024, 1679840)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = k
	l = 4680658382837776384
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = l
	Z = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ad
	Fn2479(m, b+448, b+240, b+224, b+208, b+192)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto j
e:
	P = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	Fn3826(m, b+416, b+144, 84024, 1236680)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = i
	j = 4680658382837776384
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = j
	R = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn2479(m, b+432, b+128, b+112, b+96, b+80)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto i
h:
	if h == 0 {
		goto f
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	A = Fn3700(m, b+160)
	a = m.M
	if A == 0 {
		goto f
	}
	goto e
c:
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ao
	Fn3826(m, b+464, b, 86176, 1236752)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aq
	goto l
k:
	if p == 0 {
		goto b
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = am
	G = Fn3700(m, b+16)
	a = m.M
	if G == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn390(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var u, b, v, w, x, y, c, z, A, B, C, D, E, F, G, H int32
	var I, J int32
	var K, d, L, N, O, P, e, f, Q, R, S, T, U, g, V, W int64
	var X, Y, h, i, Z, aa, ab, ac, ad, j, ae, af, ag, ah, k, l int64
	var ai, aj, ak, al, am, an, n, ao, ap, aq, ar, o, p, q int64
	var as, at, r, au, av, aw, s, ax, ay, az, t, aA, aB, aC, aD float64
	u = m.G0
	b = u - 2352
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(v-(b+288)) < 131073 {
		goto b
	}
	Fn1437(m, b+288)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	Fn386(m, b+2336, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	c = y + l1
	K = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3536)))
	as = *(*float64)(unsafe.Add(a, uint32(c)+3528))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = K
	at = *(*float64)(unsafe.Add(a, uint32(c)+3512))
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3520)))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = at
	if d != 1 {
		goto d
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = N
e:
	r = *(*float64)(unsafe.Add(a, uint32(b)+256))
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+3520)) = uint8(A)
	*(*float64)(unsafe.Add(a, uint32(c)+3512)) = base.F64_add(r, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = r
	au = *(*float64)(unsafe.Add(a, uint32(c)+3544))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = au
	e = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3552)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	Q = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = T
	Fn2476(m, b+2336, b+192, b+176, b+160)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	U = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3536)))
	av = *(*float64)(unsafe.Add(a, uint32(c)+3528))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = U
	aw = *(*float64)(unsafe.Add(a, uint32(c)+3512))
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3520)))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = aw
	if g != 1 {
		goto f
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = W
g:
	s = *(*float64)(unsafe.Add(a, uint32(b)+224))
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+3520)) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(c)+3512)) = base.F64_add(s, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = s
	ax = *(*float64)(unsafe.Add(a, uint32(c)+3560))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = ax
	h = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3568)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	Z = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ac
	Fn2476(m, b+2336, b+128, b+112, b+96)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3536)))
	ay = *(*float64)(unsafe.Add(a, uint32(c)+3528))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ad
	az = *(*float64)(unsafe.Add(a, uint32(c)+3512))
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3520)))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = az
	if j != 1 {
		goto h
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = af
c:
	t = *(*float64)(unsafe.Add(a, uint32(b)+224))
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+3520)) = uint8(G)
	*(*float64)(unsafe.Add(a, uint32(c)+3512)) = base.F64_add(t, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = t
	aA = *(*float64)(unsafe.Add(a, uint32(c)+3576))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aA
	k = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = k
	l = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3584)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	ai = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = al
	Fn2476(m, b+2336, b+64, b+48, b+32)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = an
	Fn3826(m, b+272, b+16, 99296, 1595312)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+272))
	*(*float64)(unsafe.Add(a, uint32(c)+3544)) = aB
	n = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*uint8)(unsafe.Add(a, uint32(c)+3552)) = uint8(n)
	if uint32(base.I32_wrap_i64(n)) < 3 {
		goto i
	}
	Fn3743(m, l1)
	a = m.M
i:
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	Fn3826(m, b+2336, b, 110736, 1595384)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ar
	aC = *(*float64)(unsafe.Add(a, uint32(b)+272))
	*(*float64)(unsafe.Add(a, uint32(c)+3560)) = aC
	o = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*uint8)(unsafe.Add(a, uint32(c)+3568)) = uint8(o)
	if uint32(base.I32_wrap_i64(o)) < 3 {
		goto j
	}
	Fn3743(m, l1)
	a = m.M
j:
	aD = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+3576)) = aD
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+3584)) = uint8(p)
	if uint32(base.I32_wrap_i64(p)) < 3 {
		goto k
	}
	Fn3743(m, l1)
	a = m.M
k:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	m.G0 = b + 2352
	return
a:
	return
d:
	O = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = P
	Fn1524(m, b+256, b+208)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto e
f:
	X = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Y
	Fn1524(m, b+224, b+144)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto g
h:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ah
	Fn1524(m, b+224, b+80)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn436(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, b, C, D, f, g, e, E, d, F, G, H, h, I, J, K int32
	var L, i, N, O, P, j, Q, R, S, T int32
	var k, U, V, l, n, W, X, o, p, Y, Z, q, r, aa, ab, s int64
	var t, ac, ad, u, v, ae, af, w, ag, ah, ai, aj, x, ak, al, y int64
	var am, an int64
	var z, c, A float64
	B = m.G0
	b = B - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(C-(b+352)) < 131073 {
		goto d
	}
	Fn1437(m, b+352)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto e
	}
d:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	switch f {
	case 0:
		goto h
	case 1:
		c = float64(216)
		goto b
	case 2:
		goto i
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto j
	case 5:
		goto k
	case 6:
		goto l
	case 33:
		goto m
	case 67:
		goto f
	default:
	}
	if f == 195 {
		goto f
	}
j:
	c = float64(26712)
b:
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 195
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = c
	A = c
	e = 1
n:
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	d = E + base.I32_trunc_sat_f64_u(A)
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	switch F + -6 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	case 3:
		goto q
	}
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
g:
	m.G0 = b + 2400
	return
e:
	return
c:
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = an
	goto g
f:
	c = float64(2856)
	goto b
m:
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = V
	Fn1906(m, b+320, b+208)
	a = m.M
	l = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	z = *(*float64)(unsafe.Add(a, uint32(b)+320))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = z
	g = base.I32_wrap_i64(l)
	if g|128 != 195 {
		goto a
	}
	A = z
	e = base.B2i32(g == 195)
	goto n
k:
	c = float64(84144)
	goto b
l:
	c = float64(26696)
	goto b
h:
	c = float64(536)
	goto b
i:
	c = float64(84128)
	goto b
r:
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = x
	ak = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = al
	y = 4680764485709856768
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = y
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	T = Fn3807(m, b+16, b)
	a = m.M
	if T != 0 {
		goto c
	}
	goto a
s:
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = v
	ae = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = af
	w = 4673071752606121984
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	R = Fn3807(m, b+128, b+112)
	a = m.M
	if R == 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ah
	Fn430(m, b+320, b, b+96)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto e
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aj
	goto g
q:
	if e == 0 {
		goto t
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	j = O
u:
	if j != 117 {
		goto a
	}
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = t
	ac = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ad
	u = 4647925921678884864
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = t
	Q = Fn3807(m, b+192, b+176)
	a = m.M
	if Q == 0 {
		goto a
	}
	goto c
p:
	if e == 0 {
		goto v
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	i = K
w:
	if i != 98 {
		goto a
	}
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	aa = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ab
	s = 4680517645349421056
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = r
	N = Fn3807(m, b+160, b+144)
	a = m.M
	if N != 0 {
		goto c
	}
	goto a
o:
	if e == 0 {
		goto x
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	h = G
y:
	switch h&65535 + -98 {
	case 0:
		goto r
	default:
		goto a
	case 12:
		goto z
	case 13:
		goto s
	case 17:
		goto A
	}
x:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	h = H
	goto y
A:
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = p
	Y = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Z
	q = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	J = Fn3807(m, b+80, b+64)
	a = m.M
	if J != 0 {
		goto c
	}
	goto a
z:
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	W = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	o = 4641803840935428096
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	I = Fn3807(m, b+48, b+32)
	a = m.M
	if I != 0 {
		goto c
	}
	goto a
v:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	i = L
	goto w
t:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	j = P
	goto u
}
func Fn451(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var B, b, C, D, h, l, i, E, F, G, n, H, o, I, J, K int32
	var L, N, O, P, Q, R, S, p, q, r, j, f, T, U, V, e int32
	var g, s, t, W, X, Y, Z int32
	var d, aa, ab, u, c, v, ac, ad, ae, af, ag, w, x, ah, ai, aj int64
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, y int64
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, z int64
	var k, A, aK, aL float64
	B = m.G0
	b = B - 2544
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(C-(b+480)) < 131073 {
		goto d
	}
	Fn1437(m, b+480)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	l = h + l1
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3648)))
	k = *(*float64)(unsafe.Add(a, uint32(l)+3640))
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = base.I64_extend_i32_u(i) & 255
	if 1 < uint32((i+-1)&255) {
		goto e
	}
	A = float64(0)
	if base.F64_gt(k, A)|base.F64_lt(k, A) != 1 {
		goto c
	}
b:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	m.G0 = b + 2544
	return
a:
	return
f:
	Fn3714(m, 42, 85048)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[22]))
	n = Fn3694(m, F, 6)
	a = m.M
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	o = n + H
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(o))) = G + 440
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = base.F64_convert_i32_u(n)
	u = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = u
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	Fn1193(m, b+416, b+304, l1, b+288, b+272, b+256, b+240)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ag
	J = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if J == 0 {
		goto f
	}
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = w
	x = 7
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = x
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = x
	Fn1569(m, b+416, b+224, 149040, b+208, 1589768, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L != 7 {
		goto g
	}
	aK = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(aK) == 0 {
		goto b
	}
g:
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ak
	Fn452(m, b+416, l1, b+192)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l3))) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ao
	Fn3826(m, b+464, b+176, 149056, 1589840)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if P != 72 {
		goto h
	}
	aL = *(*float64)(unsafe.Add(a, uint32(b)+464))
	Q = *(*int32)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(aL))+12))
	if Q == 0 {
		goto i
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aq
	Fn3826(m, b+448, b+96, 88560, 1589912)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aw
	Fn2474(m, b+416, b+80, b+64, b+48)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
e:
	if i&255 == 0 {
		goto c
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ab
	E = Fn3700(m, b+320)
	a = m.M
	if E != 0 {
		goto b
	}
	goto c
h:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aD
	Fn3826(m, b+432, b+160, 88560, 1698704)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aJ
	Fn2474(m, b+416, b+144, b+128, b+112)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
i:
	p = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	q = 72
	r = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[5]))))
	j = p * 12
	f = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[6])))
	T = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[7])))
	if uint32(T) <= uint32(f) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[6]))) = f + r
	U = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(U+int32(uint32(f)>>4)))) = uint8(q)
	e = f
k:
	g = h + e
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	s = 16
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e + s
	t = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ay
	Fn3788(m, e, t, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(e)
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	az = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b))) = aB
	Fn1784(m, b+416, b+s, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
j:
	V = Fn3716(m, r, q)
	a = m.M
	e = V
	goto k
}
func Fn494(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var D, b, E, F, G, H, I, J, g, K, c, d, n, o, L, p int32
	var N, q, O, h, P, Q int32
	var r, R, S, T, U, k, V, W, X, s, Y, Z, aa, e, t, ab int64
	var ac, ad, ae, af, ag, u, ah, ai, aj, ak, al, am, l, an, ao, ap int64
	var v, aq, ar, as, w int64
	var at, au, f, i, x, j, y, z, A, B, C, av float64
	_ = L
	D = m.G0
	b = D - 2336
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(E-(b+272)) < 131073 {
		goto g
	}
	Fn1437(m, b+272)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
g:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = r
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = S
	Fn3826(m, b+240, b+192, 158616, 1236032)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = U
	Fn3826(m, b+224, b+176, 368, 1236104)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = k
	V = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = V
	if k == 0 {
		goto b
	}
	if k != 7 {
		goto h
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+256))
	if base.I32_trunc_sat_f64_u(at) == 0 {
		goto b
	}
h:
	W = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = X
	I = Fn3806(m, b+160, 161216, 4)
	a = m.M
	if I != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(l1)
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	g = J + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[40]))))
	au = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[41])))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = s
	Y = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aa
	Fn2491(m, b+2320, b+144, b+128)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 2
	e = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	c = base.I32_wrap_i64(e)
	f = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	d = base.I32_trunc_sat_f64_u(f)
	if c|d != 0 {
		goto i
	}
	i = float64(1)
j:
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = i
	x = float64(0)
	if base.F64_gt(i, x)|base.F64_lt(i, x) != 0 {
		goto k
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = e
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	j = *(*float64)(unsafe.Add(a, uint32(l2)))
	if e != 1 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 2
	n = base.B2i32(t != 1) | base.F64_ne(f, j)
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(n)
	if n != 0 {
		goto c
	}
e:
	al = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = am
k:
	l = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = l
	an = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = an
	if 1 < uint64(l+-1) {
		goto m
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+240))
	C = float64(0)
	if base.F64_gt(B, C)|base.F64_lt(B, C) != 1 {
		goto d
	}
b:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	m.G0 = b + 2336
	return
a:
	return
i:
	i = float64(0)
	goto j
c:
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ag
	Fn3826(m, b+208, b+80, 146928, 1236176)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = e
	u = *(*int64)(unsafe.Add(a, uint32(b)+216))
	A = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if e != 1 {
		goto n
	}
	h = base.B2i32(u != 1) | base.F64_ne(f, A)
f:
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(h)
	goto e
l:
	o = base.I32_wrap_i64(t)
	if c&-129 != 67 {
		goto o
	}
	if o&-129 == 67 {
		goto p
	}
o:
	if c == o {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = 4607182418800017408
	goto c
p:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ae
	p = Fn3807(m, b+112, b+96)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 2
	if p != 0 {
		goto r
	}
	z = float64(1)
s:
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = z
	if p != 0 {
		goto e
	}
	goto c
q:
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 2
	L = base.B2i32(d != base.I32_trunc_sat_f64_u(j))
	if d != base.I32_trunc_sat_f64_u(j) {
		goto t
	}
	y = float64(0)
u:
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = y
	if d != base.I32_trunc_sat_f64_u(j) {
		goto c
	}
	goto e
t:
	y = float64(1)
	goto u
r:
	z = float64(0)
	goto s
n:
	q = base.I32_wrap_i64(u)
	if c&-129 != 67 {
		goto v
	}
	if q&-129 == 67 {
		ah = *(*int64)(unsafe.Add(a, uint32(b)+2328))
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
		ai = *(*int64)(unsafe.Add(a, uint32(b)+2320))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = ai
		aj = *(*int64)(unsafe.Add(a, uint32(b)+208))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = aj
		ak = *(*int64)(unsafe.Add(a, uint32(b)+216))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
		O = Fn3807(m, b+64, b+48)
		a = m.M
		h = base.B2i32(O == 0)
		goto f
	}
v:
	if c != q {
		h = 1
		goto f
	}
	h = base.B2i32(d != base.I32_trunc_sat_f64_u(A))
	goto f
d:
	v = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[40]))))
	av = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[41])))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	aq = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = as
	Fn2508(m, b+2320, b+16, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
m:
	if l == 0 {
		goto d
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ap
	P = Fn3700(m, b+32)
	a = m.M
	if P != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn507(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, b, z, A, B, c, C, D, i, E, F, G, H, I, J, l int32
	var K, L, N, O int32
	var d, j, P, Q, R, S, T, U, V, W, X, n, Y, o, p, q int64
	var Z, aa, ab, e, r, ac, f, s, ad, g, t, ae, h, u, af int64
	var ag, v, w, k, x, ah, ai, aj, ak, al, am, an float64
	y = m.G0
	b = y - 2496
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(z-(b+432)) < 131073 {
		goto c
	}
	Fn1437(m, b+432)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	c = B + l1
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[42]))))
	if j == 7 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = 4607182418800017408
	ag = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[43])))
	w = ag
g:
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	P = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = P
	Fn3826(m, b+384, b+256, 147544, 1165112)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = T
	Fn2485(m, b+2480, b+240, b+224)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[48]))))
	k = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = base.I64_extend_i32_u(i) & 255
	if 1 < uint32((i+-1)&255) {
		goto h
	}
	x = float64(0)
	if base.F64_gt(k, x)|base.F64_lt(k, x) != 1 {
		goto b
	}
d:
	J = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[42]))) = uint8(J)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[43]))) = 0
	Fn3743(m, l1)
	a = m.M
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[50]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[51]))) = uint8(l)
	aj = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[52])))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[53]))) = aj
	if uint32(l) < 3 {
		goto e
	}
	Fn3743(m, l1)
	a = m.M
e:
	ak = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[44])))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = ak
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	r = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[45]))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	ac = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ac
	Fn2485(m, b+2480, b+112, b+96)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	al = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[46])))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = al
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	s = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[47]))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	ad = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ad
	Fn2485(m, b+2480, b+80, b+64)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	am = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[54])))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = am
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = g
	t = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[55]))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	ae = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	Fn2485(m, b+2480, b+48, b+32)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	an = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[56])))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = an
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	u = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[57]))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	af = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	Fn2485(m, l0, b+16, b)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		m.G0 = b + 2496
		return
	}
a:
	return
f:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 2
	v = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[43])))
	if base.I32_trunc_sat_f64_u(v) == 0 {
		goto e
	}
	w = v
	goto g
b:
	F = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[48]))) = uint8(F)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[49]))) = 4607182418800017408
	W = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = W
	X = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = X
	Fn3826(m, b+2480, b+192, 84560, 1165184)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = ah
	n = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n
	Y = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Y
	Fn3826(m, b+2480, b+176, 85584, 1165256)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = ai
	o = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = o
	p = 4684310410709434368
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = p
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = o
	Z = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ab
	Fn2474(m, b+2480, b+160, b+144, b+128)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto d
h:
	if i&255 == 0 {
		goto b
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = V
	E = Fn3700(m, b+208)
	a = m.M
	if E != 0 {
		goto d
	}
	goto b
	goto b
}
func Fn566(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var q, b, r, s, t, u, v, w, x, y, z, A, B, C, g, D int32
	var E, F, G, H, h, I, J, K int32
	var f, c, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int64
	var aa, ab, ac, ad, ae, af, i, ag, ah, j, ai, aj, ak, al, d, am int64
	var an, ao, ap, aq, ar, e, as, at, k, au, av, l int64
	var aw, ax, ay, az, aA, aB, n, o, p float64
	q = m.G0
	b = q - 2416
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(r-(b+368)) < 131073 {
		goto c
	}
	Fn1437(m, b+368)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	t = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if t != 7 {
		goto h
	}
	aw = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(aw) == 0 {
		goto i
	}
h:
	u = *(*int32)(unsafe.Add(a, _consts[22]))
	c = 0
d:
	L = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = N
	Fn3826(m, b+288, b+240, 86328, 1335104)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if O != 1 {
		goto e
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if base.F64_ne(ax, float64(5)) != 0 {
		goto e
	}
	P = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Q
	Fn3826(m, b+288, b+224, 146200, 1336616)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = R
	ay = *(*float64)(unsafe.Add(a, uint32(b)+288))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = ay
	S = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = T
	Fn3826(m, b+336, b+208, 158616, 1336688)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = X
	Fn567(m, b+288, l2, b+192, b+176)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = c
b:
	as = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = as
	at = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = at
	Fn3826(m, b+288, b, 148128, 1337048)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+288))
	k = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = k
	*(*float64)(unsafe.Add(a, uint32(l5))) = p
	if base.I32_wrap_i64(k) != 7 {
		c = e
		goto d
	}
	if base.I32_trunc_sat_f64_u(p) != 0 {
		c = e
		goto d
	}
i:
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K == 0 {
		goto j
	}
	au = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = av
k:
	m.G0 = b + 2416
	return
a:
	return
e:
	Y = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Z
	Fn3826(m, b+288, b+160, 86328, 1336760)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if aa != 1 {
		goto f
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if base.F64_ne(az, float64(22)) != 0 {
		goto f
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ac
	Fn3826(m, b+352, b+144, 148144, 1336832)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if B != 7 {
		e = c
		goto b
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+352))
	if base.I32_trunc_sat_f64_u(aA) != 0 {
		e = c
		goto b
	}
f:
	ad = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ae
	Fn3826(m, b+288, b+128, 86328, 1336904)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = af
	i = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 2
	aB = *(*float64)(unsafe.Add(a, uint32(b)+352))
	g = base.B2i32(i == 1) & base.F64_eq(aB, float64(30))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(g)
	if g != 1 {
		goto l
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ah
l:
	j = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if 1 < uint64(j+-1) {
		goto m
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+336))
	o = float64(0)
	if base.F64_gt(n, o)|base.F64_lt(n, o) == 1 {
		e = c
		goto b
	}
g:
	ak = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = al
	Fn3826(m, b+320, b+96, 145080, 1336976)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if c != 6 {
		F = 0
		G = Fn3694(m, F, 6)
		a = m.M
		H = *(*int32)(unsafe.Add(a, _consts[1]))
		h = G + H
		*(*int32)(unsafe.Add(a, uint32(h)+4)) = l2
		*(*int32)(unsafe.Add(a, uint32(h))) = u + 762
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	am = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	aq = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	Fn566(m, b+288, b+80, l2, b+64, b+48, b+32, b+16)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	e = 6
	goto b
m:
	if j == 0 {
		goto g
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aj
	D = Fn3700(m, b+112)
	a = m.M
	if D != 0 {
		e = c
		goto b
	}
	goto g
j:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	goto k
}
func Fn605(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var u, a, v, w, x, d, y, z, e, A, B, C, D, E, F, f int32
	var G, H, I, J, g, K, L int32
	var c, h, N, O, P, Q, R, i, j, S, T, U, V, W, X, Y int64
	var Z, aa, ab, k, l, ac, ad, ae, af, ag, ah, ai, aj, n, o, ak int64
	var al, am, an, p, q, ao, ap, aq, ar, as, at, r int64
	var au, av, s, aw, t float64
	u = m.G0
	a = u - 2464
	m.G0 = a
	if 33030144 <= uint32(a+416) {
		goto b
	}
	v = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(v-(a+416)) < 131073 {
		goto b
	}
	Fn1437(m, a+416)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+400)) = base.F64_convert_i32_u(l1)
	x = *(*int32)(unsafe.Add(b, _consts[1]))
	d = x + l1
	h = int64(*(*uint8)(unsafe.Add(b, uint32(d)+912)))
	au = *(*float64)(unsafe.Add(b, uint32(d)+904))
	*(*float64)(unsafe.Add(b, uint32(a)+384)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = h
	N = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = N
	Fn3826(m, a+368, a+256, 85752, 1439936)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(b, uint32(a)+376))
	if z == 7 {
		goto e
	}
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = 2
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = 0
c:
	W = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = W
	X = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = X
	Fn603(m, a+304, l1, a+160)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = Z
	Fn3826(m, a+400, a+144, 5336, 1440152)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(b, uint32(a)+408))
	if F == 7 {
		goto f
	}
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = 2
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = 0
d:
	ae = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ah
	Fn3826(m, a+384, a+96, 5336, 1440368)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aj
	Fn3826(m, a+272, a+80, 157256, 1440440)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = n
	o = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = n
	g = a + 272
	Fn1521(m, g, 2)
	b = m.M
	ak = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = al
	am = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = am
	an = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = an
	Fn299(m, g, l1, a+64)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = q
	ao = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = p
	*(*int64)(unsafe.Add(b, uint32(a))) = q
	Fn307(m, a+272, l1, a+48, a+32, a+16, a)
	b = m.M
	L = m.ExcPending
	if L == 0 {
		r = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = r
		*(*int64)(unsafe.Add(b, uint32(l0))) = r
		m.G0 = a + 2464
		return
	}
a:
	return
e:
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = 2
	av = *(*float64)(unsafe.Add(b, uint32(a)+368))
	e = base.I32_trunc_sat_f64_u(av)
	if e != 0 {
		goto g
	}
	s = float64(1)
h:
	*(*float64)(unsafe.Add(b, uint32(a)+352)) = s
	if e != 0 {
		goto c
	}
	O = *(*int64)(unsafe.Add(b, _consts[38]))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = O
	P = *(*int64)(unsafe.Add(b, _consts[39]))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = P
	Fn3826(m, a+336, a+240, 84560, 1440008)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = R
	Fn3826(m, a+320, a+224, 84576, 1440080)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = 195
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = i
	j = 4686016028122021888
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = i
	S = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = V
	Fn2474(m, a+304, a+208, a+192, a+176)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto c
g:
	s = float64(0)
	goto h
f:
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = 2
	aw = *(*float64)(unsafe.Add(b, uint32(a)+400))
	f = base.I32_trunc_sat_f64_u(aw)
	if f != 0 {
		goto i
	}
	t = float64(1)
j:
	*(*float64)(unsafe.Add(b, uint32(a)+384)) = t
	if f != 0 {
		goto d
	}
	aa = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = ab
	Fn3826(m, a+272, a+128, 146928, 1440224)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = k
	l = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = k
	Fn3826(m, a+352, a+112, 148144, 1440296)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = ad
	goto d
i:
	t = float64(0)
	goto j
}
func Fn740(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, R, b, u, j, k, l, v, S, T, U, n, V, h, o, p int32
	var W, X, w, x, Y, Z, y, q, r, f, z, aa, ab, A, ac, B int32
	var ad, C, D, c, d, e, E, ae, af, ag, ah, ai, aj, ak, al, am int32
	var an, ao, ap, F, G, s, H, I, aq, t, ar, as, at, au, av int32
	var J, K, aw, ax, ay, L, az, aA, aB, aC, aD, aE, i, aF, aG, aH int64
	var aI, N, O, P, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, Q int64
	var aU, aV, aW float64
	_, _, _, _ = Z, aa, ah, aj
	g = 0
	R = m.G0
	b = R - 2352
	m.G0 = b
	u = -1
	j = g
	k = g
	l = g
	v = g
h:
	if u == 1 {
		c = j
		d = k
		e = l
		E = v
		goto c
	}
	if 33030144 <= uint32(b+288) {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(S-(b+288)) < 131073 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2344)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2340)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2348)) = l
	Fn1437(m, b+288)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
d:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = U
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = J
	n = b + 264
	*(*int32)(unsafe.Add(a, uint32(b)+2340)) = n
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	h = V + l1
	K = int64(*(*uint8)(unsafe.Add(a, uint32(h)+1200)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = K
	aU = *(*float64)(unsafe.Add(a, uint32(h)+1192))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = aU
	o = h + 1200
	*(*int32)(unsafe.Add(a, uint32(b)+2344)) = o
	p = h + 1192
	*(*int32)(unsafe.Add(a, uint32(b)+2348)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = K
	aw = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aw
	Fn3826(m, b+240, b+112, 94544, 1230704)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = 0
	w = *(*int32)(unsafe.Add(a, _consts[9]))
	x = w + 1
	*(*int32)(unsafe.Add(a, _consts[9])) = x
	ax = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = X
	Y = *(*int32)(unsafe.Add(a, _consts[10]))
	if w < Y {
		B = x
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2344)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2340)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2348)) = p
	Z = 0
	y = *(*int32)(unsafe.Add(a, _consts[9]))
	q = *(*int32)(unsafe.Add(a, _consts[10]))
	if y <= q {
		z = q
		goto i
	}
	r = q
j:
	if r != 0 {
		goto k
	}
	f = 8
l:
	if f < y {
		r = f
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = f
	z = f
i:
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[11]))
	A = Fn1433(m, ab, z*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[11])) = A
	if A != 0 {
		goto m
	}
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	av = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if av != 2 {
		goto o
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aT
p:
	m.G0 = b + 2352
	return
a:
	ap = int32(m.ExcTag)
	aR = int64(m.ExcVals[0])
	m.ExcPending = 0
	if ap == 0 {
		goto q
	}
	m.ExcPending = 1
r:
	return
c:
	if E != 0 {
		goto s
	}
	L = int64(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*int64)(unsafe.Add(a, uint32(d))) = L
	aV = *(*float64)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = aV
	if L != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2344)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2340)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2348)) = e
	Fn3714(m, 42, 85048)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
e:
	ad = *(*int32)(unsafe.Add(a, _consts[11]))
	C = ad + B*164 + -164
	D = b + 132
	if D == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	c = o
	d = n
	e = p
	E = 0
	goto c
m:
	ac = *(*int32)(unsafe.Add(a, _consts[9]))
	B = ac
	goto e
k:
	f = r << 1
	goto l
u:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	P = int64(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*int64)(unsafe.Add(a, uint32(d))) = P
	aW = *(*float64)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = aW
	if P != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2344)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2340)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2348)) = e
	Fn3714(m, 42, 85048)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
s:
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = ak + -1
	N = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = N
	O = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 1
	goto f
t:
	*(*int32)(unsafe.Add(a, uint32(b)+2340)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2344)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2348)) = e
	az = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aC
	Fn1569(m, b+200, b+96, 94544, b+80, 1230776, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aE
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2340)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2344)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2348)) = e
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	Fn2485(m, b+184, b+64, b+48)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = ai + -1
	aH = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 2
	goto f
v:
	*(*int32)(unsafe.Add(a, uint32(b)+2340)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2344)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2348)) = e
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aM
	Fn1569(m, b+136, b+32, 94544, b+16, 1230848, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aO
	an = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if an != 1 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2344)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2340)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2348)) = e
	aP = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b))) = aQ
	Fn3712(m, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
q:
	F = int32(aR)
	m.G0 = b
	G = *(*int32)(unsafe.Add(a, uint32(F+4)))
	s = *(*int32)(unsafe.Add(a, uint32(F)))
	H = b + 132
	I = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if I == 0 {
		goto g
	}
	if H == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if aq == H {
		goto w
	}
	t = 0
x:
	if t != 0 {
		ar = *(*int32)(unsafe.Add(a, uint32(b)+2348))
		as = *(*int32)(unsafe.Add(a, uint32(b)+2344))
		at = *(*int32)(unsafe.Add(a, uint32(b)+2340))
		u = t
		j = as
		k = at
		l = ar
		v = G
		goto h
	}
	Fn21(m, s, G)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	t = I
	goto x
o:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	goto p
}
func Fn742(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, b, E, F, G, f, H, d, I, J, K, g, L, N, O, P int32
	var h, Q, R, S, T, U, V, i, W, X, Y, j, Z int32
	var k, l, aa, ab, ac, n, o, ad, ae, p, q, af, ag, r, s, ah int64
	var ai, t, u, aj, ak, v, w, al, am, x, y, an, ao, z, A, ap int64
	var aq, B, C, ar, as int64
	var e, at, au, c float64
	D = m.G0
	b = D - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(E-(b+448)) < 131073 {
		goto c
	}
	Fn1437(m, b+448)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto d
	}
c:
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = k
	l = 4684410741145468928
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = l
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = k
	Fn2482(m, b+432, b+272, b+256)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto d
	}
	e = float64(0)
	ac = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if ac != 1 {
		goto e
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+432))
	if base.F64_eq(at, float64(-1)) != 0 {
		c = e
		goto b
	}
e:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f|128 != 195 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	au = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = H + base.I32_trunc_sat_f64_u(au)
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	switch I + -9 {
	case 0:
		goto f
	default:
	case 4:
		goto g
	case 5:
		goto h
	case 7:
		goto i
	}
a:
	c = float64(1)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 2496
	return
d:
	return
i:
	if f != 195 {
		goto j
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	j = X
k:
	if j != 102 {
		goto a
	}
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = B
	C = 4684612501529165824
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = C
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = B
	Z = Fn3807(m, b+240, b+224)
	a = m.M
	if Z != 0 {
		c = e
		goto b
	}
	goto a
f:
	if f != 195 {
		goto l
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	i = U
m:
	if i != 102 {
		goto a
	}
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = z
	A = 4684611951773351936
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = A
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = z
	W = Fn3807(m, b+208, b+192)
	a = m.M
	if W == 0 {
		goto a
	}
	c = e
	goto b
g:
	if f != 195 {
		goto n
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	h = O
o:
	switch h&65535 + -99 {
	case 0:
		goto p
	default:
		goto a
	case 3:
		goto q
	case 10:
		goto r
	}
h:
	if f != 195 {
		goto s
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	g = J
t:
	switch g&65535 + -97 {
	case 0:
		goto u
	default:
		goto a
	case 5:
		goto v
	}
s:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	g = K
	goto t
v:
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = p
	q = 4684608653238468608
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = q
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	N = Fn3807(m, b+48, b+32)
	a = m.M
	if N == 0 {
		goto a
	}
	c = e
	goto b
u:
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = n
	o = 4684607828604747776
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = o
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	L = Fn3807(m, b+16, b)
	a = m.M
	if L == 0 {
		goto a
	}
	c = e
	goto b
n:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	h = P
	goto o
r:
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = x
	y = 4684611127139631104
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = y
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = x
	T = Fn3807(m, b+176, b+160)
	a = m.M
	if T == 0 {
		goto a
	}
	c = e
	goto b
q:
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = t
	u = 4684609477872189440
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = u
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	R = Fn3807(m, b+144, b+128)
	a = m.M
	if R != 0 {
		c = e
		goto b
	}
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = v
	w = 4684610302505910272
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = w
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	S = Fn3807(m, b+112, b+96)
	a = m.M
	if S == 0 {
		goto a
	}
	c = e
	goto b
p:
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = r
	s = 4682532500407320576
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = s
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	Q = Fn3807(m, b+80, b+64)
	a = m.M
	if Q == 0 {
		goto a
	}
	c = e
	goto b
l:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	i = V
	goto m
j:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	j = Y
	goto k
}
func Fn745(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, b, F, G, e, h, c, H, I, J, l, K, n, L, N, O int32
	var P, o, Q, R, S, p, T, U, V, W, q, X, Y, r, f, s int32
	var Z, g int32
	var t, u, v, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, w, x, ak int64
	var al, y, z, am, an, A, B, ao, ap, C, D, aq, ar, as, at, i int64
	var au, av, aw, ax int64
	var ay, az, aA, j, k, d float64
	E = m.G0
	b = E - 2448
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(F-(b+368)) < 131073 {
		goto e
	}
	Fn1437(m, b+368)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
e:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = t
	e = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if e|128 != 195 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	ay = *(*float64)(unsafe.Add(a, uint32(l2)))
	c = h + base.I32_trunc_sat_f64_u(ay)
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	switch H + -5 {
	case 0:
		goto f
	default:
	case 2:
		goto g
	case 3:
		goto h
	case 4:
		goto i
	}
a:
	d = float64(0)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	m.G0 = b + 2448
	return
c:
	return
j:
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = at
	Fn3826(m, b+2432, b+112, 136912, 1201760)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	r = h + l1
	k = *(*float64)(unsafe.Add(a, uint32(r)+2360))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2368)))
	i = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = base.I64_extend_i32_u(f)
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = k
	if i != 1 {
		goto k
	}
	g = base.B2i32(f != 1) | base.F64_ne(j, k)
d:
	d = base.F64_convert_i32_u(g)
	goto b
i:
	if e != 195 {
		goto l
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	q = V
m:
	if q != 109 {
		goto a
	}
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = C
	D = 4684532237180338176
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = D
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = C
	X = Fn3807(m, b+240, b+224)
	a = m.M
	if X == 0 {
		goto a
	}
	d = float64(1)
	goto b
h:
	if e != 195 {
		goto n
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	p = R
o:
	switch p&65535 + -102 {
	case 0:
		goto p
	default:
		goto a
	case 5:
		goto q
	}
g:
	if e != 195 {
		goto r
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	o = O
s:
	if o != 107 {
		goto a
	}
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = w
	x = 4683945372849012736
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = x
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	Q = Fn3807(m, b+144, b+128)
	a = m.M
	if Q != 0 {
		goto j
	}
	goto a
f:
	if e != 195 {
		goto t
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	l = I
u:
	if l != 107 {
		goto a
	}
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = u
	v = 4683945922604826624
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = v
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	K = Fn3807(m, b+64, b+48)
	a = m.M
	if K == 0 {
		goto a
	}
	n = h + l1
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(n)+2352)))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = ac
	az = *(*float64)(unsafe.Add(a, uint32(n)+2344))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = az
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	Fn3826(m, b+352, b+32, 136912, 1201688)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	Fn2482(m, b+256, b+16, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+264))
	aA = *(*float64)(unsafe.Add(a, uint32(b)+256))
	d = base.F64_convert_i32_u(base.B2i32(aj != 1) | base.F64_ne(aA, float64(-1)))
	goto b
t:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	l = J
	goto u
r:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	o = P
	goto s
n:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	p = S
	goto o
p:
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = A
	B = 4684526739622199296
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = B
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = A
	U = Fn3807(m, b+208, b+192)
	a = m.M
	if U == 0 {
		goto a
	}
	d = float64(1)
	goto b
q:
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = y
	z = 4683943723581571072
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = z
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = y
	T = Fn3807(m, b+176, b+160)
	a = m.M
	if T == 0 {
		goto a
	}
	d = float64(1)
	goto b
l:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	q = W
	goto m
k:
	s = base.I32_wrap_i64(i)
	if s&-129 != 67 {
		goto v
	}
	if f&127 == 67 {
		au = *(*int64)(unsafe.Add(a, uint32(b)+2424))
		*(*int64)(unsafe.Add(a, uint32(b)+104)) = au
		av = *(*int64)(unsafe.Add(a, uint32(b)+2416))
		*(*int64)(unsafe.Add(a, uint32(b)+96)) = av
		aw = *(*int64)(unsafe.Add(a, uint32(b)+2432))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = aw
		ax = *(*int64)(unsafe.Add(a, uint32(b)+2440))
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = ax
		Z = Fn3807(m, b+96, b+80)
		a = m.M
		g = base.B2i32(Z == 0)
		goto d
	}
v:
	if s != f {
		g = 1
		goto d
	}
	g = base.B2i32(base.I32_trunc_sat_f64_u(j) != base.I32_trunc_sat_f64_u(k))
	goto d
}
func Fn808(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var u, a, v, w, e, i, x, y, z, j, A, B int32
	var c, C, D, E, d, F, G, k, l, H, I, n, J, K, o, L int64
	var N, p, q, O, P, Q, R, f, r, S, T, s, U, V, W, g int64
	var t, X, Y, h float64
	u = m.G0
	a = u - 2464
	m.G0 = a
	if 33030144 <= uint32(a+416) {
		goto e
	}
	v = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(v-(a+416)) < 131073 {
		goto e
	}
	Fn1437(m, a+416)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
e:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(l0))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = c
	t = *(*float64)(unsafe.Add(b, uint32(l1)))
	C = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	e = base.I32_wrap_i64(C)
	switch e {
	case 0:
		goto h
	default:
	case 7:
		goto i
	}
f:
	D = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = D
	E = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = E
	i = 0
	x = Fn3806(m, a+224, i, i)
	b = m.M
	if x == i {
		goto j
	}
	h = float64(95544)
	g = 195
c:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = g
	*(*float64)(unsafe.Add(b, uint32(l0))) = h
	m.G0 = a + 2464
	return
b:
	return
h:
	if base.I32_trunc_sat_f64_u(t) != 0 {
		goto f
	}
	h = float64(95528)
	g = 195
	goto c
i:
	if base.I32_trunc_sat_f64_u(t) != 0 {
		goto f
	}
	h = float64(95512)
	g = 195
	goto c
j:
	if e&-129 != 67 {
		goto k
	}
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = d
	F = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = F
	G = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = d
	*(*int64)(unsafe.Add(b, uint32(a))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = d
	Fn1596(m, a+352, a+32, a+16, a)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
g:
	W = *(*int64)(unsafe.Add(b, uint32(a)+360))
	Y = *(*float64)(unsafe.Add(b, uint32(a)+352))
	h = Y
	g = W
	goto c
k:
	switch e {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32:
		goto o
	case 5:
		goto p
	case 6:
		goto q
	case 33:
		goto r
	default:
	}
	if e == 195 {
		goto s
	}
o:
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = 4673071752606121984
a:
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = f
	r = 4681304345919094784
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = f
	S = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = T
	Fn1719(m, a+384, a+96, a+80)
	b = m.M
	s = 4681306544942350336
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = f
	U = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = V
	Fn1719(m, a+352, a+64, a+48)
	b = m.M
	goto g
s:
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = 4658498825491578880
	goto a
r:
	Q = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = R
	Fn1906(m, a+400, a+208)
	b = m.M
	goto a
p:
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = 4680518744861048832
	goto a
q:
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = 4673067354559610880
	goto a
l:
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = 4647925921678884864
	goto a
n:
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = 4680517645349421056
	goto a
m:
	k = 195
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = k
	l = 4681303796163280896
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = k
	H = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = H
	I = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = I
	Fn1720(m, a+384, a+192, a+176)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(a)+392))
	if j < 6 {
		goto d
	}
	X = *(*float64)(unsafe.Add(b, uint32(a)+384))
	if base.B2i32(j == 7)&base.B2i32(base.I32_trunc_sat_f64_u(X) == 0) != 0 {
		goto d
	}
	if j|128 == 195 {
		goto d
	}
	n = 195
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = n
	J = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = K
	o = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = n
	Fn1775(m, a+368, a+160, a+144)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
t:
	p = 4681303796163280896
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = p
	q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = q
	O = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = q
	Fn1720(m, a+352, a+128, a+112)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	goto g
d:
	L = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = N
	goto t
}
func Fn825(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, p, q, e, r, s, t, u, v, w, x, y, z, A, B int32
	var d, C, D, E, F, G, H, I, J, K, L, N, O, f, g, P int64
	var Q, R, S, h, i, T, U, c, V, W, X, Y, Z, aa, j, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, k int64
	var ap, l, n float64
	o = m.G0
	b = o - 2624
	m.G0 = b
	if 33030144 <= uint32(b+576) {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(p-(b+576)) < 131073 {
		goto d
	}
	Fn1437(m, b+576)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e == 6 {
		goto i
	}
	if e != 33 {
		goto j
	}
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = D
	Fn1906(m, b+496, b+224)
	a = m.M
	E = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = F
	r = Fn3806(m, b+208, 26696, 8)
	a = m.M
	if r == 0 {
		goto e
	}
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = H
	Fn3826(m, b+512, b+192, 84024, 1685528)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = O
	Fn2474(m, b+368, b+176, b+160, b+144)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
f:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	m.G0 = b + 2624
	return
a:
	return
i:
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aa
	Fn1937(m, b+384, b+352)
	a = m.M
	j = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if 1 < uint64(j+-1) {
		goto k
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+384))
	n = float64(0)
	if base.F64_gt(l, n)|base.F64_lt(l, n) == 1 {
		goto b
	}
g:
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ao
	Fn2485(m, b+560, b+256, b+240)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto f
h:
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = h
	i = 4685197166837235712
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	T = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	Fn1720(m, b+544, b+96, b+80)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	V = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	Fn1519(m, b+448, b+64, b+48, b+32, b+16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	Fn3712(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = S
	goto h
e:
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = f
	g = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = g
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	Fn1775(m, b+560, b+128, b+112)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto h
j:
	if e < 6 {
		goto c
	}
	if e != 7 {
		goto l
	}
	ap = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(ap) == 0 {
		goto c
	}
l:
	if e|128 == 195 {
		goto c
	}
	goto e
b:
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ae
	Fn3826(m, b+528, b+320, 84024, 1299104)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ak
	Fn2474(m, b+560, b+304, b+288, b+272)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto f
k:
	if j == 0 {
		goto g
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ac
	y = Fn3700(m, b+336)
	a = m.M
	if y == 0 {
		goto g
	}
	goto b
	goto b
}
func Fn846(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var p, b, q, r, s, t, d, e, u, v, w, x, y, z, A, B int32
	var C, D, f, g, h int32
	var c, E, i, F, G, H, I, J, K, j, L, N, O, P, Q, R int64
	var S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int64
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax int64
	var ay, az, aA, aB, aC, aD int64
	var k, aE, aF, l, n, o, aG float64
	p = m.G0
	b = p - 2544
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(q-(b+480)) < 131073 {
		goto b
	}
	Fn1437(m, b+480)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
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
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	d = t + l1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	k = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = base.I64_extend_i32_u(e)
	if e == s {
		goto c
	}
	if e != 7 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(k) == 0 {
		goto c
	}
g:
	E = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = E
	aE = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = aE
	aF = *(*float64)(unsafe.Add(a, uint32(d)+40))
	i = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = aF
	if i != 1 {
		goto h
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = G
i:
	l = *(*float64)(unsafe.Add(a, uint32(b)+352))
	v = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = base.F64_add(l, float64(1))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = l
	if e != 6 {
		goto j
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = K
	Fn1937(m, b+336, b+208)
	a = m.M
	j = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if 1 < uint64(j+-1) {
		goto k
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+336))
	o = float64(0)
	if base.F64_gt(n, o)|base.F64_lt(n, o) == 1 {
		goto d
	}
e:
	am = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ar = *(*int64)(unsafe.Add(a, uint32(l4)))
	as = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
	Fn2479(m, b+400, b+80, b+64, b+48, b+32)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
l:
	au = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = av
m:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if D == 0 {
		goto n
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = az
	f = b + 16
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g < 6 {
		goto f
	}
	if g&2147483519 == 67 {
		goto f
	}
	aG = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aG) != 0) != 0 {
		h = f
		goto o
	}
f:
	h = b
o:
	aA = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aB
p:
	m.G0 = b + 2544
	return
a:
	return
c:
	Fn3714(m, 42, 87936)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	H = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = I
	Fn1524(m, b+352, b+320)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto i
j:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ab
	Fn3826(m, b+368, b+304, 84024, 1670552)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = al
	Fn3653(m, b+416, b+288, b+272, b+256, b+240, b+224)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto m
d:
	O = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = P
	Fn3826(m, b+384, b+176, 84024, 1097936)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Z
	Fn3653(m, b+400, b+160, b+144, b+128, b+112, b+96)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto l
k:
	if j == 0 {
		goto e
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	w = Fn3700(m, b+192)
	a = m.M
	if w == 0 {
		goto e
	}
	goto d
n:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aD
	goto p
}
func Fn871(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var V, b, W, X, Y, c, Z, aa, t, u, v, l, ab, i, j, ac int32
	var w, x, y, z, A, B, ad, ae, af, ag, ah, ai, aj, C, D, E int32
	var ak int32
	var f, F, al, am, an, ao, ap, aq, G, ar, H, as, at, I, au, av int64
	var aw, J, ax, ay, az, aA int64
	var aB, k, K, aC, d, L, n, N, o, O, p, aD, e, P, q, Q float64
	var g, R, r, S, aE, aF, h, T, s, U, aG float64
	V = m.G0
	b = V - 2304
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(W-(b+240)) < 131073 {
		goto d
	}
	Fn1437(m, b+240)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
d:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	c = Y + l1
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[58]))))
	if Z != 1 {
		goto b
	}
	aB = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[61])))
	if base.F64_ne(aB, float64(0)) != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 37
	k = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = k
	F = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[62]))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = F
	K = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[63])))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = K
	if F == 1 {
		d = K
		goto e
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = am
	Fn1533(m, b+2288, b+128)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	d = aC
e:
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto f
	}
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
g:
	v = u & 536870912
	if v != 0 {
		goto h
	}
	i = int32(uint32(v)>>29) ^ 1
c:
	if i == 0 {
		goto i
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[64]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 37
	p = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[65])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = base.I64_extend_i32_u(j)
	if j == 1 {
		e = p
		goto j
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aq
	Fn1533(m, b+2288, b+96)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aD = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	e = aD
j:
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto k
	}
	x = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
l:
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[64]))) = uint8(y)
	z = x << (uint(y) % 32)
	g = base.F64_convert_i32_s(z)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[65]))) = g
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) != 0 {
		B = z
		goto m
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		A = 0
		goto n
	}
	R = float64(4.294967296e+09)
	r = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), R)), g)
	if base.F64_lt(r, float64(0)) != 0 {
		goto o
	}
	S = r
p:
	A = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(S))
n:
	B = A
m:
	if B&3932160 != 0 {
		goto q
	}
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[64]))) = uint8(ad)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[65]))) = 4688247212092686336
q:
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = k
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[58]))) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[61]))) = p
	if uint32(j) < 3 {
		goto b
	}
	Fn3743(m, l1)
	a = m.M
b:
	G = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[59]))))
	aE = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[60])))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	ar = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ar
	Fn3826(m, b+208, b+80, 91560, 1393928)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+216))
	switch ag {
	case 0:
		goto r
	default:
	case 7:
		goto s
	}
t:
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = H
	as = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = at
	I = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	Fn1787(m, b+192, b+64, b+48, -1554927784)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if au == 1 {
		C = b + 192
		goto u
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aw
	Fn1533(m, b+2288, b+32)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	C = b + 2288
u:
	h = *(*float64)(unsafe.Add(a, uint32(C)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto v
	}
	E = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
w:
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_s(E | 32)
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = J
	ax = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	az = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = az
	Fn1569(m, b+224, b+16, 48512, b, 1394000, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
x:
	aA = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[58]))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aA
	aG = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[61])))
	*(*float64)(unsafe.Add(a, uint32(l0))) = aG
	m.G0 = b + 2304
	return
a:
	return
f:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		t = 0
		goto y
	}
	L = float64(4.294967296e+09)
	n = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), L)), d)
	if base.F64_lt(n, float64(0)) != 0 {
		goto z
	}
	N = n
A:
	t = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(N))
y:
	u = t
	goto g
z:
	N = base.F64_add(n, L)
	goto A
h:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3600)))
	o = *(*float64)(unsafe.Add(a, uint32(c)+3592))
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = base.I64_extend_i32_u(l) & 255
	if !(1 < uint32((l+-1)&255)) {
		O = float64(0)
		i = base.F64_gt(o, O) | base.F64_lt(o, O)
		goto c
	}
	if l&255 == 0 {
		i = 0
		goto c
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ao
	ab = Fn3700(m, b+112)
	a = m.M
	i = ab
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = k
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[58]))) = uint8(ae)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[61]))) = 4737786807993761792
	goto b
k:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		w = 0
		goto B
	}
	P = float64(4.294967296e+09)
	q = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), P)), e)
	if base.F64_lt(q, float64(0)) != 0 {
		goto C
	}
	Q = q
D:
	w = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Q))
B:
	x = w
	goto l
C:
	Q = base.F64_add(q, P)
	goto D
o:
	S = base.F64_add(r, R)
	goto p
s:
	aF = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.I32_trunc_sat_f64_u(aF) == 0 {
		goto x
	}
	goto t
r:
	Fn3714(m, 42, 85048)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		D = 0
		goto E
	}
	T = float64(4.294967296e+09)
	s = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), T)), h)
	if base.F64_lt(s, float64(0)) != 0 {
		goto F
	}
	U = s
G:
	D = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(U))
E:
	E = D
	goto w
F:
	U = base.F64_add(s, T)
	goto G
}
func Fn964(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var p, b, q, r, s, t, e, f, c, u, g, v, w, x, y, z int32
	var A, B, C, D, E, F, G, H int32
	var d, I, J, K, L, N, O, P, Q, R, h, i, S, T, U, V int64
	var W, X, Y, Z, aa, ab, ac, j, k, ad, ae, l, n, af, ag, ah int64
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, o int64
	var ax, ay, az, aA, aB, aC, aD float64
	p = m.G0
	b = p - 2480
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(q-(b+432)) < 131073 {
		goto b
	}
	Fn1437(m, b+432)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = J
	Fn3826(m, b+416, b+288, 148144, 1602584)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+424))
	switch t {
	case 0:
		goto c
	default:
	case 7:
		goto d
	}
e:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ac
	Fn1569(m, b+400, b+208, 216328, b+192, 1602728, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = j
	k = 7
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = k
	ad = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ae
	Fn1569(m, b+336, b+176, 211824, b+160, 1602800, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = l
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	af = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ag
	Fn1569(m, b+336, b+144, 216304, b+128, 1602872, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ak
	Fn1569(m, b+336, b+112, 216344, b+96, 1602944, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ao
	Fn1569(m, b+336, b+80, 211840, b+64, 1603016, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = as
	Fn1569(m, b+336, b+48, 216176, b+32, 1603088, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aw
	Fn1569(m, b+384, b+16, 216280, b, 1603160, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
f:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = b + 2480
	return
a:
	return
g:
	Fn3714(m, 42, 85048)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn3714(m, 42, 85048)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ax = *(*float64)(unsafe.Add(a, uint32(b)+416))
	if base.I32_trunc_sat_f64_u(ax) != 0 {
		goto e
	}
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = L
	ay = *(*float64)(unsafe.Add(a, uint32(l6)))
	az = *(*float64)(unsafe.Add(a, uint32(l5)))
	aA = *(*float64)(unsafe.Add(a, uint32(l3)))
	aB = *(*float64)(unsafe.Add(a, uint32(l4)))
	aC = *(*float64)(unsafe.Add(a, uint32(l2)))
	N = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	O = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	P = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	R = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	e = 7
	Fn1521(m, b+384, e)
	a = m.M
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	aD = *(*float64)(unsafe.Add(a, uint32(b)+384))
	c = f + base.I32_trunc_sat_f64_u(aD)
	*(*uint8)(unsafe.Add(a, uint32(c)+21)) = uint8(R)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(Q)
	u = 263
	*(*uint16)(unsafe.Add(a, uint32(c)+17)) = uint16(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(P)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(O)
	*(*uint8)(unsafe.Add(a, uint32(c)+22)) = uint8(N)
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = h
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = aC
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = h
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = aB
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = aA
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = az
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = ay
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(e)
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[66])))
	if g != 0 {
		goto h
	}
	v = Fn3794(m, 219448)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(v)
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = i
	S = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = U
	Fn2030(m, b+336, b+272, 1084976, b+256)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
i:
	x = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if x == 0 {
		goto g
	}
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Y
	Fn1569(m, b+368, b+240, 148144, b+224, 1602656, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto f
h:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(g)
	goto i
}
func Fn1053(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, b, C, D, E, c, k, d, F, G, H, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, V, l, n, W, X, o, p, Y, g int32
	var Z, f, aa, ab, ac, ad, q, ae, af, ag, ah int32
	var e, r, s, t, u, v, ai, aj, w, x, y, ak, al, am, an, ao int64
	var ap, aq, ar, as, h, at, au, av, aw, ax, ay, z, az, aA, aB, aC int64
	var aD, aE, aF, aG, aH, aI, aJ int64
	var i, aK, j, aL, aM, aN, aO, aP, aQ, A, aR, aS, aT, aU, aV, aW float64
	B = m.G0
	b = B - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(C-(b+304)) < 131073 {
		goto c
	}
	Fn1437(m, b+304)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	c = E + l1
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[67]))))
	r = base.I64_extend_i32_u(k)
	s = r & 255
	i = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[68])))
	if r&127 != 67 {
		n = k
		t = s
		j = i
		goto h
	}
	d = base.I32_trunc_sat_f64_u(i)
	F = *(*int32)(unsafe.Add(a, _consts[69]))
	if F != d {
		goto i
	}
	G = 0
	*(*int32)(unsafe.Add(a, _consts[70])) = G
i:
	H = *(*int32)(unsafe.Add(a, _consts[71]))
	if H != d {
		goto j
	}
	I = 0
	*(*int32)(unsafe.Add(a, _consts[72])) = I
j:
	J = *(*int32)(unsafe.Add(a, _consts[73]))
	if J != d {
		goto k
	}
	K = 0
	*(*int32)(unsafe.Add(a, _consts[74])) = K
k:
	L = *(*int32)(unsafe.Add(a, _consts[75]))
	if L != d {
		goto l
	}
	N = 0
	*(*int32)(unsafe.Add(a, _consts[76])) = N
l:
	O = *(*int32)(unsafe.Add(a, _consts[77]))
	if O != d {
		goto m
	}
	P = 0
	*(*int32)(unsafe.Add(a, _consts[78])) = P
m:
	Q = *(*int32)(unsafe.Add(a, _consts[79]))
	if Q != d {
		goto n
	}
	R = 0
	*(*int32)(unsafe.Add(a, _consts[80])) = R
n:
	S = *(*int32)(unsafe.Add(a, _consts[81]))
	if S != d {
		goto o
	}
	T = 0
	*(*int32)(unsafe.Add(a, _consts[82])) = T
o:
	U = *(*int32)(unsafe.Add(a, _consts[83]))
	if U != d {
		goto p
	}
	V = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = V
p:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[67]))))
	aK = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[68])))
	n = l
	t = base.I64_extend_i32_u(l) & 255
	j = aK
h:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = j
	if n&255 != 1 {
		goto q
	}
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[67]))) = uint8(W)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[68]))) = base.F64_add(j, float64(1))
d:
	o = 7
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[85]))))
	if p == o {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = 0
	f = p
b:
	aO = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[86])))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aO
	x = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[87]))))
	aP = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[88])))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = x
	y = base.I64_extend_i32_u(f) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	ak = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	ao = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ap
	Fn1049(m, b+208, l1, b+144, b+128, b+112, b+96)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ar
	as = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[87]))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = as
	aQ = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[88])))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = aQ
	A = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[89])))
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[90]))))
	if h != 7 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(A) != 0 {
		goto e
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = au
	Fn3826(m, b+208, b+64, 148144, 1388096)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
s:
	aR = *(*float64)(unsafe.Add(a, uint32(b)+208))
	aw = int64(*(*uint32)(unsafe.Add(a, uint32(b)+216)))
	if base.I32_wrap_i64(aw) != 7 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(aR) != 0 {
		goto f
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ay
	Fn3826(m, b+256, b+48, 146928, 1388240)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = z
	az = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = az
	aS = *(*float64)(unsafe.Add(a, uint32(c)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aS
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+912)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = base.I64_extend_i32_u(q) & 255
	if base.I32_wrap_i64(z) != 7 {
		goto t
	}
	aT = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if base.I32_trunc_sat_f64_u(aT) == 0 {
		goto g
	}
t:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aB
	Fn3826(m, b+224, b+32, 148144, 1388312)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if af != 7 {
		goto u
	}
	aU = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if base.I32_trunc_sat_f64_u(aU) == 0 {
		goto g
	}
u:
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[91]))))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aC
	aV = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[92])))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = aV
v:
	if q&255 == 0 {
		goto w
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aH
	Fn1569(m, b+208, b+16, 85736, b, 1388384, 1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
f:
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aJ
	m.G0 = b + 2352
	return
a:
	return
q:
	u = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = u
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	ai = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = v
	Fn1603(m, b+208, b+176, b+160)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aL = *(*float64)(unsafe.Add(a, uint32(b)+208))
	w = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[67]))) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[68]))) = aL
	if uint32(base.I32_wrap_i64(w)) < 3 {
		goto d
	}
	Fn3743(m, l1)
	a = m.M
	goto d
r:
	aM = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[86])))
	if base.I32_trunc_sat_f64_u(aM) != 0 {
		f = o
		goto b
	}
	Fn1048(m, b+256)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aN = *(*float64)(unsafe.Add(a, uint32(b)+256))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[86]))) = aN
	g = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[85]))) = uint8(g)
	if uint32(g) < 3 {
		f = g
		goto b
	}
	Fn3743(m, l1)
	a = m.M
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[85]))))
	f = Z
	goto b
e:
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	av = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = av
	Fn3826(m, b+208, b+80, 5336, 1388168)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto s
w:
	Fn3714(m, 42, 85048)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[93]))))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aD
	aW = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[94])))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = aW
	goto v
}
func Fn1081(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var z, b, A, B, h, c, k, C, D, E, F, f, G, l, H, I int32
	var J, K, L, N int32
	var d, n, o, O, g, P, Q, p, R, i, S, T, U, q, V, W int64
	var X, r, s, Y, Z, aa, ab, t, ac, ad, ae, af, ag, ah, u int64
	var v, ai, e, w, aj, x, j, y, ak, al, am float64
	z = m.G0
	b = z - 2352
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(A-(b+288)) < 131073 {
		goto c
	}
	Fn1437(m, b+288)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	c = h + l1
	v = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = v
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(n)
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	k = base.I32_wrap_i64(n)
	if uint32(k) < 3 {
		goto g
	}
	Fn3743(m, l1)
	a = m.M
g:
	ai = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ai
	o = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = o
	O = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn3826(m, b+2336, b+160, 368, 1109456)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	g = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = e
	if 1 < uint64(g+-1) {
		goto h
	}
	w = float64(0)
	if base.F64_gt(e, w)|base.F64_lt(e, w) == 1 {
		j = e
		goto i
	}
d:
	aj = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = aj
	p = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = p
	R = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = R
	Fn3826(m, b+240, b+128, 84520, 1109528)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+240))
	i = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = x
	if 1 < uint64(i+-1) {
		goto j
	}
	j = x
i:
	y = float64(0)
	if base.F64_gt(j, y)|base.F64_lt(j, y) != 1 {
		goto b
	}
e:
	L = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if L == 0 {
		goto k
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ah
l:
	m.G0 = b + 2352
	return
a:
	return
m:
	Fn3714(m, 42, 85048)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	U = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = U
	ak = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = ak
	Fn1521(m, b+224, 2)
	a = m.M
	al = *(*float64)(unsafe.Add(a, uint32(b)+224))
	f = h + base.I32_trunc_sat_f64_u(al)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(k)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = v
	G = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(G)
	l = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[95])))
	if l != 0 {
		goto n
	}
	H = Fn3794(m, 92136)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(H)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	V = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = X
	Fn2030(m, b+2336, b+96, 1055672, b+80)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
o:
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = r
	s = 4645181540655955968
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = s
	Y = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	aa = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ab
	Fn1788(m, b+2336, b+64, b+48, b+32)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	t = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	am = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = am
	if t == 0 {
		goto m
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	Fn1569(m, b+2336, b+16, 84520, b, 1109600, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto e
f:
	S = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	F = Fn3700(m, b+112)
	a = m.M
	if F != 0 {
		goto e
	}
	goto b
j:
	if i == 0 {
		goto b
	}
	goto f
h:
	if g == 0 {
		goto d
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	D = Fn3700(m, b+144)
	a = m.M
	if D == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = e
	goto f
n:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(l)
	goto o
k:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	goto l
}
func Fn1194(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var E, b, F, G, j, k, l, h, e, H, I, J, K, d, L, n int32
	var N, o, O, i, P, Q, R, S, T, U, V, W, X, Y, Z, p int32
	var f, aa, ab, q, ac, r, ad, ae int32
	var c, s, af, ag, t, ah, ai, aj, ak, al, am, an, ao, ap, aq, u int64
	var v, ar, as, at, au, av, aw, w, x, y, z, A, ax, ay, az, aA int64
	var aB, aC, aD, aE, B, g, aF, aG, aH, aI, aJ, C int64
	var aK, aL, aM, D, aN, aO, aP, aQ float64
	E = m.G0
	b = E - 2448
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(F-(b+368)) < 131073 {
		goto c
	}
	Fn1437(m, b+368)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	k = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[5]))))
	h = k * 12
	e = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[6])))
	H = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[7])))
	if uint32(H) <= uint32(e) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[6]))) = e + l
	I = *(*int32)(unsafe.Add(a, _consts[8]))
	J = 37
	*(*uint8)(unsafe.Add(a, uint32(I+int32(uint32(e)>>4)))) = uint8(J)
	d = e
g:
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(L+d))) = l1
	n = 0
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	o = N + d + n
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(n)
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(O+d)+4)) = 1
	i = j + d
	aK = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = aK
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(s)
	if uint32(base.I32_wrap_i64(s)) < 3 {
		goto h
	}
	Fn3743(m, d)
	a = m.M
h:
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ag
	Fn3826(m, b+2432, b+256, 175208, 1315520)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	aL = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	t = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = aL
	if base.I32_wrap_i64(t) != 1 {
		goto i
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = ai
j:
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 1
	aM = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_add(aM, float64(-1))
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if R == 0 {
		goto k
	}
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ao
	Fn1569(m, b+336, b+224, 175208, b+208, 1315592, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aq
	Fn3826(m, b+2432, b+192, 175208, 1315664)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	u = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = D
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = v
	if u != v {
		goto l
	}
	if base.F64_lt(D, float64(0)) != 0 {
		goto b
	}
d:
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aB
	Fn3826(m, b+2432, b+64, 175208, 1315880)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	if aC != 1 {
		goto e
	}
	aO = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	if base.F64_ne(aO, float64(0)) != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 37
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(p)
	f = j + p
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(f)+3936)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aD
	aP = *(*float64)(unsafe.Add(a, uint32(f)+3928))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aP
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(f)+3952)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aE
	aQ = *(*float64)(unsafe.Add(a, uint32(f)+3944))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = aQ
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[22]))
	q = Fn3694(m, aa, 6)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	r = q + ac
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(r))) = ab + 466
	B = 6
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(q)
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	aF = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b))) = aJ
	Fn2479(m, b+2432, b+48, b+32, b+16, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
e:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	m.G0 = b + 2448
	return
a:
	return
f:
	K = Fn3716(m, l, 37)
	a = m.M
	d = K
	goto g
i:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ak
	Fn1524(m, b+2416, b+240)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto j
k:
	Fn3714(m, 42, 85048)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	av = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = av
	aw = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aw
	Fn3826(m, b+352, b+144, 84560, 1315736)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	Fn3826(m, b+2432, b+128, 85584, 1315808)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aN = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = aN
	y = 4685260663633739776
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = y
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	ax = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = az
	Fn2474(m, b+2432, b+112, b+96, b+80)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto d
l:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = au
	U = Fn3820(m, b+176, b+160)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 1 {
		goto d
	}
	goto b
	goto b
}
func Fn1275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, ad, b, A, l, n, o, p, B, ae, af, C, ag, i, D, ah int32
	var E, F, G, H, I, ai, aj, J, q, r, k, K, ak, al, L, am int32
	var N, an, O, P, d, c, e, f, Q, ao, ap, aq, ar, as, R, at int32
	var au, av, s, t, u, aw, S, T, v, U, V, ax, w, ay, az, aA int32
	var aB, aC int32
	var W, x, y, X, z, g, h, aD, aE, aF float64
	var Y, aG, aH, aI, aJ, aK, aL, aM, aN, Z, aa, aO, aP, ab, aQ, aR int64
	var aS, aT, aU, aV, aW, aX, aY, ac, aZ, a0 int64
	_, _, _ = aj, ak, ar
	j = 0
	W = float64(0)
	ad = m.G0
	b = ad - 2256
	m.G0 = b
	A = -1
	l = j
	n = j
	x = W
	o = j
	p = j
	y = W
	B = j
h:
	if A == 1 {
		d = l
		c = n
		g = x
		e = o
		f = p
		h = y
		Q = B
		goto c
	}
	if 33030144 <= uint32(b+176) {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ae-(b+176)) < 131073 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2228)) = l
	*(*uint8)(unsafe.Add(a, uint32(b)+2227)) = uint8(n)
	*(*float64)(unsafe.Add(a, uint32(b)+2232)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2240)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+2248)) = y
	Fn1437(m, b+176)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
d:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = C
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Y
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	i = ag + l1
	D = int32(*(*uint8)(unsafe.Add(a, uint32(i)+960)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 37
	X = *(*float64)(unsafe.Add(a, uint32(i)+952))
	z = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = z
	ah = 2
	*(*uint8)(unsafe.Add(a, uint32(i)+960)) = uint8(ah)
	*(*int64)(unsafe.Add(a, uint32(i)+952)) = 4607182418800017408
	E = *(*int32)(unsafe.Add(a, _consts[9]))
	F = E + 1
	*(*int32)(unsafe.Add(a, _consts[9])) = F
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = C
	G = i + 960
	H = i + 952
	I = b + 168
	ai = *(*int32)(unsafe.Add(a, _consts[10]))
	if E < ai {
		N = F
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2228)) = G
	*(*uint8)(unsafe.Add(a, uint32(b)+2227)) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(b)+2232)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+2240)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+2248)) = z
	aj = 0
	J = *(*int32)(unsafe.Add(a, _consts[9]))
	q = *(*int32)(unsafe.Add(a, _consts[10]))
	if J <= q {
		K = q
		goto i
	}
	r = q
j:
	if r != 0 {
		goto k
	}
	k = 8
l:
	if k < J {
		r = k
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = k
	K = k
i:
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[11]))
	L = Fn1433(m, al, K*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[11])) = L
	if L != 0 {
		goto m
	}
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 2256
	return
n:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a0
	goto b
o:
	if ab == 0 {
		goto p
	}
	aX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aY
	goto b
a:
	aw = int32(m.ExcTag)
	aW = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aw == 0 {
		goto q
	}
	m.ExcPending = 1
r:
	return
c:
	if Q != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2228)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+2227)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+2232)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2240)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+2248)) = h
	aG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aH
	Fn3826(m, b+160, b+80, 86520, 1154096)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+2227)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(b)+2228)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2232)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2240)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+2248)) = h
	aI = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aL
	Fn2485(m, b+120, b+64, b+48)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 2
	aq = *(*int32)(unsafe.Add(a, _consts[9]))
	R = aq
t:
	*(*int64)(unsafe.Add(a, uint32(f))) = 37
	*(*int32)(unsafe.Add(a, _consts[9])) = R + -1
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = h
	*(*float64)(unsafe.Add(a, uint32(e))) = g
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(c)
	if uint32(c&255) < 3 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2228)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+2227)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+2232)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2240)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+2248)) = h
	Fn3743(m, l1)
	a = m.M
u:
	at = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if at != 1 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2228)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+2227)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+2232)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2240)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+2248)) = h
	aO = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b))) = aP
	Fn3712(m, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	an = *(*int32)(unsafe.Add(a, _consts[11]))
	O = an + N*164 + -164
	P = b + 100
	if P == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	d = G
	c = D
	g = X
	e = H
	f = I
	h = z
	Q = 0
	goto c
m:
	am = *(*int32)(unsafe.Add(a, _consts[9]))
	N = am
	goto e
k:
	k = r << 1
	goto l
w:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[9]))
	Z = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 1
	R = as
	goto t
v:
	av = *(*int32)(unsafe.Add(a, uint32(b)+156))
	ab = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if av != 2 {
		goto o
	}
	if ab == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2228)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+2227)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+2232)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2240)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+2248)) = h
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aT
	s = b + 32
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if t < 6 {
		goto f
	}
	if t&2147483519 == 67 {
		goto f
	}
	aD = *(*float64)(unsafe.Add(a, uint32(s)))
	if base.B2i32(t != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aD) != 0) != 0 {
		u = s
		goto x
	}
f:
	u = b + 16
x:
	aU = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aV
	goto b
q:
	S = int32(aW)
	m.G0 = b
	T = *(*int32)(unsafe.Add(a, uint32(S+4)))
	v = *(*int32)(unsafe.Add(a, uint32(S)))
	U = b + 100
	V = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if V == 0 {
		goto g
	}
	if U == 0 {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if ax == U {
		goto y
	}
	w = 0
z:
	if w != 0 {
		aE = *(*float64)(unsafe.Add(a, uint32(b)+2248))
		ay = *(*int32)(unsafe.Add(a, uint32(b)+2244))
		az = *(*int32)(unsafe.Add(a, uint32(b)+2240))
		aF = *(*float64)(unsafe.Add(a, uint32(b)+2232))
		aA = *(*int32)(unsafe.Add(a, uint32(b)+2228))
		aB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2227)))
		A = w
		l = aA
		n = aB
		x = aF
		o = az
		p = ay
		y = aE
		B = T
		goto h
	}
	Fn21(m, v, T)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	w = V
	goto z
p:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto b
}
func Fn1323(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var q, b, r, s, t, f, u, v, w, x, y, i, z, A, B, C int32
	var D, E, F, G int32
	var d, H, I, j, g, c, k, l, J, K, L, N, O, P, Q, R int64
	var h, n, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af int64
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, o int64
	var e, aq, p, ar float64
	_ = u
	q = m.G0
	b = q - 2480
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(r-(b+432)) < 131073 {
		goto e
	}
	Fn1437(m, b+432)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 1
	H = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = I
	Fn3826(m, b+400, b+240, 86328, 1279088)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+400))
	j = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if j == 1 {
		goto g
	}
	f = base.I32_trunc_sat_f64_u(e)
	g = j & 4294967295
	if g != 1 {
		goto h
	}
	if base.B2i32(f == 31)|base.B2i32(f == 13) != 0 {
		goto b
	}
h:
	u = base.B2i32(g != 1)
	if g != 1 {
		goto i
	}
	if f == 19 {
		goto f
	}
i:
	if g != 1 {
		goto c
	}
	if f != 22 {
		goto c
	}
j:
	aa = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	Fn3826(m, b+384, b+80, 146200, 1279448)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ad
	Fn3826(m, b+352, b+64, 171280, 1279520)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = af
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if D != 7 {
		goto k
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+400))
	if base.I32_trunc_sat_f64_u(ar) == 0 {
		goto l
	}
k:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aj
	Fn2508(m, b+336, b+48, b+32)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
l:
	ak = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b))) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = an
	Fn1321(m, b+336, l1, b+16, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if G == 0 {
		goto m
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ap
n:
	m.G0 = b + 2480
	return
a:
	return
f:
	W = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = X
	Fn3826(m, b+384, b+176, 146200, 1279376)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = Z
	goto d
b:
	L = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = N
	Fn3826(m, b+384, b+224, 146200, 1279160)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = R
	Fn3826(m, b+336, b+208, 148144, 1279232)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = h
	n = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = n
	if base.I32_wrap_i64(h) == 7 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = 4607182418800017408
p:
	S = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = T
	Fn3826(m, b+352, b+192, 159728, 1279304)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = V
	goto d
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	k = 4685131471017476096
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = k
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	Fn1519(m, b+320, b+160, b+144, b+128, b+112)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	Fn3712(m, b+96)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if base.F64_eq(e, float64(31)) != 0 {
		goto b
	}
	if base.F64_eq(e, float64(13)) != 0 {
		goto b
	}
	if base.F64_eq(e, float64(19)) != 0 {
		goto f
	}
	if base.F64_eq(e, float64(22)) != 0 {
		goto j
	}
	goto c
o:
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 2
	aq = *(*float64)(unsafe.Add(a, uint32(b)+368))
	i = base.I32_trunc_sat_f64_u(aq)
	if i != 0 {
		goto q
	}
	p = float64(0)
r:
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = p
	if i == 0 {
		goto d
	}
	goto p
q:
	p = float64(1)
	goto r
m:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	goto n
}
func Fn1363(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var N, b, k, l, O, P, Q, R, n, o, S, T, p, g, h, d int32
	var q, U, V, r, W, s, X, t, u, v, Y, Z, aa, ab, ac, e int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, w, x, i, y, z, am, j int32
	var an, ao int32
	var A, B, C, D, E, ap, aq, ar, as, F, at, au, av, aw, ax, ay int64
	var az, G, aA, aB, aC, aD, aE, aF, aG, f, c, H, I, aH, aI, aJ int64
	var aK, J, K, aL, aM, aN, L int64
	var aO, aP float64
	_, _, _, _, _ = R, T, U, Y, ai
	N = m.G0
	b = N - 2608
	m.G0 = b
	k = -1
	l = 0
f:
	if k == 1 {
		v = l
		goto b
	}
	if 33030144 <= uint32(b+560) {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(O-(b+560)) < 131073 {
		goto c
	}
	Fn1437(m, b+560)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
c:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = A
	B = 2
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = B
	C = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = C
	Fn1341(m, b+464, l1, b+280)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = 0
	n = *(*int32)(unsafe.Add(a, _consts[9]))
	o = n + 1
	*(*int32)(unsafe.Add(a, _consts[9])) = o
	S = *(*int32)(unsafe.Add(a, _consts[10]))
	if n < S {
		s = o
		goto d
	}
	T = 0
	p = *(*int32)(unsafe.Add(a, _consts[9]))
	g = *(*int32)(unsafe.Add(a, _consts[10]))
	if p <= g {
		q = g
		goto g
	}
	h = g
h:
	if h != 0 {
		goto i
	}
	d = 8
j:
	if d < p {
		h = d
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = d
	q = d
g:
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[11]))
	r = Fn1433(m, V, q*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[11])) = r
	if r != 0 {
		goto k
	}
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ao = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ao == 0 {
		goto m
	}
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aN
n:
	m.G0 = b + 2608
	return
a:
	al = int32(m.ExcTag)
	aL = int64(m.ExcVals[0])
	m.ExcPending = 0
	if al == 0 {
		goto o
	}
	m.ExcPending = 1
p:
	return
b:
	if v == 0 {
		goto q
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = Z + -1
	D = 2
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = D
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = E
	ap = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ap
	aq = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = E
	Fn1341(m, b+304, l1, b+264)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = as
	Fn3712(m, b+248)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	X = *(*int32)(unsafe.Add(a, _consts[11]))
	t = X + s*164 + -164
	u = b + 300
	if u == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	v = 0
	goto b
k:
	W = *(*int32)(unsafe.Add(a, _consts[9]))
	s = W
	goto d
i:
	d = h << 1
	goto j
r:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	e = ac + l1
	F = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[96]))))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = F
	aO = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[97])))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = aO
	at = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = F
	Fn500(m, b+448, l1, b+232, b+216)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ax
	Fn44(m, b+432, l1, b+200)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = az
	Fn3826(m, b+512, b+184, 146928, 1320920)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	G = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[96]))))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = G
	aP = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[97])))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aP
	aA = *(*int64)(unsafe.Add(a, uint32(l4)))
	aB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aC = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aA
	aD = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aF = *(*int64)(unsafe.Add(a, uint32(l5)))
	aG = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aE
	Fn64(m, b+416, l1, b+168, b+152, b+136, b+120)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	f = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	H = 7
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	I = 2
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	aH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	Fn42(m, b+336, l1, b+104, b+88, b+72, b+56, b+40, b+24)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = aj + -1
	J = 2
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = J
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	Fn1341(m, b+304, l1, b+8)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto l
o:
	w = int32(aL)
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(w+4)))
	i = *(*int32)(unsafe.Add(a, uint32(w)))
	y = b + 300
	z = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if z == 0 {
		goto e
	}
	if y == 0 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if am == y {
		goto s
	}
	j = 0
t:
	if j != 0 {
		goto u
	}
	Fn21(m, i, x)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	k = j
	l = x
	goto f
e:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	j = z
	goto t
m:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
	goto n
}
func Fn1464(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, b, A, B, C, l, n, o, j, e, D, E, F, G, d, H int32
	var p, f, q, I, J, K, r, L, N, O, P, Q, s, R, t, S int32
	var u, T, U, V, W, X int32
	var c, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, v, g, ak int64
	var al, am, an, ao, h, ap, aq, ar, as, at, au, av, aw, ax, ay, az int64
	var aA, aB, aC, aD, aE, aF, aG, i, aH, aI, aJ, aK, w, aL, aM, aN int64
	var x, y, k, aO float64
	_ = J
	z = m.G0
	b = z - 2688
	m.G0 = b
	if 33030144 <= uint32(b+640) {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(A-(b+640)) < 131073 {
		goto b
	}
	Fn1437(m, b+640)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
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
	C = 0
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	n = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[5]))))
	j = n * 12
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[6])))
	D = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[7])))
	if uint32(D) <= uint32(e) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[6]))) = e + o
	E = *(*int32)(unsafe.Add(a, _consts[8]))
	F = 72
	*(*uint8)(unsafe.Add(a, uint32(E+int32(uint32(e)>>4)))) = uint8(F)
	d = e
e:
	H = 0
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	f = p + d
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 4
	q = d + 16
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	base.MemoryFill(m, p+q, int32(0), int32(32))
	I = 0
	*(*int32)(unsafe.Add(a, uint32(l+d))) = I
	Y = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = Y
	J = 8
	Z = *(*int64)(unsafe.Add(a, _consts[99]))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Z
	aa = *(*int64)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aa
	ab = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	ae = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ae
	af = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ac
	Fn1769(m, b+592, b+352, b+336)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r != 33 {
		goto f
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ah
	Fn1906(m, b+480, b+320)
	a = m.M
	ai = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aj
	L = Fn3806(m, b+304, 81240, 8)
	a = m.M
	y = base.F64_convert_i32_s(L)
g:
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = y
	v = 2
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = v
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = g
	ak = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = g
	am = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = v
	ao = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ao
	Fn2479(m, b+560, b+288, b+272, b+256, b+240)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 72
	k = base.F64_convert_i32_u(d)
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = k
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	ap = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = as
	Fn2474(m, b+432, b+224, b+208, b+192)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aw
	Fn1688(m, b+400, b+176, b+160)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ay
	Fn2050(m, b+544, b+144)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	s = 0
	R = *(*int32)(unsafe.Add(a, _consts[104]))
	t = Fn3694(m, s, 6)
	a = m.M
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	u = t + S
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(u))) = R + 35
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(t)
	aO = *(*float64)(unsafe.Add(a, uint32(b)+544))
	T = *(*int32)(unsafe.Add(a, uint32(l+base.I32_trunc_sat_f64_u(aO))+12))
	if T == 0 {
		goto h
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aA
	Fn3826(m, b+496, b+128, 81312, 1050912)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aG
	Fn2474(m, b+512, b+112, b+96, b+80)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
c:
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = k
	w = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	aL = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b))) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aN
	Fn1688(m, b+400, b+16, b)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
		*(*float64)(unsafe.Add(a, uint32(l0))) = k
		m.G0 = b + 2688
		return
	}
a:
	return
d:
	G = Fn3716(m, o, 72)
	a = m.M
	d = G
	goto e
f:
	if r == 6 {
		goto i
	}
	x = float64(0)
j:
	y = x
	goto g
i:
	x = float64(1)
	goto j
h:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = i
	aH = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	Fn1927(m, b+512, b+64, b+48, b+32)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1581(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, s, h, t, u, O, P, Q, R, S, T, i, v, w, x, U int64
	var V, j, y, z, A, W, X, k, B, Y, Z, C, aa, ab, ac, ad int64
	var ae, af, ag int64
	var ah, b, l, n, D, E, ai, aj, ak, F, G, al, am, an, ao, ap int32
	var aq, ar, as, at, H, I, o, f, au, av, aw, ax, c, ay, J, g int32
	var K, az, aA, aB, aC, aD, aE, aF int32
	var aG, d, p, L, N, q, r float64
	e = 0
	ah = m.G0
	b = ah - 320
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	l = base.I32_wrap_i64(s)
	if l&-129 == 67 {
		goto b
	}
	if l < 6 {
		goto b
	}
	h = s & 4294967295
	aG = *(*float64)(unsafe.Add(a, uint32(l1)))
	n = base.I32_trunc_sat_f64_u(aG)
	if base.B2i32(h == 7)&base.B2i32(n == 0) != 0 {
		goto b
	}
	switch l + -11 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	u = 4678154794861330432
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = u
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = t
	Fn1787(m, b+304, b+192, b+176, -893598986)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
c:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if ap != 1 {
		goto g
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = R
h:
	d = *(*float64)(unsafe.Add(a, uint32(b)+240))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = d
	i = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	v = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = v
	ar = Fn3821(m, b+144, b+128)
	a = m.M
	if ar&-3 == 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = d
	p = float64(0)
	if base.F64_gt(d, p)|base.F64_lt(d, p) != 1 {
		r = p
		goto d
	}
	if base.F64_eq(base.F64_abs(d), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		q = d
		goto j
	}
	L = float64(0)
	N = base.F64_trunc(d)
	if base.F64_eq(N, L) != 0 {
		r = L
		goto d
	}
	q = N
j:
	if base.F64_lt(q, float64(0)) != 0 {
		goto k
	}
	r = q
d:
	w = 4677274086047481856
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = w
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = x
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	Fn1787(m, b+240, b+112, b+96, -1535856657)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = j
	y = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = y
	if base.I32_wrap_i64(j) != 6 {
		goto l
	}
	z = 4678170188024119296
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = z
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = A
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	Fn1787(m, b+240, b+80, b+64, -536118777)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = k
	B = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = B
	if base.I32_wrap_i64(k) != 6 {
		goto m
	}
	H = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(H<<1)+uint32(_consts[5]))))
	o = H * 12
	f = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[6])))
	au = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[7])))
	if uint32(au) <= uint32(f) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[6]))) = f + I
	av = *(*int32)(unsafe.Add(a, _consts[8]))
	aw = 72
	*(*uint8)(unsafe.Add(a, uint32(av+int32(uint32(f)>>4)))) = uint8(aw)
	c = f
o:
	ay = 0
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	g = J + c
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 4
	K = c + 16
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	base.MemoryFill(m, J+K, int32(0), int32(32))
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
	Fn3791(m, c, 0, b+48)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = r
	C = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	aa = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	Fn3791(m, c, 1, b+32)
	a = m.M
	ab = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	Fn3791(m, c, 2, b+16)
	a = m.M
	ad = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	Fn3791(m, c, 3, b)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(c)
	m.G0 = b + 320
	return
m:
	Fn3714(m, 42, 58408)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn3714(m, 42, 58368)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn3714(m, 45, 58336)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn3714(m, 42, 58312)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn3714(m, 42, 49296)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn3714(m, 42, 49240)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn3714(m, 42, 58272)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if h != 11 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	G = F + n
	al = *(*int32)(unsafe.Add(a, uint32(G)))
	am = *(*int32)(unsafe.Add(a, uint32(F+al)))
	an = *(*int32)(unsafe.Add(a, uint32(G)+16))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_sub(base.F64_convert_i32_u(am), base.F64_convert_i32_s(an))
	goto c
f:
	if h != 12 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	E = D + n
	ai = *(*int32)(unsafe.Add(a, uint32(E)))
	aj = *(*int32)(unsafe.Add(a, uint32(D+ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(E)+16))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_sub(base.F64_convert_i32_u(aj), base.F64_convert_i32_s(ak))
	goto c
a:
	return
g:
	S = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = T
	Fn1524(m, b+240, b+160)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto h
n:
	ax = Fn3716(m, I, 72)
	a = m.M
	c = ax
	goto o
}
func Fn1588(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, G, H, k, o, p, I, J, K, g, L, N, O, P, q, r int64
	var Q, R, S, T, s, t, U, V, W, X, Y, Z, aa, ab, ac, ad int64
	var u, d, v, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int64
	var ar, as, at, au, av, w, x int64
	var aw, b, ax, e, y, ay, z, az, aA, A, B, aB, aC, aD, aE, C int32
	var f, c, D, l, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, n, aN, j, E, F, h float64
	i = 0
	aw = m.G0
	b = aw - 368
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = i
	ax = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ax != 0 {
		goto m
	}
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = H
m:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e&-129 == 67 {
		goto d
	}
	if e < 6 {
		goto d
	}
	aM = *(*float64)(unsafe.Add(a, uint32(l1)))
	y = base.I32_trunc_sat_f64_u(aM)
	if base.B2i32(e == 7)&base.B2i32(y == 0) != 0 {
		goto d
	}
	if e != 33 {
		goto n
	}
	n = *(*float64)(unsafe.Add(a, uint32(l2)))
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(k) != 7 {
		j = n
		g = k
		goto g
	}
	if base.I32_trunc_sat_f64_u(n) == 0 {
		j = n
		g = k
		goto g
	}
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = o
	p = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = p
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	Fn1775(m, b+336, b+80, b+64)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	aN = *(*float64)(unsafe.Add(a, uint32(b)+336))
	K = *(*int64)(unsafe.Add(a, uint32(b)+344))
	j = aN
	g = K
g:
	z = base.I32_wrap_i64(g)
	if z != 5 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = j
h:
	q = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	Fn1776(m, l0, b+32, b+16, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
i:
	m.G0 = b + 368
	return
e:
	aE = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aE != 1 {
		goto p
	}
	switch e + -67 {
	case 0:
		goto j
	case 1, 2, 3, 4:
		goto q
	case 5:
		goto r
	default:
	}
	if e == 195 {
		goto j
	}
q:
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = an
	Fn1769(m, b+320, b+160, b+144)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
f:
	w = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = w
	goto i
d:
	Fn3714(m, 42, 51040)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	E = *(*float64)(unsafe.Add(a, uint32(l3)))
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	F = *(*float64)(unsafe.Add(a, uint32(l1)))
	t = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if t != 1 {
		goto s
	}
	if s != 1 {
		goto c
	}
	if base.F64_eq(E, F) != 0 {
		goto e
	}
c:
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ad
	Fn1992(m, l0, b+128, b+112, b+96)
	a = m.M
	aC = m.ExcPending
	if aC == 0 {
		goto i
	}
a:
	return
o:
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = j
	if z&-129 == 67 {
		L = *(*int64)(unsafe.Add(a, uint32(b)+360))
		*(*int64)(unsafe.Add(a, uint32(b)+344)) = L
		N = *(*int64)(unsafe.Add(a, uint32(b)+352))
		*(*int64)(unsafe.Add(a, uint32(b)+336)) = N
		goto h
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	Fn1516(m, b+336, b+48)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto h
s:
	A = base.I32_wrap_i64(s)
	B = base.I32_wrap_i64(t)
	if B&-129 != 67 {
		goto t
	}
	if A&-129 == 67 {
		goto u
	}
t:
	if B != A {
		goto c
	}
	if base.I32_trunc_sat_f64_u(E) != base.I32_trunc_sat_f64_u(F) {
		goto c
	}
	goto e
u:
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = X
	aB = Fn3807(m, b+288, b+272)
	a = m.M
	if aB != 0 {
		goto e
	}
	goto c
j:
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = av
	Fn1689(m, b+320, b+224, b+208)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto f
p:
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ar
	Fn1769(m, b+320, b+256, b+240)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto f
r:
	h = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(h, float64(-1)) == 0 {
		goto k
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto k
	}
	f = base.I32_trunc_sat_f64_u(h)
v:
	if 2147483646 < uint32(f) {
		goto l
	}
	if base.F64_ne(h, base.F64_convert_i32_u(f)) != 0 {
		goto l
	}
	c = b + 304
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	l = D + y
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(aF) <= uint32(f) {
		goto w
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(f) < uint32(aG) {
		goto x
	}
w:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(c))) = u
b:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aj
	goto f
k:
	if base.F64_gt(h, float64(0)) != 0 {
		goto y
	}
	C = 0
z:
	f = C
	goto v
y:
	C = -1
	goto z
l:
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ah
	Fn1769(m, b+304, b+192, b+176)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
x:
	aH = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d = *(*int64)(unsafe.Add(a, uint32(D+aH+f<<3)))
	if d == 0 {
		v = 0
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = v
		*(*int64)(unsafe.Add(a, uint32(c))) = v
		goto b
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(c))) = d
		goto b
	}
	if d&4398046511104 != 0 {
		Fn3695(m, c, d)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto b
}
func Fn1686(m *base.Module, l0 int32) int32 {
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
	R = *(*int32)(unsafe.Add(a, _consts[1]))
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
	U = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn3714(m, 42, 232)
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
	aJ = Fn3703(m, x)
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
	aK = Fn3703(m, e)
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
	Fn1664(m, b+176, b+96, b+80)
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
	Fn1533(m, b+176, b+64)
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
	Fn1524(m, b+176, b+48)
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
	Fn1533(m, b+176, b)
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
	Fn1664(m, b+144, b+32, b+16)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	goto o
W:
	Fn3714(m, 42, 232)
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
func Fn1732(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var eL, c, bH, bI, bJ, az, eM, d, b, bK, O, P, Q, eN, j, x int32
	var aA, eO, R, bL, aB, aC, aD, aE, eP, bM, S, aF, bN, bO, bP, T int32
	var bQ, bR, bS, bT, aG, U, V, bU, bV, aH, bW, bX, W, aI, bY, bZ int32
	var aJ, b0, b1, aK, eQ, eR, b2, aL, eS, b3, e, eT, b4, X, aM, k int32
	var eU, eV, eW, eX, eY, eZ, e0, y, b5, aN, e1, e2, b6, b7, e3, e4 int32
	var e5, b8, b9, ca, cb, cc, e6, e7, cd, ce, aO, cf, aP, e8, cg, ch int32
	var ci, e9, fa, cj, aQ, fb, ck, f, fc, cl, Y, aR, l, fd, fe, ff int32
	var fg, fh, fi, fj, z, cm, aS, fk, fl, cn, co, fm, cp, fn, cq, fo int32
	var fp, fq, aT, cr, fr, aU, aV, cs, n, aW, ct, fs, cu, A, cv, cw int32
	var cx, cy, cz, cA, cB, ft, cC, cD, aX, cE, cF, cG, cH, cI, aY, fu int32
	var Z, aa, cJ, ab, o, cK, aZ, a0, cL, cM, cN, fv, cO, cP, cQ, cR int32
	var cS, cT, cU, cV, ac, cW, a1, ad, cX, ae, af, fw, p, B, a2, cY int32
	var ag, cZ, fx, a3, fy, a4, a5, a6, fz, c0, ah, a7, c1, c2, c3, ai int32
	var c4, c5, c6, c7, a8, aj, ak, c8, c9, a9, da, db, al, ba, dc, dd int32
	var bb, de, df, am, fA, fB, dg, bc, fC, dh, g, fD, di, an, bd, q int32
	var fE, fF, fG, fH, fI, fJ, fK, C, dj, be, fL, fM, dk, dl, fN, fO int32
	var fP, dm, dn, do, dp, fQ, fR, dq, dr, bf, ds, bg, fS, dt, du, ao int32
	var dv, dw, dx, fT, bh, bi, dy, r, bj, dz, fU, dA, D, dB, dC, dD int32
	var dE, dF, dG, dH, fV, dI, dJ, bk, dK, dL, dM, dN, dO, bl, fW, ap int32
	var aq, dP, ar, s, dQ, bm, bn, dR, dS, dT, fX, dU, dV, dW, dX, dY int32
	var dZ, d0, d1, as, d2, bo int32
	var fY, fZ, at, E, t, d3, d4, F, h, f0, d5, G, d6, d7, au, H float64
	var d8, f1, f2, f3, f4, av, I, u, d9, ea, J, i, f5, eb, K, ec float64
	var ed, aw, f6, f7, f8 float64
	var L, bp, v, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, bq, br int64
	var bs, bt, ep, eq, bu, bv, ax, bw, er, bx, es, et, eu, N, by, w int64
	var ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, bz, bA, bB, bC, eG int64
	var eH, bD, bE, ay, bF, eI, bG, eJ, eK int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = eM, eQ, e3, e4, e6, e9, fm, fn, fp, fr, fu, fA, fN, fO, fQ, fT
	_ = fW
	eL = m.G0
	c = eL - 16
	m.G0 = c
	Fn1626(m, c, l2)
	a = m.M
	if l2 != 0 {
		goto H
	}
	bH = 34167144
I:
	fY = *(*float64)(unsafe.Add(a, uint32(bH)))
	bI = base.I32_trunc_sat_f64_u(fY)
	bJ = 2147483647
	if uint32(bI) < uint32(bJ) {
		goto J
	}
	az = bJ
K:
	eM = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	b = *(*int32)(unsafe.Add(a, _consts[105]))
	if l2 != 0 {
		goto L
	}
	bK = 34169596
M:
	O = *(*int32)(unsafe.Add(a, uint32(bK)))
	if O < 1 {
		cg = b
		goto N
	}
	P = 0
O:
	if l1 < 1 {
		goto P
	}
	Q = d + az + P<<4
	eN = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	j = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	x = *(*int32)(unsafe.Add(a, uint32(Q)))
	aA = (eN+-1)*j + x
	eO = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	fZ = *(*float64)(unsafe.Add(a, _consts[106]))
	at = base.F64_convert_i32_s(j)
	E = fZ
	R = l0
Q:
	bL = d + base.I32_trunc_sat_f64_u(E) + R<<3
	aB = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	if aB < x {
		au = E
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(bL)))
	if aA < aC {
		au = E
		goto c
	}
	if x < aC {
		goto R
	}
	aD = x
S:
	aE = aD - x
	if j < 1 {
		goto h
	}
	if aE < 1 {
		goto h
	}
	eP = base.I32_rem_u_s(aE, j)
	h = base.F64_convert_i32_u(eP)
T:
	if aB < aA {
		goto U
	}
	aI = aA
V:
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto i
	}
	aJ = base.I32_trunc_sat_f64_s(h)
	d5 = E
W:
	if aJ != 0 {
		goto X
	}
	b0 = 0
Y:
	b1 = b0 + aD
	if aI < b1 {
		au = d5
		goto c
	}
	aK = b1
Z:
	eQ = 0
	eR = *(*int32)(unsafe.Add(a, _consts[105]))
	b2 = (eR + 1) << 3
	aL = *(*int32)(unsafe.Add(a, _consts[107]))
	if b2 <= aL {
		goto aa
	}
	if aL != 0 {
		goto ab
	}
	G = float64(4096)
ac:
	if base.F64_gt(G, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(G, float64(2.147483648e+09)) == 0 {
		goto j
	}
	b3 = base.I32_trunc_sat_f64_s(G)
ad:
	e = b3
ae:
	if e < b2 {
		e = e << 1
		goto ae
	}
	if uint32(e) < 8193 {
		goto af
	}
	eT = Fn3716(m, e, 0)
	a = m.M
	y = eT
d:
	b5 = 2147483647
	if uint32(y) < uint32(b5) {
		goto ag
	}
	aN = b5
ah:
	d6 = *(*float64)(unsafe.Add(a, _consts[106]))
	if base.F64_eq(d6, float64(0)) != 0 {
		goto k
	}
	e1 = 0
	e2 = *(*int32)(unsafe.Add(a, _consts[105]))
	b6 = e2 << 3
	if b6 == e1 {
		goto k
	}
	b7 = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, b7+aN, b7+base.I32_trunc_sat_f64_u(d6), b6)
k:
	*(*int64)(unsafe.Add(a, _consts[108])) = 195
	e3 = 0
	*(*float64)(unsafe.Add(a, _consts[106])) = base.F64_convert_i32_u(aN)
	*(*int32)(unsafe.Add(a, _consts[107])) = e
aa:
	et = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = et
	*(*int64)(unsafe.Add(a, uint32(c))) = et
	e4 = 0
	e5 = *(*int32)(unsafe.Add(a, _consts[105]))
	d7 = *(*float64)(unsafe.Add(a, _consts[106]))
	b8 = e5<<3 + base.I32_trunc_sat_f64_u(d7)
	b9 = 2147483647
	if uint32(b8) < uint32(b9) {
		goto ai
	}
	ca = b9
aj:
	cb = d + ca
	cc = eO + aK
	*(*int32)(unsafe.Add(a, uint32(cb)+4)) = cc
	*(*int32)(unsafe.Add(a, uint32(cb))) = cc
	e6 = 0
	e7 = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, _consts[105])) = e7 + 1
	cd = aK + j
	if cd <= aI {
		aK = cd
		goto Z
	}
	au = d7
c:
	ce = R + 1
	if ce < R {
		goto ak
	}
	aO = ce
al:
	if aO < l1+l0 {
		E = au
		R = aO
		goto Q
	}
P:
	cf = P + 1
	if cf < P {
		goto am
	}
	aP = cf
an:
	if aP < O {
		P = aP
		goto O
	}
	e8 = *(*int32)(unsafe.Add(a, _consts[105]))
	cg = e8
N:
	ch = 3
	ci = l0 << (uint(ch) % 32)
	e9 = 0
	fa = *(*int32)(unsafe.Add(a, _consts[105]))
	cj = (fa + l1) << (uint(ch) % 32)
	aQ = *(*int32)(unsafe.Add(a, _consts[107]))
	if cj <= aQ {
		goto ao
	}
	if aQ != 0 {
		goto ap
	}
	H = float64(4096)
aq:
	if base.F64_gt(H, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(H, float64(2.147483648e+09)) == 0 {
		goto l
	}
	ck = base.I32_trunc_sat_f64_s(H)
ar:
	f = ck
as:
	if f < cj {
		f = f << 1
		goto as
	}
	if uint32(f) < 8193 {
		goto at
	}
	fc = Fn3716(m, f, 0)
	a = m.M
	z = fc
e:
	cm = 2147483647
	if uint32(z) < uint32(cm) {
		goto au
	}
	aS = cm
av:
	d8 = *(*float64)(unsafe.Add(a, _consts[106]))
	if base.F64_eq(d8, float64(0)) != 0 {
		goto m
	}
	fk = 0
	fl = *(*int32)(unsafe.Add(a, _consts[105]))
	cn = fl << 3
	if cn == fk {
		goto m
	}
	co = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, co+aS, co+base.I32_trunc_sat_f64_u(d8), cn)
m:
	*(*int64)(unsafe.Add(a, _consts[108])) = 195
	fm = 0
	*(*float64)(unsafe.Add(a, _consts[106])) = base.F64_convert_i32_u(aS)
	*(*int32)(unsafe.Add(a, _consts[107])) = f
ao:
	eu = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = eu
	*(*int64)(unsafe.Add(a, uint32(c))) = eu
	cp = l1 << 3
	if cp == 0 {
		goto aw
	}
	fn = 0
	f1 = *(*float64)(unsafe.Add(a, _consts[106]))
	cq = d + base.I32_trunc_sat_f64_u(f1)
	fo = *(*int32)(unsafe.Add(a, _consts[105]))
	base.MemoryCopy(m, cq+fo<<3, cq+ci, cp)
aw:
	fp = 0
	fq = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, _consts[105])) = fq + l1
	aT = l1 - b + cg
	cr = aT + b
	if aT < 2 {
		goto ax
	}
	fr = 0
	aU = *(*int32)(unsafe.Add(a, _consts[1]))
	f2 = *(*float64)(unsafe.Add(a, _consts[106]))
	aV = base.I32_trunc_sat_f64_u(f2)
	cs = aU + aV
	n = b + 1
ay:
	aW = n << 3
	ct = cs + aW
	fs = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	if n <= b {
		aX = aW
		goto n
	}
	A = aW
	cv = n + -1
az:
	cw = cs + A
	cx = *(*int32)(unsafe.Add(a, uint32(cw+-8)))
	if cx <= cu {
		aX = A
		goto n
	}
	cy = aV + A
	cz = 2147483647
	if uint32(cy) < uint32(cz) {
		goto aA
	}
	cA = cz
aB:
	cB = aU + cA
	ft = *(*int32)(unsafe.Add(a, uint32(cw+-4)))
	*(*int32)(unsafe.Add(a, uint32(cB)+4)) = ft
	*(*int32)(unsafe.Add(a, uint32(cB))) = cx
	cC = A + -8
	cD = cv + -1
	if b <= cD {
		A = cC
		cv = cD
		goto az
	}
	aX = cC
n:
	cE = aX + aV
	cF = 2147483647
	if uint32(cE) < uint32(cF) {
		goto aC
	}
	cG = cF
aD:
	cH = aU + cG
	*(*int32)(unsafe.Add(a, uint32(cH)+4)) = fs
	*(*int32)(unsafe.Add(a, uint32(cH))) = cu
	cI = n + 1
	if cI < n {
		goto aE
	}
	aY = cI
aF:
	if aY < cr {
		n = aY
		goto ay
	}
ax:
	if aT < 1 {
		a1 = b
		goto aG
	}
	fu = 0
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	f3 = *(*float64)(unsafe.Add(a, _consts[106]))
	aa = base.I32_trunc_sat_f64_u(f3)
	cJ = Z + aa
	ab = Z + (aa + b<<3)
	o = b
	cK = b
aH:
	aZ = o << 3
	a0 = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	cL = *(*int32)(unsafe.Add(a, uint32(ab)))
	if o <= b {
		goto o
	}
	cM = *(*int32)(unsafe.Add(a, uint32(cJ+aZ+-4)))
	if cM+1 < cL {
		goto o
	}
	if a0 <= cM {
		ac = o
		goto p
	}
	cN = aZ + -8
	fv = *(*int32)(unsafe.Add(a, uint32(cJ+cN)))
	cO = cN + aa
	cP = 2147483647
	if uint32(cO) < uint32(cP) {
		goto aI
	}
	cQ = cP
aJ:
	cR = Z + cQ
	*(*int32)(unsafe.Add(a, uint32(cR)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(cR))) = fv
	ac = o
p:
	cW = cK + 1
	if cW < cr {
		ab = ab + 8
		o = ac
		cK = cW
		goto aH
	}
	a1 = ac
aG:
	*(*int32)(unsafe.Add(a, _consts[105])) = a1
	ad = a1 - b
	cX = *(*int32)(unsafe.Add(a, _consts[105]))
	if O < 1 {
		dt = cX
		goto aK
	}
	ae = 0
aL:
	if ad < 1 {
		goto aM
	}
	af = d + az + ae<<4
	fw = *(*int32)(unsafe.Add(a, uint32(af)+4))
	p = *(*int32)(unsafe.Add(a, uint32(af)+8))
	B = *(*int32)(unsafe.Add(a, uint32(af)))
	a2 = (fw+-1)*p + B
	cY = *(*int32)(unsafe.Add(a, uint32(af)+12))
	f4 = *(*float64)(unsafe.Add(a, _consts[106]))
	av = base.F64_convert_i32_s(p)
	I = f4
	ag = b
aN:
	cZ = d + base.I32_trunc_sat_f64_u(I) + ag<<3
	fx = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	a3 = fx - cY
	if a3 < B {
		aw = I
		goto f
	}
	fy = *(*int32)(unsafe.Add(a, uint32(cZ)))
	a4 = fy - cY
	if a2 < a4 {
		aw = I
		goto f
	}
	if B < a4 {
		goto aO
	}
	a5 = B
aP:
	a6 = a5 - B
	if p < 1 {
		goto q
	}
	if a6 < 1 {
		goto q
	}
	fz = base.I32_rem_u_s(a6, p)
	i = base.F64_convert_i32_u(fz)
aQ:
	if a3 < a2 {
		goto aR
	}
	ba = a2
aS:
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto r
	}
	bb = base.I32_trunc_sat_f64_s(i)
	eb = I
aT:
	if bb != 0 {
		goto aU
	}
	de = 0
aV:
	df = de + a5
	if ba < df {
		aw = eb
		goto f
	}
	am = df
aW:
	fA = 0
	fB = *(*int32)(unsafe.Add(a, _consts[105]))
	dg = (fB + 1) << 3
	bc = *(*int32)(unsafe.Add(a, _consts[107]))
	if dg <= bc {
		goto aX
	}
	if bc != 0 {
		goto aY
	}
	K = float64(4096)
aZ:
	if base.F64_gt(K, float64(-2.147483649e+09)) == 0 {
		goto s
	}
	if base.F64_lt(K, float64(2.147483648e+09)) == 0 {
		goto s
	}
	dh = base.I32_trunc_sat_f64_s(K)
a0:
	g = dh
a1:
	if g < dg {
		g = g << 1
		goto a1
	}
	if uint32(g) < 8193 {
		goto a2
	}
	fD = Fn3716(m, g, 0)
	a = m.M
	C = fD
g:
	dj = 2147483647
	if uint32(C) < uint32(dj) {
		goto a3
	}
	be = dj
a4:
	ec = *(*float64)(unsafe.Add(a, _consts[106]))
	if base.F64_eq(ec, float64(0)) != 0 {
		goto t
	}
	fL = 0
	fM = *(*int32)(unsafe.Add(a, _consts[105]))
	dk = fM << 3
	if dk == fL {
		goto t
	}
	dl = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, dl+be, dl+base.I32_trunc_sat_f64_u(ec), dk)
t:
	*(*int64)(unsafe.Add(a, _consts[108])) = 195
	fN = 0
	*(*float64)(unsafe.Add(a, _consts[106])) = base.F64_convert_i32_u(be)
	*(*int32)(unsafe.Add(a, _consts[107])) = g
aX:
	eK = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = eK
	*(*int64)(unsafe.Add(a, uint32(c))) = eK
	fO = 0
	fP = *(*int32)(unsafe.Add(a, _consts[105]))
	ed = *(*float64)(unsafe.Add(a, _consts[106]))
	dm = fP<<3 + base.I32_trunc_sat_f64_u(ed)
	dn = 2147483647
	if uint32(dm) < uint32(dn) {
		goto a5
	}
	do = dn
a6:
	dp = d + do
	*(*int32)(unsafe.Add(a, uint32(dp)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(dp))) = am
	fQ = 0
	fR = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, _consts[105])) = fR + 1
	dq = am + p
	if dq <= ba {
		am = dq
		goto aW
	}
	aw = ed
f:
	dr = ag + 1
	if dr < ag {
		goto a7
	}
	bf = dr
a8:
	if bf < ad+b {
		I = aw
		ag = bf
		goto aN
	}
aM:
	ds = ae + 1
	if ds < ae {
		goto a9
	}
	bg = ds
ba:
	if bg < O {
		ae = bg
		goto aL
	}
	fS = *(*int32)(unsafe.Add(a, _consts[105]))
	dt = fS
aK:
	du = dt - cX
	ao = du + ad
	dv = ao << 3
	if dv == 0 {
		goto bb
	}
	f6 = *(*float64)(unsafe.Add(a, _consts[106]))
	dw = d + base.I32_trunc_sat_f64_u(f6)
	base.MemoryCopy(m, dw+ci, dw+b<<3, dv)
bb:
	*(*int32)(unsafe.Add(a, _consts[105])) = ad + l0 + du
	dx = ao + l0
	if ao < 2 {
		goto bc
	}
	fT = 0
	bh = *(*int32)(unsafe.Add(a, _consts[1]))
	f7 = *(*float64)(unsafe.Add(a, _consts[106]))
	bi = base.I32_trunc_sat_f64_u(f7)
	dy = bh + bi
	r = l0 + 1
bd:
	bj = r << 3
	dz = dy + bj
	fU = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	if r <= l0 {
		bk = bj
		goto u
	}
	D = bj
	dB = r + -1
be:
	dC = dy + D
	dD = *(*int32)(unsafe.Add(a, uint32(dC+-8)))
	if dD <= dA {
		bk = D
		goto u
	}
	dE = bi + D
	dF = 2147483647
	if uint32(dE) < uint32(dF) {
		goto bf
	}
	dG = dF
bg:
	dH = bh + dG
	fV = *(*int32)(unsafe.Add(a, uint32(dC+-4)))
	*(*int32)(unsafe.Add(a, uint32(dH)+4)) = fV
	*(*int32)(unsafe.Add(a, uint32(dH))) = dD
	dI = D + -8
	dJ = dB + -1
	if l0 <= dJ {
		D = dI
		dB = dJ
		goto be
	}
	bk = dI
u:
	dK = bk + bi
	dL = 2147483647
	if uint32(dK) < uint32(dL) {
		goto bh
	}
	dM = dL
bi:
	dN = bh + dM
	*(*int32)(unsafe.Add(a, uint32(dN)+4)) = fU
	*(*int32)(unsafe.Add(a, uint32(dN))) = dA
	dO = r + 1
	if dO < r {
		goto bj
	}
	bl = dO
bk:
	if bl < dx {
		r = bl
		goto bd
	}
bc:
	if ao < 1 {
		bo = l0
		goto bl
	}
	fW = 0
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	f8 = *(*float64)(unsafe.Add(a, _consts[106]))
	aq = base.I32_trunc_sat_f64_u(f8)
	dP = ap + aq
	ar = ap + (aq + l0<<3)
	s = l0
	dQ = l0
bm:
	bm = s << 3
	bn = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	dR = *(*int32)(unsafe.Add(a, uint32(ar)))
	if s <= l0 {
		goto v
	}
	dS = *(*int32)(unsafe.Add(a, uint32(dP+bm+-4)))
	if dS+1 < dR {
		goto v
	}
	if bn <= dS {
		as = s
		goto w
	}
	dT = bm + -8
	fX = *(*int32)(unsafe.Add(a, uint32(dP+dT)))
	dU = dT + aq
	dV = 2147483647
	if uint32(dU) < uint32(dV) {
		goto bn
	}
	dW = dV
bo:
	dX = ap + dW
	*(*int32)(unsafe.Add(a, uint32(dX)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(dX))) = fX
	as = s
w:
	d2 = dQ + 1
	if d2 < dx {
		ar = ar + 8
		s = as
		dQ = d2
		goto bm
	}
	bo = as
bl:
	*(*int32)(unsafe.Add(a, _consts[105])) = bo
	m.G0 = c + 16
	return bo - l0
H:
	bH = 34167160
	goto I
J:
	az = bI
	goto K
L:
	bK = 34169600
	goto M
R:
	aD = aC
	goto S
h:
	t = base.F64_convert_i32_s(aE)
	L = base.I64_reinterpret_f64(at)
	bp = L << 1
	if bp == 0 {
		goto x
	}
	if base.F64_ne(at, at) != 0 {
		goto x
	}
	v = base.I64_reinterpret_f64(t)
	bM = 2047
	S = base.I32_wrap_i64(int64(uint64(v)>>52)) & bM
	if S != bM {
		goto bp
	}
x:
	d3 = base.F64_mul(t, at)
	F = base.F64_div(d3, d3)
a:
	h = F
	goto T
bp:
	ee = v << 1
	if uint64(bp) < uint64(ee) {
		goto bq
	}
	if ee == bp {
		goto br
	}
	d4 = t
bs:
	F = d4
	goto a
bq:
	aF = base.I32_wrap_i64(int64(uint64(L)>>52)) & 2047
	if S != 0 {
		goto bt
	}
	bN = 0
	ef = v << 12
	if ef < 0 {
		T = bN
		goto bu
	}
	eg = ef
	bO = bN
bv:
	bP = bO + -1
	eh = eg << 1
	if -1 < eh {
		eg = eh
		bO = bP
		goto bv
	}
	T = bP
bu:
	ei = v << (uint(base.I64_extend_i32_u(1-T)) % 64)
	if aF != 0 {
		ek = ei
		bQ = T
		goto y
	}
	el = ei
	bR = T
bw:
	em = L << 12
	if 0 <= em {
		goto bx
	}
	aG = 0
by:
	bq = L << (uint(base.I64_extend_i32_u(1-aG)) % 64)
	br = el
	U = bR
	V = aG
bz:
	if U <= V {
		bu = br
		aH = U
		goto z
	}
	bs = br
	bU = U
bA:
	bt = bs - bq
	if bt <= -1 {
		ep = bs
		goto A
	}
	if bt != 0 {
		ep = bt
		goto A
	}
	F = base.F64_mul(t, float64(0))
	goto a
br:
	d4 = base.F64_mul(t, float64(0))
	goto bs
y:
	bq = L&4503599627370495 | 4503599627370496
	br = ek
	U = bQ
	V = aF
	goto bz
bt:
	ej = v&4503599627370495 | 4503599627370496
	if aF == 0 {
		el = ej
		bR = S
		goto bw
	}
	ek = ej
	bQ = S
	goto y
bx:
	en = em
	bS = 0
bB:
	bT = bS + -1
	eo = en << 1
	if -1 < eo {
		en = eo
		bS = bT
		goto bB
	}
	aG = bT
	goto by
z:
	bv = bu - bq
	if bv <= -1 {
		ax = bu
		goto B
	}
	if bv != 0 {
		ax = bv
		goto B
	}
	F = base.F64_mul(t, float64(0))
	goto a
bC:
	bu = eq
	aH = V
	goto z
A:
	eq = ep << 1
	bV = bU + -1
	if V < bV {
		bs = eq
		bU = bV
		goto bA
	}
	goto bC
B:
	if 4503599627370495 < uint64(ax) {
		bx = ax
		W = aH
		goto bD
	}
	bw = ax
	bW = aH
bE:
	bX = bW + -1
	er = bw << 1
	if uint64(bw) < 2251799813685248 {
		bw = er
		bW = bX
		goto bE
	}
	bx = er
	W = bX
bD:
	if W <= 0 {
		goto bF
	}
	es = bx + -4503599627370496 | base.I64_extend_i32_u(W)<<52
bG:
	F = base.F64_reinterpret_i64(es | v&int64(-9223372036854775807-1))
	goto a
bF:
	es = int64(uint64(bx) >> (uint(base.I64_extend_i32_u(1-W)) % 64))
	goto bG
U:
	aI = aB
	goto V
i:
	if base.F64_lt(h, float64(0)) != 0 {
		goto bH
	}
	bY = 2147483647
bI:
	if base.F64_ne(h, h) != 0 {
		goto bJ
	}
	bZ = bY
bK:
	f0 = *(*float64)(unsafe.Add(a, _consts[106]))
	aJ = bZ
	d5 = f0
	goto W
bH:
	bY = -2147483648
	goto bI
bJ:
	bZ = 0
	goto bK
X:
	b0 = j - aJ
	goto Y
j:
	eS = Fn3703(m, G)
	a = m.M
	b3 = eS
	goto ad
ab:
	G = base.F64_convert_i32_s(aL)
	goto ac
af:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+7)>>3))+uint32(_consts[109]))))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(b4<<1)+uint32(_consts[5]))))
	aM = b4 * 12
	k = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[6])))
	eU = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[7])))
	if uint32(eU) <= uint32(k) {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[6]))) = k + X
	eV = 0
	eW = *(*int32)(unsafe.Add(a, _consts[8]))
	eX = 254
	*(*uint8)(unsafe.Add(a, uint32(eW+int32(uint32(k)>>4)))) = uint8(eX)
	if X == eV {
		y = k
		goto d
	}
	eY = 0
	eZ = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, eZ+k, eY, X)
	y = k
	goto d
bL:
	e0 = Fn3716(m, X, 0)
	a = m.M
	y = e0
	goto d
ag:
	aN = y
	goto ah
ai:
	ca = b8
	goto aj
ak:
	aO = 2147483647
	goto al
am:
	aP = 2147483647
	goto an
l:
	fb = Fn3703(m, H)
	a = m.M
	ck = fb
	goto ar
ap:
	H = base.F64_convert_i32_s(aQ)
	goto aq
at:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+7)>>3))+uint32(_consts[109]))))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(cl<<1)+uint32(_consts[5]))))
	aR = cl * 12
	l = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[6])))
	fd = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[7])))
	if uint32(fd) <= uint32(l) {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[6]))) = l + Y
	fe = 0
	ff = *(*int32)(unsafe.Add(a, _consts[8]))
	fg = 254
	*(*uint8)(unsafe.Add(a, uint32(ff+int32(uint32(l)>>4)))) = uint8(fg)
	if Y == fe {
		z = l
		goto e
	}
	fh = 0
	fi = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, fi+l, fh, Y)
	z = l
	goto e
bM:
	fj = Fn3716(m, Y, 0)
	a = m.M
	z = fj
	goto e
au:
	aS = z
	goto av
aA:
	cA = cy
	goto aB
aC:
	cG = cE
	goto aD
aE:
	aY = 2147483647
	goto aF
o:
	cS = aZ + aa
	cT = 2147483647
	if uint32(cS) < uint32(cT) {
		goto bN
	}
	cU = cT
bO:
	cV = Z + cU
	*(*int32)(unsafe.Add(a, uint32(cV)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(cV))) = cL
	ac = o + 1
	goto p
aI:
	cQ = cO
	goto aJ
bN:
	cU = cS
	goto bO
aO:
	a5 = a4
	goto aP
q:
	u = base.F64_convert_i32_s(a6)
	N = base.I64_reinterpret_f64(av)
	by = N << 1
	if by == 0 {
		goto C
	}
	if base.F64_ne(av, av) != 0 {
		goto C
	}
	w = base.I64_reinterpret_f64(u)
	c0 = 2047
	ah = base.I32_wrap_i64(int64(uint64(w)>>52)) & c0
	if ah != c0 {
		goto bP
	}
C:
	d9 = base.F64_mul(u, av)
	J = base.F64_div(d9, d9)
b:
	i = J
	goto aQ
bP:
	ev = w << 1
	if uint64(by) < uint64(ev) {
		goto bQ
	}
	if ev == by {
		goto bR
	}
	ea = u
bS:
	J = ea
	goto b
bQ:
	a7 = base.I32_wrap_i64(int64(uint64(N)>>52)) & 2047
	if ah != 0 {
		goto bT
	}
	c1 = 0
	ew = w << 12
	if ew < 0 {
		ai = c1
		goto bU
	}
	ex = ew
	c2 = c1
bV:
	c3 = c2 + -1
	ey = ex << 1
	if -1 < ey {
		ex = ey
		c2 = c3
		goto bV
	}
	ai = c3
bU:
	ez = w << (uint(base.I64_extend_i32_u(1-ai)) % 64)
	if a7 != 0 {
		eB = ez
		c4 = ai
		goto D
	}
	eC = ez
	c5 = ai
bW:
	eD = N << 12
	if 0 <= eD {
		goto bX
	}
	a8 = 0
bY:
	bz = N << (uint(base.I64_extend_i32_u(1-a8)) % 64)
	bA = eC
	aj = c5
	ak = a8
bZ:
	if aj <= ak {
		bD = bA
		a9 = aj
		goto E
	}
	bB = bA
	c8 = aj
b0:
	bC = bB - bz
	if bC <= -1 {
		eG = bB
		goto F
	}
	if bC != 0 {
		eG = bC
		goto F
	}
	J = base.F64_mul(u, float64(0))
	goto b
bR:
	ea = base.F64_mul(u, float64(0))
	goto bS
D:
	bz = N&4503599627370495 | 4503599627370496
	bA = eB
	aj = c4
	ak = a7
	goto bZ
bT:
	eA = w&4503599627370495 | 4503599627370496
	if a7 == 0 {
		eC = eA
		c5 = ah
		goto bW
	}
	eB = eA
	c4 = ah
	goto D
bX:
	eE = eD
	c6 = 0
b1:
	c7 = c6 + -1
	eF = eE << 1
	if -1 < eF {
		eE = eF
		c6 = c7
		goto b1
	}
	a8 = c7
	goto bY
E:
	bE = bD - bz
	if bE <= -1 {
		ay = bD
		goto G
	}
	if bE != 0 {
		ay = bE
		goto G
	}
	J = base.F64_mul(u, float64(0))
	goto b
b2:
	bD = eH
	a9 = ak
	goto E
F:
	eH = eG << 1
	c9 = c8 + -1
	if ak < c9 {
		bB = eH
		c8 = c9
		goto b0
	}
	goto b2
G:
	if 4503599627370495 < uint64(ay) {
		bG = ay
		al = a9
		goto b3
	}
	bF = ay
	da = a9
b4:
	db = da + -1
	eI = bF << 1
	if uint64(bF) < 2251799813685248 {
		bF = eI
		da = db
		goto b4
	}
	bG = eI
	al = db
b3:
	if al <= 0 {
		goto b5
	}
	eJ = bG + -4503599627370496 | base.I64_extend_i32_u(al)<<52
b6:
	J = base.F64_reinterpret_i64(eJ | w&int64(-9223372036854775807-1))
	goto b
b5:
	eJ = int64(uint64(bG) >> (uint(base.I64_extend_i32_u(1-al)) % 64))
	goto b6
aR:
	ba = a3
	goto aS
r:
	if base.F64_lt(i, float64(0)) != 0 {
		goto b7
	}
	dc = 2147483647
b8:
	if base.F64_ne(i, i) != 0 {
		goto b9
	}
	dd = dc
ca:
	f5 = *(*float64)(unsafe.Add(a, _consts[106]))
	bb = dd
	eb = f5
	goto aT
b7:
	dc = -2147483648
	goto b8
b9:
	dd = 0
	goto ca
aU:
	de = p - bb
	goto aV
s:
	fC = Fn3703(m, K)
	a = m.M
	dh = fC
	goto a0
aY:
	K = base.F64_convert_i32_s(bc)
	goto aZ
a2:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+7)>>3))+uint32(_consts[109]))))
	an = int32(*(*uint16)(unsafe.Add(a, uint32(di<<1)+uint32(_consts[5]))))
	bd = di * 12
	q = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[6])))
	fE = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[7])))
	if uint32(fE) <= uint32(q) {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[6]))) = q + an
	fF = 0
	fG = *(*int32)(unsafe.Add(a, _consts[8]))
	fH = 254
	*(*uint8)(unsafe.Add(a, uint32(fG+int32(uint32(q)>>4)))) = uint8(fH)
	if an == fF {
		C = q
		goto g
	}
	fI = 0
	fJ = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, fJ+q, fI, an)
	C = q
	goto g
cb:
	fK = Fn3716(m, an, 0)
	a = m.M
	C = fK
	goto g
a3:
	be = C
	goto a4
a5:
	do = dm
	goto a6
a7:
	bf = 2147483647
	goto a8
a9:
	bg = 2147483647
	goto ba
bf:
	dG = dE
	goto bg
bh:
	dM = dK
	goto bi
bj:
	bl = 2147483647
	goto bk
v:
	dY = bm + aq
	dZ = 2147483647
	if uint32(dY) < uint32(dZ) {
		goto cc
	}
	d0 = dZ
cd:
	d1 = ap + d0
	*(*int32)(unsafe.Add(a, uint32(d1)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(d1))) = dR
	as = s + 1
	goto w
bn:
	dW = dU
	goto bo
cc:
	d0 = dY
	goto cd
}
func Fn1745(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var al, am, b, c, z, e, an, r, A, B, o, C, D, E, F, ao int32
	var ap, s, G, p, H, d, t, I, j, J, K, L, N, aq, O, ar int32
	var P, k, Q, R, S, T, as, U, at, u, V, W, X, Y, au, av int32
	var Z, v, aa, w, ab, ac, x, ad, aw, ax, ay int32
	var q, az, f, aA, aB, aC, aD, aE, ae, af, aF, y, aG, aH, aI, l float64
	var ag, aJ, ah, g, h float64
	var ai, aj, ak, n, aK, aL, i int64
	_ = al
	al = 0
	am = m.G0
	b = am - 32
	m.G0 = b
	q = float64(1)
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	z = c + l1*24
	az = *(*float64)(unsafe.Add(a, _consts[110]))
	e = z + base.I32_trunc_sat_f64_u(az)
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch an + -1 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	default:
		h = q
		i = 2
	case 4:
		goto k
	case 5, 8:
		goto l
	case 7:
		goto m
	case 9:
		goto n
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*float64)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = b + 32
	return
a:
	h = g
	i = 2
	goto b
d:
	g = float64(0)
	goto a
n:
	aw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn1745(m, b+16, aw)
	a = m.M
	l = *(*float64)(unsafe.Add(a, uint32(b)+16))
	n = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = l
	if 1 < uint64(n+-1) {
		goto o
	}
	ag = float64(0)
	if base.F64_gt(l, ag)|base.F64_lt(l, ag) != 1 {
		goto c
	}
	h = l
	i = n
	goto b
l:
	ac = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ac == -1 {
		g = q
		goto a
	}
	x = ac
p:
	Fn1745(m, b+16, x)
	a = m.M
	aH = *(*float64)(unsafe.Add(a, uint32(b)+16))
	if base.F64_eq(aH, float64(0)) != 0 {
		goto d
	}
	aI = *(*float64)(unsafe.Add(a, _consts[110]))
	ad = *(*int32)(unsafe.Add(a, uint32(c+x*24+base.I32_trunc_sat_f64_u(aI))+16))
	if ad != -1 {
		x = ad
		goto p
	}
	g = q
	goto a
m:
	aa = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aa == -1 {
		goto d
	}
	w = aa
	af = float64(0)
q:
	Fn1745(m, b+16, w)
	a = m.M
	aF = *(*float64)(unsafe.Add(a, uint32(b)+16))
	if base.F64_ne(aF, float64(0)) != 0 {
		goto r
	}
	y = af
s:
	aG = *(*float64)(unsafe.Add(a, _consts[110]))
	ab = *(*int32)(unsafe.Add(a, uint32(c+w*24+base.I32_trunc_sat_f64_u(aG))+16))
	if ab != -1 {
		w = ab
		af = y
		goto q
	}
	g = y
	goto a
k:
	ak = 2
	*(*int64)(unsafe.Add(a, _consts[111])) = ak
	*(*int64)(unsafe.Add(a, _consts[112])) = 4607182418800017408
	h = q
	i = ak
	goto b
j:
	aj = 2
	*(*int64)(unsafe.Add(a, _consts[111])) = aj
	*(*int64)(unsafe.Add(a, _consts[112])) = 4607182418800017408
	h = float64(0)
	i = aj
	goto b
i:
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if s < 1 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+4))
	p = G
t:
	aB = *(*float64)(unsafe.Add(a, _consts[106]))
	H = c + base.I32_trunc_sat_f64_u(aB) + p<<3
	d = *(*int32)(unsafe.Add(a, uint32(H)))
	if d < 256 {
		goto u
	}
	*(*int64)(unsafe.Add(a, _consts[113])) = 2
	*(*int64)(unsafe.Add(a, _consts[114])) = 4607182418800017408
e:
	if s != 0 {
		goto v
	}
	ae = float64(1)
w:
	g = ae
	goto a
h:
	r = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if r < 65536 {
		goto x
	}
	f = base.F64_convert_i32_u(int32(uint32(r+-65536)>>10) + 55296)
y:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto f
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto f
	}
	o = base.I32_trunc_sat_f64_s(f)
z:
	if o < 256 {
		goto A
	}
	ai = 2
	*(*int64)(unsafe.Add(a, _consts[113])) = ai
	*(*int64)(unsafe.Add(a, _consts[114])) = 4607182418800017408
	h = float64(0)
	i = ai
	goto b
x:
	f = base.F64_convert_i32_s(r)
	goto y
f:
	if base.F64_lt(f, float64(0)) != 0 {
		goto B
	}
	A = 2147483647
C:
	if base.F64_ne(f, f) != 0 {
		goto D
	}
	B = A
E:
	o = B
	goto z
B:
	A = -2147483648
	goto C
D:
	B = 0
	goto E
A:
	aA = *(*float64)(unsafe.Add(a, _consts[115]))
	C = o>>3 + base.I32_trunc_sat_f64_u(aA)
	D = 2147483647
	if uint32(C) < uint32(D) {
		goto F
	}
	E = D
G:
	F = c + E
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ap = int32(int64(ao) | int64(int32(1)<<(uint(o&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(ap)
	g = float64(0)
	goto a
F:
	E = C
	goto G
u:
	t = *(*int32)(unsafe.Add(a, uint32(H)+4))
	I = 255
	if t < I {
		goto H
	}
	j = I
I:
	if t < 256 {
		goto J
	}
	*(*int64)(unsafe.Add(a, _consts[113])) = 2
	*(*int64)(unsafe.Add(a, _consts[114])) = 4607182418800017408
J:
	if j < d {
		goto g
	}
	if (j+d)&1 != 0 {
		P = d
		goto K
	}
	aC = *(*float64)(unsafe.Add(a, _consts[115]))
	J = d>>3 + base.I32_trunc_sat_f64_u(aC)
	K = 2147483647
	if uint32(J) < uint32(K) {
		goto L
	}
	L = K
M:
	N = c + L
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	O = 1
	ar = int32(int64(aq) | int64(O<<(uint(d&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(ar)
	P = d + O
K:
	if j == d {
		goto g
	}
	k = P
N:
	aD = *(*float64)(unsafe.Add(a, _consts[115]))
	Q = k>>3 + base.I32_trunc_sat_f64_u(aD)
	R = 2147483647
	if uint32(Q) < uint32(R) {
		goto O
	}
	S = R
P:
	T = c + S
	as = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	U = 1
	at = int32(int64(as) | int64(U<<(uint(k&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(at)
	u = k + U
	aE = *(*float64)(unsafe.Add(a, _consts[115]))
	V = u>>3 + base.I32_trunc_sat_f64_u(aE)
	W = 2147483647
	if uint32(V) < uint32(W) {
		goto Q
	}
	X = W
R:
	Y = c + X
	au = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	av = int32(int64(au) | int64(int32(1)<<(uint(u&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(av)
	if u < j {
		k = k + 2
		goto N
	}
g:
	Z = p + 1
	if Z < p {
		goto S
	}
	v = Z
T:
	if v < s+G {
		p = v
		goto t
	}
	goto e
H:
	j = t
	goto I
L:
	L = J
	goto M
O:
	S = Q
	goto P
Q:
	X = V
	goto R
S:
	v = 2147483647
	goto T
v:
	ae = float64(0)
	goto w
r:
	y = float64(1)
	goto s
c:
	aJ = *(*float64)(unsafe.Add(a, _consts[110]))
	ay = *(*int32)(unsafe.Add(a, uint32(z+base.I32_trunc_sat_f64_u(aJ))+4))
	if ay != 0 {
		goto U
	}
	ah = float64(1)
V:
	g = ah
	goto a
o:
	if n == 0 {
		goto c
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = aL
	ax = Fn3700(m, b)
	a = m.M
	if ax != 0 {
		h = l
		i = n
		goto b
	}
	goto c
U:
	ah = float64(0)
	goto V
}
func Fn1754(m *base.Module) int32 {
	a := m.M
	var bN, bO, b, j, an, bP, bQ, bR, bS, bT, bU, ao, ap, q, bV, c int32
	var bW, aq, r, D, bX, ar, bY, bZ, as, d, b0, b1, E, at, b2, F int32
	var au, b3, b4, av, s, b5, b6, aw, b7, ax, b8, ay, R, b9, az, e int32
	var ca, aA, G, S, k, cb, cc, cd, ce, cf, cg, ch, t, aB, T, ci int32
	var cj, aC, aD, ck, cl, H, aE, cm, I, aF, cn, co, aG, J, cp, cq int32
	var aH, U, cr, aI, cs, ct, aJ, V, cu, aK, f, cv, aL, K, W, l int32
	var cw, cx, cy, cz, cA, cB, cC, u, aM, X, cD, cE, aN, aO, cF, cG int32
	var cH, aP, aQ, aR, aS, cI, aT, aU, aV, Y, cJ, aW, g, cK, aX, L int32
	var Z, n, cL, cM, cN, cO, cP, cQ, cR, v, aY, aa, cS, cT, aZ, a0 int32
	var cU, a1, cV, cW, a2, ab, cX, a3, h, cY, a4, N, ac, o, cZ, c0 int32
	var c1, c2, c3, c4, c5, w, a5, ad, c6, c7, a6, a7, c8, a8, c9, da int32
	var a9, ae, db, ba, i, dc, bb, O, af, p, dd, de, df, dg, dh, di int32
	var dj, x, bc, ag, dk, dl, bd, be, dm, dn, do, P, bf, dp, Q, dq int32
	var dr, bg, bh, ah, bi, bj, bk, ai, aj, bl, ds, dt, du, dv, dw, bm int32
	var bn, bo, dx, dy, dz, bp, ak, al, dA, dB, bq, br, bs, bt, dC, dD int32
	var dE, am, dF, bu, dG int32
	var dH, dI, dJ, dK, dL, dM, dN, y, bv, dO, dP, z, bw, dQ, A, bx float64
	var B, by, C, bz, dR, dS, dT, dU, dV float64
	var bA, bB, bC, bD, bE, dW, dX, bF, bG, bH, bI, bJ, bK, bL, bM int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bN, bP, bS, bV, bX, b1, b2, b7, ck, cl, cm, cs, cF, cG, cI, cU
	_, _, _, _, _, _, _ = cV, c8, c9, dm, dA, dC, dE
	bN = 0
	bO = m.G0
	b = bO - 176
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 0
	j = *(*int32)(unsafe.Add(a, _consts[116]))
	an = *(*int32)(unsafe.Add(a, _consts[117]))
	if an <= j {
		q = j
		goto j
	}
	dH = *(*float64)(unsafe.Add(a, _consts[118]))
	if base.F64_eq(dH, float64(0)) != 0 {
		goto w
	}
	bP = 0
	bQ = *(*int32)(unsafe.Add(a, _consts[1]))
	dI = *(*float64)(unsafe.Add(a, _consts[119]))
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(bQ+base.I32_trunc_sat_f64_u(dI)+j<<1)+4)))
	ao = bR
x:
	if ao != 94 {
		q = j
		goto j
	}
	ap = j + 1
	*(*int32)(unsafe.Add(a, _consts[116])) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 4607182418800017408
	q = ap
j:
	if an <= q {
		bu = q
		goto y
	}
	bV = 0
	c = *(*int32)(unsafe.Add(a, _consts[105]))
	bW = *(*int32)(unsafe.Add(a, _consts[120]))
	aq = bW & 16
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	D = q
z:
	bX = 0
	dK = *(*float64)(unsafe.Add(a, _consts[119]))
	ar = r + base.I32_trunc_sat_f64_u(dK)
	dL = *(*float64)(unsafe.Add(a, _consts[118]))
	if base.F64_eq(dL, float64(0)) != 0 {
		goto A
	}
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(ar+D<<1)+4)))
	as = bY
B:
	if as == 93 {
		goto C
	}
	d = Fn1755(m)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if d != -2 {
		goto D
	}
	b1 = 0
	E = *(*int32)(unsafe.Add(a, _consts[116]))
	at = *(*int32)(unsafe.Add(a, _consts[117]))
	if at <= E {
		goto b
	}
	b2 = 0
	dM = *(*float64)(unsafe.Add(a, _consts[119]))
	F = r + base.I32_trunc_sat_f64_u(dM)
	dN = *(*float64)(unsafe.Add(a, _consts[118]))
	au = base.F64_eq(dN, float64(0))
	if au != 0 {
		goto E
	}
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(F+E<<1)+4)))
	av = b3
F:
	if av != 45 {
		goto b
	}
	s = E + 1
	if at <= s {
		goto b
	}
	if au != 0 {
		goto G
	}
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(F+s<<1)+4)))
	aw = b5
H:
	if aw == 93 {
		goto b
	}
	if aq != 0 {
		goto I
	}
	b7 = 0
	*(*int32)(unsafe.Add(a, _consts[116])) = s
	ax = b + 160
	b8 = *(*int32)(unsafe.Add(a, _consts[105]))
	ay = (b8 + 1) << 3
	R = *(*int32)(unsafe.Add(a, _consts[107]))
	if ay <= R {
		goto J
	}
	if R != 0 {
		goto K
	}
	y = float64(4096)
L:
	if base.F64_gt(y, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(y, float64(2.147483648e+09)) == 0 {
		goto k
	}
	az = base.I32_trunc_sat_f64_s(y)
M:
	e = az
N:
	if e < ay {
		e = e << 1
		goto N
	}
	if uint32(e) < 8193 {
		goto O
	}
	ca = Fn3716(m, e, 0)
	a = m.M
	t = ca
d:
	aB = 2147483647
	if uint32(t) < uint32(aB) {
		goto P
	}
	T = aB
Q:
	bv = *(*float64)(unsafe.Add(a, _consts[106]))
	if base.F64_eq(bv, float64(0)) != 0 {
		goto l
	}
	ci = 0
	cj = *(*int32)(unsafe.Add(a, _consts[105]))
	aC = cj << 3
	if aC == ci {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, aD+T, aD+base.I32_trunc_sat_f64_u(bv), aC)
l:
	*(*int64)(unsafe.Add(a, _consts[108])) = 195
	ck = 0
	*(*float64)(unsafe.Add(a, _consts[106])) = base.F64_convert_i32_u(T)
	*(*int32)(unsafe.Add(a, _consts[107])) = e
J:
	bA = 0
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = bA
	*(*int64)(unsafe.Add(a, uint32(ax))) = bA
R:
	bp = 45
	ak = bp
	al = bp
m:
	dA = 0
	dB = *(*int32)(unsafe.Add(a, _consts[105]))
	dV = *(*float64)(unsafe.Add(a, _consts[106]))
	bq = dB<<3 + base.I32_trunc_sat_f64_u(dV)
	br = 2147483647
	if uint32(bq) < uint32(br) {
		goto S
	}
	bs = br
T:
	bt = r + bs
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(bt))) = ak
	dC = 0
	dD = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, _consts[105])) = dD + 1
b:
	dE = 0
	am = *(*int32)(unsafe.Add(a, _consts[116]))
	dF = *(*int32)(unsafe.Add(a, _consts[117]))
	if am < dF {
		D = am
		goto z
	}
	bu = am
y:
	bL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bL
	bM = 4676464845489438720
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bL
	Fn1728(m, bu, b+16)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bS = 0
	bT = *(*int32)(unsafe.Add(a, _consts[1]))
	dJ = *(*float64)(unsafe.Add(a, _consts[119]))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bT+base.I32_trunc_sat_f64_u(dJ)+j)+4)))
	ao = bU
	goto x
A:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(ar+D)+4)))
	as = bZ
	goto B
U:
	bJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bJ
	bK = 4676481338163855360
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bJ
	Fn1728(m, d, b+64)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	bH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bH
	bI = 4676475840605716480
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bH
	Fn1728(m, d, b+48)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	bF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bF
	bG = 4676475840605716480
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bF
	Fn1728(m, s, b+32)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	dn = 0
	*(*int32)(unsafe.Add(a, _consts[116])) = D + 1
	dW = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dX
	do = *(*int32)(unsafe.Add(a, _consts[105]))
	P = Fn1733(m, c, do-c)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, _consts[120]))
	if bf&2 == dn {
		Q = P
		goto n
	}
	if P < 1 {
		Q = P
		goto n
	}
	dp = Fn1732(m, c, P, base.B2i32(bf&144 == 0))
	a = m.M
	Q = dp
n:
	dR = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(dR, float64(0)) != 0 {
		goto W
	}
	dq = *(*int32)(unsafe.Add(a, _consts[1]))
	ai = Q
	aj = dq
X:
	if ai != 1 {
		goto e
	}
	dT = *(*float64)(unsafe.Add(a, _consts[106]))
	bl = aj + base.I32_trunc_sat_f64_u(dT) + c<<3
	ds = *(*int32)(unsafe.Add(a, uint32(bl)))
	if ds != 0 {
		goto e
	}
	dt = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	if dt < 1114111 {
		goto e
	}
	du = 0
	*(*int32)(unsafe.Add(a, _consts[105])) = c
	dv = Fn1617(m, 3, du)
	a = m.M
	bo = dv
Y:
	m.G0 = b + 176
	return bo
D:
	if d < 0 {
		goto b
	}
	cl = 0
	H = *(*int32)(unsafe.Add(a, _consts[116]))
	aE = *(*int32)(unsafe.Add(a, _consts[117]))
	if aE <= H {
		goto c
	}
	cm = 0
	dO = *(*float64)(unsafe.Add(a, _consts[119]))
	I = r + base.I32_trunc_sat_f64_u(dO)
	dP = *(*float64)(unsafe.Add(a, _consts[118]))
	aF = base.F64_eq(dP, float64(0))
	if aF != 0 {
		goto Z
	}
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(I+H<<1)+4)))
	aG = cn
aa:
	if aG != 45 {
		goto c
	}
	J = H + 1
	if aE <= J {
		goto c
	}
	if aF != 0 {
		goto ab
	}
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(I+J<<1)+4)))
	aH = cp
ac:
	if aH == 93 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[116])) = J
	U = Fn1755(m)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if U != -2 {
		goto ad
	}
	if aq != 0 {
		goto V
	}
	aI = b + 160
	cs = 0
	ct = *(*int32)(unsafe.Add(a, _consts[105]))
	aJ = (ct + 1) << 3
	V = *(*int32)(unsafe.Add(a, _consts[107]))
	if aJ <= V {
		goto ae
	}
	if V != 0 {
		goto af
	}
	z = float64(4096)
ag:
	if base.F64_gt(z, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(z, float64(2.147483648e+09)) == 0 {
		goto o
	}
	aK = base.I32_trunc_sat_f64_s(z)
ah:
	f = aK
ai:
	if f < aJ {
		f = f << 1
		goto ai
	}
	if uint32(f) < 8193 {
		goto aj
	}
	cv = Fn3716(m, f, 0)
	a = m.M
	u = cv
f:
	aM = 2147483647
	if uint32(u) < uint32(aM) {
		goto ak
	}
	X = aM
al:
	bw = *(*float64)(unsafe.Add(a, _consts[106]))
	if base.F64_eq(bw, float64(0)) != 0 {
		goto p
	}
	cD = 0
	cE = *(*int32)(unsafe.Add(a, _consts[105]))
	aN = cE << 3
	if aN == cD {
		goto p
	}
	aO = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, aO+X, aO+base.I32_trunc_sat_f64_u(bw), aN)
p:
	*(*int64)(unsafe.Add(a, _consts[108])) = 195
	cF = 0
	*(*float64)(unsafe.Add(a, _consts[106])) = base.F64_convert_i32_u(X)
	*(*int32)(unsafe.Add(a, _consts[107])) = f
ae:
	bB = 0
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = bB
	*(*int64)(unsafe.Add(a, uint32(aI))) = bB
	cG = 0
	cH = *(*int32)(unsafe.Add(a, _consts[105]))
	dQ = *(*float64)(unsafe.Add(a, _consts[106]))
	aP = cH<<3 + base.I32_trunc_sat_f64_u(dQ)
	aQ = 2147483647
	if uint32(aP) < uint32(aQ) {
		goto am
	}
	aR = aQ
an:
	aS = r + aR
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(aS))) = d
	cI = 0
	aT = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, _consts[105])) = aT + 1
	aU = b + 160
	aV = (aT + 2) << 3
	Y = *(*int32)(unsafe.Add(a, _consts[107]))
	if aV <= Y {
		goto ao
	}
	if Y != 0 {
		goto ap
	}
	A = float64(4096)
aq:
	if base.F64_gt(A, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(A, float64(2.147483648e+09)) == 0 {
		goto q
	}
	aW = base.I32_trunc_sat_f64_s(A)
ar:
	g = aW
as:
	if g < aV {
		g = g << 1
		goto as
	}
	if uint32(g) < 8193 {
		goto at
	}
	cK = Fn3716(m, g, 0)
	a = m.M
	v = cK
g:
	aY = 2147483647
	if uint32(v) < uint32(aY) {
		goto au
	}
	aa = aY
av:
	bx = *(*float64)(unsafe.Add(a, _consts[106]))
	if base.F64_eq(bx, float64(0)) != 0 {
		goto r
	}
	cS = 0
	cT = *(*int32)(unsafe.Add(a, _consts[105]))
	aZ = cT << 3
	if aZ == cS {
		goto r
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, a0+aa, a0+base.I32_trunc_sat_f64_u(bx), aZ)
r:
	*(*int64)(unsafe.Add(a, _consts[108])) = 195
	cU = 0
	*(*float64)(unsafe.Add(a, _consts[106])) = base.F64_convert_i32_u(aa)
	*(*int32)(unsafe.Add(a, _consts[107])) = g
ao:
	bC = 0
	*(*int64)(unsafe.Add(a, uint32(aU)+8)) = bC
	*(*int64)(unsafe.Add(a, uint32(aU))) = bC
	goto R
a:
	return 0
E:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(F+E)+4)))
	av = b4
	goto F
G:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(F+s)+4)))
	aw = b6
	goto H
k:
	b9 = Fn3703(m, y)
	a = m.M
	az = b9
	goto M
K:
	y = base.F64_convert_i32_s(R)
	goto L
O:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+7)>>3))+uint32(_consts[109]))))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(aA<<1)+uint32(_consts[5]))))
	S = aA * 12
	k = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[6])))
	cb = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[7])))
	if uint32(cb) <= uint32(k) {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[6]))) = k + G
	cc = 0
	cd = *(*int32)(unsafe.Add(a, _consts[8]))
	ce = 254
	*(*uint8)(unsafe.Add(a, uint32(cd+int32(uint32(k)>>4)))) = uint8(ce)
	if G == cc {
		t = k
		goto d
	}
	cf = 0
	cg = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, cg+k, cf, G)
	t = k
	goto d
aw:
	ch = Fn3716(m, G, 0)
	a = m.M
	t = ch
	goto d
P:
	T = t
	goto Q
c:
	a8 = b + 160
	c9 = 0
	da = *(*int32)(unsafe.Add(a, _consts[105]))
	a9 = (da + 1) << 3
	ae = *(*int32)(unsafe.Add(a, _consts[107]))
	if a9 <= ae {
		goto ax
	}
	if ae != 0 {
		goto ay
	}
	C = float64(4096)
az:
	if base.F64_gt(C, float64(-2.147483649e+09)) == 0 {
		goto s
	}
	if base.F64_lt(C, float64(2.147483648e+09)) == 0 {
		goto s
	}
	ba = base.I32_trunc_sat_f64_s(C)
aA:
	i = ba
aB:
	if i < a9 {
		i = i << 1
		goto aB
	}
	if uint32(i) < 8193 {
		goto aC
	}
	dc = Fn3716(m, i, 0)
	a = m.M
	x = dc
h:
	bc = 2147483647
	if uint32(x) < uint32(bc) {
		goto aD
	}
	ag = bc
aE:
	bz = *(*float64)(unsafe.Add(a, _consts[106]))
	if base.F64_eq(bz, float64(0)) != 0 {
		goto t
	}
	dk = 0
	dl = *(*int32)(unsafe.Add(a, _consts[105]))
	bd = dl << 3
	if bd == dk {
		goto t
	}
	be = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, be+ag, be+base.I32_trunc_sat_f64_u(bz), bd)
t:
	*(*int64)(unsafe.Add(a, _consts[108])) = 195
	dm = 0
	*(*float64)(unsafe.Add(a, _consts[106])) = base.F64_convert_i32_u(ag)
	*(*int32)(unsafe.Add(a, _consts[107])) = i
ax:
	bE = 0
	*(*int64)(unsafe.Add(a, uint32(a8)+8)) = bE
	*(*int64)(unsafe.Add(a, uint32(a8))) = bE
	ak = d
	al = d
	goto m
Z:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(I+H)+4)))
	aG = co
	goto aa
ab:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(I+J)+4)))
	aH = cq
	goto ac
ad:
	if U < d {
		goto U
	}
	a1 = b + 160
	cV = 0
	cW = *(*int32)(unsafe.Add(a, _consts[105]))
	a2 = (cW + 1) << 3
	ab = *(*int32)(unsafe.Add(a, _consts[107]))
	if a2 <= ab {
		goto aF
	}
	if ab != 0 {
		goto aG
	}
	B = float64(4096)
aH:
	if base.F64_gt(B, float64(-2.147483649e+09)) == 0 {
		goto u
	}
	if base.F64_lt(B, float64(2.147483648e+09)) == 0 {
		goto u
	}
	a3 = base.I32_trunc_sat_f64_s(B)
aI:
	h = a3
aJ:
	if h < a2 {
		h = h << 1
		goto aJ
	}
	if uint32(h) < 8193 {
		goto aK
	}
	cY = Fn3716(m, h, 0)
	a = m.M
	w = cY
i:
	a5 = 2147483647
	if uint32(w) < uint32(a5) {
		goto aL
	}
	ad = a5
aM:
	by = *(*float64)(unsafe.Add(a, _consts[106]))
	if base.F64_eq(by, float64(0)) != 0 {
		goto v
	}
	c6 = 0
	c7 = *(*int32)(unsafe.Add(a, _consts[105]))
	a6 = c7 << 3
	if a6 == c6 {
		goto v
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, a7+ad, a7+base.I32_trunc_sat_f64_u(by), a6)
v:
	*(*int64)(unsafe.Add(a, _consts[108])) = 195
	c8 = 0
	*(*float64)(unsafe.Add(a, _consts[106])) = base.F64_convert_i32_u(ad)
	*(*int32)(unsafe.Add(a, _consts[107])) = h
aF:
	bD = 0
	*(*int64)(unsafe.Add(a, uint32(a1)+8)) = bD
	*(*int64)(unsafe.Add(a, uint32(a1))) = bD
	ak = d
	al = U
	goto m
o:
	cu = Fn3703(m, z)
	a = m.M
	aK = cu
	goto ah
af:
	z = base.F64_convert_i32_s(V)
	goto ag
aj:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+7)>>3))+uint32(_consts[109]))))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(aL<<1)+uint32(_consts[5]))))
	W = aL * 12
	l = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[6])))
	cw = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[7])))
	if uint32(cw) <= uint32(l) {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[6]))) = l + K
	cx = 0
	cy = *(*int32)(unsafe.Add(a, _consts[8]))
	cz = 254
	*(*uint8)(unsafe.Add(a, uint32(cy+int32(uint32(l)>>4)))) = uint8(cz)
	if K == cx {
		u = l
		goto f
	}
	cA = 0
	cB = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, cB+l, cA, K)
	u = l
	goto f
aN:
	cC = Fn3716(m, K, 0)
	a = m.M
	u = cC
	goto f
ak:
	X = u
	goto al
am:
	aR = aP
	goto an
q:
	cJ = Fn3703(m, A)
	a = m.M
	aW = cJ
	goto ar
ap:
	A = base.F64_convert_i32_s(Y)
	goto aq
at:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+7)>>3))+uint32(_consts[109]))))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(aX<<1)+uint32(_consts[5]))))
	Z = aX * 12
	n = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[6])))
	cL = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[7])))
	if uint32(cL) <= uint32(n) {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[6]))) = n + L
	cM = 0
	cN = *(*int32)(unsafe.Add(a, _consts[8]))
	cO = 254
	*(*uint8)(unsafe.Add(a, uint32(cN+int32(uint32(n)>>4)))) = uint8(cO)
	if L == cM {
		v = n
		goto g
	}
	cP = 0
	cQ = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, cQ+n, cP, L)
	v = n
	goto g
aO:
	cR = Fn3716(m, L, 0)
	a = m.M
	v = cR
	goto g
au:
	aa = v
	goto av
u:
	cX = Fn3703(m, B)
	a = m.M
	a3 = cX
	goto aI
aG:
	B = base.F64_convert_i32_s(ab)
	goto aH
aK:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[109]))))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(a4<<1)+uint32(_consts[5]))))
	ac = a4 * 12
	o = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[6])))
	cZ = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[7])))
	if uint32(cZ) <= uint32(o) {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[6]))) = o + N
	c0 = 0
	c1 = *(*int32)(unsafe.Add(a, _consts[8]))
	c2 = 254
	*(*uint8)(unsafe.Add(a, uint32(c1+int32(uint32(o)>>4)))) = uint8(c2)
	if N == c0 {
		w = o
		goto i
	}
	c3 = 0
	c4 = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, c4+o, c3, N)
	w = o
	goto i
aP:
	c5 = Fn3716(m, N, 0)
	a = m.M
	w = c5
	goto i
aL:
	ad = w
	goto aM
s:
	db = Fn3703(m, C)
	a = m.M
	ba = db
	goto aA
ay:
	C = base.F64_convert_i32_s(ae)
	goto az
aC:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[109]))))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(bb<<1)+uint32(_consts[5]))))
	af = bb * 12
	p = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[6])))
	dd = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[7])))
	if uint32(dd) <= uint32(p) {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[6]))) = p + O
	de = 0
	df = *(*int32)(unsafe.Add(a, _consts[8]))
	dg = 254
	*(*uint8)(unsafe.Add(a, uint32(df+int32(uint32(p)>>4)))) = uint8(dg)
	if O == de {
		x = p
		goto h
	}
	dh = 0
	di = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, di+p, dh, O)
	x = p
	goto h
aQ:
	dj = Fn3716(m, O, 0)
	a = m.M
	x = dj
	goto h
aD:
	ag = x
	goto aE
W:
	dr = 0
	bg = *(*int32)(unsafe.Add(a, _consts[1]))
	bh = Fn1733(m, c, Q)
	a = m.M
	ah = Fn1735(m, c, bh, 1114111)
	a = m.M
	bi = ah << 3
	if bi == dr {
		goto aR
	}
	dS = *(*float64)(unsafe.Add(a, _consts[106]))
	bj = bg + base.I32_trunc_sat_f64_u(dS)
	bk = 3
	base.MemoryCopy(m, bj+c<<(uint(bk)%32), bj+(bh+c)<<(uint(bk)%32), bi)
aR:
	*(*int32)(unsafe.Add(a, _consts[105])) = ah + c
	ai = ah
	aj = bg
	goto X
e:
	dw = 0
	bm = Fn1617(m, 2, dw)
	a = m.M
	dU = *(*float64)(unsafe.Add(a, _consts[110]))
	bn = aj + bm*24 + base.I32_trunc_sat_f64_u(dU)
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = c
	bo = bm
	goto Y
S:
	bs = bq
	goto T
}
func Fn1833(m *base.Module) int32 {
	b := m.M
	var R, a, i, S, j, k, l, g, d, T, U, V, c, h, n, o int32
	var p, W, X, Y, Z, aa, ab, ac, ad, ae, q int32
	var r, s, t, af, ag, ah, u, e, v, ai, aj, ak, al, w, x, y int64
	var f, z, am, an, A, B, C, D, ao, ap, E, F, G, H, aq, ar int64
	var I, J, K, L, as, at, N, O, P, Q, au, av int64
	_ = W
	R = m.G0
	a = R - 624
	m.G0 = a
	i = *(*int32)(unsafe.Add(b, _consts[121]))
	if i != 0 {
		q = i
		goto b
	}
	S = *(*int32)(unsafe.Add(b, _consts[1]))
	j = int32(*(*uint8)(unsafe.Add(b, _consts[122])))
	k = 7
	l = int32(*(*uint16)(unsafe.Add(b, uint32(j<<1)+uint32(_consts[5]))))
	g = j * 12
	d = *(*int32)(unsafe.Add(b, uint32(g)+uint32(_consts[6])))
	T = *(*int32)(unsafe.Add(b, uint32(g)+uint32(_consts[7])))
	if uint32(T) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(g)+uint32(_consts[6]))) = d + l
	U = *(*int32)(unsafe.Add(b, _consts[8]))
	*(*uint8)(unsafe.Add(b, uint32(U+int32(uint32(d)>>4)))) = uint8(k)
	c = d
d:
	h = S + c
	*(*int32)(unsafe.Add(b, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(h))) = 281474978283520
	n = c + 16
	o = 2147483647
	if uint32(n) < uint32(o) {
		goto e
	}
	p = o
f:
	*(*int32)(unsafe.Add(b, uint32(h)+12)) = p
	W = 0
	*(*int32)(unsafe.Add(b, _consts[121])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+608)) = base.F64_convert_i32_u(c)
	r = 4679854639837872128
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = r
	s = 7
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = s
	t = 6
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = t
	af = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = af
	ag = *(*int64)(unsafe.Add(b, _consts[123]))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ag
	ah = *(*int64)(unsafe.Add(b, _consts[124]))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = r
	Fn1821(m, a+576, a+352, a+336, a+320, 10)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	u = 4679855189593686016
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = u
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = e
	v = 4679855739349499904
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = v
	ai = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = aj
	ak = *(*int64)(unsafe.Add(b, _consts[125]))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = ak
	al = *(*int64)(unsafe.Add(b, _consts[126]))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = al
	Fn1824(m, a+576, a+304, a+288, a+272, a+256, 3)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	w = 4635329916471083008
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = w
	x = 195
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = x
	y = 4679856289105313792
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = y
	f = 6
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = f
	z = 4679856838861127680
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = f
	am = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = an
	Fn1824(m, a+576, a+240, a+224, a+208, a+192, 3)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	A = 4678403284489207808
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = A
	B = 195
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = B
	C = 4679858488128569344
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = C
	D = 6
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = D
	ao = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = ap
	Fn1821(m, a+576, a+176, a+160, a+144, 10)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	E = 4678401085465952256
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = E
	F = 195
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = F
	G = 4679857388616941568
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = G
	H = 6
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = H
	aq = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = ar
	Fn1821(m, a+576, a+128, a+112, a+96, 10)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	I = 4678405483512463360
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = I
	J = 195
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = J
	K = 4679859037884383232
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = K
	L = 6
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = L
	as = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = at
	Fn1821(m, a+576, a+80, a+64, a+48, 10)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	N = 4678160292419469312
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = N
	O = 195
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = O
	P = 4679857938372755456
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = P
	Q = 6
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = O
	*(*int64)(unsafe.Add(b, uint32(a))) = P
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = Q
	au = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = av
	Fn1821(m, a+576, a+32, a+16, a, 10)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(b, _consts[121]))
	q = ae
b:
	m.G0 = a + 624
	return q
c:
	V = Fn3716(m, l, k)
	b = m.M
	c = V
	goto d
e:
	p = n
	goto f
a:
	return 0
}
func Fn1842(m *base.Module) int32 {
	b := m.M
	var P, a, g, Q, h, i, j, e, d, R, S, T, c, f, k, l int32
	var n, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, o int32
	var p, q, r, s, t, af, u, v, w, x, ag, ah, y, z, A, B int64
	var ai, aj, C, D, E, F, ak, al, G, H, I, J, am, an, K, L int64
	var ao, ap, aq, ar, N, O, as, at, au, av int64
	_ = aa
	P = m.G0
	a = P - 576
	m.G0 = a
	g = *(*int32)(unsafe.Add(b, _consts[127]))
	if g != 0 {
		o = g
		goto b
	}
	Q = *(*int32)(unsafe.Add(b, _consts[1]))
	h = int32(*(*uint8)(unsafe.Add(b, _consts[128])))
	i = 7
	j = int32(*(*uint16)(unsafe.Add(b, uint32(h<<1)+uint32(_consts[5]))))
	e = h * 12
	d = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[6])))
	R = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[7])))
	if uint32(R) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[6]))) = d + j
	S = *(*int32)(unsafe.Add(b, _consts[8]))
	*(*uint8)(unsafe.Add(b, uint32(S+int32(uint32(d)>>4)))) = uint8(i)
	c = d
d:
	f = Q + c
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(f))) = 281474977169408
	k = c + 16
	l = 2147483647
	if uint32(k) < uint32(l) {
		goto e
	}
	n = l
f:
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = n
	*(*int32)(unsafe.Add(b, _consts[127])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+560)) = base.F64_convert_i32_u(c)
	p = 4676708937070804992
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = p
	q = 4680186692349460480
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = q
	r = 7
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = r
	s = 195
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = s
	t = 6
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = t
	af = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = q
	Fn1821(m, a+512, a+320, a+304, a+288, 10)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	u = 4678053639791575040
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = u
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = v
	w = 4680185592837832704
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = w
	x = 6
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = x
	ag = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = ah
	Fn1821(m, a+512, a+272, a+256, a+240, 10)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	y = 4678055838814830592
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = y
	z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = z
	A = 4680186142593646592
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = A
	B = 6
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = B
	ai = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aj
	Fn1821(m, a+512, a+224, a+208, a+192, 10)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	C = 4658604378607845376
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = C
	D = 195
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = D
	E = 4680187791861088256
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = E
	F = 6
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = F
	ak = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = al
	Fn1821(m, a+512, a+176, a+160, a+144, 10)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	G = 4677890912070664192
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = G
	H = 195
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = H
	I = 4680187242105274368
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = I
	J = 6
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = J
	am = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = an
	Fn1821(m, a+512, a+128, a+112, a+96, 10)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = 4635329916471083008
	Z = *(*int32)(unsafe.Add(b, _consts[129]))
	if Z != 0 {
		goto g
	}
	aa = Fn1841(m)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
g:
	K = 6
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = K
	L = 4679805711570436096
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = L
	ao = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = K
	Fn1821(m, a+512, a+80, a+64, a+48, 10)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	N = 4676840878466138112
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = N
	O = 195
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = O
	*(*int64)(unsafe.Add(b, uint32(a))) = N
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = O
	as = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = at
	au = *(*int64)(unsafe.Add(b, _consts[125]))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = au
	av = *(*int64)(unsafe.Add(b, _consts[126]))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = av
	Fn1821(m, a+512, a+32, a+16, a, 2)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(b, _consts[127]))
	o = ae
b:
	m.G0 = a + 576
	return o
c:
	T = Fn3716(m, j, i)
	b = m.M
	c = T
	goto d
e:
	n = k
	goto f
a:
	return 0
}
func Fn1864(m *base.Module) int32 {
	b := m.M
	var O, a, g, P, h, i, j, e, d, Q, R, S, c, f, k, l int32
	var n, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, o int32
	var p, q, r, s, t, af, u, v, w, x, ag, ah, y, z, A, B int64
	var ai, aj, C, D, E, F, ak, al, G, H, I, am, an, ao, ap, aq int64
	var J, K, ar, as, at, au, L, N, av, aw, ax, ay int64
	O = m.G0
	a = O - 624
	m.G0 = a
	g = *(*int32)(unsafe.Add(b, _consts[130]))
	if g != 0 {
		o = g
		goto b
	}
	P = *(*int32)(unsafe.Add(b, _consts[1]))
	h = int32(*(*uint8)(unsafe.Add(b, _consts[128])))
	i = 7
	j = int32(*(*uint16)(unsafe.Add(b, uint32(h<<1)+uint32(_consts[5]))))
	e = h * 12
	d = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[6])))
	Q = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[7])))
	if uint32(Q) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[6]))) = d + j
	R = *(*int32)(unsafe.Add(b, _consts[8]))
	*(*uint8)(unsafe.Add(b, uint32(R+int32(uint32(d)>>4)))) = uint8(i)
	c = d
d:
	f = P + c
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(f))) = 281474977169408
	k = c + 16
	l = 2147483647
	if uint32(k) < uint32(l) {
		goto e
	}
	n = l
f:
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = n
	*(*int32)(unsafe.Add(b, _consts[130])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+528)) = base.F64_convert_i32_u(c)
	p = 4677274086047481856
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = p
	q = 4680252113291313152
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = q
	r = 7
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = r
	s = 195
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = s
	t = 6
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = t
	af = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = q
	Fn1821(m, a+608, a+336, a+320, a+304, 10)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	u = 4676977217907982336
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = u
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = v
	w = 4680251013779685376
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = w
	x = 6
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = x
	ag = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ah
	Fn1821(m, a+608, a+288, a+272, a+256, 10)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	y = 4678155894372958208
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = y
	z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = z
	A = 4680251563535499264
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = A
	B = 6
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = B
	ai = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aj
	Fn1821(m, a+608, a+240, a+224, a+208, 10)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	C = 4658604378607845376
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = C
	D = 195
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = D
	E = 4680252663047127040
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = E
	F = 6
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = F
	ak = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = al
	Fn1821(m, a+608, a+192, a+176, a+160, 10)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = 4635329916471083008
	X = *(*int32)(unsafe.Add(b, _consts[131]))
	if X != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(b, _consts[131])) = 1
	G = 4679812858396016640
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = G
	H = 6
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = H
	Fn1777(m, a+608, a+144)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = 4645322278144311296
	Z = Fn1864(m)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+560)) = base.F64_convert_i32_u(Z)
	I = 7
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = I
	am = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aq
	Fn1541(m, a+544, a+128, a+112, a+96, 0)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
g:
	J = 6
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = J
	K = 4679812858396016640
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = K
	ar = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = J
	Fn1821(m, a+608, a+80, a+64, a+48, 10)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	L = 4676836480419627008
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = L
	N = 195
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = N
	*(*int64)(unsafe.Add(b, uint32(a))) = L
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = N
	av = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aw
	ax = *(*int64)(unsafe.Add(b, _consts[125]))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ax
	ay = *(*int64)(unsafe.Add(b, _consts[126]))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ay
	Fn1821(m, a+608, a+32, a+16, a, 2)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(b, _consts[130]))
	o = ae
b:
	m.G0 = a + 624
	return o
c:
	S = Fn3716(m, j, i)
	b = m.M
	c = S
	goto d
e:
	n = k
	goto f
a:
	return 0
}
func Fn1933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, r, k, h, H, I, J, K, L, N, s, t, i, u, O, P int64
	var Q, v, w, R, S, T, x, U, V, W, y, X, Y, Z, aa int64
	var ab, b, ac, l, ad, ae, af, ag, ah, ai, aj, z, ak, al, A, am int32
	var an int32
	var ao, n, ap, o, p, aq, ar, g, q, B, C, c, j, D, d, as float64
	var E, F, G, e float64
	f = 0
	ab = m.G0
	b = ab - 352
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ac != 0 {
		goto h
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l3))) = r
h:
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if k == 0 {
		goto e
	}
	if k != 7 {
		goto i
	}
	ao = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(ao) == 0 {
		goto e
	}
i:
	l = base.I32_wrap_i64(k)
	if uint32(l+-1) < 2 {
		goto f
	}
	if l == 195 {
		goto f
	}
	if l != 67 {
		goto j
	}
f:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	H = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = K
	Fn1919(m, b+256, b+192, b+176, b+160)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
k:
	s = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	Fn1770(m, b+336, b+144)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+336))
	if base.F64_eq(n, float64(0)) != 0 {
		e = float64(-1)
		goto b
	}
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	ap = *(*float64)(unsafe.Add(a, uint32(l4)))
	ag = *(*int32)(unsafe.Add(a, uint32(af+base.I32_trunc_sat_f64_u(ap))))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_s(ag)
	i = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = i
	u = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	O = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = O
	o = float64(-1)
	p = base.F64_add(n, o)
	ah = Fn3819(m, b+128, b+112)
	a = m.M
	if ah != 1 {
		c = p
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai != 1 {
		goto l
	}
	aq = *(*float64)(unsafe.Add(a, uint32(l3)))
	g = aq
m:
	q = float64(0)
	if base.F64_gt(g, q)|base.F64_lt(g, q) != 1 {
		c = q
		goto d
	}
	if base.F64_ne(base.F64_abs(g), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto n
	}
	c = g
d:
	if base.F64_eq(c, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		e = o
		goto b
	}
	if base.F64_ge(c, float64(0)) == 0 {
		goto o
	}
	if base.F64_gt(c, p) == 0 {
		j = c
		goto g
	}
	j = p
g:
	if base.F64_ge(j, float64(0)) == 0 {
		e = o
		goto b
	}
	D = *(*float64)(unsafe.Add(a, uint32(l2)))
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	z = base.I32_wrap_i64(v)
	d = j
p:
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = d
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = w
	R = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	T = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	Fn1771(m, b+336, b+80, b+64)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+336))
	if base.F64_eq(as, float64(0)) != 0 {
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = d
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = x
	U = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	W = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W
	Fn1772(m, b+208, b+48, b+32)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+208))
	y = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if y != 1 {
		goto q
	}
	if v != 1 {
		goto c
	}
	if base.F64_ne(E, D) != 0 {
		goto c
	}
	e = d
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 352
	return
e:
	Fn3714(m, 42, 4816)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = N
	goto k
a:
	return
l:
	P = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Q
	Fn1524(m, b+336, b+96)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+336))
	g = ar
	goto m
n:
	B = float64(0)
	C = base.F64_trunc(g)
	if base.F64_eq(C, B) != 0 {
		c = B
		goto d
	}
	c = C
	goto d
o:
	j = base.F64_add(n, c)
	goto g
r:
	e = F
	goto b
c:
	F = float64(-1)
	G = base.F64_add(d, F)
	if base.F64_ge(G, float64(0)) != 0 {
		d = G
		goto p
	}
	goto r
q:
	A = base.I32_wrap_i64(y)
	if A&-129 != 67 {
		goto s
	}
	if z&-129 == 67 {
		goto t
	}
s:
	if A != z {
		goto c
	}
	if base.I32_trunc_sat_f64_u(E) != base.I32_trunc_sat_f64_u(D) {
		goto c
	}
	e = d
	goto b
t:
	X = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	am = Fn3807(m, b+16, b)
	a = m.M
	if am == 0 {
		goto c
	}
	e = d
	goto b
}
func Fn1987(m *base.Module, l0 int32) int32 {
	a := m.M
	var ar, b, as, G, c, r, H, n, I, at, J, K, s, t, au, L int32
	var u, e, N, O, P, v, h, w, i, Q, R, j, x, av, S, aw int32
	var T, y, z, o, U, V, W, p, A, q, ax, X, k, Y, Z, ay int32
	var aa, ab, az, ac, B, aA, aB, ad, C, ae, af, l, ag, aC, aD, D int32
	var E, F, aE, ah, aF, f, aG, ai, aH, g int32
	var aI, aJ, aj, aK, ak, al, am, aL, an, ao, ap, aM int64
	var aq, d, aN float64
	ar = m.G0
	b = ar - 144
	m.G0 = b
	aI = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aJ
	Fn1777(m, b+128, b+80)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto f
	}
	G = 352
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(c)+352))
	H = r + G
	if r < 4 {
		s = G
		t = 374761393
		goto g
	}
	n = 356
	I = 374761393
h:
	at = *(*int32)(unsafe.Add(a, uint32(c+n)))
	J = base.I32_rotl(at*-1028477379+I, int32(17)) * 668265263
	K = n + 4
	if K <= H {
		n = K
		I = J
		goto h
	}
	s = n + 0
	t = J
g:
	aq = *(*float64)(unsafe.Add(a, uint32(b)+128))
	if s == H {
		u = t
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+s)+4))
	L = -1
	u = base.I32_rotl(au&int32(int64(L<<(uint(r<<3)%32))^int64(L))*-1028477379+t, int32(17)) * 668265263
i:
	e = 0
	N = base.I32_trunc_sat_f64_u(aq)
	if N == e {
		g = e
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+136))
	O = (int32(uint32(u)>>15) ^ u) * -2048144777
	P = (int32(uint32(O)>>13) ^ O) * -1028477379
	v = int32(uint32(P)>>16) ^ P
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aj
	aK = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	Fn1543(m, b+128, b+64)
	a = m.M
	h = c + N
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if Q&8 != 0 {
		goto j
	}
	R = w * 20
	if R < 1 {
		g = e
		goto a
	}
	j = i
k:
	x = c + j
	av = *(*int32)(unsafe.Add(a, uint32(x)))
	if av != v {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if S == 352 {
		f = j
		goto b
	}
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(x+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_s(S)
	al = 4644900065679245312
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ak
	aL = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = aL
	aw = Fn3807(m, b+16, b)
	a = m.M
	if aw != 0 {
		f = j
		goto b
	}
l:
	T = j + 20
	if T < R+i {
		j = T
		goto k
	}
	g = e
a:
	m.G0 = b + 144
	return g
f:
	return 0
b:
	if f == 0 {
		g = e
		goto a
	}
	aN = *(*float64)(unsafe.Add(a, uint32(l0)))
	aG = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(aN))))
	ai = c + f
	aH = 1
	*(*uint8)(unsafe.Add(a, uint32(ai)+17)) = uint8(aH)
	*(*float64)(unsafe.Add(a, uint32(ai)+8)) = base.F64_convert_i32_u(aG)
	g = f
	goto a
j:
	if Q&32 == 0 {
		goto m
	}
	y = c + i
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y)+19)))
	o = z & 31
	U = int32(1) << (uint(z) % 32)
	if U < 16 {
		p = 0
		goto c
	}
	if 15 < uint32(o) {
		goto n
	}
	d = base.F64_convert_i32_u(int32(5) << (uint(o) % 32))
o:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto d
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto d
	}
	p = base.I32_trunc_sat_f64_s(d)
c:
	A = int32(int64(y) + int64(int32(20)<<(uint(z)%32)))
	if p == 0 {
		goto p
	}
	base.MemoryFill(m, A, int32(0), p)
p:
	if w < 1 {
		goto q
	}
	q = 0
r:
	ax = *(*int32)(unsafe.Add(a, uint32(y+q*20)))
	X = ax
s:
	k = X & int32(int64(int32(2)<<(uint(o)%32))+int64(int32(-1)))
	if U < 32769 {
		goto t
	}
	Y = 2
	Z = A + int32(uint32(k)>>(uint(Y)%32))*20 + k<<(uint(Y)%32)&12
	ay = *(*int32)(unsafe.Add(a, uint32(Z)))
	if ay != 0 {
		goto e
	}
	aa = q + 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	B = aa
u:
	if B != w {
		q = B
		goto r
	}
q:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	aB = aA & 223
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(aB)
m:
	ad = c + i
	C = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+19)))
	ae = int32(int64(ad) + int64(int32(20)<<(uint(C)%32)))
	af = v
v:
	l = af & int32(int64(int32(2)<<(uint(C)%32))+int64(int32(-1)))
	if int32(1)<<(uint(C)%32) < 32769 {
		goto w
	}
	ag = 2
	aC = *(*int32)(unsafe.Add(a, uint32(ae+int32(uint32(l)>>(uint(ag)%32))*20+l<<(uint(ag)%32)&12)))
	D = aC
x:
	if D == 0 {
		g = e
		goto a
	}
	E = i + -20 + D*20
	F = c + E
	aE = *(*int32)(unsafe.Add(a, uint32(F)))
	if aE != v {
		goto y
	}
	ah = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if ah == 352 {
		f = E
		goto b
	}
	an = int64(*(*uint8)(unsafe.Add(a, uint32(F)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_s(ah)
	ao = 4644900065679245312
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ao
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = an
	aM = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aM
	aF = Fn3807(m, b+48, b+32)
	a = m.M
	if aF != 0 {
		f = E
		goto b
	}
y:
	af = l + 1
	goto v
d:
	if base.F64_lt(d, float64(0)) != 0 {
		goto z
	}
	V = 2147483647
A:
	if base.F64_ne(d, d) != 0 {
		goto B
	}
	W = V
C:
	p = W
	goto c
n:
	d = base.F64_convert_i32_s(int32(10) << (uint(o) % 32))
	goto o
z:
	V = -2147483648
	goto A
B:
	W = 0
	goto C
D:
	ac = q + 1
	*(*uint16)(unsafe.Add(a, uint32(ab))) = uint16(ac)
	B = ac
	goto u
e:
	X = k + 1
	goto s
t:
	ab = A + k>>3*20 + k<<1&14
	az = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	if az == 0 {
		goto D
	}
	goto e
w:
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(ae+l>>3*20+l<<1&14))))
	D = aD
	goto x
}
func Fn2002(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ae, b, h, r, s, i, t, af, ag, u, v, ah, ai, aj, ak, w int32
	var x, j, y, al, z, am, an, ao, A, ap, aq, B, C, D, E, F int32
	var ar, G int32
	var H, I, J, as, at, au, av, aw, ax, K, L, N, l, ay, az, aA int64
	var aB, aC, aD, O, aE, k, aF, g, aG, aH, P, Q, R int64
	var aI, S, c, T, n, U, aJ, e, o, V, W, f, X, Y, aK, d float64
	var Z, aa, ab, ac, ad, p, q float64
	_, _ = ap, aq
	ae = m.G0
	b = ae - 192
	m.G0 = b
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if H&4294967167 == 67 {
		goto n
	}
	I = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
a:
	m.G0 = b + 192
	return
n:
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	aI = *(*float64)(unsafe.Add(a, uint32(l1)))
	r = base.I32_trunc_sat_f64_u(aI)
	s = h + r
	i = *(*int32)(unsafe.Add(a, uint32(s)))
	if i == 0 {
		J = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
		*(*int64)(unsafe.Add(a, uint32(l0))) = J
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 0
	t = base.I32_wrap_i64(H) & 255
	if t == 67 {
		goto o
	}
	if t != 195 {
		goto p
	}
	if i < 1 {
		goto q
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	d = base.F64_convert_i32_u(af)
d:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto h
	}
	j = base.I32_trunc_sat_f64_s(d)
r:
	if 4294967285 < uint32(j+-58) {
		goto e
	}
	switch j + -73 {
	case 0, 5:
		goto e
	case 1, 2, 3, 4:
		goto s
	default:
	}
	if j == 45 {
		goto e
	}
s:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	goto a
o:
	au = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ax
	Fn1664(m, b+176, b+128, b+112)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)+176))
	d = aK
	goto d
p:
	Fn3714(m, 42, 408)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	S = base.F64_convert_i32_u(r)
	ag = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if ag != 1 {
		goto t
	}
	c = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.F64_ge(c, float64(0)) == 0 {
		e = c
		goto f
	}
	if base.F64_lt(c, base.F64_convert_i32_s(i)) == 0 {
		e = c
		goto f
	}
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto u
	}
	v = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
v:
	Y = base.F64_add(S, base.F64_convert_i32_s(v))
w:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(Y))+4)))
	d = base.F64_convert_i32_u(ai)
	goto d
f:
	o = float64(0)
	if base.F64_gt(e, o)|base.F64_lt(e, o) != 1 {
		f = o
		goto g
	}
	if base.F64_ne(base.F64_abs(e), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto x
	}
	f = e
g:
	X = math.Float64frombits(uint64(0x7ff8000000000000))
	if base.F64_lt(f, float64(0)) != 0 {
		d = X
		goto d
	}
	if base.F64_ge(f, base.F64_convert_i32_s(i)) != 0 {
		d = X
		goto d
	}
	Y = base.F64_add(f, S)
	goto w
t:
	as = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = at
	Fn1524(m, b+176, b+96)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+176))
	e = aJ
	goto f
u:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		u = 0
		goto y
	}
	T = float64(4.294967296e+09)
	n = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), T)), c)
	if base.F64_lt(n, float64(0)) != 0 {
		goto z
	}
	U = n
A:
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(U))
y:
	v = u
	goto v
z:
	U = base.F64_add(n, T)
	goto A
b:
	return
x:
	V = float64(0)
	W = base.F64_trunc(e)
	if base.F64_eq(W, V) != 0 {
		f = V
		goto g
	}
	f = W
	goto g
h:
	if base.F64_lt(d, float64(0)) != 0 {
		goto B
	}
	w = 2147483647
C:
	if base.F64_ne(d, d) != 0 {
		goto D
	}
	x = w
E:
	j = x
	goto r
B:
	w = -2147483648
	goto C
D:
	x = 0
	goto E
e:
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = L
	N = 4647151865492930560
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = N
	l = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	Z = *(*float64)(unsafe.Add(a, uint32(l1)))
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	y = Fn3821(m, b+80, b+64)
	a = m.M
	if y != 2 {
		z = y
		goto F
	}
	if base.B2i32(l != 2)&base.B2i32(l != 1) != 0 {
		goto i
	}
	if l == 2 {
		goto G
	}
	aa = Z
H:
	if base.F64_ne(aa, float64(0)) != 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)+480))
	z = base.B2i32(al == 0)
F:
	if z != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
		goto a
	}
i:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if am != 1 {
		goto I
	}
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aB
J:
	ab = *(*float64)(unsafe.Add(a, uint32(b)+176))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = ab
	O = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	aE = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aE
	Fn1516(m, b+144, b+32)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*float64)(unsafe.Add(a, uint32(l1)))
	aF = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aF
	g = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	aG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aH
	ad = *(*float64)(unsafe.Add(a, uint32(b)+144))
	A = Fn3821(m, b+16, b)
	a = m.M
	if A != 2 {
		G = A
		goto j
	}
	ap = base.B2i32(base.I32_wrap_i64(k) == 2)
	if base.I32_wrap_i64(k) == 2 {
		goto K
	}
	p = ac
L:
	aq = base.B2i32(base.I32_wrap_i64(g) == 2)
	if base.I32_wrap_i64(g) == 2 {
		goto M
	}
	q = ad
N:
	if base.I32_wrap_i64(k) == 2 {
		goto O
	}
	P = k
P:
	B = base.I32_wrap_i64(P)
	if base.I32_wrap_i64(g) == 2 {
		goto Q
	}
	Q = g
R:
	C = base.I32_wrap_i64(Q)
	if C&-129 != 67 {
		goto k
	}
	if B != 1 {
		goto k
	}
	if base.F64_ne(p, float64(0)) != 0 {
		goto c
	}
	D = base.I32_trunc_sat_f64_u(q)
	if D != 0 {
		F = D
		goto l
	}
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = ab
	goto a
G:
	aa = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(Z))
	goto H
I:
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aD
	Fn1524(m, b+176, b+48)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	goto J
c:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	goto a
j:
	if G == 0 {
		goto c
	}
	goto m
K:
	p = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ac))
	goto L
M:
	q = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ad))
	goto N
O:
	P = 1
	goto P
l:
	ar = *(*int32)(unsafe.Add(a, uint32(h+F)))
	G = base.B2i32(ar == 0)
	goto j
k:
	if C != 1 {
		goto c
	}
	if B&-129 != 67 {
		goto c
	}
	if base.F64_ne(q, float64(0)) != 0 {
		goto c
	}
	E = base.I32_trunc_sat_f64_u(p)
	if E == 0 {
		goto m
	}
	F = E
	goto l
Q:
	Q = 1
	goto R
}
func Fn2111(m *base.Module, l0 int32) int32 {
	a := m.M
	var aA, b, p, q, F, d, j, r, G, H, I, J, s, f, K, t int32
	var L, N, O, P, k, u, g, Q, R, S, v, w, T, U, V, W int32
	var X, Y, aB, x, Z, y, aa, aC, aD, aE, ab, ac, ad, aF, aG, aH int32
	var ae, aI, af, ag, ah, z, ai, aj, ak, A, al, B, am, l, an, aJ int32
	var ao, C, n, aK, ap, D, aq, ar, h, as, at, c int32
	var au, i, aL, aM, aN, av, aw, ax, ay, aO, aP, aQ, aR int64
	var aS, az, o, aT, E, e, aU float64
	_ = aB
	aA = m.G0
	b = aA - 96
	m.G0 = b
	au = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	p = base.I32_wrap_i64(au)
	if p&-129 != 67 {
		goto j
	}
	aS = *(*float64)(unsafe.Add(a, uint32(l0)))
	q = base.I32_trunc_sat_f64_u(aS)
	F = 2147483647
	if uint32(q) < uint32(F) {
		goto k
	}
	d = F
l:
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(j+q)))
	if p != 67 {
		goto m
	}
	G = 1
	H = r << (uint(G) % 32)
	if G <= H {
		goto n
	}
	h = 374761393
b:
	as = (int32(uint32(h)>>15) ^ h) * -2048144777
	at = (int32(uint32(as)>>13) ^ as) * -1028477379
	c = int32(uint32(at)>>16) ^ at
a:
	m.G0 = b + 96
	return c
m:
	B = d + r
	if r < 4 {
		C = 374761393
		n = d
		goto o
	}
	am = 374761393
	l = d
p:
	an = l + 4
	aJ = *(*int32)(unsafe.Add(a, uint32(j+4+l)))
	ao = base.I32_rotl(aJ*-1028477379+am, int32(17)) * 668265263
	if l+8 <= B {
		am = ao
		l = an
		goto p
	}
	C = ao
	n = an
o:
	if B == n {
		D = C
		goto q
	}
	aK = *(*int32)(unsafe.Add(a, uint32(j+n)+4))
	ap = -1
	D = base.I32_rotl(aK&int32(int64(ap<<(uint((B-n)<<3)%32))^int64(ap))*-1028477379+C, int32(17)) * 668265263
q:
	aq = (int32(uint32(D)>>15) ^ D) * -2048144777
	ar = (int32(uint32(aq)>>13) ^ aq) * -1028477379
	c = int32(uint32(ar)>>16) ^ ar
	goto a
j:
	if p != 1 {
		goto r
	}
	az = *(*float64)(unsafe.Add(a, uint32(l0)))
	i = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	aL = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aN
	Y = Fn3821(m, b+64, b+48)
	a = m.M
	if Y != 2 {
		ab = Y
		goto d
	}
	aB = base.B2i32(base.I32_wrap_i64(i) == 2)
	if base.I32_wrap_i64(i) == 2 {
		goto s
	}
	o = az
t:
	if base.I32_wrap_i64(i) == 2 {
		goto u
	}
	av = i
v:
	x = base.I32_wrap_i64(av)
	Z = x & -129
	if Z != 67 {
		goto e
	}
	if x != 1 {
		goto e
	}
	if base.F64_eq(o, float64(0)) != 0 {
		goto f
	}
	c = 32760
	goto a
k:
	d = q
	goto l
n:
	I = H + d
	J = 0
	s = J
	f = d + 2
	K = J
	t = 374761393
w:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(j+f+2))))
	N = int32(int64(L&255<<(uint(s)%32)) | int64(K))
	O = s + 8
	if O != 32 {
		k = O
		u = N
		g = t
		goto x
	}
	P = 0
	k = P
	u = P
	g = base.I32_rotl(N*-1028477379+t, int32(17)) * 668265263
x:
	Q = int32(uint32(L) >> 8)
	if Q == 0 {
		v = k
		w = u
		goto y
	}
	R = int32(int64(Q<<(uint(k)%32)) | int64(u))
	S = k + 8
	if S == 32 {
		goto z
	}
	v = S
	w = R
y:
	if I <= f {
		goto A
	}
	V = v
	W = w
	X = g
B:
	s = V
	f = f + 2
	K = W
	t = X
	goto w
A:
	if v == 0 {
		h = g
		goto b
	}
	h = base.I32_rotl(w*-1028477379+g, int32(17)) * 668265263
	goto b
z:
	T = base.I32_rotl(R*-1028477379+g, int32(17)) * 668265263
	U = 0
	if f < I {
		V = U
		W = U
		X = T
		goto B
	}
	h = T
	goto b
r:
	aU = *(*float64)(unsafe.Add(a, uint32(l0)))
	aj = base.I32_trunc_sat_f64_u(aU)
	ak = 2147483647
	if uint32(aj) < uint32(ak) {
		goto C
	}
	A = ak
D:
	al = (int32(uint32(A)>>3) ^ int32(uint32(A)>>19)) * 2146121005
	c = int32(uint32(al)>>15) ^ al
	goto a
g:
	aw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aw
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ax
	ay = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	aT = *(*float64)(unsafe.Add(a, uint32(l0)))
	aO = *(*int64)(unsafe.Add(a, uint32(l0)))
	aP = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ax
	ac = Fn3821(m, b+32, b+16)
	a = m.M
	if ac != 2 {
		ae = ac
		goto h
	}
	if ay == 2 {
		goto c
	}
	if ay&4294967167 != 67 {
		goto c
	}
	ad = base.I32_trunc_sat_f64_u(aT)
	if ad != 0 {
		goto E
	}
	c = 0
	goto a
d:
	if ab != 0 {
		goto g
	}
	c = 32760
	goto a
s:
	o = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(az))
	goto t
f:
	aa = base.I32_trunc_sat_f64_u(o)
	if aa == 0 {
		goto g
	}
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[1]))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+aa)))
	ab = base.B2i32(aE == aC)
	goto d
e:
	y = 32760
	if x != 1 {
		c = y
		goto a
	}
	if Z != 67 {
		c = y
		goto a
	}
	if base.F64_ne(o, float64(0)) != 0 {
		c = y
		goto a
	}
	goto f
u:
	av = 1
	goto v
c:
	if au == 1 {
		af = l0
		goto F
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aR
	Fn1533(m, b+80, b)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto G
	}
	af = b + 80
F:
	E = *(*float64)(unsafe.Add(a, uint32(af)))
	e = base.F64_copysign(base.F64_add(E, base.F64_mul(base.F64_trunc(base.F64_mul(E, float64(4.656612873077393e-10))), float64(-2.147483648e+09))), E)
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto i
	}
	z = base.I32_trunc_sat_f64_s(e)
H:
	ai = (int32(uint32(z)>>16) ^ z) * 2146121005
	c = int32(uint32(ai)>>15) ^ ai
	goto a
h:
	if ae == 0 {
		goto c
	}
	c = 0
	goto a
E:
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[1]))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+ad)))
	ae = base.B2i32(aH == aF)
	goto h
G:
	return 0
i:
	if base.F64_lt(e, float64(0)) != 0 {
		goto I
	}
	ag = 2147483647
J:
	if base.F64_ne(e, e) != 0 {
		goto K
	}
	ah = ag
L:
	z = ah
	goto H
I:
	ag = -2147483648
	goto J
K:
	ah = 0
	goto L
C:
	A = aj
	goto D
}
func Fn2132(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, t, u, Q, d, v, R, S, T, w, U, V, e, x, W, X int64
	var Y, y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var an, ao, ap, aq, z int64
	var ar, b, as, at, au, av, f, k, p, A, B, C, aw, q, D, c int32
	var l, ax, ay, E, i, az, aA, aB, F, aC, G, j, aD, aE, aF, H int32
	var aG, aH, aI, aJ, aK, aL, n, I, r, J, K, aM, aN, aO int32
	var aP, L, N, s, g, O, o, P float64
	_ = ay
	h = 0
	ar = m.G0
	b = ar - 304
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = h
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if as != 12 {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if at != 0 {
		goto j
	}
	t = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l3))) = t
j:
	au = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if au != 6 {
		goto k
	}
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = u
	av = 0
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	aP = *(*float64)(unsafe.Add(a, uint32(l1)))
	k = f + base.I32_trunc_sat_f64_u(aP)
	p = *(*int32)(unsafe.Add(a, uint32(k)))
	L = base.F64_convert_i32_s(p)
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = L
	A = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_s(A)
	B = *(*int32)(unsafe.Add(a, uint32(k)+20))
	N = base.F64_convert_i32_s(B)
	C = f + p
	aw = *(*int32)(unsafe.Add(a, uint32(C)))
	if base.F64_lt(N, base.F64_convert_i32_u(aw)) == av {
		goto l
	}
	q = f + A
	D = p
	s = L
	c = B
	g = N
	l = C
m:
	ax = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Q = *(*int64)(unsafe.Add(a, uint32(f+ax+c<<3)))
	if Q == -1 {
		o = s
		n = c
		goto f
	}
	ay = base.B2i32(-1 < c)
	if -1 < c {
		i = c
		goto n
	}
	if base.F64_gt(g, float64(0)) != 0 {
		goto o
	}
	E = 0
p:
	i = E
n:
	if 2147483646 < uint32(i) {
		goto g
	}
	if base.F64_ne(g, base.F64_convert_i32_u(i)) != 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(az) <= uint32(i) {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(aA) <= uint32(i) {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)+4))
	d = *(*int64)(unsafe.Add(a, uint32(f+aB+i<<3)))
	if d == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(d) {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
c:
	U = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = V
r:
	if -1 < c {
		j = c
		goto s
	}
	if base.F64_gt(g, float64(0)) != 0 {
		goto t
	}
	G = 0
u:
	j = G
s:
	if 2147483646 < uint32(j) {
		goto h
	}
	if base.F64_ne(g, base.F64_convert_i32_u(j)) != 0 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(aD) <= uint32(j) {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(aE) <= uint32(j) {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e = *(*int64)(unsafe.Add(a, uint32(f+aF+j<<3)))
	if e == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(e) {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
e:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aa
w:
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ak
	Fn3653(m, b+256, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(k)))
	if aI == D {
		o = s
		n = c
		goto f
	}
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	aJ = Fn2133(m, b+16, b, c+1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 72
	aL = *(*int32)(unsafe.Add(a, uint32(k)))
	O = base.F64_convert_i32_s(aL)
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = O
	o = O
	n = aJ + -1
f:
	I = n + 1
	if I < n {
		goto x
	}
	r = I
y:
	P = base.F64_convert_i32_s(r)
	J = base.I32_trunc_sat_f64_u(o)
	K = f + J
	aM = *(*int32)(unsafe.Add(a, uint32(K)))
	if base.F64_lt(P, base.F64_convert_i32_u(aM)) != 0 {
		D = J
		s = o
		c = r
		g = P
		l = K
		goto m
	}
l:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	m.G0 = b + 304
	return
i:
	Fn3714(m, 42, 49464)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn3714(m, 42, 49520)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	E = -1
	goto p
b:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = w
	goto c
g:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = g
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	R = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = v
	T = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = T
	Fn1769(m, b+240, b+160, b+144)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto r
q:
	if d&4398046511104 != 0 {
		F = b + 208
		*(*int64)(unsafe.Add(a, uint32(F)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(F))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto c
a:
	return
t:
	G = -1
	goto u
d:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = y
	goto e
h:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = g
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = x
	W = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	Y = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Y
	Fn1769(m, b+224, b+128, b+112)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto w
v:
	if e&4398046511104 != 0 {
		H = b + 208
		*(*int64)(unsafe.Add(a, uint32(H)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(H))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto e
x:
	r = 2147483647
	goto y
}
func Fn2163(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, ax, b, P, Q, R, q, r, s, t, u, y, S, ay, v, az int32
	var T, z, w, A, aA, aB, U, e, V, f, g, h, j, W, B, l int32
	var n, C, c, D, o, E, X, F, aC, Y, aD, aE, Z, G, H, p int32
	var aa, aF, aG, ab, aH, ac, aI, ad, ae, I, aJ, aK, aL, af, aM, aN int32
	var aO, aP, ag, aQ, aR, J, x, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aS, K, L, aT, aq, ar, N, as, at, aU, O, aV, aW, aX, aY, aZ int32
	var a0, a1 int32
	var au, i, av, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be int64
	var aw int64
	var bf, k, bg, bh, bi float64
	_, _, _, _, _ = aC, aE, aF, aO, aQ
	d = 0
	ax = m.G0
	b = ax - 160
	m.G0 = b
	P = -1
	Q = d
	R = d
	q = d
	r = d
	s = d
	t = d
	u = d
	y = d
	S = d
j:
	if P == 1 {
		goto k
	}
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = au
	ay = 0
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	bf = *(*float64)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(v+base.I32_trunc_sat_f64_u(bf))))
	k = base.F64_add(base.F64_convert_i32_u(az), float64(-1))
	if base.F64_gt(k, float64(-2.147483649e+09)) == ay {
		goto c
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto c
	}
	w = base.I32_trunc_sat_f64_s(k)
	A = u
l:
	if w < 0 {
		ai = v
		aj = w
		ak = q
		al = r
		am = s
		an = t
		ao = A
		ap = y
		goto d
	}
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[9]))
	U = aA
	e = v
	V = w
	f = b + 112
	g = b + 96
	h = l2 + 8
	j = A
	W = aB
m:
	l = U
	C = V
	D = r
	E = W
	F = S
	B = l
	n = C
	c = D
	o = E
	X = F
e:
	switch B {
	case 0:
		goto n
	default:
	}
	if X != 0 {
		goto o
	}
	if c == 2147483647 {
		goto p
	}
	bg = *(*float64)(unsafe.Add(a, uint32(l1)))
	I = e + base.I32_trunc_sat_f64_u(bg)
	aJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(aJ) <= uint32(c) {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if uint32(aK) <= uint32(c) {
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(I)+4))
	i = *(*int64)(unsafe.Add(a, uint32(e+aL+c<<3)))
	if i != 0 {
		goto q
	}
f:
	av = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = av
a:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a3
r:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a9
	Fn1599(m, b+72, b+16)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		K = n
		L = o
		goto b
	}
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[9]))
	ag = aP + -1
	*(*int32)(unsafe.Add(a, _consts[9])) = ag
	x = ag
g:
	ah = c + -1
	if c <= 0 {
		ai = e
		aj = ah
		ak = f
		al = c
		am = g
		an = h
		ao = j
		ap = x
		goto d
	}
	l = 0
	C = ah
	E = x
	B = l
	n = C
	o = E
	goto e
s:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aw
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
	m.G0 = b + 160
	return
b:
	aT = int32(m.ExcTag)
	be = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aT == 0 {
		goto u
	}
	m.ExcPending = 1
v:
	return
d:
	bi = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_eq(bi, float64(0)) != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ai
	bc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bd
	Fn3712(m, b)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		K = aj
		L = ap
		goto b
	}
	goto s
k:
	U = 1
	e = Q
	V = R
	f = q
	g = s
	h = t
	j = u
	W = y
	goto m
c:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = v
	if base.F64_lt(k, float64(0)) != 0 {
		goto w
	}
	T = 2147483647
x:
	if base.F64_ne(k, k) != 0 {
		goto y
	}
	z = T
z:
	w = z
	A = z
	goto l
w:
	T = -2147483648
	goto x
y:
	z = 0
	goto z
n:
	aC = 0
	Y = o + 1
	*(*int32)(unsafe.Add(a, _consts[9])) = Y
	aD = *(*int32)(unsafe.Add(a, _consts[10]))
	if o < aD {
		ac = Y
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e
	aE = 0
	Z = *(*int32)(unsafe.Add(a, _consts[9]))
	G = *(*int32)(unsafe.Add(a, _consts[10]))
	if Z <= G {
		aa = G
		goto A
	}
	H = G
B:
	if H != 0 {
		goto C
	}
	p = 8
D:
	if p < Z {
		H = p
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = p
	aa = p
A:
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[11]))
	ab = Fn1433(m, aG, aa*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[11])) = ab
	if ab != 0 {
		goto E
	}
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aI = *(*int32)(unsafe.Add(a, _consts[11]))
	ad = aI + ac*164 + -164
	ae = b + 68
	if ae == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	l = 1
	D = n
	F = 0
	B = l
	c = D
	X = F
	goto e
E:
	aH = *(*int32)(unsafe.Add(a, _consts[9]))
	ac = aH
	goto h
C:
	p = H << 1
	goto D
F:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[9]))
	J = aR + -1
	*(*int32)(unsafe.Add(a, _consts[9])) = J
	bh = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_ne(bh, float64(0)) != 0 {
		x = J
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(h))) = 2
	*(*int64)(unsafe.Add(a, uint32(l2))) = 4607182418800017408
	ba = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(l3))) = ba
	bb = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = bb
	x = J
	goto g
p:
	*(*int64)(unsafe.Add(a, uint32(g))) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+88)) = base.F64_convert_i32_u(c)
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a7
	Fn1769(m, b+120, b+48, b+32)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		K = n
		L = o
		goto b
	}
	goto r
q:
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(f))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
		goto a
	}
	if i&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+140)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+136)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+144)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+148)) = h
		*(*int32)(unsafe.Add(a, uint32(b)+152)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+156)) = e
		af = b + 104
		*(*int64)(unsafe.Add(a, uint32(af)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(af))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+104)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto a
u:
	aq = int32(be)
	m.G0 = b
	ar = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	N = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = b + 68
	at = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if at == 0 {
		goto i
	}
	if as == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(N)))
	if aU == as {
		goto G
	}
	O = 0
H:
	if O != 0 {
		aV = *(*int32)(unsafe.Add(a, uint32(b)+156))
		aW = *(*int32)(unsafe.Add(a, uint32(b)+152))
		aX = *(*int32)(unsafe.Add(a, uint32(b)+148))
		aY = *(*int32)(unsafe.Add(a, uint32(b)+144))
		aZ = *(*int32)(unsafe.Add(a, uint32(b)+140))
		a0 = *(*int32)(unsafe.Add(a, uint32(b)+136))
		P = O
		Q = aV
		R = K
		q = aZ
		r = a0
		s = aY
		t = aX
		u = aW
		y = L
		S = ar
		goto j
	}
	Fn21(m, N, ar)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	O = at
	goto H
}
func Fn2222(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, C, D, l, E, F, G, n, H, I, J, c, o, K, L, N int64
	var O, p, P, Q, R, S, T, U, V, q, W, X, Y, Z, aa, r int64
	var ab, ac, ad, ae, af, f, ag, ah, ai, aj, ak, al, am, an int64
	var ao, b, ap, aq, ar, as, s, t, i, g, at, au, av, aw, e, ax int32
	var u, h, v, ay, d, j, az, aA, aB, w, aC, x, aD, aE, y, aF int32
	var aG, aH, z, aI, aJ, A, aK, B, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, aU, aV, aW, aX, aY, aZ float64
	k = 0
	ao = m.G0
	b = ao - 432
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ap != 11 {
		goto f
	}
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = D
	Fn1581(m, b+416, b+320)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	aT = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aT))
	l = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = l
	E = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = E
	Fn1580(m, b+416, b+304)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 72
	aU = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aU))
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = G
	Fn2184(m, b+416, b+288)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 11
	aV = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aV))
	s = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[5]))))
	i = s * 12
	g = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[6])))
	at = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[7])))
	if uint32(at) <= uint32(g) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[6]))) = g + t
	au = *(*int32)(unsafe.Add(a, _consts[8]))
	av = 72
	*(*uint8)(unsafe.Add(a, uint32(au+int32(uint32(g)>>4)))) = uint8(av)
	e = g
h:
	ax = 0
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	h = u + e
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 4
	v = e + 16
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	base.MemoryFill(m, u+v, int32(0), int32(32))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(e)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	H = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = J
	Fn1582(m, b+416, b+272, b+256)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	aW = *(*float64)(unsafe.Add(a, uint32(b)+416))
	if base.F64_eq(aW, float64(0)) != 0 {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	j = d + e
j:
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if az == 0 {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aA == 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = *(*int64)(unsafe.Add(a, uint32(d+aB)))
	if c == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(c) {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
d:
	K = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = L
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aC != 11 {
		goto l
	}
	aX = *(*float64)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(aX))+8))
	if x == 0 {
		goto e
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = O
	aD = Fn2111(m, b+240)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_s(aD)
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = p
	y = Fn2112(m, b+224, b+208, b+192)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if y == -1 {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d+x+y<<2)))
	if aG == 0 {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aH != 11 {
		goto m
	}
	aY = *(*float64)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(aY))+8))
	if z == 0 {
		goto b
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = V
	aI = Fn2111(m, b+176)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_s(aI)
	W = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	A = Fn2112(m, b+160, b+144, b+128)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if A == -1 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(d+z+A<<2)))
	if B == 0 {
		goto b
	}
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_s(B + -1)
	ab = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
	Fn2131(m, b+400, b+112, b+96, b+80)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
b:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = an
	Fn1582(m, b+416, b+16, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+416))
	if base.F64_ne(aZ, float64(0)) != 0 {
		goto j
	}
i:
	m.G0 = b + 432
	return
f:
	Fn3714(m, 42, 58704)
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
g:
	aw = Fn3716(m, t, 72)
	a = m.M
	e = aw
	goto h
n:
	Fn3714(m, 42, 49120)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn3714(m, 42, 52216)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn3714(m, 42, 54920)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = o
	goto d
k:
	if c&4398046511104 != 0 {
		w = b + 416
		*(*int64)(unsafe.Add(a, uint32(w)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(w))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto d
e:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aM != 11 {
		goto n
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = f
	ag = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	Fn1601(m, b+400, b+64, b+48, b+32)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2226(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aV, b, Z, aW, aX, aY, c, aZ, B, d, aa, ab, ac, a0, e, n int32
	var a1, a2, a3, C, a4, ad, D, p, a5, a6, ae, a7, a8, a9, ba, af int32
	var ag, E, q, bb, bc, bd, ah, be, f, o, bf, bg, bh, F, bi, ai int32
	var G, r, bj, bk, aj, bl, bm, bn, bo, g, ak, al, H, I, s, t int32
	var u, bp, am, bq, an, br, bs, J, K, ao, L, N, ap, bt, aq, O int32
	var ar, bu, bv, bw, bx, by, bz int32
	var v, bA, bB, bC, bD, bE, bF, bG, bH, bI, as, P, bJ, bK, at, au int64
	var Q, av, R, aw, ax, w, ay, az, aA, bL, bM, bN, aB, S, bO, bP int64
	var aC, aD, T, aE, U, aF, aG, x, aH, aI, aJ, bQ, bR, bS, bT, bU int64
	var aK, bV, bW, bX, aL, bY int64
	var bZ, b0, aM, aN, V, b1, b2, h, W, aO, aP, i, b3, b4, j, X float64
	var aQ, aR, k, l, aS, y, aT, z, A, Y, aU float64
	_, _, _, _, _, _ = a2, a7, ba, bg, bl, bo
	aV = m.G0
	b = aV - 144
	m.G0 = b
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = v
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch Z {
	case 0:
		goto n
	case 1, 2, 3, 4, 5, 6:
		goto b
	case 7:
		goto o
	default:
	}
	if Z != 67 {
		goto b
	}
	bZ = *(*float64)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, _consts[1]))
	V = bZ
	O = aW
f:
	ar = *(*int32)(unsafe.Add(a, uint32(O+base.I32_trunc_sat_f64_u(V))))
	bu = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bu != 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l3))) = base.F64_convert_i32_s(ar)
p:
	bv = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bv != 1 {
		goto q
	}
	b1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	h = b1
r:
	W = float64(0)
	if base.F64_gt(h, W)|base.F64_lt(h, W) != 1 {
		i = W
		goto c
	}
	if base.F64_ne(base.F64_abs(h), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto s
	}
	i = h
c:
	bx = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bx != 1 {
		goto t
	}
	b3 = *(*float64)(unsafe.Add(a, uint32(l3)))
	j = b3
u:
	X = float64(0)
	if base.F64_gt(j, X)|base.F64_lt(j, X) != 1 {
		k = X
		goto d
	}
	if base.F64_ne(base.F64_abs(j), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto v
	}
	k = j
d:
	l = base.F64_convert_i32_s(ar)
	if base.F64_lt(i, float64(0)) == 0 {
		y = i
		goto g
	}
	aS = base.F64_add(i, l)
	if base.F64_lt(aS, float64(0)) == 0 {
		y = aS
		goto g
	}
	y = float64(0)
g:
	if base.F64_lt(k, float64(0)) == 0 {
		z = k
		goto h
	}
	aT = base.F64_add(k, l)
	if base.F64_lt(aT, float64(0)) == 0 {
		z = aT
		goto h
	}
	z = float64(0)
h:
	aK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aK
	if base.F64_gt(y, l) != 0 {
		goto w
	}
	A = y
x:
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = A
	if base.F64_gt(z, l) != 0 {
		goto y
	}
	Y = z
z:
	if base.F64_gt(A, Y) != 0 {
		goto A
	}
	aU = Y
B:
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = aU
	bV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bX
	aL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aL
	bY = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aL
	Fn2176(m, l0, b+32, b+16, b)
	a = m.M
	m.G0 = b + 144
	return
C:
	Fn3714(m, 42, 5944)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bA&4294967167 != 67 {
		goto D
	}
	bB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bC
E:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l1))) = bG
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	aM = *(*float64)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aZ != 195 {
		V = aM
		O = c
		goto f
	}
	B = base.I32_trunc_sat_f64_u(aM)
	d = *(*int32)(unsafe.Add(a, uint32(c+B)))
	aa = d << 1
	ab = aa + 6
	if uint32(ab) < 8193 {
		goto F
	}
	ac = 67
	a0 = m.G0
	e = a0 - 32
	m.G0 = e
	n = ab
i:
	a1 = *(*int32)(unsafe.Add(a, _consts[132]))
	if a1 != 0 {
		goto G
	}
	Fn3718(m)
	a = m.M
	goto i
o:
	b0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(b0) == 0 {
		goto C
	}
	goto b
n:
	Fn3714(m, 42, 5944)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
D:
	bD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bE
	Fn1516(m, b+128, b+80)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto E
e:
	*(*int32)(unsafe.Add(a, uint32(c+g))) = d
	if d == 0 {
		goto j
	}
	ak = d & 3
	if uint32(d) < 4 {
		K = 0
		goto H
	}
	al = 0
	H = g
	I = B
I:
	s = c + H
	t = 4
	u = c + I
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(u+t))))
	*(*uint16)(unsafe.Add(a, uint32(s+t))) = uint16(bp)
	am = 6
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(u+5))))
	*(*uint16)(unsafe.Add(a, uint32(s+am))) = uint16(bq)
	an = 8
	br = int32(*(*uint8)(unsafe.Add(a, uint32(u+am))))
	*(*uint16)(unsafe.Add(a, uint32(s+an))) = uint16(br)
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(u+7))))
	*(*uint16)(unsafe.Add(a, uint32(s+10))) = uint16(bs)
	J = al + t
	if d&-4 != J {
		al = J
		H = H + an
		I = I + t
		goto I
	}
	if ak == 0 {
		goto j
	}
	K = J
H:
	ao = 4
	L = K + B + c + ao
	N = g + K<<1 + c + ao
	ap = ak
J:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	*(*uint16)(unsafe.Add(a, uint32(N))) = uint16(bt)
	aq = ap + -1
	if aq != 0 {
		L = L + 1
		N = N + 2
		ap = aq
		goto J
	}
j:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 67
	aN = base.F64_convert_i32_u(g)
	*(*float64)(unsafe.Add(a, uint32(l1))) = aN
	V = aN
	O = c
	goto f
F:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aa+13)>>3))+uint32(_consts[109]))))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(af<<1)+uint32(_consts[5]))))
	E = af * 12
	q = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[6])))
	bb = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[7])))
	if uint32(bb) <= uint32(q) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[6]))) = q + ag
	bc = *(*int32)(unsafe.Add(a, _consts[8]))
	bd = 67
	*(*uint8)(unsafe.Add(a, uint32(bc+int32(uint32(q)>>4)))) = uint8(bd)
	g = q
	goto e
L:
	g = ae
	goto e
M:
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = a8
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	bL = *(*int64)(unsafe.Add(a, _consts[134]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(bL) >> 20)
	a9 = *(*int32)(unsafe.Add(a, _consts[135]))
	ba = Fn3688(m, a9, 33562026, e)
	a = m.M
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.G0 = e + 32
	goto L
N:
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[6]))) = p + ad
	a6 = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(a6+int32(uint32(p)>>4)))) = uint8(ac)
	ae = p
	goto k
G:
	a2 = 0
	bH = *(*int64)(unsafe.Add(a, _consts[136]))
	bI = *(*int64)(unsafe.Add(a, _consts[137]))
	as = bH + bI
	P = int64(*(*uint32)(unsafe.Add(a, _consts[138])))
	bJ = *(*int64)(unsafe.Add(a, _consts[139]))
	if bJ < 51 {
		R = P
		goto O
	}
	bK = *(*int64)(unsafe.Add(a, _consts[140]))
	at = bK << 1
	au = 134217728
	if at < au {
		goto P
	}
	Q = au
Q:
	if P < Q {
		goto R
	}
	av = P
S:
	R = av
O:
	aw = 134217728
	ax = int64(*(*uint32)(unsafe.Add(a, _consts[133])))
	if uint64(ax) < uint64(aw) {
		goto T
	}
	w = 0
U:
	ay = 1048576
	if uint64(ay) < uint64(w) {
		goto V
	}
	az = ay
W:
	if uint64(w) < uint64(R) {
		goto X
	}
	aA = R
Y:
	if as < aA {
		goto Z
	}
	*(*int64)(unsafe.Add(a, _consts[136])) = 0
	Fn3737(m, as)
	a = m.M
Z:
	if uint32(n) < 8193 {
		goto aa
	}
	a3 = Fn3738(m, n, ac)
	a = m.M
	ae = a3
	goto k
P:
	Q = at
	goto Q
R:
	av = Q
	goto S
T:
	w = int64(uint64(aw-ax) >> 2)
	goto U
V:
	az = w
	goto W
X:
	aA = az
	goto Y
aa:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+7)>>3))+uint32(_consts[109]))))
	a4 = Fn3736(m, C)
	a = m.M
	if a4 == 0 {
		goto M
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[5]))))
	D = C * 12
	p = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[6])))
	a5 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[7])))
	if uint32(a5) <= uint32(p) {
		n = ad
		goto i
	}
	goto N
K:
	ah = 67
	be = m.G0
	f = be - 32
	m.G0 = f
	o = ag
l:
	bf = *(*int32)(unsafe.Add(a, _consts[132]))
	if bf != 0 {
		goto ab
	}
	Fn3718(m)
	a = m.M
	goto l
ac:
	g = aj
	goto e
ad:
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = bm
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	bQ = *(*int64)(unsafe.Add(a, _consts[134]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(bQ) >> 20)
	bn = *(*int32)(unsafe.Add(a, _consts[135]))
	bo = Fn3688(m, bn, 33562026, f)
	a = m.M
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.G0 = f + 32
	goto ac
ae:
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[6]))) = r + ai
	bk = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(bk+int32(uint32(r)>>4)))) = uint8(ah)
	aj = r
	goto m
ab:
	bg = 0
	bM = *(*int64)(unsafe.Add(a, _consts[136]))
	bN = *(*int64)(unsafe.Add(a, _consts[137]))
	aB = bM + bN
	S = int64(*(*uint32)(unsafe.Add(a, _consts[138])))
	bO = *(*int64)(unsafe.Add(a, _consts[139]))
	if bO < 51 {
		U = S
		goto af
	}
	bP = *(*int64)(unsafe.Add(a, _consts[140]))
	aC = bP << 1
	aD = 134217728
	if aC < aD {
		goto ag
	}
	T = aD
ah:
	if S < T {
		goto ai
	}
	aE = S
aj:
	U = aE
af:
	aF = 134217728
	aG = int64(*(*uint32)(unsafe.Add(a, _consts[133])))
	if uint64(aG) < uint64(aF) {
		goto ak
	}
	x = 0
al:
	aH = 1048576
	if uint64(aH) < uint64(x) {
		goto am
	}
	aI = aH
an:
	if uint64(x) < uint64(U) {
		goto ao
	}
	aJ = U
ap:
	if aB < aJ {
		goto aq
	}
	*(*int64)(unsafe.Add(a, _consts[136])) = 0
	Fn3737(m, aB)
	a = m.M
aq:
	if uint32(o) < 8193 {
		goto ar
	}
	bh = Fn3738(m, o, ah)
	a = m.M
	aj = bh
	goto m
ag:
	T = aC
	goto ah
ai:
	aE = T
	goto aj
ak:
	x = int64(uint64(aF-aG) >> 2)
	goto al
am:
	aI = x
	goto an
ao:
	aJ = aI
	goto ap
ar:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[109]))))
	bi = Fn3736(m, F)
	a = m.M
	if bi == 0 {
		goto ad
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[5]))))
	G = F * 12
	r = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[6])))
	bj = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[7])))
	if uint32(bj) <= uint32(r) {
		o = ai
		goto l
	}
	goto ae
q:
	bR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bS
	Fn1524(m, b+128, b+64)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+128))
	h = b2
	goto r
s:
	aO = float64(0)
	aP = base.F64_trunc(h)
	if base.F64_eq(aP, aO) != 0 {
		i = aO
		goto c
	}
	i = aP
	goto c
t:
	bT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bU
	Fn1524(m, b+128, b+48)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	b4 = *(*float64)(unsafe.Add(a, uint32(b)+128))
	j = b4
	goto u
v:
	aQ = float64(0)
	aR = base.F64_trunc(j)
	if base.F64_eq(aR, aQ) != 0 {
		k = aQ
		goto d
	}
	k = aR
	goto d
w:
	A = l
	goto x
y:
	Y = l
	goto z
A:
	aU = A
	goto B
}
func Fn2228(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bI, b, ax, bJ, bK, bL, f, bM, N, h, ay, az, aA, bN, i, r int32
	var bO, bP, bQ, O, bR, aB, P, v, bS, bT, aC, bU, bV, bW, bX, aD int32
	var aE, Q, w, bY, bZ, b0, aF, b1, j, s, b2, b3, b4, R, b5, aG int32
	var S, x, b6, b7, aH, b8, b9, ca, cb, k, aI, aJ, T, U, y, z int32
	var A, cc, aK, cd, aL, ce, cf, V, W, aM, X, Y, aN, cg, aO, l int32
	var B, aP, c, aQ, Z, aa, g, d, aR, ch, ab, ac, e, aS, n, o int32
	var C, ad, ae, D, aT, aU, ci, p, t, cj, ck, cl, af, cm, aV, ag int32
	var E, cn, co, aW, cp, cq, cr, cs, aX, aY, ah, F, ct, cu, cv, aZ int32
	var cw, q, u, cx, cy, cz, ai, cA, a0, aj, G, cB, cC, a1, cD, cE int32
	var cF, cG, H, a2, a3, a4, a5, a6 int32
	var cH, cI, a7, ak float64
	var cJ, cK, cL, cM, cN, cO, cP, cQ, cR, a8, al, cS, cT, a9, ba, am int64
	var bb, an, bc, bd, I, be, bf, bg, cU, cV, cW, bh, ao, cX, cY, bi int64
	var bj, ap, bk, aq, bl, bm, J, bn, bo, bp, cZ, c0, c1, bq, ar, c2 int64
	var c3, br, bs, as, bt, at, bu, bv, K, bw, bx, by, c4, c5, c6, bz int64
	var au, c7, c8, bA, bB, av, bC, aw, bD, bE, L, bF, bG, bH, c9 int64
	_, _, _, _, _, _, _, _, _, _, _, _ = bP, bU, bX, b3, b8, cb, ck, cp, cs, cy, cD, cG
	bI = m.G0
	b = bI - 32
	m.G0 = b
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch ax {
	case 0:
		goto t
	case 1, 2, 3, 4, 5, 6:
		goto c
	case 7:
		goto u
	default:
	}
	if ax != 67 {
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[1]))
	cH = *(*float64)(unsafe.Add(a, uint32(l1)))
	l = bJ
	ak = cH
h:
	B = base.I32_trunc_sat_f64_u(ak)
	aP = l + B
	c = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1 <= c {
		goto v
	}
	n = 0
	o = c
d:
	if n != 0 {
		C = n
		ad = o
		goto i
	}
	if o == c {
		a6 = B
		goto j
	}
	C = n
	ad = o
i:
	ae = ad - C
	D = ae << 1
	aT = D + 6
	if uint32(aT) < 8193 {
		goto w
	}
	aU = 67
	ci = m.G0
	p = ci - 32
	m.G0 = p
	t = aT
k:
	cj = *(*int32)(unsafe.Add(a, _consts[132]))
	if cj != 0 {
		goto x
	}
	Fn3718(m)
	a = m.M
	goto k
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(a6)
	m.G0 = b + 32
	return
y:
	if g < c {
		goto z
	}
	n = g
	o = c
	goto d
A:
	Fn3714(m, 42, 50816)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cJ&4294967167 != 67 {
		goto B
	}
	cK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cL
C:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l1))) = cP
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	a7 = *(*float64)(unsafe.Add(a, uint32(l1)))
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bM != 195 {
		l = f
		ak = a7
		goto h
	}
	N = base.I32_trunc_sat_f64_u(a7)
	h = *(*int32)(unsafe.Add(a, uint32(f+N)))
	ay = h << 1
	az = ay + 6
	if uint32(az) < 8193 {
		goto D
	}
	aA = 67
	bN = m.G0
	i = bN - 32
	m.G0 = i
	r = az
l:
	bO = *(*int32)(unsafe.Add(a, _consts[132]))
	if bO != 0 {
		goto E
	}
	Fn3718(m)
	a = m.M
	goto l
u:
	cI = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(cI) == 0 {
		goto A
	}
	goto c
t:
	Fn3714(m, 42, 50816)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return
B:
	cM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cN
	Fn1516(m, b+16, b)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto e
	}
	goto C
f:
	*(*int32)(unsafe.Add(a, uint32(f+k))) = h
	if h == 0 {
		goto m
	}
	aI = h & 3
	if uint32(h) < 4 {
		W = 0
		goto F
	}
	aJ = 0
	T = k
	U = N
G:
	y = f + T
	z = 4
	A = f + U
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(A+z))))
	*(*uint16)(unsafe.Add(a, uint32(y+z))) = uint16(cc)
	aK = 6
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(A+5))))
	*(*uint16)(unsafe.Add(a, uint32(y+aK))) = uint16(cd)
	aL = 8
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(A+aK))))
	*(*uint16)(unsafe.Add(a, uint32(y+aL))) = uint16(ce)
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(A+7))))
	*(*uint16)(unsafe.Add(a, uint32(y+10))) = uint16(cf)
	V = aJ + z
	if h&-4 != V {
		aJ = V
		T = T + aL
		U = U + z
		goto G
	}
	if aI == 0 {
		goto m
	}
	W = V
F:
	aM = 4
	X = W + N + f + aM
	Y = k + W<<1 + f + aM
	aN = aI
H:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	*(*uint16)(unsafe.Add(a, uint32(Y))) = uint16(cg)
	aO = aN + -1
	if aO != 0 {
		X = X + 1
		Y = Y + 2
		aN = aO
		goto H
	}
m:
	l = f
	ak = base.F64_convert_i32_u(k)
	goto h
D:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ay+13)>>3))+uint32(_consts[109]))))
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(aD<<1)+uint32(_consts[5]))))
	Q = aD * 12
	w = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[6])))
	bY = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[7])))
	if uint32(bY) <= uint32(w) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[6]))) = w + aE
	bZ = *(*int32)(unsafe.Add(a, _consts[8]))
	b0 = 67
	*(*uint8)(unsafe.Add(a, uint32(bZ+int32(uint32(w)>>4)))) = uint8(b0)
	k = w
	goto f
J:
	k = aC
	goto f
K:
	bU = 0
	bV = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, uint32(i+16))) = bV
	*(*int32)(unsafe.Add(a, uint32(i))) = r
	cU = *(*int64)(unsafe.Add(a, _consts[134]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = int64(uint64(cU) >> 20)
	bW = *(*int32)(unsafe.Add(a, _consts[135]))
	bX = Fn3688(m, bW, 33562026, i)
	a = m.M
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = i + 32
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[6]))) = v + aB
	bT = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(bT+int32(uint32(v)>>4)))) = uint8(aA)
	aC = v
	goto n
E:
	bP = 0
	cQ = *(*int64)(unsafe.Add(a, _consts[136]))
	cR = *(*int64)(unsafe.Add(a, _consts[137]))
	a8 = cQ + cR
	al = int64(*(*uint32)(unsafe.Add(a, _consts[138])))
	cS = *(*int64)(unsafe.Add(a, _consts[139]))
	if cS < 51 {
		an = al
		goto M
	}
	cT = *(*int64)(unsafe.Add(a, _consts[140]))
	a9 = cT << 1
	ba = 134217728
	if a9 < ba {
		goto N
	}
	am = ba
O:
	if al < am {
		goto P
	}
	bb = al
Q:
	an = bb
M:
	bc = 134217728
	bd = int64(*(*uint32)(unsafe.Add(a, _consts[133])))
	if uint64(bd) < uint64(bc) {
		goto R
	}
	I = 0
S:
	be = 1048576
	if uint64(be) < uint64(I) {
		goto T
	}
	bf = be
U:
	if uint64(I) < uint64(an) {
		goto V
	}
	bg = an
W:
	if a8 < bg {
		goto X
	}
	*(*int64)(unsafe.Add(a, _consts[136])) = 0
	Fn3737(m, a8)
	a = m.M
X:
	if uint32(r) < 8193 {
		goto Y
	}
	bQ = Fn3738(m, r, aA)
	a = m.M
	aC = bQ
	goto n
N:
	am = a9
	goto O
P:
	bb = am
	goto Q
R:
	I = int64(uint64(bc-bd) >> 2)
	goto S
T:
	bf = I
	goto U
V:
	bg = bf
	goto W
Y:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r+7)>>3))+uint32(_consts[109]))))
	bR = Fn3736(m, O)
	a = m.M
	if bR == 0 {
		goto K
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1)+uint32(_consts[5]))))
	P = O * 12
	v = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[6])))
	bS = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[7])))
	if uint32(bS) <= uint32(v) {
		r = aB
		goto l
	}
	goto L
I:
	aF = 67
	b1 = m.G0
	j = b1 - 32
	m.G0 = j
	s = aE
o:
	b2 = *(*int32)(unsafe.Add(a, _consts[132]))
	if b2 != 0 {
		goto Z
	}
	Fn3718(m)
	a = m.M
	goto o
aa:
	k = aH
	goto f
ab:
	b8 = 0
	b9 = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, uint32(j+16))) = b9
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	cZ = *(*int64)(unsafe.Add(a, _consts[134]))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = int64(uint64(cZ) >> 20)
	ca = *(*int32)(unsafe.Add(a, _consts[135]))
	cb = Fn3688(m, ca, 33562026, j)
	a = m.M
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = j + 32
	goto aa
ac:
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[6]))) = x + aG
	b7 = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(b7+int32(uint32(x)>>4)))) = uint8(aF)
	aH = x
	goto p
Z:
	b3 = 0
	cV = *(*int64)(unsafe.Add(a, _consts[136]))
	cW = *(*int64)(unsafe.Add(a, _consts[137]))
	bh = cV + cW
	ao = int64(*(*uint32)(unsafe.Add(a, _consts[138])))
	cX = *(*int64)(unsafe.Add(a, _consts[139]))
	if cX < 51 {
		aq = ao
		goto ad
	}
	cY = *(*int64)(unsafe.Add(a, _consts[140]))
	bi = cY << 1
	bj = 134217728
	if bi < bj {
		goto ae
	}
	ap = bj
af:
	if ao < ap {
		goto ag
	}
	bk = ao
ah:
	aq = bk
ad:
	bl = 134217728
	bm = int64(*(*uint32)(unsafe.Add(a, _consts[133])))
	if uint64(bm) < uint64(bl) {
		goto ai
	}
	J = 0
aj:
	bn = 1048576
	if uint64(bn) < uint64(J) {
		goto ak
	}
	bo = bn
al:
	if uint64(J) < uint64(aq) {
		goto am
	}
	bp = aq
an:
	if bh < bp {
		goto ao
	}
	*(*int64)(unsafe.Add(a, _consts[136])) = 0
	Fn3737(m, bh)
	a = m.M
ao:
	if uint32(s) < 8193 {
		goto ap
	}
	b4 = Fn3738(m, s, aF)
	a = m.M
	aH = b4
	goto p
ae:
	ap = bi
	goto af
ag:
	bk = ap
	goto ah
ai:
	J = int64(uint64(bl-bm) >> 2)
	goto aj
ak:
	bo = J
	goto al
am:
	bp = bo
	goto an
ap:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s+7)>>3))+uint32(_consts[109]))))
	b5 = Fn3736(m, R)
	a = m.M
	if b5 == 0 {
		goto ab
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[5]))))
	S = R * 12
	x = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[6])))
	b6 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[7])))
	if uint32(b6) <= uint32(x) {
		s = aG
		goto o
	}
	goto ac
v:
	aQ = 2147483647
	if uint32(B) < uint32(aQ) {
		goto aq
	}
	Z = aQ
ar:
	aa = Z + l + 4
	g = 0
as:
	d = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	if d == 65279 {
		goto a
	}
	if d == 12288 {
		goto a
	}
	if d == 8287 {
		goto a
	}
	if d == 8239 {
		goto a
	}
	if d&65534 == 8232 {
		goto a
	}
	if uint32((d+-8192)&65535) < 11 {
		goto a
	}
	if d == 5760 {
		goto a
	}
	if uint32((d+-9)&65535) < 5 {
		goto a
	}
	if d&65407 != 32 {
		goto y
	}
a:
	aR = g + 1
	if c != aR {
		aa = aa + 2
		g = aR
		goto as
	}
	C = c
	ad = c
	goto i
aq:
	Z = B
	goto ar
z:
	ab = Z + c<<1 + l + 2
	ac = c
at:
	e = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	if e == 65279 {
		goto b
	}
	if e == 12288 {
		goto b
	}
	if e == 8287 {
		goto b
	}
	if e == 8239 {
		goto b
	}
	if e&65534 == 8232 {
		goto b
	}
	if uint32((e+-8192)&65535) < 11 {
		goto b
	}
	if e == 5760 {
		goto b
	}
	if uint32((e+-9)&65535) < 5 {
		goto b
	}
	if e&65407 != 32 {
		n = g
		o = ac
		goto d
	}
b:
	aS = ac + -1
	if g < aS {
		ab = ab + -2
		ac = aS
		goto at
	}
	n = g
	o = g
	goto d
g:
	a2 = l + H
	if D == 0 {
		goto au
	}
	a3 = 4
	base.MemoryCopy(m, a2+a3, aP+C<<1+a3, D)
au:
	a4 = 0
	if a4 < ae {
		goto av
	}
	a5 = a4
aw:
	*(*int32)(unsafe.Add(a, uint32(a2))) = a5
	a6 = H
	goto j
w:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(D+13)>>3))+uint32(_consts[109]))))
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(aX<<1)+uint32(_consts[5]))))
	ah = aX * 12
	F = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[6])))
	ct = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[7])))
	if uint32(ct) <= uint32(F) {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[6]))) = F + aY
	cu = *(*int32)(unsafe.Add(a, _consts[8]))
	cv = 67
	*(*uint8)(unsafe.Add(a, uint32(cu+int32(uint32(F)>>4)))) = uint8(cv)
	H = F
	goto g
ay:
	H = aW
	goto g
az:
	cp = 0
	cq = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, uint32(p+16))) = cq
	*(*int32)(unsafe.Add(a, uint32(p))) = t
	c4 = *(*int64)(unsafe.Add(a, _consts[134]))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = int64(uint64(c4) >> 20)
	cr = *(*int32)(unsafe.Add(a, _consts[135]))
	cs = Fn3688(m, cr, 33562026, p)
	a = m.M
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.G0 = p + 32
	goto ay
aA:
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[6]))) = E + aV
	co = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(co+int32(uint32(E)>>4)))) = uint8(aU)
	aW = E
	goto q
x:
	ck = 0
	c0 = *(*int64)(unsafe.Add(a, _consts[136]))
	c1 = *(*int64)(unsafe.Add(a, _consts[137]))
	bq = c0 + c1
	ar = int64(*(*uint32)(unsafe.Add(a, _consts[138])))
	c2 = *(*int64)(unsafe.Add(a, _consts[139]))
	if c2 < 51 {
		at = ar
		goto aB
	}
	c3 = *(*int64)(unsafe.Add(a, _consts[140]))
	br = c3 << 1
	bs = 134217728
	if br < bs {
		goto aC
	}
	as = bs
aD:
	if ar < as {
		goto aE
	}
	bt = ar
aF:
	at = bt
aB:
	bu = 134217728
	bv = int64(*(*uint32)(unsafe.Add(a, _consts[133])))
	if uint64(bv) < uint64(bu) {
		goto aG
	}
	K = 0
aH:
	bw = 1048576
	if uint64(bw) < uint64(K) {
		goto aI
	}
	bx = bw
aJ:
	if uint64(K) < uint64(at) {
		goto aK
	}
	by = at
aL:
	if bq < by {
		goto aM
	}
	*(*int64)(unsafe.Add(a, _consts[136])) = 0
	Fn3737(m, bq)
	a = m.M
aM:
	if uint32(t) < 8193 {
		goto aN
	}
	cl = Fn3738(m, t, aU)
	a = m.M
	aW = cl
	goto q
aC:
	as = br
	goto aD
aE:
	bt = as
	goto aF
aG:
	K = int64(uint64(bu-bv) >> 2)
	goto aH
aI:
	bx = K
	goto aJ
aK:
	by = bx
	goto aL
aN:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t+7)>>3))+uint32(_consts[109]))))
	cm = Fn3736(m, af)
	a = m.M
	if cm == 0 {
		goto az
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(af<<1)+uint32(_consts[5]))))
	ag = af * 12
	E = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[6])))
	cn = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[7])))
	if uint32(cn) <= uint32(E) {
		t = aV
		goto k
	}
	goto aA
ax:
	aZ = 67
	cw = m.G0
	q = cw - 32
	m.G0 = q
	u = aY
r:
	cx = *(*int32)(unsafe.Add(a, _consts[132]))
	if cx != 0 {
		goto aO
	}
	Fn3718(m)
	a = m.M
	goto r
aP:
	H = a1
	goto g
aQ:
	cD = 0
	cE = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, uint32(q+16))) = cE
	*(*int32)(unsafe.Add(a, uint32(q))) = u
	c9 = *(*int64)(unsafe.Add(a, _consts[134]))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = int64(uint64(c9) >> 20)
	cF = *(*int32)(unsafe.Add(a, _consts[135]))
	cG = Fn3688(m, cF, 33562026, q)
	a = m.M
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.G0 = q + 32
	goto aP
aR:
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[6]))) = G + a0
	cC = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(cC+int32(uint32(G)>>4)))) = uint8(aZ)
	a1 = G
	goto s
aO:
	cy = 0
	c5 = *(*int64)(unsafe.Add(a, _consts[136]))
	c6 = *(*int64)(unsafe.Add(a, _consts[137]))
	bz = c5 + c6
	au = int64(*(*uint32)(unsafe.Add(a, _consts[138])))
	c7 = *(*int64)(unsafe.Add(a, _consts[139]))
	if c7 < 51 {
		aw = au
		goto aS
	}
	c8 = *(*int64)(unsafe.Add(a, _consts[140]))
	bA = c8 << 1
	bB = 134217728
	if bA < bB {
		goto aT
	}
	av = bB
aU:
	if au < av {
		goto aV
	}
	bC = au
aW:
	aw = bC
aS:
	bD = 134217728
	bE = int64(*(*uint32)(unsafe.Add(a, _consts[133])))
	if uint64(bE) < uint64(bD) {
		goto aX
	}
	L = 0
aY:
	bF = 1048576
	if uint64(bF) < uint64(L) {
		goto aZ
	}
	bG = bF
a0:
	if uint64(L) < uint64(aw) {
		goto a1
	}
	bH = aw
a2:
	if bz < bH {
		goto a3
	}
	*(*int64)(unsafe.Add(a, _consts[136])) = 0
	Fn3737(m, bz)
	a = m.M
a3:
	if uint32(u) < 8193 {
		goto a4
	}
	cz = Fn3738(m, u, aZ)
	a = m.M
	a1 = cz
	goto s
aT:
	av = bA
	goto aU
aV:
	bC = av
	goto aW
aX:
	L = int64(uint64(bD-bE) >> 2)
	goto aY
aZ:
	bG = L
	goto a0
a1:
	bH = bG
	goto a2
a4:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u+7)>>3))+uint32(_consts[109]))))
	cA = Fn3736(m, ai)
	a = m.M
	if cA == 0 {
		goto aQ
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(ai<<1)+uint32(_consts[5]))))
	aj = ai * 12
	G = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[6])))
	cB = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[7])))
	if uint32(cB) <= uint32(G) {
		u = a0
		goto r
	}
	goto aR
av:
	a5 = ae
	goto aw
}
func Fn2244(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, h, i, d, E, F, j, k, G, H, l, n, I, J, o, K int64
	var L, N, O, P, p, q, e, Q, R, r, s, S, T, U, V, t int64
	var u, W, X, Y, Z, v, aa, ab, ac, ad, ae, af, ag int64
	var ah, b, w, ai, aj, ak, x, al, am, an, f, y, ao, ap, aq, z int32
	var ar, as, at, g, au int32
	var A, B, av, C, D, aw float64
	c = 0
	ah = m.G0
	b = ah - 368
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = h
	i = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = i
	d = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	A = *(*float64)(unsafe.Add(a, uint32(l2)))
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = i
	w = Fn3821(m, b+240, b+224)
	a = m.M
	if w != 2 {
		x = w
		goto e
	}
	if base.B2i32(d != 2)&base.B2i32(d != 1) != 0 {
		goto c
	}
	if d == 2 {
		goto f
	}
	B = A
g:
	if base.F64_ne(B, float64(0)) != 0 {
		goto c
	}
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+2856))
	x = base.B2i32(ak == ai)
e:
	if x == 0 {
		goto c
	}
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = j
	k = 4658604378607845376
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = k
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	Fn1787(m, b+320, b+208, b+192, 1769632442)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
h:
	o = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = o
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = K
	if base.I32_wrap_i64(o) != 6 {
		goto i
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = P
	Fn2485(m, l0, b+144, b+128)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f&-129 == 67 {
		goto b
	}
	if f < 6 {
		goto b
	}
	av = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.B2i32(f == 7)&base.B2i32(base.I32_trunc_sat_f64_u(av) == 0) != 0 {
		goto b
	}
i:
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = p
	q = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = q
	e = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	C = *(*float64)(unsafe.Add(a, uint32(l2)))
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = q
	y = Fn3821(m, b+112, b+96)
	a = m.M
	if y != 2 {
		z = y
		goto j
	}
	if base.B2i32(e != 2)&base.B2i32(e != 1) != 0 {
		goto d
	}
	if e == 2 {
		goto k
	}
	D = C
l:
	if base.F64_ne(D, float64(0)) != 0 {
		goto d
	}
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+2856))
	z = base.B2i32(aq == ao)
j:
	if z == 0 {
		goto d
	}
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = r
	s = 4658639562979934208
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = S
	Fn1787(m, b+352, b+80, b+64, -1308455042)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = V
m:
	v = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = v
	aa = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aa
	if base.I32_wrap_i64(v) != 6 {
		goto n
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	Fn2485(m, b+352, b+16, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ag
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g&-129 == 67 {
		goto b
	}
	if g < 6 {
		goto b
	}
	aw = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.B2i32(g == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aw) == 0) != 0 {
		goto b
	}
n:
	Fn3714(m, 42, 2936)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	n = 4658639562979934208
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = n
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	Fn1787(m, b+320, b+176, b+160, -1308455042)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto h
f:
	B = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(A))
	goto g
a:
	return
b:
	m.G0 = b + 368
	return
d:
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	u = 4658604378607845376
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = u
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	Fn1787(m, b+352, b+48, b+32, 1769632442)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = Z
	goto m
k:
	D = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(C))
	goto l
}
func Fn2260(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, b, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, h, i, g, e, J, K, L, N, d, j, O, f, P int32
	var c, k, l, Q, R, n, o, S, T, U, V, W, p, X, Y, q int64
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, r, s int64
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int64
	var aC, aD float64
	t = m.G0
	b = t - 4640
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(u-(b+528)) < 131073 {
		goto c
	}
	Fn1437(m, b+528)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	c = 0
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
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = k
	l = 4690156788912226304
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = l
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = l
	Fn2482(m, b+512, b+320, b+304)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = n
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = o
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = n
	U = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = V
	Fn2477(m, b+496, b+288, b+272, b+256)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if W != 1 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 1
	aC = *(*float64)(unsafe.Add(a, uint32(b)+512))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_add(aC, float64(1))
f:
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ac
	Fn2480(m, b+480, b+208, b+192)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ae
	Fn2297(m, b+448, b+176)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ai
	Fn2383(m, b+432, b+160, b+144)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ak
	C = Fn3806(m, b+128, 373312, 2)
	a = m.M
	if C == 0 {
		goto b
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = am
	D = Fn3806(m, b+112, 372648, 12)
	a = m.M
	if D == 0 {
		goto b
	}
	r = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = r
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = s
	an = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	ap = *(*int64)(unsafe.Add(a, _consts[141]))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ap
	aq = *(*int64)(unsafe.Add(a, _consts[142]))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aq
	Fn2480(m, b+416, b+96, b+80)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if 33030144 <= uint32(b+2592) {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(F-(b+2592)) < 131073 {
		goto d
	}
	Fn1437(m, b+2592)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
d:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = au
	Fn2278(m, b+2576, b+64, b+48)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	if av != 1 {
		goto g
	}
	aD = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	if base.F64_eq(aD, float64(-1)) != 0 {
		goto b
	}
g:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = 4690157201229086720
b:
	I = 2
	h = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[5]))))
	g = h * 12
	e = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[6])))
	J = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[7])))
	if uint32(J) <= uint32(e) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[6]))) = e + i
	K = *(*int32)(unsafe.Add(a, _consts[8]))
	L = 72
	*(*uint8)(unsafe.Add(a, uint32(K+int32(uint32(e)>>4)))) = uint8(L)
	d = e
i:
	j = 0
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	f = O + d
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	aw = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ax
	Fn3788(m, d, 0, b+32)
	a = m.M
	ay = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = az
	Fn2382(m, b+336, b+16)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		aA = *(*int64)(unsafe.Add(a, uint32(b)+344))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = aA
		aB = *(*int64)(unsafe.Add(a, uint32(b)+336))
		*(*int64)(unsafe.Add(a, uint32(b))) = aB
		Fn3791(m, d, 1, b)
		a = m.M
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
		*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(d)
		m.G0 = b + 4640
		return
	}
a:
	return
e:
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = p
	X = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Y
	q = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = p
	Fn1984(m, b+464, b+240, b+224)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto f
h:
	N = Fn3716(m, i, 72)
	a = m.M
	d = N
	goto i
}
func Fn2293(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, b, E, F, n, G, H, I, o, p, J, K, q, L, N, r int32
	var O, s, P, Q, R, S, T, U, V, W, X, t, Y int32
	var e, Z, aa, d, u, ab, ac, ad, ae, v, w, af, ag, ah, ai, aj int64
	var ak, j, x, al, am, an, ao, y, ap, aq, z, ar, as int64
	var at, f, g, A, k, B, l, au, av, h, i, c, C float64
	D = m.G0
	b = D - 4336
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(E-(b+208)) < 131073 {
		goto c
	}
	Fn1437(m, b+208)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if n != 72 {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	at = *(*float64)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(G+base.I32_trunc_sat_f64_u(at))))
	g = base.F64_convert_i32_u(H)
l:
	if base.F64_ge(g, float64(5)) == 0 {
		goto d
	}
	o = base.F64_le(g, float64(8))
	if o == 0 {
		goto d
	}
	if o != 0 {
		goto m
	}
	A = float64(0)
n:
	c = A
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	C = float64(0)
	if base.F64_gt(c, C)|base.F64_lt(c, C) != 1 {
		goto o
	}
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = as
	Fn2285(m, l0, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
o:
	m.G0 = b + 4336
	return
a:
	return
e:
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 0
	if n != 195 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	au = *(*float64)(unsafe.Add(a, uint32(l1)))
	s = O + base.I32_trunc_sat_f64_u(au)
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	if P < 1 {
		goto f
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	h = base.F64_convert_i32_u(Q)
	j = 1
p:
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = h
	if 33030144 <= uint32(b+2272) {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(S-(b+2272)) < 131073 {
		goto g
	}
	Fn1437(m, b+2272)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
g:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = 4631952216750555136
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = x
	if j != x {
		goto q
	}
	if base.F64_ge(h, float64(48)) != 0 {
		goto r
	}
	i = float64(0)
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	c = i
	goto b
s:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ae
	J = Fn3820(m, b+160, b+144)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if 2 <= uint32(J) {
		goto i
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	v = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = v
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = v
	af = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = af
	q = Fn3820(m, b+128, b+112)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = base.B2i32(q < 1)
	if N == 0 {
		goto i
	}
	if q < 1 {
		goto t
	}
	B = float64(0)
u:
	c = B
	goto b
k:
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aa
	Fn2475(m, b+2272, b+176)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	d = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = 4617315517961601024
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = u
	if d != u {
		goto s
	}
	g = f
	goto l
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	p = base.F64_eq(g, float64(4))
	if p != 0 {
		goto v
	}
	k = float64(0)
w:
	*(*float64)(unsafe.Add(a, uint32(l0))) = k
	if p != 0 {
		goto e
	}
	c = k
	goto b
m:
	A = float64(1)
	goto n
v:
	k = float64(1)
	goto w
i:
	if base.I32_wrap_i64(d) == 1 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	c = float64(0)
	goto b
t:
	B = float64(1)
	goto u
x:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	r = base.I32_trunc_sat_f64_u(f)
	if r == 4 {
		goto y
	}
	l = float64(0)
z:
	*(*float64)(unsafe.Add(a, uint32(l0))) = l
	if r != 4 {
		c = l
		goto b
	}
	goto e
y:
	l = float64(1)
	goto z
f:
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aj
	Fn2472(m, b+2272, b+96, b+80)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	av = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	h = av
	j = ak
	goto p
j:
	i = base.F64_convert_i32_u(t)
	goto h
A:
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = y
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aq
	z = 4633218854145753088
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	W = Fn3820(m, b+32, b+16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	t = base.B2i32(W < 1)
	goto j
r:
	t = base.F64_le(h, float64(57))
	goto j
q:
	al = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	U = Fn3820(m, b+64, b+48)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if uint32(U) < 2 {
		goto A
	}
	i = float64(0)
	goto h
}
func Fn2377(m *base.Module) {
	a := m.M
	var R, b, q, r, l, e, S, T, U, V, f, W, s, X, t, Y int32
	var u, n, v, Z, w, aa, ab, x, ac, y, ad, z, ae, A, B, af int32
	var C, ag, ah, ai, aj, D, E, c, ak, al, am, an, ao, ap, F, G int32
	var o, g, aq, ar, as, at, d, au, H, h, I, av, aw, ax, ay, az int32
	var aA int32
	var J, aB, aC, aD, K, aE, aF, aG, L, aH, aI, aJ, p, N, aK, aL int64
	var aM, aN, aO, aP, aQ, aR, aS, O, P, Q, aT, aU, aV, aW, aX, aY int64
	var aZ, i, a0, a1, a2, a3, j, a4, a5, a6, a7, k, a8, a9, ba, bb int64
	var bc, bd int64
	var be float64
	_, _, _, _ = ab, ah, ai, ap
	R = m.G0
	b = R - 496
	m.G0 = b
	q = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[5]))))
	l = q * 12
	e = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[6])))
	S = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[7])))
	if uint32(S) <= uint32(e) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[6]))) = e + r
	T = *(*int32)(unsafe.Add(a, _consts[8]))
	U = 37
	*(*uint8)(unsafe.Add(a, uint32(T+int32(uint32(e)>>4)))) = uint8(U)
	f = e
c:
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(W+f))) = 0
	s = 0
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	t = X + f + s
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+16)) = uint8(s)
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(Y+f)+4)) = 1
	u = 0
	n = *(*int32)(unsafe.Add(a, _consts[145]))
	v = Fn3694(m, u, 6)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	w = v + Z
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(w))) = n + 137
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(v)
	J = 6
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = J
	aB = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aB
	Fn2338(m, b+464, b+272)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = 8
	aC = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, _consts[146])) = aC
	x = 0
	aD = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, _consts[147])) = aD
	ac = Fn3794(m, 480776)
	a = m.M
	*(*int64)(unsafe.Add(a, _consts[148])) = 72
	*(*float64)(unsafe.Add(a, _consts[149])) = base.F64_convert_i32_u(ac)
	y = Fn3694(m, x, 6)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	z = y + ad
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(z))) = n + 138
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(y)
	K = 6
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = K
	aE = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aE
	Fn2338(m, b+464, b+256)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, _consts[150])) = aF
	A = 0
	aG = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, _consts[151])) = aG
	B = Fn3694(m, A, 6)
	a = m.M
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	C = B + af
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(C))) = n + 139
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(B)
	L = 6
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = L
	aH = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aH
	Fn2338(m, b+464, b+240)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = 8
	aI = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, _consts[152])) = aI
	ai = 0
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, _consts[153])) = aJ
	aj = Fn3794(m, 494512)
	a = m.M
	p = 72
	*(*int64)(unsafe.Add(a, _consts[154])) = p
	*(*float64)(unsafe.Add(a, _consts[155])) = base.F64_convert_i32_u(aj)
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 6
	N = 4692282144888717312
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = N
	D = 3
	Fn1521(m, b+432, D)
	a = m.M
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	be = *(*float64)(unsafe.Add(a, uint32(b)+432))
	c = E + base.I32_trunc_sat_f64_u(be)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4692282419766624256
	ak = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(ak)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = N
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 4692282557205577728
	al = 1542
	*(*uint16)(unsafe.Add(a, uint32(c)+17)) = uint16(al)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(D)
	am = Fn3794(m, 494768)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(am)
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	aK = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aM
	Fn2030(m, b+464, b+224, 1718648, b+208)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = 0
	aN = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, _consts[156])) = aN
	ap = 8
	aO = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, _consts[157])) = aO
	Fn1521(m, b+480, 2)
	a = m.M
	aP = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, _consts[158])) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, _consts[159])) = aQ
	aR = *(*int64)(unsafe.Add(a, _consts[160]))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aR
	aS = *(*int64)(unsafe.Add(a, _consts[161]))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aS
	O = *(*int64)(unsafe.Add(a, _consts[162]))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = O
	P = *(*int64)(unsafe.Add(a, _consts[163]))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = P
	F = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[5]))))
	o = F * 12
	g = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[6])))
	aq = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[7])))
	if uint32(aq) <= uint32(g) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[6]))) = g + G
	ar = *(*int32)(unsafe.Add(a, _consts[8]))
	as = 72
	*(*uint8)(unsafe.Add(a, uint32(ar+int32(uint32(g)>>4)))) = uint8(as)
	d = g
e:
	au = 0
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	h = H + d
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 4
	I = d + 16
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	base.MemoryFill(m, H+I, int32(0), int32(32))
	av = 0
	*(*int32)(unsafe.Add(a, uint32(E+d))) = av
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(d)
	Q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Q
	aT = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aT
	aU = *(*int64)(unsafe.Add(a, _consts[123]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aU
	aV = *(*int64)(unsafe.Add(a, _consts[124]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aV
	Fn1769(m, b+416, b+192, b+176)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aZ
	Fn2485(m, b+400, b+160, b+144)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a3
	Fn2474(m, b+384, b+128, b+112, b+96)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a7
	Fn2474(m, b+368, b+80, b+64, b+48)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bb
	Fn2474(m, b+304, b+32, b+16, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, _consts[164])) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, _consts[165])) = bd
	m.G0 = b + 496
	return
b:
	V = Fn3716(m, r, 37)
	a = m.M
	f = V
	goto c
a:
	return
d:
	at = Fn3716(m, G, 72)
	a = m.M
	d = at
	goto e
}
func Fn2411(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, b, u, v, w, x, y, z, A, B, C, D, E, i, j, c int32
	var F, k, G, H, I, l, n, d, o, J, K, f int32
	var e, L, N, O, P, Q, R, S, T, g, U, V, p, q, W, X int64
	var Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, r, ak, al, am int64
	var an, ao, ap, aq, s, ar, as, at, au, av int64
	var h, aw, ax, ay, az, aA, aB float64
	t = m.G0
	b = t - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(u-(b+416)) < 131073 {
		goto c
	}
	Fn1437(m, b+416)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = N
	Fn3826(m, b+400, b+256, 2856, 1720168)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = T
	Fn2477(m, b+352, b+240, b+224, b+208)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+360))
	h = *(*float64)(unsafe.Add(a, uint32(b)+352))
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = V
	Fn3826(m, b+352, b+192, 494848, 1720240)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = p
	z = Fn3806(m, b+176, 494744, 4)
	a = m.M
	if z == 0 {
		goto d
	}
	aw = *(*float64)(unsafe.Add(a, uint32(l2)))
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Y
	Fn3826(m, b+352, b+160, 2856, 1720312)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+352))
	Z = *(*int64)(unsafe.Add(a, uint32(b)+360))
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ab
	Fn3826(m, b+368, b+144, 2856, 1720384)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = af
	Fn2406(m, b+352, b+128, b+112)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ah
	Fn2408(m, b+320, b+96)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aj
	E = Fn3806(m, b+80, 494664, 1)
	a = m.M
	i = 4
	Fn1521(m, b+336, i)
	a = m.M
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	ay = *(*float64)(unsafe.Add(a, uint32(b)+336))
	c = j + base.I32_trunc_sat_f64_u(ay)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(W)
	F = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(F)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = aw
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = h
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = ax
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = base.F64_convert_i32_s(E)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(i)
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[166])))
	if k != 0 {
		goto e
	}
	G = Fn3794(m, 494928)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(G)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	ak = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = am
	Fn2030(m, b+288, b+64, 1703744, b+48)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = b + 336
b:
	au = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = au
	av = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = av
	m.G0 = b + 2464
	return
a:
	return
d:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = h
	az = *(*float64)(unsafe.Add(a, uint32(l2)))
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ao = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ap
	Fn3826(m, b+352, b+32, 2856, 1720456)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+352))
	aq = *(*int64)(unsafe.Add(a, uint32(b)+360))
	l = 3
	Fn1521(m, b+384, l)
	a = m.M
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	aB = *(*float64)(unsafe.Add(a, uint32(b)+384))
	d = n + base.I32_trunc_sat_f64_u(aB)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(an)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(aq)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = h
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = az
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = aA
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(l)
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[167])))
	if o != 0 {
		goto f
	}
	J = Fn3794(m, 494976)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(J)
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	ar = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = at
	Fn2030(m, b+352, b+16, 1703816, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	f = b + 384
	goto b
e:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(k)
	f = b + 336
	goto b
f:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(o)
	f = b + 384
	goto b
}
func Fn3870(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
	a := m.M
	var ah, ai, e, f, aj, G, ak, al, am, an, ao, h, B, u, H, ap int64
	var aq, ar, I, J, aV, aW, K, as, i, v, at, au, L, N, aX, aY int64
	var av, O, P, aw, j, k, ax, Q, R, ay, S, T, aZ, a0, a1, a2 int64
	var w, g, U, C, V, W, X, D, Y, p, q, az, aA, Z, aa, a3 int64
	var a4, ab, ac, x, l, aB, ad, ae, a5, a6, aC, aD, aE, aF, af, aG int64
	var aH, c, d int64
	var a7, b, aI, aJ, aK, aL, aM, a8, y, aN, aO, aP, aQ, r, n, aR int32
	var s, ag, o, aS, z, aT, aU, t, E, F, A int32
	_ = a8
	ah = 0
	a7 = m.G0
	b = a7 - 96
	m.G0 = b
	ai = 9223372036854775807
	e = l4 & ai
	aI = base.B2i32(l1 == ah)
	f = l2 & ai
	aj = -9223090561878065152
	if f == ah {
		goto l
	}
	aJ = base.B2i32(uint64(f+aj) < uint64(aj))
m:
	if aJ != 0 {
		goto n
	}
	G = -9223090561878065152
	ak = e + G
	if ak == G {
		goto o
	}
	aK = base.B2i32(uint64(ak) < uint64(G))
p:
	if aK == 0 {
		goto c
	}
n:
	al = 9223090561878065152
	if f == al {
		goto q
	}
	aL = base.B2i32(uint64(f) < uint64(al))
r:
	if aL != 0 {
		goto s
	}
	c = l1
	d = l2 | 140737488355328
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	m.G0 = b + 96
	return
c:
	if e == f {
		goto t
	}
	y = base.B2i32(uint64(f) < uint64(e))
u:
	if y != 0 {
		goto v
	}
	h = l1
w:
	if y != 0 {
		goto x
	}
	B = l2
y:
	u = B & 281474976710655
	if y != 0 {
		goto z
	}
	H = l4
A:
	ap = 48
	aN = 32767
	aO = base.I32_wrap_i64(int64(uint64(H)>>(uint(ap)%64))) & aN
	aP = base.I32_wrap_i64(int64(uint64(B)>>(uint(ap)%64))) & aN
	if aP != 0 {
		K = h
		n = aP
		as = u
		goto B
	}
	aQ = b + 80
	if u != 0 {
		goto C
	}
	aq = base.I64_clz(h) + 64
D:
	r = (base.I32_wrap_i64(aq) + -15) & 255
	if r <= 63 {
		goto E
	}
	I = 0
	J = h << (uint(base.I64_extend_i32_u(r)) % 64)
d:
	*(*int64)(unsafe.Add(a, uint32(aQ))) = I
	*(*int64)(unsafe.Add(a, uint32(aQ)+8)) = J
	aV = *(*int64)(unsafe.Add(a, uint32(b)+88))
	aW = *(*int64)(unsafe.Add(a, uint32(b)+80))
	K = aW
	n = 1 - r
	as = aV
B:
	if y != 0 {
		goto F
	}
	i = l3
G:
	v = H & 281474976710655
	if aO != 0 {
		av = v
		O = i
		ag = aO
		goto H
	}
	aR = b + 64
	if v != 0 {
		goto I
	}
	at = base.I64_clz(i) + 64
J:
	s = (base.I32_wrap_i64(at) + -15) & 255
	if s <= 63 {
		goto K
	}
	L = 0
	N = i << (uint(base.I64_extend_i32_u(s)) % 64)
e:
	*(*int64)(unsafe.Add(a, uint32(aR))) = L
	*(*int64)(unsafe.Add(a, uint32(aR)+8)) = N
	aX = *(*int64)(unsafe.Add(a, uint32(b)+72))
	aY = *(*int64)(unsafe.Add(a, uint32(b)+64))
	av = aX
	O = aY
	ag = 1 - s
H:
	P = 3
	aw = 61
	j = av<<(uint(P)%64) | int64(uint64(O)>>(uint(aw)%64)) | 2251799813685248
	k = O << (uint(P) % 64)
	if n == ag {
		w = j
		g = k
		goto f
	}
	o = n - ag
	if uint32(o) <= 127 {
		goto L
	}
	w = 0
	g = 1
f:
	U = as<<(uint(P)%64) | int64(uint64(K)>>(uint(aw)%64)) | 2251799813685248
	C = K << 3
	V = B & int64(-9223372036854775807-1)
	if -1 < l4^l2 {
		goto M
	}
	W = 0
	if base.B2i32(C^g|(U^w) == W) == 0 {
		goto N
	}
	c = W
	d = W
	goto a
l:
	aJ = aI
	goto m
o:
	aK = base.B2i32(l3 == 0)
	goto p
s:
	am = 9223090561878065152
	if e == am {
		goto O
	}
	aM = base.B2i32(uint64(e) < uint64(am))
P:
	if aM != 0 {
		goto Q
	}
	c = l3
	d = l4 | 140737488355328
	goto a
q:
	aL = aI
	goto r
Q:
	if l1|(f^9223090561878065152) != 0 {
		goto R
	}
	a8 = base.B2i32(l3^l1|(l4^l2^int64(-9223372036854775807-1)) == 0)
	if l3^l1|(l4^l2^int64(-9223372036854775807-1)) == 0 {
		goto S
	}
	an = l2
T:
	if l3^l1|(l4^l2^int64(-9223372036854775807-1)) == 0 {
		goto U
	}
	ao = l1
V:
	c = ao
	d = an
	goto a
O:
	aM = base.B2i32(l3 == 0)
	goto P
R:
	if l3|(e^9223090561878065152) == 0 {
		c = l3
		d = l4
		goto a
	}
	if l1|f != 0 {
		goto W
	}
	if base.B2i32(l3|e == 0) == 0 {
		c = l3
		d = l4
		goto a
	}
	c = l3 & l1
	d = l4 & l2
	goto a
S:
	an = 9223231299366420480
	goto T
U:
	ao = 0
	goto V
W:
	if base.B2i32(l3|e == 0) == 0 {
		goto c
	}
	c = l1
	d = l2
	goto a
t:
	y = base.B2i32(uint64(l1) < uint64(l3))
	goto u
v:
	h = l3
	goto w
x:
	B = l4
	goto y
z:
	H = l2
	goto A
C:
	aq = base.I64_clz(u)
	goto D
E:
	if r == 0 {
		I = h
		J = u
		goto d
	}
	ar = base.I64_extend_i32_u(r)
	I = h << (uint(ar) % 64)
	J = int64(uint64(h)>>(uint(base.I64_extend_i32_u(0-r))%64)) | u<<(uint(ar)%64)
	goto d
F:
	i = l1
	goto G
I:
	at = base.I64_clz(v)
	goto J
K:
	if s == 0 {
		L = i
		N = v
		goto e
	}
	au = base.I64_extend_i32_u(s)
	L = i << (uint(au) % 64)
	N = int64(uint64(i)>>(uint(base.I64_extend_i32_u(0-s))%64)) | v<<(uint(au)%64)
	goto e
L:
	aS = b + 48
	z = (0 - o) & 127
	if z <= 63 {
		goto X
	}
	Q = 0
	R = k << (uint(base.I64_extend_i32_u(z)) % 64)
g:
	*(*int64)(unsafe.Add(a, uint32(aS))) = Q
	*(*int64)(unsafe.Add(a, uint32(aS)+8)) = R
	aT = b + 32
	if o <= 63 {
		goto Y
	}
	S = int64(uint64(j) >> (uint(base.I64_extend_i32_u(o)) % 64))
	T = 0
h:
	*(*int64)(unsafe.Add(a, uint32(aT))) = S
	*(*int64)(unsafe.Add(a, uint32(aT)+8)) = T
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+32))
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	w = a2
	g = aZ | base.I64_extend_i32_u(base.B2i32(a0|a1 != 0))
	goto f
X:
	if z == 0 {
		Q = k
		R = j
		goto g
	}
	ax = base.I64_extend_i32_u(z)
	Q = k << (uint(ax) % 64)
	R = int64(uint64(k)>>(uint(base.I64_extend_i32_u(0-z))%64)) | j<<(uint(ax)%64)
	goto g
Y:
	if o == 0 {
		S = k
		T = j
		goto h
	}
	ay = base.I64_extend_i32_u(o)
	S = j<<(uint(base.I64_extend_i32_u(0-o))%64) | int64(uint64(k)>>(uint(ay)%64))
	T = int64(uint64(j) >> (uint(ay) % 64))
	goto h
i:
	if 0 < F {
		goto Z
	}
	A = 4 - F
	if A <= 63 {
		goto aa
	}
	ad = int64(uint64(l) >> (uint(base.I64_extend_i32_u(A)) % 64))
	ae = 0
j:
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	a6 = *(*int64)(unsafe.Add(a, uint32(b)))
	c = a6
	d = a5 | V
	goto a
b:
	if E <= 32766 {
		x = ab
		l = ac
		F = E
		goto i
	}
	c = 0
	d = V | 9223090561878065152
	goto a
N:
	p = C - g
	q = U - w - base.I64_extend_i32_u(base.B2i32(uint64(C) < uint64(g)))
	if 2251799813685247 < uint64(q) {
		ab = p
		ac = q
		E = n
		goto b
	}
	aU = b + 16
	if q != 0 {
		goto ab
	}
	az = base.I64_clz(p) + 64
ac:
	t = base.I32_wrap_i64(az) + -12
	if t <= 63 {
		goto ad
	}
	Z = 0
	aa = p << (uint(base.I64_extend_i32_u(t)) % 64)
k:
	*(*int64)(unsafe.Add(a, uint32(aU))) = Z
	*(*int64)(unsafe.Add(a, uint32(aU)+8)) = aa
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	x = a4
	l = a3
	F = n - t
	goto i
M:
	X = g + C
	D = w + U + base.I64_extend_i32_u(base.B2i32(uint64(X) < uint64(g)))
	if D&4503599627370496 == 0 {
		ab = X
		ac = D
		E = n
		goto b
	}
	Y = 1
	ab = int64(uint64(X)>>(uint(Y)%64)) | D<<63 | g&Y
	ac = int64(uint64(D) >> (uint(Y) % 64))
	E = n + 1
	goto b
ab:
	az = base.I64_clz(q)
	goto ac
ad:
	if t == 0 {
		Z = p
		aa = q
		goto k
	}
	aA = base.I64_extend_i32_u(t)
	Z = p << (uint(aA) % 64)
	aa = int64(uint64(p)>>(uint(base.I64_extend_i32_u(0-t))%64)) | q<<(uint(aA)%64)
	goto k
Z:
	aC = 3
	aD = int64(uint64(x)>>(uint(aC)%64)) | l<<61
	aE = x & 7
	aF = 4
	af = aD + base.I64_extend_i32_u(base.B2i32(uint64(aF) < uint64(aE)))
	aG = base.I64_extend_i32_u(base.B2i32(aE == aF)) & af & 1
	aH = aG + af
	c = aH
	d = base.I64_extend_i32_u(F)<<48 | int64(uint64(l)>>(uint(aC)%64))&281474976710655 | V + base.I64_extend_i32_u(base.B2i32(uint64(af) < uint64(aD))) + base.I64_extend_i32_u(base.B2i32(uint64(aH) < uint64(aG)))
	goto a
aa:
	if A == 0 {
		ad = x
		ae = l
		goto j
	}
	aB = base.I64_extend_i32_u(A)
	ad = l<<(uint(base.I64_extend_i32_u(0-A))%64) | int64(uint64(x)>>(uint(aB)%64))
	ae = int64(uint64(l) >> (uint(aB) % 64))
	goto j
}
