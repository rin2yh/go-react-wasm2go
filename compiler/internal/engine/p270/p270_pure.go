package p270

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p269"
	"unsafe"
)

func Fn176(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var T, b, U, V, q, c, d, W, e, l, X, r, s, t, Y, Z int32
	var u, f, aa, g, n, ab, v, w, x, ac, ad, ae, y, h, af, i int32
	var o, ag, z, A, B, ah, ai, aj, ak, C, j, al, k, p, am, D int32
	var E, F, an, ao, ap int32
	var G, aq, ar, as, at, au, av, H, I, J, K, aw, ax, ay, az, aA int64
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int64
	var aR, L, N, O, P, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, Q int64
	var R, a2, a3, a4, a5, S int64
	var a6, a7, a8, a9, ba, bb, bc, bd float64
	T = m.G0
	b = T - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(U-(b+384)) < 131073 {
		goto b
	}
	Fn8678(m, b+384)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
b:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = G
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ar
	q = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	a6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if as == 7 {
		goto g
	}
	d = q
h:
	if d == 0 {
		e = q
		goto i
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = W
i:
	if e == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[2])))
	if int32(uint32(l)>>16) != e {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	r = c + X
	s = l & 65535
	t = s << 3
	at = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = at
	a7 = *(*float64)(unsafe.Add(a, uint32(r+t+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = a7
j:
	H = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = I
	J = 4687807132563668992
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = J
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = H
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aw
	Fn9870(m, b+320, b+256, b+240, b+224)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	u = 0
	a8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ay == 7 {
		goto k
	}
	f = u
l:
	if f == 0 {
		g = u
		goto m
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = aa
m:
	if g == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[3])))
	if int32(uint32(n)>>16) != g {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	v = c + ab
	w = n & 65535
	x = w << 3
	az = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = az
	a9 = *(*float64)(unsafe.Add(a, uint32(v+x+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = a9
n:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aF
	Fn10157(m, b+336, b+192, 368, 3970104)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	aK = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aI
	Fn9870(m, b+320, b+176, b+160, b+144)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aN
	y = 0
	ba = *(*float64)(unsafe.Add(a, uint32(l2)))
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aO == 7 {
		goto o
	}
	h = y
p:
	if h == 0 {
		i = y
		goto q
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = af
q:
	if i == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[4])))
	if int32(uint32(o)>>16) != i {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	z = c + ag
	A = o & 65535
	B = A << 3
	aP = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aP
	bb = *(*float64)(unsafe.Add(a, uint32(z+B+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = bb
r:
	L = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = N
	O = 4687807132563668992
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = O
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aS
	Fn9870(m, b+320, b+112, b+96, b+80)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aV
	Fn10157(m, b+368, b+64, 98312, 3970248)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aX
	ak = Fn10129(m, b+48, 107400, 9)
	a = m.M
	if ak == 0 {
		goto s
	}
	C = 0
	bc = *(*float64)(unsafe.Add(a, uint32(l2)))
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aY == 7 {
		goto t
	}
	j = C
u:
	if j == 0 {
		k = C
		goto v
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = al
v:
	if k == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[5])))
	if int32(uint32(p)>>16) != k {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	D = c + am
	E = p & 65535
	F = E << 3
	aZ = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aZ
	bd = *(*float64)(unsafe.Add(a, uint32(D+F+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = bd
w:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a3
	Fn9881(m, b+320, b+16, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
s:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ap == 0 {
		goto x
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a5
y:
	m.G0 = b + 2432
	return
a:
	return
g:
	d = base.I32_trunc_sat_f64_u(a6)
	goto h
c:
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = av
	Fn9162(m, b+320, b+272, 241168, 3969960)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto j
k:
	f = base.I32_trunc_sat_f64_u(a8)
	goto l
d:
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aB
	Fn9162(m, b+320, b+208, 443768, 3970032)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto n
o:
	h = base.I32_trunc_sat_f64_u(ba)
	goto p
e:
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aR
	Fn9162(m, b+320, b+128, 241168, 3970176)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto r
t:
	j = base.I32_trunc_sat_f64_u(bc)
	goto u
f:
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a1
	Fn9162(m, b+320, b+32, 268064, 3970320)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto w
x:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
	goto y
}
func Fn229(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var V, b, W, X, r, c, e, Y, f, n, Z, s, t, u, aa, ab int32
	var v, g, ac, h, o, ad, w, x, y, ae, af, z, i, ag, j, p int32
	var ah, A, B, C, ai, aj, ak, D, k, al, l, q, am, E, F, G int32
	var an, ao, ap int32
	var d, aq, ar, as, at, H, I, J, K, au, av, aw, ax, ay, az, aA int64
	var aB, aC, aD, aE, aF, aG, aH, L, N, O, P, aI, aJ, aK, aL, aM int64
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, Q, R, S, T, aW, aX, aY int64
	var aZ, U int64
	var a0, a1, a2, a3, a4, a5, a6, a7 float64
	V = m.G0
	b = V - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(W-(b+416)) < 131073 {
		goto b
	}
	Fn8678(m, b+416)
	a = m.M
	X = m.ExcPending
	if X != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	r = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	a0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aq == 7 {
		goto g
	}
	e = r
h:
	if e == 0 {
		f = r
		goto i
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = Y
i:
	if f == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[6])))
	if int32(uint32(n)>>16) != f {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	s = c + Z
	t = n & 65535
	u = t << 3
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ar
	a1 = *(*float64)(unsafe.Add(a, uint32(s+u+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = a1
j:
	H = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = I
	J = 4636103972657037312
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = J
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = H
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = au
	Fn9870(m, b+336, b+256, b+240, b+224)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	v = 0
	a2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aw == 7 {
		goto k
	}
	g = v
l:
	if g == 0 {
		h = v
		goto m
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = ac
m:
	if h == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[7])))
	if int32(uint32(o)>>16) != h {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	w = c + ad
	x = o & 65535
	y = x << 3
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ax
	a3 = *(*float64)(unsafe.Add(a, uint32(w+y+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = a3
n:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aD
	Fn10157(m, b+384, b+192, 172112, 3874848)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	z = 0
	a4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aE == 7 {
		goto o
	}
	i = z
p:
	if i == 0 {
		j = z
		goto q
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = ag
q:
	if j == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[8])))
	if int32(uint32(p)>>16) != j {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	A = c + ah
	B = p & 65535
	C = B << 3
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aF
	a5 = *(*float64)(unsafe.Add(a, uint32(A+C+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = a5
r:
	L = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = N
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = O
	P = 4672774884466622464
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = L
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aI
	Fn9870(m, b+352, b+160, b+144, b+128)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aN = *(*int64)(unsafe.Add(a, uint32(l2)))
	aO = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aM
	Fn9876(m, b+336, b+112, b+96, b+80, b+64)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	D = 0
	a6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aS == 7 {
		goto s
	}
	k = D
t:
	if k == 0 {
		l = D
		goto u
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = al
u:
	if l == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[9])))
	if int32(uint32(q)>>16) != l {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	E = c + am
	F = q & 65535
	G = F << 3
	aT = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aT
	a7 = *(*float64)(unsafe.Add(a, uint32(E+G+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = a7
v:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = R
	S = 4636244710145392640
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = S
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aW
	Fn9870(m, b+336, b+32, b+16, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ap == 0 {
		goto w
	}
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aZ
x:
	m.G0 = b + 2464
	return
a:
	return
g:
	e = base.I32_trunc_sat_f64_u(a0)
	goto h
c:
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = at
	Fn9162(m, b+336, b+272, 444056, 3874704)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto j
k:
	g = base.I32_trunc_sat_f64_u(a2)
	goto l
d:
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = az
	Fn9162(m, b+336, b+208, 444120, 3874776)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto n
o:
	i = base.I32_trunc_sat_f64_u(a4)
	goto p
e:
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aH
	Fn9162(m, b+336, b+176, 444136, 3874920)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto r
s:
	k = base.I32_trunc_sat_f64_u(a6)
	goto t
f:
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aV
	Fn9162(m, b+336, b+48, 444056, 3874992)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto v
w:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
	goto x
}
func Fn309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var N, b, O, P, s, k, c, Q, t, R, S, d, T, U, V, u int32
	var W, X, Y int32
	var h, Z, aa, ab, ac, v, ad, ae, af, ag, ah, w, ai, l, n, aj int64
	var x, y, i, z, A, ak, al, am, an, ao, ap, aq, ar, as, o, at int64
	var j, B, C, D, au, p, E, F, G, H, av, q, I, J, K, L int64
	var aw, r, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int64
	var aJ, aK, aL, aM, aN, aO, e, f, g float64
	N = m.G0
	b = N - 2512
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(O-(b+464)) < 131073 {
		goto e
	}
	Fn8678(m, b+464)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
e:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = h
	Z = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aa
	aJ = *(*float64)(unsafe.Add(a, uint32(l4)))
	ab = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	s = 3
	Fn9120(m, b+416, s)
	a = m.M
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	aK = *(*float64)(unsafe.Add(a, uint32(b)+416))
	c = k + base.I32_trunc_sat_f64_u(aK)
	Q = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(ab)
	ac = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(ac)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = aJ
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681491262895816704
	aL = *(*float64)(unsafe.Add(a, uint32(b)+432))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = aL
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(s)
	t = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[10])))
	if t != 0 {
		goto i
	}
	R = Fn10115(m, 187976)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(R)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = v
	ad = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = af
	Fn9394(m, b+368, b+248, 2174424, b+232)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
j:
	d = k + l1
	aM = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = aM
	ag = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ah
	w = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = w
	ai = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ai
	Fn10157(m, b+368, b+216, 98296, 2802480)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = l
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aj
	aN = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = l
	Fn10157(m, b+368, b+200, 98312, 2802552)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = y
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = i
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = z
	A = 4681492362407444480
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	ak = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	am = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	ao = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ap
	Fn9924(m, b+368, b+184, b+168, b+152, b+136, b+120, b+104)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aq = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aq
	aO = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = aO
	ar = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = as
	u = 368
	Fn10157(m, b+u, b+88, u, 2802624)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = o
	at = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = at
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = j
	e = *(*float64)(unsafe.Add(a, uint32(b)+416))
	B = o + -1
	if 3 < uint64(B) {
		goto b
	}
	switch base.I32_wrap_i64(B) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	C = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(C) {
		goto l
	}
	D = C
m:
	p = D
f:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = p
	f = *(*float64)(unsafe.Add(a, uint32(b)+448))
	E = *(*int64)(unsafe.Add(a, uint32(b)+456))
	F = E + -1
	if 3 < uint64(F) {
		goto c
	}
	switch base.I32_wrap_i64(F) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto n
	}
	G = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(G) {
		goto o
	}
	H = G
p:
	q = H
g:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = -536561674354320
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = q
	g = *(*float64)(unsafe.Add(a, uint32(l5)))
	I = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	J = I + -1
	if 3 < uint64(J) {
		goto d
	}
	switch base.I32_wrap_i64(J) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto q
	}
	K = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(K) {
		goto r
	}
	L = K
s:
	r = L
h:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	ax = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	Fn9895(m, b+368, b+72, b+56, b+40, 5, b+264)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Y == 0 {
		goto t
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aG
	Fn10004(m, l0, b+24, b+8)
	a = m.M
u:
	m.G0 = b + 2512
	return
a:
	return
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(t)
	goto j
b:
	p = o<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
k:
	if base.F64_ge(e, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
v:
	au = Fn9997(m, e)
	a = m.M
	p = au
	goto f
l:
	D = 9221120237041090560
	goto m
c:
	q = E<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
n:
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
w:
	av = Fn9997(m, f)
	a = m.M
	q = av
	goto g
o:
	H = 9221120237041090560
	goto p
d:
	r = I<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto h
q:
	if base.F64_ge(g, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto d
	}
x:
	aw = Fn9997(m, g)
	a = m.M
	r = aw
	goto h
r:
	L = 9221120237041090560
	goto s
t:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aI
	goto u
}
func Fn480(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, b, u, v, i, w, x, j, y, k, z, A, B, C, d, f int32
	var l, D, E, F, G, H, I, J, n, K, L, e, g, N int32
	var c, h, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab int64
	var o, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, p, an, ao, ap int64
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int64
	var aG, aH, aI, aJ, aK, aL, aM, q, aN, aO, aP, aQ, aR, aS, aT, aU int64
	var aV int64
	var aW, r, s float64
	t = m.G0
	b = t - 2640
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(u-(b+592)) < 131073 {
		goto d
	}
	Fn8678(m, b+592)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if h == c {
		goto e
	}
	aW = *(*float64)(unsafe.Add(a, uint32(l2)))
	i = base.I32_trunc_sat_f64_u(aW)
	if h != 7 {
		goto h
	}
	if i == 0 {
		goto e
	}
h:
	w = *(*int32)(unsafe.Add(a, _consts[11]))
	x = Fn10113(m, w+4316, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(x)
	Fn9120(m, b+560, 2)
	a = m.M
	j = base.I32_wrap_i64(h)
	if j == 81 {
		goto i
	}
	if j != 72 {
		goto j
	}
	y = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	z = *(*int32)(unsafe.Add(a, uint32(k+i)+12))
	if z == y {
		goto k
	}
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = P
	Fn10157(m, b+528, b+240, 221528, 4378344)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	U = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = S
	Fn9876(m, b+544, b+224, b+208, b+192, b+176)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
l:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ak
f:
	m.G0 = b + 2640
	return
a:
	return
g:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aV
	goto f
b:
	n = 0
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	L = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	e = Fn10049(m, L, 72)
	a = m.M
	g = K + e
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e + 16
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aK
	Fn10109(m, e, n, b+336)
	a = m.M
	aL = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aM
	Fn10109(m, e, 1, b+320)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g))) = 2
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(e)
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	aP = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aN
	Fn8959(m, b+544, b+304, b+288, b+272, b+256)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto g
e:
	Fn10017(m, 42, 97192)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	Fn10157(m, b+512, b+64, 221528, 6247392)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	aF = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b))) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aD
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto f
i:
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = am
	Fn8778(m, b+480, b+448)
	a = m.M
	p = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if 1 < uint64(p+-1) {
		goto m
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+480))
	s = float64(0)
	if base.F64_gt(r, s)|base.F64_lt(r, s) == 1 {
		goto c
	}
	goto b
k:
	C = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	d = Fn10049(m, C, 72)
	a = m.M
	f = k + d
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d + 16
	l = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	Y = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Z
	Fn10109(m, d, l, b+160)
	a = m.M
	aa = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ab
	Fn10109(m, d, 1, b+144)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f))) = 2
	o = 72
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(d)
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	ae = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ac
	Fn9194(m, b+544, b+128, b+112, b+96, b+80)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto l
c:
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aq
	Fn10157(m, b+528, b+416, 221528, 4378416)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	av = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = at
	Fn9876(m, b+544, b+400, b+384, b+368, b+352)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto g
m:
	if p == 0 {
		goto b
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ao
	E = Fn10003(m, b+432)
	a = m.M
	if E == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn576(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var y, a, z, A, j, d, B, C, D, E, F, G, e, H, I, J int32
	var k, K, L, N, O, P, Q, R, S int32
	var c, l, T, U, V, W, X, Y, Z, aa, ab, n, ac, ad, ae, af int64
	var ag, f, o, p, ah, ai, aj, ak, g, q, r, s, al, h, t, u int64
	var am, an, ao, ap, aq, ar, v, as, at, au, av, aw, ax, ay, i, az int64
	var aA, aB, aC, aD, aE, aF, aG int64
	var aH, w, x, aI, aJ, aK, aL, aM float64
	y = m.G0
	a = y - 2880
	m.G0 = a
	if 33030144 <= uint32(a+832) {
		goto c
	}
	z = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(z-(a+832)) < 131073 {
		goto c
	}
	Fn8678(m, a+832)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	c = 0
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
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = c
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
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = c
	j = *(*int32)(unsafe.Add(b, _consts[0]))
	d = j + l1
	l = int64(*(*uint8)(unsafe.Add(b, uint32(d)+64)))
	aH = *(*float64)(unsafe.Add(b, uint32(d)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+816)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = l
	T = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = T
	Fn10157(m, a+800, a+416, 268120, 4113960)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = V
	Fn10157(m, a+784, a+400, 430584, 4114032)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = X
	Fn10157(m, a+768, a+384, 106808, 4114104)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = ab
	Fn9881(m, a+544, a+368, a+352)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(b, uint32(a)+552))
	if 1 < uint64(n+-1) {
		goto e
	}
	w = *(*float64)(unsafe.Add(b, uint32(a)+544))
	x = float64(0)
	if base.F64_gt(w, x)|base.F64_lt(w, x) == 1 {
		goto b
	}
d:
	Fn577(m, l0, l1)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
f:
	m.G0 = a + 2880
	return
a:
	return
b:
	G = *(*int32)(unsafe.Add(b, uint32(d)))
	e = j + G
	ae = int64(*(*uint8)(unsafe.Add(b, uint32(e)+272)))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = ae
	aI = *(*float64)(unsafe.Add(b, uint32(e)+264))
	*(*float64)(unsafe.Add(b, uint32(a)+752)) = aI
	af = int64(*(*uint8)(unsafe.Add(b, uint32(e)+288)))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = af
	aJ = *(*float64)(unsafe.Add(b, uint32(e)+280))
	*(*float64)(unsafe.Add(b, uint32(a)+736)) = aJ
	ag = int64(*(*uint8)(unsafe.Add(b, uint32(e)+304)))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = ag
	aK = *(*float64)(unsafe.Add(b, uint32(e)+296))
	*(*float64)(unsafe.Add(b, uint32(a)+720)) = aK
	Fn577(m, a+704, l1)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = f
	o = 4683252130767699968
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = o
	p = 195
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = p
	ah = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = ak
	Fn9876(m, a+688, a+320, a+304, a+288, a+272)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(b, uint32(d)))
	k = j + J
	aL = *(*float64)(unsafe.Add(b, uint32(k)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+672)) = aL
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = g
	q = 4647925921678884864
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = q
	r = 195
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = r
	s = int64(*(*uint8)(unsafe.Add(b, uint32(k)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = r
	al = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = al
	Fn9870(m, a+656, a+256, a+240, a+224)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = h
	t = 4683499520883949568
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = t
	u = 195
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = u
	am = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ar
	Fn9933(m, a+640, a+208, a+192, a+176, a+160, a+144)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	aM = *(*float64)(unsafe.Add(b, uint32(d)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+624)) = aM
	v = int64(*(*uint8)(unsafe.Add(b, uint32(d)+64)))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = v
	as = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = as
	Fn10157(m, a+608, a+128, 268120, 4114176)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = au
	Fn10157(m, a+592, a+112, 207232, 4114248)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ay
	Fn9881(m, a+576, a+96, a+80)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn577(m, a+560, l1)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = i
	az = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a))) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aG
	Fn9933(m, l0, a+64, a+48, a+32, a+16, a)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto f
e:
	if n == 0 {
		goto d
	}
	ac = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ad
	F = Fn10003(m, a+336)
	b = m.M
	if F == 0 {
		goto d
	}
	goto b
	goto b
}
func Fn624(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var w, a, x, y, d, i, f, z, A, j, B, C, D, k, e, l int32
	var E, F, G, H, I, J, K, L, N, O, P, Q, R, S int32
	var c, n, o, T, U, V, p, W, X, Y, Z, aa, ab, ac, ad, ae int64
	var af, g, ag, ah, ai, aj, ak, al, am, an, q, ao, ap, aq, ar, as int64
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, h, aG, aH int64
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int64
	var aU, aV, r, s, t, u, v float64
	w = m.G0
	a = w - 2624
	m.G0 = a
	if 33030144 <= uint32(a+576) {
		goto d
	}
	x = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(x-(a+576)) < 131073 {
		goto d
	}
	Fn8678(m, a+576)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = c
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	i = Fn10114(m, l1, 1)
	b = m.M
	f = d + i
	aU = *(*float64)(unsafe.Add(b, uint32(l4)))
	*(*float64)(unsafe.Add(b, uint32(f)+8)) = aU
	n = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*uint8)(unsafe.Add(b, uint32(f)+16)) = uint8(n)
	if uint32(base.I32_wrap_i64(n)) < 3 {
		goto j
	}
	Fn10056(m, i)
	b = m.M
j:
	z = *(*int32)(unsafe.Add(b, uint32(f)))
	A = *(*int32)(unsafe.Add(b, uint32(d+z)))
	j = d + A
	aV = *(*float64)(unsafe.Add(b, uint32(j)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+560)) = aV
	o = int64(*(*uint8)(unsafe.Add(b, uint32(j)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = o
	T = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	U = *(*int64)(unsafe.Add(b, uint32(l4)))
	V = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = T
	Fn623(m, a+544, a+384, a+368)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(b, uint32(a)+552))
	if 1 < uint64(p+-1) {
		goto k
	}
	r = *(*float64)(unsafe.Add(b, uint32(a)+544))
	s = float64(0)
	if base.F64_gt(r, s)|base.F64_lt(r, s) == 1 {
		goto e
	}
b:
	S = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if S == 0 {
		goto l
	}
	aO = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aR
	Fn10004(m, l0, a+16, a)
	b = m.M
m:
	m.G0 = a + 2624
	return
a:
	return
e:
	D = *(*int32)(unsafe.Add(b, uint32(f)))
	k = d + D
	t = *(*float64)(unsafe.Add(b, uint32(k)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+528)) = t
	e = int32(*(*uint8)(unsafe.Add(b, uint32(k)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = base.I64_extend_i32_u(e)
	if e == 0 {
		goto f
	}
	l = base.I32_trunc_sat_f64_u(t)
	if e != 7 {
		goto n
	}
	if l == 0 {
		goto f
	}
n:
	E = *(*int32)(unsafe.Add(b, _consts[11]))
	F = Fn10113(m, E+3820, i)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+512)) = base.F64_convert_i32_u(F)
	if e == 81 {
		goto o
	}
	if e != 72 {
		goto p
	}
	G = *(*int32)(unsafe.Add(b, uint32(d+l)+12))
	if G == 0 {
		goto q
	}
	Y = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = Z
	Fn10157(m, a+464, a+192, 269488, 4232544)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = af
	Fn9870(m, a+480, a+176, a+160, a+144)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
r:
	ak = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = al
g:
	aM = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = aN
	goto b
k:
	if p == 0 {
		goto b
	}
	W = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = X
	C = Fn10003(m, a+352)
	b = m.M
	if C == 0 {
		goto b
	}
	goto e
h:
	aK = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = aL
	goto g
c:
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = h
	aG = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = h
	Fn9051(m, a+480, a+240, a+224, a+208)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto h
f:
	Fn10017(m, 42, 97192)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ay = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = az
	Fn10157(m, a+448, a+80, 269488, 6240408)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aF
	Fn9870(m, a+496, a+64, a+48, a+32)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto g
o:
	am = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = an
	Fn8778(m, a+416, a+336)
	b = m.M
	q = *(*int64)(unsafe.Add(b, uint32(a)+424))
	if 1 < uint64(q+-1) {
		goto s
	}
	u = *(*float64)(unsafe.Add(b, uint32(a)+416))
	v = float64(0)
	if base.F64_gt(u, v)|base.F64_lt(u, v) == 1 {
		goto i
	}
	goto c
q:
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = g
	ag = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g
	Fn9187(m, a+480, a+128, a+112, a+96)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto r
i:
	aq = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = ar
	Fn10157(m, a+464, a+304, 269488, 4232616)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = ax
	Fn9870(m, a+480, a+288, a+272, a+256)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto h
s:
	if q == 0 {
		goto c
	}
	ao = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = ap
	K = Fn10003(m, a+320)
	b = m.M
	if K == 0 {
		goto c
	}
	goto i
l:
	aS = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(l0))) = aT
	goto m
}
func Fn1190(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var I, b, J, K, L, N, k, d, e, O, f, i, P, l, n, o int32
	var Q, R, S, p, g, T, h, j, U, q, r, s, V, t, W, X int32
	var Y, Z, u, aa, ab, ac, ad, ae int32
	var c, v, w, af, ag, x, ah, ai, aj, ak, al, am, y, z, an, ao int64
	var A, ap, aq, ar, as, at, au, av, aw, B, ax, ay, az, aA, aB, aC int64
	var aD, aE, aF, C, aG, aH, D, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int64
	var aR, aS, aT, aU, aV, aW int64
	var E, F, aX, aY, G, H, aZ, a0, a1, a2 float64
	I = m.G0
	b = I - 2592
	m.G0 = b
	if 33030144 <= uint32(b+544) {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(J-(b+544)) < 131073 {
		goto d
	}
	Fn8678(m, b+544)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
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
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = v
	w = 4626041242239631360
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = w
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = w
	Fn9906(m, b+400, b+336, b+320)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if 1 < uint64(x+-1) {
		goto i
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+400))
	F = float64(0)
	if base.F64_gt(E, F)|base.F64_lt(E, F) != 1 {
		goto b
	}
j:
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aH
	Fn10155(m, b+512, b+288, 245448, 3367608, 1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	u = Z + l1
	a2 = *(*float64)(unsafe.Add(a, uint32(u)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = a2
	D = int64(*(*uint8)(unsafe.Add(a, uint32(u)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = D
	aI = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aI
	Fn10157(m, b+464, b+272, 242208, 3367680)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aK
	Fn10155(m, b+432, b+256, 245536, 3367752, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aM
	Fn10157(m, b+416, b+240, 262944, 3367824)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	aR = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aP
	Fn9876(m, b+368, b+224, b+208, b+192, b+176)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aW
	Fn10015(m, b+160)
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
b:
	k = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = *(*float64)(unsafe.Add(a, uint32(l2)))
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aj == 7 {
		goto k
	}
	e = k
l:
	if e == 0 {
		f = k
		goto m
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = O
m:
	if f == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[13])))
	if int32(uint32(i)>>16) != f {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	l = d + P
	n = i & 65535
	o = n << 3
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ak
	aY = *(*float64)(unsafe.Add(a, uint32(l+o+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = aY
n:
	y = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	Fn9881(m, b+352, b+128, b+112)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if 1 < uint64(A+-1) {
		goto o
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+352))
	H = float64(0)
	if base.F64_gt(G, H)|base.F64_lt(G, H) != 1 {
		goto c
	}
f:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	m.G0 = b + 2592
	return
i:
	if x == 0 {
		goto b
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ai
	N = Fn10003(m, b+304)
	a = m.M
	if N != 0 {
		goto j
	}
	goto b
k:
	e = base.I32_trunc_sat_f64_u(aX)
	goto l
e:
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = am
	Fn9162(m, b+480, b+144, 290536, 3367896)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto n
c:
	p = 0
	aZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ar == 7 {
		goto p
	}
	g = p
q:
	if g == 0 {
		h = p
		goto r
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(d+g)+6)))
	h = T
r:
	if h == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(d+h<<2&28)+uint32(_consts[14])))
	if int32(uint32(j)>>16) != h {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(d+g)+12))
	q = d + U
	r = j & 65535
	s = r << 3
	as = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = as
	a0 = *(*float64)(unsafe.Add(a, uint32(q+s+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = a0
h:
	av = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aw
	t = d + l1
	B = int64(*(*uint8)(unsafe.Add(a, uint32(t)+144)))
	a1 = *(*float64)(unsafe.Add(a, uint32(t)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	ax = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ax
	Fn10157(m, b+448, b+64, 242312, 3368040)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	aC = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aA
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aF
	Fn9876(m, b+480, b+48, b+32, b+16, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto f
o:
	if A == 0 {
		goto c
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aq
	S = Fn10003(m, b+96)
	a = m.M
	if S != 0 {
		goto f
	}
	goto c
p:
	g = base.I32_trunc_sat_f64_u(aZ)
	goto q
g:
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = au
	Fn9162(m, b+480, b+80, 245448, 3367968)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn1524(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var F, b, G, H, I, j, c, n, J, o, K, p, d, q, L, N int32
	var O, P, Q, R, S, T, U, V, W, X, Y int32
	var f, r, k, s, t, Z, aa, ab, ac, ad, ae, af, u, ag, ah, ai int64
	var g, aj, ak, al, v, h, am, an, ao, i, w, ap, aq, ar, as, at int64
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, x, e, aF, y, z int64
	var A, aG, aH, aI, aJ int64
	var B, l, aK, C, aL, aM, D, E, aN, aO, aP float64
	F = m.G0
	b = F - 2736
	m.G0 = b
	if 33030144 <= uint32(b+688) {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(G-(b+688)) < 131073 {
		goto b
	}
	Fn8678(m, b+688)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = f
	I = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if I != 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l5))) = 4685274407529086976
f:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = r
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = j + l1
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+400)))
	B = *(*float64)(unsafe.Add(a, uint32(c)+392))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = B
	l = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = l
	k = 37
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = k
	s = 255
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = base.I64_extend_i32_u(n) & s
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = l
	aK = *(*float64)(unsafe.Add(a, uint32(c)+408))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+416)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+432)))
	C = *(*float64)(unsafe.Add(a, uint32(c)+424))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = base.I64_extend_i32_u(o) & s
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = k
	aL = *(*float64)(unsafe.Add(a, uint32(c)+440))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+448)))
	p = 4
	Fn9120(m, b+576, p)
	a = m.M
	aM = *(*float64)(unsafe.Add(a, uint32(b)+576))
	d = j + base.I32_trunc_sat_f64_u(aM)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(J)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(K)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = aK
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = B
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = C
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = aL
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[15])))
	if q != 0 {
		goto g
	}
	L = Fn10115(m, 481512)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(L)
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = t
	Z = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ab
	Fn9394(m, b+528, b+352, 2294016, b+336)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
h:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = af
	Fn9290(m, b+560, b+320, b+304)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if 1 < uint64(u+-1) {
		goto i
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+560))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) == 1 {
		goto c
	}
d:
	aA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if aA&4294967167 != 67 {
		goto j
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aC
e:
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = x
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e
	aF = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aF
	aP = *(*float64)(unsafe.Add(a, uint32(b)+528))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = 4692016750269562880
	Fn10143(m, b+656, 3, b+464)
	a = m.M
	y = 6
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	z = 7
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e
	A = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	aG = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aH
	Fn9118(m, b+448, b+64, b+48, b+32, b+16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b))) = aJ
	Fn10015(m, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(q)
	goto h
c:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ai
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = g
	aj = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	ak = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = al
	Fn9870(m, b+672, b+272, b+256, b+240)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	v = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	aN = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = aN
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	am = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = am
	Fn9881(m, b+640, b+224, b+208)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ao
	Fn10157(m, b+528, b+192, 6328, 4331400)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aO = *(*float64)(unsafe.Add(a, uint32(b)+528))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = aO
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	w = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = w
	ap = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ar
	Fn9870(m, b+608, b+176, b+160, b+144)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = at
	Fn10157(m, b+592, b+128, 125304, 4331472)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if V == 0 {
		goto k
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ax
	Fn10004(m, l0, b+112, b+96)
	a = m.M
l:
	m.G0 = b + 2736
	return
i:
	if u == 0 {
		goto d
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ah
	P = Fn10003(m, b+288)
	a = m.M
	if P == 0 {
		goto d
	}
	goto c
k:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0))) = az
	goto l
j:
	aD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aE
	Fn9072(m, b+528, b+80)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn2105(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var N, b, O, P, p, d, i, Q, j, o, R, q, r, s, S, T int32
	var U, V, W, X, Y, t, u, v, c, Z, aa, ab, w, ac, ad, ae int32
	var af int32
	var k, ag, ah, ai, aj, l, x, ak, al, am, an, ao, ap, y, z, e int64
	var A, aq, B, C, f, D, ar, E, F, g, G, as, H, I, h, J int64
	var at, au, av, n, K, aw, ax, ay, az, aA, aB, aC, aD, aE, L int64
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO float64
	N = m.G0
	b = N - 2672
	m.G0 = b
	if 33030144 <= uint32(b+624) {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(O-(b+624)) < 131073 {
		goto b
	}
	Fn8678(m, b+624)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = k
	p = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	aF = *(*float64)(unsafe.Add(a, uint32(l1)))
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ag == 7 {
		goto e
	}
	i = p
f:
	if i == 0 {
		j = p
		goto g
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(d+i)+6)))
	j = Q
g:
	if j == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(d+j<<2&28)+uint32(_consts[16])))
	if int32(uint32(o)>>16) != j {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(d+i)+12))
	q = d + R
	r = o & 65535
	s = r << 3
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ah
	aG = *(*float64)(unsafe.Add(a, uint32(q+s+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = aG
h:
	l = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = l
	x = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = l
	if l == 0 {
		goto d
	}
	if l != 7 {
		goto i
	}
	aH = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.I32_trunc_sat_f64_u(aH) == 0 {
		goto d
	}
i:
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = al
	Fn10157(m, b+576, b+288, 183536, 6106272)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ap
	Fn10157(m, b+528, b+272, 183536, 6106344)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	y = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = y
	z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = z
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e
	A = 7
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	aI = *(*float64)(unsafe.Add(a, uint32(b)+528))
	aq = *(*int64)(unsafe.Add(a, uint32(b)+536))
	Fn9121(m, b+528, b+256, b+240, b+224)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	B = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = B
	C = 6
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = C
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = f
	D = 7
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
	ar = *(*int64)(unsafe.Add(a, uint32(b)+536))
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+528))
	Fn9121(m, b+528, b+208, b+192, b+176)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	E = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = E
	F = 6
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = F
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = g
	G = 7
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	as = *(*int64)(unsafe.Add(a, uint32(b)+536))
	aK = *(*float64)(unsafe.Add(a, uint32(b)+528))
	Fn9121(m, b+528, b+160, b+144, b+128)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	H = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = H
	I = 6
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = I
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = h
	J = 7
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h
	at = *(*int64)(unsafe.Add(a, uint32(b)+536))
	aL = *(*float64)(unsafe.Add(a, uint32(b)+528))
	Fn9121(m, b+528, b+112, b+96, b+80)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+536))
	aM = *(*float64)(unsafe.Add(a, uint32(b)+528))
	t = 0
	u = Fn10106(m, t, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+u))) = t
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aN = *(*float64)(unsafe.Add(a, uint32(l3)))
	v = 11
	Fn9120(m, b+544, v)
	a = m.M
	aO = *(*float64)(unsafe.Add(a, uint32(b)+544))
	c = d + base.I32_trunc_sat_f64_u(aO)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = aJ
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aq)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = aI
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = aK
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(ar)
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = aL
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(as)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = aM
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(at)
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = base.F64_convert_i32_u(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(au)
	n = 0
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = n
	Z = 72
	*(*uint8)(unsafe.Add(a, uint32(c)+21)) = uint8(Z)
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = n
	aa = 1799
	*(*uint16)(unsafe.Add(a, uint32(c)+22)) = uint16(aa)
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = n
	ab = 1793
	*(*uint16)(unsafe.Add(a, uint32(c)+88)) = uint16(ab)
	*(*float64)(unsafe.Add(a, uint32(c)+112)) = aN
	*(*uint8)(unsafe.Add(a, uint32(c)+90)) = uint8(av)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(v)
	w = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[17])))
	if w != 0 {
		goto j
	}
	ac = Fn10115(m, 894168)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(ac)
	K = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	aw = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ay
	Fn9394(m, b+528, b+64, 2611824, b+48)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
k:
	az = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b))) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aE
	Fn9901(m, b+528, b+32, b+16, b)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		L = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
		*(*int64)(unsafe.Add(a, uint32(l0))) = L
		m.G0 = b + 2672
		return
	}
a:
	return
e:
	i = base.I32_trunc_sat_f64_u(aF)
	goto f
c:
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aj
	Fn9162(m, b+560, b+304, 427392, 6106200)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto h
d:
	Fn10017(m, 42, 97192)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(w)
	goto k
}
func Fn2376(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var I, b, J, K, p, d, f, L, g, k, N, q, r, s, O, P int32
	var Q, R, h, S, T, U, V, W, X, t, l, Y, Z, e, aa, ab int32
	var c, ac, ad, ae, af, u, v, ag, ah, ai, aj, ak, al, am, an, i int64
	var w, ao, ap, aq, x, ar, as, j, y, at, au, av, z, aw, ax, ay int64
	var az, n, aA, aB, A, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int64
	var aN, aO, aP, B, C, aQ, aR int64
	var aS, aT, aU, D, E, aV, F, G, o, H float64
	I = m.G0
	b = I - 2640
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(J-(b+592)) < 131073 {
		goto f
	}
	Fn8678(m, b+592)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
f:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	p = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	aS = *(*float64)(unsafe.Add(a, uint32(l3)))
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ac == 7 {
		goto h
	}
	f = p
i:
	if f == 0 {
		g = p
		goto j
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(d+f)+6)))
	g = L
j:
	if g == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(d+g<<2&28)+uint32(_consts[18])))
	if int32(uint32(k)>>16) != g {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(d+f)+12))
	q = d + N
	r = k & 65535
	s = r << 3
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ad
	aT = *(*float64)(unsafe.Add(a, uint32(q+s+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = aT
k:
	u = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = u
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ah
	Fn9881(m, b+576, b+352, b+336)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aj
	Fn10157(m, b+560, b+320, 453800, 4049376)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = an
	Fn9881(m, b+544, b+304, b+288)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 37
	h = d + l1
	aU = *(*float64)(unsafe.Add(a, uint32(h)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = aU
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = i
	w = int64(*(*uint8)(unsafe.Add(a, uint32(h)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = i
	ao = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aq
	Fn9870(m, b+464, b+272, b+256, b+240)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if 1 < uint64(x+-1) {
		goto l
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+464))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) != 1 {
		goto d
	}
b:
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ab == 0 {
		goto m
	}
	B = 2
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = B
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aR
	Fn10004(m, l0, b+16, b)
	a = m.M
e:
	m.G0 = b + 2640
	return
a:
	return
h:
	f = base.I32_trunc_sat_f64_u(aS)
	goto i
g:
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = af
	Fn9162(m, b+528, b+368, 453800, 4049304)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto k
d:
	aV = *(*float64)(unsafe.Add(a, uint32(h)+264))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = aV
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = j
	y = int64(*(*uint8)(unsafe.Add(a, uint32(h)+272)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	at = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = av
	Fn9870(m, b+432, b+208, b+192, b+176)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if 1 < uint64(z+-1) {
		goto n
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+432))
	G = float64(0)
	if base.F64_gt(F, G)|base.F64_lt(F, G) != 1 {
		goto b
	}
o:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = az
	Fn10157(m, b+400, b+144, 97528, 4049448)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = n
	o = *(*float64)(unsafe.Add(a, uint32(b)+400))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = o
	aA = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aB
	Fn10157(m, b+496, b+128, 97528, 4049520)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+504))
	H = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if n != 1 {
		goto p
	}
	e = base.B2i32(A == 1) & base.F64_eq(o, H)
c:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_s(e)
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aa == 0 {
		goto q
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aN
	Fn10004(m, l0, b+48, b+32)
	a = m.M
	goto e
l:
	if x == 0 {
		goto d
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = as
	T = Fn10003(m, b+224)
	a = m.M
	if T != 0 {
		goto b
	}
	goto d
n:
	if z == 0 {
		goto b
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ax
	V = Fn10003(m, b+160)
	a = m.M
	if V == 0 {
		goto b
	}
	goto o
p:
	t = base.I32_wrap_i64(A)
	l = base.I32_wrap_i64(n)
	if l&-129 != 67 {
		goto r
	}
	if t&-129 == 67 {
		aC = *(*int64)(unsafe.Add(a, uint32(b)+520))
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = aC
		aD = *(*int64)(unsafe.Add(a, uint32(b)+512))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = aD
		aE = *(*int64)(unsafe.Add(a, uint32(b)+496))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
		aF = *(*int64)(unsafe.Add(a, uint32(b)+504))
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = aF
		Y = Fn10130(m, b+80, b+64)
		a = m.M
		e = Y
		goto c
	}
r:
	if l != t {
		e = 0
		goto c
	}
	if l == 4 {
		aG = *(*int64)(unsafe.Add(a, uint32(b)+520))
		*(*int64)(unsafe.Add(a, uint32(b)+120)) = aG
		aH = *(*int64)(unsafe.Add(a, uint32(b)+512))
		*(*int64)(unsafe.Add(a, uint32(b)+112)) = aH
		aI = *(*int64)(unsafe.Add(a, uint32(b)+496))
		*(*int64)(unsafe.Add(a, uint32(b)+96)) = aI
		aJ = *(*int64)(unsafe.Add(a, uint32(b)+504))
		*(*int64)(unsafe.Add(a, uint32(b)+104)) = aJ
		Z = Fn10146(m, b+112, b+96)
		a = m.M
		e = base.B2i32(Z == 0)
		goto c
	}
	e = base.B2i32(base.I32_trunc_sat_f64_u(o) == base.I32_trunc_sat_f64_u(H))
	goto c
q:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aP
	goto e
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto e
}
func Fn2648(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var J, b, K, L, N, e, c, i, O, P, Q, R, S, T, r, g int32
	var U, h, j, V, s, t, u, W, v, X, Y, w, Z, aa, k, ab int32
	var x, ac, ad, ae, af, ag int32
	var d, y, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, l int64
	var au, av, z, aw, ax, ay, az, A, B, aA, aB, aC, aD, aE, aF, aG int64
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, f, aQ, aR, aS, aT, C int64
	var aU, aV, n, D, o, E, F, aW, aX, p, G, aY, q, H, I float64
	J = m.G0
	b = J - 2432
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(K-(b+368)) < 131073 {
		goto g
	}
	Fn8678(m, b+368)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
g:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if y == d {
		goto h
	}
	if y != 7 {
		goto l
	}
	aU = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(aU) == 0 {
		goto h
	}
l:
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ai
	Fn10157(m, b+2416, b+272, 97528, 3510168)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aj
	aV = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = aV
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	c = e + l1
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	n = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = base.I64_extend_i32_u(i) & 255
	if 1 < uint32((i+-1)&255) {
		goto m
	}
	D = float64(0)
	if base.F64_gt(n, D)|base.F64_lt(n, D) == 1 {
		goto i
	}
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	p = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = base.I64_extend_i32_u(k) & 255
	if 1 < uint32((k+-1)&255) {
		goto n
	}
	G = float64(0)
	if base.F64_gt(p, G)|base.F64_lt(p, G) != 1 {
		goto f
	}
c:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	m.G0 = b + 2432
	return
a:
	return
j:
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = q
	if uint32(base.I32_wrap_i64(f)) < 3 {
		goto c
	}
	Fn10056(m, l1)
	a = m.M
	goto c
h:
	Fn10017(m, 42, 96968)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	am = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = an
	P = Fn10129(m, b+240, 109840, 10)
	a = m.M
	if P != 0 {
		goto b
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ap
	Q = Fn10129(m, b+224, 109632, 14)
	a = m.M
	if Q != 0 {
		goto b
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ar
	R = Fn10129(m, b+208, 109416, 18)
	a = m.M
	if R == 0 {
		goto d
	}
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = at
	Fn10157(m, b+2416, b+192, 128088, 3510240)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	l = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = o
	if 1 < uint64(l+-1) {
		goto o
	}
	E = float64(0)
	if base.F64_gt(o, E)|base.F64_lt(o, E) != 1 {
		goto d
	}
	goto b
m:
	if i&255 == 0 {
		goto b
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = al
	O = Fn10003(m, b+256)
	a = m.M
	if O == 0 {
		goto b
	}
	goto i
d:
	z = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = z
	F = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = F
	r = 0
	if z == 7 {
		goto p
	}
	g = r
q:
	if g == 0 {
		h = r
		goto r
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(e+g)+6)))
	h = U
r:
	if h == 0 {
		goto k
	}
	j = *(*int32)(unsafe.Add(a, uint32(e+h<<2&28)+uint32(_consts[19])))
	if int32(uint32(j)>>16) != h {
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(e+g)+12))
	s = e + V
	t = j & 65535
	u = t << 3
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	A = aw
	v = s + u + j&65528 + 8
s:
	aW = *(*float64)(unsafe.Add(a, uint32(v)))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = A
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = *(*int32)(unsafe.Add(a, uint32(e+X)))
	w = e + Y
	aX = *(*float64)(unsafe.Add(a, uint32(w)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = aX
	B = int64(*(*uint8)(unsafe.Add(a, uint32(w)+1232)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = B
	aA = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aA
	Fn10157(m, b+288, b+144, 302512, 3510384)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aI
	Fn9876(m, b+2416, b+128, b+112, b+96, b+80)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
o:
	if l == 0 {
		goto d
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = av
	T = Fn10003(m, b+176)
	a = m.M
	if T != 0 {
		goto b
	}
	goto d
p:
	g = base.I32_trunc_sat_f64_u(F)
	goto q
k:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ay
	Fn9162(m, b+2416, b+160, 245448, 3510312)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	A = az
	v = b + 2416
	goto s
f:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aM
	x = Fn10129(m, b+48, 109416, 18)
	a = m.M
	if x != 0 {
		goto t
	}
	f = 2
	q = base.F64_convert_i32_u(x)
u:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	if 1 < uint64(f+-1) {
		goto v
	}
	H = *(*float64)(unsafe.Add(a, uint32(b)+320))
	I = float64(0)
	if base.F64_gt(H, I)|base.F64_lt(H, I) != 1 {
		goto e
	}
	goto j
n:
	if k&255 == 0 {
		goto f
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	ab = Fn10003(m, b+64)
	a = m.M
	if ab != 0 {
		goto c
	}
	goto f
t:
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aO
	Fn10157(m, b+320, b+32, 128088, 3510456)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+328))
	aY = *(*float64)(unsafe.Add(a, uint32(b)+320))
	f = aP
	q = aY
	goto u
e:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = aT
	ae = Fn10129(m, b, 109632, 14)
	a = m.M
	af = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(af)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_convert_i32_s(ae)
	goto c
v:
	if f == 0 {
		goto e
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aR
	ad = Fn10003(m, b+16)
	a = m.M
	if ad != 0 {
		goto j
	}
	goto e
	goto e
}
func Fn2744(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, b, G, H, e, l, f, d, n, g, I, o, J, K, L, p int32
	var q, N, O, P, r, Q, R, S, T, U, s, t, V, W, X, Y int32
	var Z, aa, ab int32
	var c, u, v, ac, ad, ae, w, x, af, ag, ah, ai, y, h, aj, z int64
	var ak, al, am, an, ao, ap, aq, ar, as, at, i, au, av, aw, ax, A int64
	var j, ay, B, az, aA, aB, aC, aD, aE, C, D, aF, aG, aH, aI, k int64
	var aJ, aK, aL, aM, E int64
	var aN, aO, aP, aQ, aR, aS, aT, aU float64
	F = m.G0
	b = F - 2640
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(G-(b+592)) < 131073 {
		goto b
	}
	Fn8678(m, b+592)
	a = m.M
	H = m.ExcPending
	if H != 0 {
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
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	l = 3
	f = Fn10114(m, l1, l)
	a = m.M
	d = e + f
	aN = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = aN
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(u)
	if uint32(base.I32_wrap_i64(u)) < uint32(l) {
		goto d
	}
	Fn10056(m, f)
	a = m.M
d:
	n = 2
	Fn9120(m, b+560, n)
	a = m.M
	aO = *(*float64)(unsafe.Add(a, uint32(b)+560))
	g = e + base.I32_trunc_sat_f64_u(aO)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(n)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4607182418800017408
	I = 1
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(I)
	o = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[20])))
	if o != 0 {
		goto e
	}
	J = Fn10115(m, 196632)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(J)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = v
	ac = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ae
	Fn9394(m, b+480, b+384, 2182848, b+368)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
f:
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = w
	x = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = x
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = w
	ah = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ai
	Fn9304(m, b+480, b+352, b+336, b+320)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 37
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(p)
	q = e + p
	y = int64(*(*uint8)(unsafe.Add(a, uint32(q)+528)))
	aP = *(*float64)(unsafe.Add(a, uint32(q)+520))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = aP
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h
	aj = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aj
	Fn9881(m, b+544, b+304, b+288)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+544))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = aQ
	z = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(z)
	if uint32(base.I32_wrap_i64(z)) < 3 {
		goto g
	}
	Fn10056(m, f)
	a = m.M
g:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = al
	Fn9551(m, b+576, b+272)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = 0
	r = *(*int32)(unsafe.Add(a, _consts[11]))
	Q = Fn10113(m, r+752, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(Q)
	aR = *(*float64)(unsafe.Add(a, uint32(b)+576))
	R = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(aR))+12))
	if R == P {
		goto h
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = an
	Fn10157(m, b+528, b+256, 167048, 2872392)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = at
	Fn9870(m, b+480, b+240, b+224, b+208)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
i:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 37
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(s)
	t = e + s
	A = int64(*(*uint8)(unsafe.Add(a, uint32(t)+544)))
	aS = *(*float64)(unsafe.Add(a, uint32(t)+536))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = aS
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	ay = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ay
	Fn9881(m, b+512, b+144, b+128)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aT = *(*float64)(unsafe.Add(a, uint32(b)+512))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = aT
	B = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(B)
	if uint32(base.I32_wrap_i64(B)) < 3 {
		goto j
	}
	Fn10056(m, f)
	a = m.M
j:
	az = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aA
	Fn9551(m, b+480, b+112)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aC
	X = Fn10113(m, r+754, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(X)
	aU = *(*float64)(unsafe.Add(a, uint32(b)+576))
	Y = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(aU))+12))
	if Y == 0 {
		goto k
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aE
	Fn10157(m, b+480, b+96, 167048, 2872464)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	aF = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aI
	Fn9870(m, b+480, b+80, b+64, b+48)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
c:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	m.G0 = b + 2640
	return
a:
	return
e:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(o)
	goto f
h:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = i
	au = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	Fn9190(m, b+480, b+192, b+176, b+160)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto i
k:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = k
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aM
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn9190(m, b+480, b+32, b+16, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2759(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Q, b, R, S, l, c, e, T, f, i, U, n, o, p, V, W int32
	var X, Y, Z, q, g, aa, h, j, ab, r, s, t, ac, ad, u, k int32
	var ae, af, v, ag, ah, ai, aj, ak int32
	var d, al, am, an, ao, w, x, y, ap, aq, z, A, ar, as, B, at int64
	var au, av, aw, ax, ay, C, D, az, aA, E, F, aB, aC, aD, aE, aF int64
	var aG, aH, aI, G, aJ, aK, aL, H, I, aM, aN, aO, aP, aQ, aR, aS int64
	var aT, aU, aV, aW, aX int64
	var aY, aZ, J, K, L, N, a0, a1, O, P, a2 float64
	Q = m.G0
	b = Q - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(R-(b+512)) < 131073 {
		goto d
	}
	Fn8678(m, b+512)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	l = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aY = *(*float64)(unsafe.Add(a, uint32(l2)))
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if al == 7 {
		goto i
	}
	e = l
j:
	if e == 0 {
		f = l
		goto k
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = T
k:
	if f == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[21])))
	if int32(uint32(i)>>16) != f {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	n = c + U
	o = i & 65535
	p = o << 3
	am = int64(*(*uint8)(unsafe.Add(a, uint32(n+o+p&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = am
	aZ = *(*float64)(unsafe.Add(a, uint32(n+p+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = aZ
l:
	w = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = w
	Fn10157(m, b+480, b+320, 263464, 3611400)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if 1 < uint64(y+-1) {
		goto m
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+480))
	K = float64(0)
	if base.F64_gt(J, K)|base.F64_lt(J, K) == 1 {
		goto f
	}
b:
	v = c + l1
	G = int64(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	a2 = *(*float64)(unsafe.Add(a, uint32(v)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = G
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aJ
	Fn10157(m, b+464, b+112, 376, 3611544)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aL
	Fn8763(m, b+368, b+96)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = H
	I = 4688378466293252096
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	aM = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aP
	Fn9218(m, b+448, b+80, b+64, b+48)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aV
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
n:
	m.G0 = b + 2560
	return
a:
	return
i:
	e = base.I32_trunc_sat_f64_u(aY)
	goto j
e:
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ao
	Fn9162(m, b+432, b+336, 245536, 3611328)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto l
c:
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aX
	Fn9907(m, b+432, b+128)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto n
f:
	z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = z
	A = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = A
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = z
	Fn9906(m, b+416, b+288, b+272)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(B+-1) {
		goto o
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+416))
	N = float64(0)
	if base.F64_gt(L, N)|base.F64_lt(L, N) == 1 {
		goto g
	}
	goto b
m:
	if y == 0 {
		goto b
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aq
	X = Fn10003(m, b+304)
	a = m.M
	if X == 0 {
		goto b
	}
	goto f
g:
	q = 0
	a0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if av == 7 {
		goto p
	}
	g = q
q:
	if g == 0 {
		h = q
		goto r
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = aa
r:
	if h == 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[22])))
	if int32(uint32(j)>>16) != h {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	r = c + ab
	s = j & 65535
	t = s << 3
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aw
	a1 = *(*float64)(unsafe.Add(a, uint32(r+t+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = a1
s:
	C = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = C
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aA
	Fn9881(m, b+384, b+224, b+208)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	O = *(*float64)(unsafe.Add(a, uint32(l3)))
	P = *(*float64)(unsafe.Add(a, uint32(b)+384))
	F = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if F != 1 {
		goto t
	}
	if E != 1 {
		goto b
	}
	if base.F64_eq(P, O) != 0 {
		goto c
	}
	goto b
o:
	if B == 0 {
		goto b
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = au
	Z = Fn10003(m, b+256)
	a = m.M
	if Z == 0 {
		goto b
	}
	goto g
p:
	g = base.I32_trunc_sat_f64_u(a0)
	goto q
h:
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ay
	Fn9162(m, b+432, b+240, 264792, 3611472)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto s
t:
	u = base.I32_wrap_i64(E)
	k = base.I32_wrap_i64(F)
	if k&-129 != 67 {
		goto u
	}
	if u&-129 == 67 {
		goto v
	}
u:
	if k != u {
		goto b
	}
	if k != 4 {
		goto w
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aE
	ae = Fn10146(m, b+192, b+176)
	a = m.M
	if ae == 0 {
		goto c
	}
	goto b
w:
	if base.I32_trunc_sat_f64_u(P) == base.I32_trunc_sat_f64_u(O) {
		goto c
	}
	goto b
v:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aI
	af = Fn10130(m, b+160, b+144)
	a = m.M
	if af == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn3715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Q, b, R, S, T, c, q, U, V, W, r, s, X, Y, d, Z int32
	var e, j, aa, t, u, v, ab, ac, ad, w, f, ae, g, k, af, x int32
	var y, z, ag, ah, ai, aj, ak int32
	var al, A, am, an, B, C, ao, ap float64
	var D, aq, ar, as, E, F, at, au, av, aw, G, ax, ay, az, h, H int64
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, l, n, I, i, J int64
	var aL, aM, K, aN, aO, aP, aQ, aR, aS, aT, aU, o, p, L, N, aV int64
	var aW, aX, aY, O, P, aZ, a0 int64
	Q = m.G0
	b = Q - 2672
	m.G0 = b
	if 33030144 <= uint32(b+624) {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(R-(b+624)) < 131073 {
		goto c
	}
	Fn8678(m, b+624)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
c:
	T = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	q = c + l1
	al = *(*float64)(unsafe.Add(a, uint32(q)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = al
	D = int64(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = D
	aq = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aq
	Fn10157(m, b+576, b+368, 376, 2967288)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = as
	Fn8763(m, b+544, b+352)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = E
	F = 4687662271906709504
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = E
	at = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aw
	Fn9218(m, b+560, b+336, b+320, b+304)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	r = 0
	s = Fn10106(m, r, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+s))) = r
	A = base.F64_convert_i32_u(s)
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = A
	G = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = G
	ax = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = az
	Fn9212(m, b+608, b+288, b+272)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = A
	H = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = H
	aA = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = h
	aE = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aC
	Fn9894(m, l0, b+256, b+240, b+224, b+208)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aG
	am = *(*float64)(unsafe.Add(a, uint32(l2)))
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aH == 7 {
		goto h
	}
	d = 0
i:
	if d == 0 {
		e = T
		goto j
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = Z
j:
	if e == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[23])))
	if int32(uint32(j)>>16) != e {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	t = c + aa
	u = j & 65535
	v = u << 3
	aI = int64(*(*uint8)(unsafe.Add(a, uint32(t+u+v&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aI
	an = *(*float64)(unsafe.Add(a, uint32(t+v+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = an
k:
	l = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = l
	I = 4687650727034617856
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = I
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = i
	J = 4687651276790431744
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aL
	Fn9876(m, b+448, b+176, b+160, b+144, b+128)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if 1 < uint64(K+-1) {
		goto l
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+448))
	C = float64(0)
	if base.F64_gt(B, C)|base.F64_lt(B, C) == 1 {
		goto e
	}
b:
	m.G0 = b + 2672
	return
a:
	return
h:
	d = base.I32_trunc_sat_f64_u(am)
	goto i
d:
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aK
	Fn9162(m, b+464, b+192, 244760, 2967360)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto k
m:
	Fn10017(m, 42, 96824)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aQ
	w = 0
	ao = *(*float64)(unsafe.Add(a, uint32(l2)))
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aR == 7 {
		goto n
	}
	f = w
o:
	if f == 0 {
		g = w
		goto p
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = ae
p:
	if g == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[24])))
	if int32(uint32(k)>>16) != g {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	x = c + af
	y = k & 65535
	z = y << 3
	aS = int64(*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aS
	ap = *(*float64)(unsafe.Add(a, uint32(x+z+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = ap
g:
	o = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = o
	L = 4687661447272988672
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = L
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn9876(m, b+464, b+80, b+64, b+48, b+32)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ai == 0 {
		goto m
	}
	O = 2
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = O
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = P
	aZ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a0
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	Fn9166(m, b+608, b+16, 130528, b, 2967504, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
l:
	if K == 0 {
		goto b
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aO
	ad = Fn10003(m, b+112)
	a = m.M
	if ad == 0 {
		goto b
	}
	goto e
n:
	f = base.I32_trunc_sat_f64_u(ao)
	goto o
f:
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aU
	Fn9162(m, b+464, b+96, 244464, 2967432)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn3735(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var y, b, z, A, j, g, h, B, C, D, E, F, G, H, I, J int32
	var K, k, L, N, O, P, Q, R, S, T int32
	var c, l, U, V, W, X, Y, Z, aa, ab, ac, n, o, ad, ae, af int64
	var ag, ah, p, ai, aj, f, q, ak, al, am, an, ao, ap, aq, ar, as int64
	var at, d, au, av, aw, ax, ay, az, aA, r, s, i, e, aB, aC, t int64
	var u, v, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int64
	var aN, aO, aP, aQ, w, x, aR float64
	y = m.G0
	b = y - 2704
	m.G0 = b
	if 33030144 <= uint32(b+640) {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(z-(b+640)) < 131073 {
		goto d
	}
	Fn8678(m, b+640)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
d:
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
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	g = Fn10114(m, l1, 1)
	a = m.M
	h = j + g
	aN = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = aN
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(l)
	if uint32(base.I32_wrap_i64(l)) < 3 {
		goto h
	}
	Fn10056(m, g)
	a = m.M
h:
	B = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if B == 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if C == 2 {
		goto b
	}
j:
	ab = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ac
	Fn8719(m, b+2688, b+304)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	if base.F64_eq(aP, float64(0)) != 0 {
		goto k
	}
	n = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if n == 0 {
		goto e
	}
	if n != 7 {
		goto l
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(aQ) == 0 {
		goto e
	}
l:
	F = *(*int32)(unsafe.Add(a, _consts[11]))
	G = Fn10113(m, F+4396, g)
	a = m.M
	o = 6
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(G)
	ad = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	Fn9892(m, b+2688, b+48, b+32)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
f:
	T = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if T == 0 {
		goto m
	}
	aH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aK
	Fn10004(m, l0, b+16, b)
	a = m.M
c:
	m.G0 = b + 2704
	return
a:
	return
b:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if D == 0 {
		goto n
	}
	V = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Y
	Fn10004(m, l0, b+336, b+320)
	a = m.M
	goto c
i:
	aO = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(aO) == 0 {
		goto b
	}
	U = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	if U != 2 {
		goto j
	}
	goto b
n:
	Z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	goto c
e:
	Fn10017(m, 42, 97192)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ag = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ah
	Fn3733(m, b+2688, b+288)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	if 1 < uint64(p+-1) {
		goto o
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	x = float64(0)
	if base.F64_gt(w, x)|base.F64_lt(w, x) == 1 {
		goto f
	}
g:
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	k = j + K
	aR = *(*float64)(unsafe.Add(a, uint32(k)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = aR
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = f
	q = int64(*(*uint8)(unsafe.Add(a, uint32(k)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	ak = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = am
	Fn9870(m, b+608, b+256, b+240, b+224)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if an&4294967167 != 67 {
		goto p
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = ap
q:
	as = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = at
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	au = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	Fn8818(m, b+576, b+192, b+176, b+160)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if aw&4294967167 != 67 {
		goto r
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = ay
s:
	r = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = s
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = i
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	aB = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4692468099792764928
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = i
	Fn10143(m, b+544, 5, b+416)
	a = m.M
	t = 6
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e
	u = 7
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e
	v = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	aD = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aE
	Fn9118(m, b+400, b+128, b+112, b+96, b+80)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	Fn10015(m, b+64)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if p == 0 {
		goto g
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aj
	J = Fn10003(m, b+272)
	a = m.M
	if J != 0 {
		goto f
	}
	goto g
p:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ar
	Fn9072(m, b+2688, b+208)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto q
r:
	az = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aA
	Fn9072(m, b+2688, b+144)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto s
m:
	aL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aM
	goto c
}
func Fn3891(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Z, b, aa, ab, s, d, h, ac, i, l, ad, t, u, v, ae, w int32
	var af, n, o, x, p, c, y, ag, ah, z, ai, aj, ak, al, A, am int32
	var an, j, ao, B, ap, aq, ar, as, at, k, au int32
	var g, av, aw, ax, ay, C, az, D, E, aA, aB, aC, aD, e, aE, aF int64
	var aG, aH, f, F, G, aI, aJ, H, I, aK, J, aL, K, L, N, O int64
	var P, aM, aN, Q, R, aO, aP, S, T, q, aQ, aR, aS, U int64
	var aT, aU, aV, aW, r, V, W, X, Y float64
	Z = m.G0
	b = Z - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aa-(b+320)) < 131073 {
		goto i
	}
	Fn8678(m, b+320)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
i:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g
	s = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	aT = *(*float64)(unsafe.Add(a, uint32(l1)))
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if av == 7 {
		goto k
	}
	h = s
l:
	if h == 0 {
		i = s
		goto m
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(d+h)+6)))
	i = ac
m:
	if i == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(d+i<<2&28)+uint32(_consts[25])))
	if int32(uint32(l)>>16) != i {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d+h)+12))
	t = d + ad
	u = l & 65535
	v = u << 3
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(t+u+v&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aw
	aU = *(*float64)(unsafe.Add(a, uint32(t+v+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aU
n:
	C = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = C
	az = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = az
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = D
	w = 0
	aV = *(*float64)(unsafe.Add(a, uint32(b)+304))
	E = C & 4294967295
	if E == 72 {
		n = w
		goto o
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aB
	Fn9115(m, b+288, b+176)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aD
	Fn10116(m, b+160)
	a = m.M
	aW = *(*float64)(unsafe.Add(a, uint32(b)+288))
	n = base.I32_trunc_sat_f64_u(aW)
o:
	o = d + n
	x = base.I32_trunc_sat_f64_u(aV)
	p = d + x
	c = w
	r = float64(0)
p:
	if E != 72 {
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if y <= c {
		goto b
	}
	if uint32(y) <= uint32(c) {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(ag) <= uint32(c) {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)+4))
	e = *(*int64)(unsafe.Add(a, uint32(d+ah+c<<3)))
	if e == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(e) {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
d:
	I = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = I
	aK = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aK
	if base.I32_wrap_i64(I) != 0 {
		goto s
	}
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(x)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = J
	aL = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aL
	Fn9424(m, b+256, b+112, c)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
s:
	j = c + 1
e:
	K = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = K
	Fn10157(m, b+240, b+96, 715680, 5481168)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	B = 1
	P = 2
	ap = Fn10129(m, b+80, 48168, 5)
	a = m.M
	if ap != 0 {
		k = B
		q = P
		goto f
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aN
	Fn10157(m, b+240, b+64, 715680, 5481240)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	ar = Fn10129(m, b+48, 715560, 7)
	a = m.M
	if ar != 0 {
		k = B
		q = P
		goto f
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aP
	Fn10157(m, b+240, b+16, 715680, 5481312)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = T
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	at = Fn10129(m, b, 715576, 4)
	a = m.M
	if at != 0 {
		goto t
	}
	X = r
u:
	c = j
	r = X
	goto p
a:
	return
k:
	h = base.I32_trunc_sat_f64_u(aT)
	goto l
j:
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ay
	Fn9162(m, b+240, b+192, 243488, 5481096)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto n
f:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if aQ != 0 {
		goto v
	}
	if n == 0 {
		goto w
	}
v:
	Fn10117(m)
	a = m.M
	aR = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aS
	Fn9116(m, b+240, b+32)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
w:
	if k != 0 {
		goto x
	}
	U = 2
y:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	if k != 0 {
		goto z
	}
	Y = r
A:
	*(*float64)(unsafe.Add(a, uint32(l0))) = Y
	m.G0 = b + 2368
	return
b:
	k = 0
	q = 0
	goto f
c:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = H
	goto d
q:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aF
	Fn9207(m, b+240, b+144)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aH
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(aj) < 3 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(ak) <= 2 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)+4))
	f = *(*int64)(unsafe.Add(a, uint32(d+al)+16))
	if f == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(f) {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
h:
	G = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if 1 < uint64(G+-1) {
		goto C
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+208))
	W = float64(0)
	if base.F64_gt(V, W)|base.F64_lt(V, W) == 1 {
		goto b
	}
	j = c
	goto e
r:
	if e&4398046511104 != 0 {
		z = b + 240
		*(*int64)(unsafe.Add(a, uint32(z)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto d
g:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = F
	goto h
B:
	if f&4398046511104 != 0 {
		A = b + 208
		*(*int64)(unsafe.Add(a, uint32(A)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto h
C:
	if G == 0 {
		j = c
		goto e
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aJ
	am = Fn10003(m, b+128)
	a = m.M
	if am != 0 {
		goto b
	}
	j = c
	goto e
t:
	X = float64(1)
	goto u
x:
	U = q
	goto y
z:
	Y = float64(0)
	goto A
}
func Fn4580(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var w, a, x, y, z, A, B, f, C, D, E, F, G, H, I, g int32
	var J, K, h, L, N, O, P int32
	var d, i, Q, j, R, k, l, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, n, o, am, an, ao int64
	var ap, p, q, aq, ar, r, as, s, at, au, t, av, aw, u, ax, ay int64
	var v, c, az, aA, aB, aC, aD, aE int64
	var e, aF, aG float64
	w = m.G0
	a = w - 2720
	m.G0 = a
	if 33030144 <= uint32(a+672) {
		goto e
	}
	x = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(x-(a+672)) < 131073 {
		goto e
	}
	Fn8678(m, a+672)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
e:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = d
	z = Fn9404(m)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+656)) = base.F64_convert_i32_u(z)
	i = 7
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = i
	Q = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = Q
	Fn10157(m, a+640, a+400, 96568, 2099112)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(a)+648))
	switch f {
	case 0:
		goto g
	case 1:
		e = float64(216)
		goto b
	case 2:
		goto h
	case 3:
		goto f
	case 4:
		goto i
	case 5:
		goto j
	case 6:
		goto k
	default:
	}
	if f == 67 {
		goto l
	}
	if f != 195 {
		goto f
	}
l:
	e = float64(2856)
b:
	*(*float64)(unsafe.Add(b, uint32(a)+624)) = e
	j = 195
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = j
	R = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = R
	C = Fn10129(m, a+384, 536, 9)
	b = m.M
	if C != 0 {
		goto m
	}
	k = 195
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = k
	l = 4681372515640016896
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = k
	Fn9239(m, a+608, a+160, 1310672564)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(a)+616))
	if E != 6 {
		goto n
	}
	S = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = T
	U = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = U
	V = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = V
	W = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = W
	X = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = X
	Fn8974(m, a+592, a+64, a+48, a+32)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
o:
	I = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if I == 0 {
		goto p
	}
	ai = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = ak
	al = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = al
	Fn10004(m, l0, a+16, a)
	b = m.M
q:
	m.G0 = a + 2720
	return
a:
	return
h:
	e = float64(96584)
	goto b
f:
	e = float64(111656)
	goto b
i:
	e = float64(96632)
	goto b
j:
	e = float64(96616)
	goto b
k:
	e = float64(96600)
	goto b
g:
	e = float64(536)
	goto b
p:
	aD = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(l0))) = aE
	goto q
m:
	g = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	if g < 6 {
		goto c
	}
	aF = *(*float64)(unsafe.Add(b, uint32(l3)))
	if base.B2i32(g == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aF) == 0) != 0 {
		goto c
	}
	if g|128 == 195 {
		goto c
	}
	n = 195
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = n
	o = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = o
	am = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = am
	an = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = n
	Fn9293(m, a+656, a+368, a+352)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
r:
	p = 4681379662465597440
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = p
	q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = q
	aq = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = ar
	Fn9233(m, a+528, a+336, a+320)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = r
	as = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = as
	h = base.I32_wrap_i64(r)
	if h < 6 {
		goto d
	}
	aG = *(*float64)(unsafe.Add(b, uint32(a)+640))
	if base.B2i32(h == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aG) == 0) != 0 {
		goto d
	}
	if h|128 == 195 {
		goto d
	}
	s = 195
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = s
	at = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = au
	t = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = s
	Fn9293(m, a+624, a+304, a+288)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
s:
	u = 195
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = u
	ax = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = ay
	v = 4681381311733039104
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = u
	Fn9233(m, a+608, a+272, a+256)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = c
	az = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aA
	Fn9118(m, a+464, a+240, a+224, a+208, a+192)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aC
	Fn10015(m, a+176)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Y = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = Z
	Fn10157(m, a+576, a+144, 26152, 6190944)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ah
	Fn9876(m, a+592, a+128, a+112, a+96, a+80)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto o
c:
	ao = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = ap
	goto r
d:
	av = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = aw
	goto s
}
func Fn4768(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var L, b, N, O, s, k, c, P, t, Q, R, d, S, T, U, V int32
	var W, X int32
	var h, Y, Z, aa, ab, u, ac, ad, ae, af, ag, v, ah, l, n, ai int64
	var w, x, i, y, z, aj, ak, al, am, an, ao, ap, aq, ar, o, as int64
	var j, A, B, C, at, p, D, E, F, G, au, q, H, I, J, K int64
	var av, r, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int64
	var aI, aJ, aK, aL, aM, aN, e, f, g float64
	L = m.G0
	b = L - 2512
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(N-(b+464)) < 131073 {
		goto e
	}
	Fn8678(m, b+464)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
e:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = h
	Y = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Z
	aI = *(*float64)(unsafe.Add(a, uint32(l4)))
	aa = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	s = 3
	Fn9120(m, b+416, s)
	a = m.M
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+416))
	c = k + base.I32_trunc_sat_f64_u(aJ)
	P = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(P)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(aa)
	ab = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = aI
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681586370651619328
	aK = *(*float64)(unsafe.Add(a, uint32(b)+432))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = aK
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(s)
	t = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[26])))
	if t != 0 {
		goto i
	}
	Q = Fn10115(m, 196000)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(Q)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = u
	ac = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ae
	Fn9394(m, b+368, b+248, 2182056, b+232)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
j:
	d = k + l1
	aL = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = aL
	af = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ag
	v = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = v
	ah = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ah
	Fn10157(m, b+368, b+216, 99680, 2833152)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = l
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ai
	aM = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = l
	Fn10157(m, b+368, b+200, 139696, 2833224)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = x
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = i
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = y
	z = 4684039930849001472
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	aj = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = x
	al = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = z
	an = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ao
	Fn9924(m, b+368, b+184, b+168, b+152, b+136, b+120, b+104)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ap
	aN = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = aN
	aq = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ar
	Fn10157(m, b+368, b+88, 143416, 2833296)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = o
	as = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = as
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = j
	e = *(*float64)(unsafe.Add(a, uint32(b)+416))
	A = o + -1
	if 3 < uint64(A) {
		goto b
	}
	switch base.I32_wrap_i64(A) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	B = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(B) {
		goto l
	}
	C = B
m:
	p = C
f:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = p
	f = *(*float64)(unsafe.Add(a, uint32(b)+448))
	D = *(*int64)(unsafe.Add(a, uint32(b)+456))
	E = D + -1
	if 3 < uint64(E) {
		goto c
	}
	switch base.I32_wrap_i64(E) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto n
	}
	F = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(F) {
		goto o
	}
	G = F
p:
	q = G
g:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = -536561674211272
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = q
	g = *(*float64)(unsafe.Add(a, uint32(l5)))
	H = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	I = H + -1
	if 3 < uint64(I) {
		goto d
	}
	switch base.I32_wrap_i64(I) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto q
	}
	J = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(J) {
		goto r
	}
	K = J
s:
	r = K
h:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	aw = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aB
	Fn9895(m, b+368, b+72, b+56, b+40, 5, b+264)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if X == 0 {
		goto t
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aF
	Fn10004(m, l0, b+24, b+8)
	a = m.M
u:
	m.G0 = b + 2512
	return
a:
	return
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(t)
	goto j
b:
	p = o<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
k:
	if base.F64_ge(e, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
v:
	at = Fn9997(m, e)
	a = m.M
	p = at
	goto f
l:
	C = 9221120237041090560
	goto m
c:
	q = D<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
n:
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
w:
	au = Fn9997(m, f)
	a = m.M
	q = au
	goto g
o:
	G = 9221120237041090560
	goto p
d:
	r = H<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto h
q:
	if base.F64_ge(g, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto d
	}
x:
	av = Fn9997(m, g)
	a = m.M
	r = av
	goto h
r:
	K = 9221120237041090560
	goto s
t:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aH
	goto u
}
func Fn5287(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var B, b, C, D, E, F, G, h, H, I, J, K, L, N, O, P int32
	var Q, R, i, S, T, U, e, V int32
	var c, W, X, j, Y, Z, f, k, aa, ab, ac, g, ad, ae, l, af int64
	var ag, ah, ai, n, aj, ak, o, p, al, am, an, ao, ap, aq, q, ar int64
	var as, r, s, at, au, av, aw, ax, ay, az, d, aA, aB, aC, aD, aE int64
	var aF, t, aG, aH, aI, aJ, aK, aL, aM, aN int64
	var aO, aP, aQ, u, aR, v, w, x, y, aS, z, A float64
	B = m.G0
	b = B - 2624
	m.G0 = b
	if 33030144 <= uint32(b+576) {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(C-(b+576)) < 131073 {
		goto e
	}
	Fn8678(m, b+576)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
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
	E = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if E != 0 {
		goto k
	}
	Fn9120(m, b+560, 2)
	a = m.M
	W = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l6))) = X
k:
	j = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if j == 0 {
		goto f
	}
	if j != 7 {
		goto l
	}
	aO = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.I32_trunc_sat_f64_u(aO) == 0 {
		goto f
	}
l:
	Y = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Z
	Fn10157(m, b+448, b+336, 501344, 4374672)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = f
	k = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = k
	if f != 0 {
		goto g
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if base.I32_trunc_sat_f64_u(aP) != 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	h = G + l1
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(h)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aa
	aQ = *(*float64)(unsafe.Add(a, uint32(h)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = aQ
g:
	ab = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ac
	Fn10157(m, b+448, b+320, 206696, 4374744)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = g
	u = *(*float64)(unsafe.Add(a, uint32(b)+448))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = u
	ad = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ae
	Fn10157(m, b+512, b+304, 501360, 4374816)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if l == 0 {
		goto c
	}
	if l != 7 {
		goto m
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.I32_trunc_sat_f64_u(aR) == 0 {
		goto c
	}
m:
	af = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ai
	Fn9886(m, b+432, b+288, b+272)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if 1 < uint64(n+-1) {
		goto n
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+432))
	w = float64(0)
	if base.F64_gt(v, w)|base.F64_lt(v, w) == 1 {
		goto h
	}
c:
	if g == 0 {
		goto d
	}
	if g != 7 {
		goto o
	}
	if base.I32_trunc_sat_f64_u(u) == 0 {
		goto d
	}
o:
	an = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aq
	Fn9886(m, b+400, b+208, b+192)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if 1 < uint64(q+-1) {
		goto p
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+400))
	y = float64(0)
	if base.F64_gt(x, y)|base.F64_lt(x, y) == 1 {
		goto i
	}
d:
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	i = R + l1
	av = int64(*(*uint8)(unsafe.Add(a, uint32(i)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = av
	aS = *(*float64)(unsafe.Add(a, uint32(i)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aS
	aw = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = az
	Fn9878(m, b+480, b+128, b+112)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	aA = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aD = *(*int64)(unsafe.Add(a, uint32(l5)))
	aE = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aC
	Fn9876(m, b+368, b+96, b+80, b+64, b+48)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if 1 < uint64(t+-1) {
		goto q
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+368))
	A = float64(0)
	e = base.F64_gt(z, A) | base.F64_lt(z, A) ^ 1
j:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(e)
	V = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if V == 0 {
		goto r
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aL
	Fn10004(m, l0, b+16, b)
	a = m.M
b:
	m.G0 = b + 2624
	return
a:
	return
f:
	Fn10017(m, 42, 96968)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	L = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if L == 0 {
		goto s
	}
	o = 2
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = o
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = o
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = am
	Fn10004(m, l0, b+240, b+224)
	a = m.M
	goto b
n:
	if n == 0 {
		goto c
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ak
	K = Fn10003(m, b+256)
	a = m.M
	if K == 0 {
		goto c
	}
	goto h
s:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
i:
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Q == 0 {
		goto t
	}
	r = 2
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	s = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = r
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = au
	Fn10004(m, l0, b+160, b+144)
	a = m.M
	goto b
p:
	if q == 0 {
		goto d
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = as
	P = Fn10003(m, b+176)
	a = m.M
	if P == 0 {
		goto d
	}
	goto i
t:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
q:
	if base.B2i32(t == 0) != 0 {
		e = 1
		goto j
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aH
	U = Fn10003(m, b+32)
	a = m.M
	e = base.B2i32(U == 0)
	goto j
r:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aN
	goto b
}
func Fn5626(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var J, b, K, L, N, O, P, h, n, i, c, o, Q, R, p, S int32
	var j, T, U, V, q, W, X, Y, Z, g, aa, ab, ac, ad, ae, af int32
	var ag, ah int32
	var d, ai, aj, r, s, ak, al, am, an, e, ao, ap, aq, ar, f, t int64
	var u, as, at, au, av, aw, ax, ay, az, aA, aB, aC, v, w, x, aD int64
	var y, aE, z, k, A, B, aF, aG, aH, l, aI, C, D, aJ, aK, E int64
	var F, aL, aM int64
	var aN, aO, G, H, aP, aQ, aR, I, aS float64
	J = m.G0
	b = J - 2480
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(K-(b+432)) < 131073 {
		goto i
	}
	Fn8678(m, b+432)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
i:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	ai = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aj
	Fn10157(m, b+416, b+272, 135176, 6027936)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = r
	aN = *(*float64)(unsafe.Add(a, uint32(b)+416))
	s = int64(*(*uint32)(unsafe.Add(a, uint32(b)+424)))
	if s == 72 {
		goto j
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = al
	Fn9115(m, b+400, b+256)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = an
	Fn10116(m, b+240)
	a = m.M
j:
	P = 0
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	n = base.I32_trunc_sat_f64_u(aN)
	i = h + n
	c = P
c:
	if s != 72 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	if o <= c {
		goto b
	}
	if uint32(o) <= uint32(c) {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(Q) <= uint32(c) {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e = *(*int64)(unsafe.Add(a, uint32(h+R+c<<3)))
	if e == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(e) {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
e:
	x = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = x
	aD = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aD
	if base.I32_wrap_i64(x) != 0 {
		goto m
	}
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(n)
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	aE = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aE
	Fn9424(m, b+368, b+128, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
m:
	g = c + 1
f:
	z = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = z
	k = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+384))
	Fn10157(m, b+320, b+112, 139696, 6028008)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	ab = Fn10129(m, b+96, 102208, 10)
	a = m.M
	if ab != 0 {
		I = aQ
		l = k
		goto n
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aG
	Fn10157(m, b+336, b+80, 594416, 6028080)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+336))
	aH = *(*int64)(unsafe.Add(a, uint32(b)+344))
	I = aR
	l = aH
n:
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	aI = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	Fn10157(m, b+320, b+64, 183536, 6028152)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	Fn10157(m, b+320, b+48, 368, 6028224)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if af != 7 {
		c = g
		goto c
	}
	aS = *(*float64)(unsafe.Add(a, uint32(b)+320))
	if base.I32_trunc_sat_f64_u(aS) != 0 {
		c = g
		goto c
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aK
	Fn10157(m, b+320, b+32, 183536, 6028296)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	aL = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aM
	Fn5690(m, b+320, l1, b+16, b)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		c = g
		goto c
	}
a:
	return
d:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = w
	goto e
b:
	au = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if au != 0 {
		goto o
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+400))
	if base.I32_trunc_sat_f64_u(aP) == 0 {
		goto p
	}
o:
	Fn10117(m)
	a = m.M
	av = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aw
	Fn9116(m, b+320, b+192)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
p:
	ax = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aC
	Fn5620(m, b+320, b+176, b+160, b+144)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	v = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	m.G0 = b + 2480
	return
k:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ap
	Fn9207(m, b+320, b+224)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ar
	aO = *(*float64)(unsafe.Add(a, uint32(b)+400))
	j = h + base.I32_trunc_sat_f64_u(aO)
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(T) < 3 {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(U) <= 2 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)+4))
	f = *(*int64)(unsafe.Add(a, uint32(h+V)+16))
	if f == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(f) {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f
h:
	u = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if 1 < uint64(u+-1) {
		goto r
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+288))
	H = float64(0)
	if base.F64_gt(G, H)|base.F64_lt(G, H) != 1 {
		g = c
		goto f
	}
	goto b
l:
	if e&4398046511104 != 0 {
		p = b + 320
		*(*int64)(unsafe.Add(a, uint32(p)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(p))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto e
g:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = t
	goto h
q:
	if f&4398046511104 != 0 {
		q = b + 288
		*(*int64)(unsafe.Add(a, uint32(q)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(q))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto h
r:
	if u == 0 {
		g = c
		goto f
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = at
	W = Fn10003(m, b+208)
	a = m.M
	if W == 0 {
		g = c
		goto f
	}
	goto b
	goto b
}
func Fn5660(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, E, F, G, H, I, J, K, L, N, O, P, Q, R, e int32
	var S, d, T, U, V, f, W, X, Y, g, Z, aa, ab, h, ac, ad int32
	var ae, i, af, ag, ah, j, ai, aj int32
	var c, k, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, l, n int64
	var aw, ax, ay, az, o, p, aA, aB, q, r, aC, aD, s, aE, aF, t int64
	var u, aG, aH, v, w, aI, aJ, x, y, aK, aL, z, A, aM, aN, B int64
	var aO, aP, C float64
	D = m.G0
	b = D - 2592
	m.G0 = b
	if 33030144 <= uint32(b+544) {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(E-(b+544)) < 131073 {
		goto d
	}
	Fn8678(m, b+544)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
d:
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
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if k == c {
		goto e
	}
	if k != 7 {
		goto f
	}
	aO = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(aO) == 0 {
		goto e
	}
f:
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = al
	Fn10157(m, b+528, b+336, 3152, 6114624)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = an
	Fn10157(m, b+512, b+320, 139696, 6114696)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ap
	I = Fn10129(m, b+304, 98904, 14)
	a = m.M
	if I != 0 {
		goto g
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ar
	Fn10157(m, b+496, b+288, 139696, 6114768)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = at
	K = Fn10129(m, b+272, 599464, 10)
	a = m.M
	if K == 0 {
		goto a
	}
g:
	au = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = av
	Fn10157(m, b+432, b+256, 139696, 6114840)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = l
	N = Fn10129(m, b+240, 98904, 14)
	a = m.M
	if N == 0 {
		goto h
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ax
	Fn10157(m, b+464, b+224, 129200, 6114912)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
i:
	o = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = p
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = p
	Fn10157(m, b+432, b+192, 183536, 6115056)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = r
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = q
	Fn5661(m, b+448, b, b+176, b+160)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if e|128 != 195 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	aP = *(*float64)(unsafe.Add(a, uint32(b)+448))
	d = S + base.I32_trunc_sat_f64_u(aP)
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	switch T + -6 {
	case 0:
		goto j
	default:
	case 2:
		goto k
	case 4:
		goto l
	case 7:
		goto m
	case 8:
		goto n
	}
a:
	C = float64(0)
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = C
	m.G0 = b + 2592
	return
b:
	return
c:
	C = float64(1)
	goto o
e:
	Fn10017(m, 42, 96968)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = az
	Fn10157(m, b+464, b+208, 111688, 6114984)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	goto i
m:
	if e != 195 {
		goto p
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	j = ag
q:
	if j != 117 {
		goto a
	}
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = A
	aM = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aN
	B = 4695625553590353920
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	ai = Fn10130(m, b+144, b+128)
	a = m.M
	if ai != 0 {
		goto c
	}
	goto a
j:
	if e != 195 {
		goto r
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	i = ad
s:
	if i != 117 {
		goto a
	}
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = y
	aK = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aL
	z = 4695616826216808448
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = y
	af = Fn10130(m, b+112, b+96)
	a = m.M
	if af != 0 {
		goto c
	}
	goto a
n:
	if e != 195 {
		goto t
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	h = aa
u:
	if h != 117 {
		goto a
	}
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = w
	aI = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aJ
	x = 4695614833351983104
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	ac = Fn10130(m, b+80, b+64)
	a = m.M
	if ac != 0 {
		goto c
	}
	goto a
l:
	if e != 195 {
		goto v
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	g = X
w:
	if g != 117 {
		goto a
	}
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = u
	aG = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	v = 4693984326327468032
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	Z = Fn10130(m, b+48, b+32)
	a = m.M
	if Z != 0 {
		goto c
	}
	goto a
k:
	if e != 195 {
		goto x
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	f = U
y:
	if f != 117 {
		goto a
	}
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = s
	aE = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	t = 4693984188888514560
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = t
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	W = Fn10130(m, b+16, b)
	a = m.M
	if W == 0 {
		goto a
	}
	goto c
x:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	f = V
	goto y
v:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	g = Y
	goto w
t:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	h = ab
	goto u
r:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	i = ae
	goto s
p:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	j = ah
	goto q
}
func Fn5952(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var D, b, E, F, k, c, l, e, G, H, I, f, n, g, J, h int32
	var K, L, N, O, i, P, Q, R, S, T, U, V, j, W, X, Y int32
	var d, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an int64
	var o, p, ao, ap, aq, ar, as, at, au, av, aw, ax, q, r, ay, az int64
	var aA, aB, aC, s, t, u, aD, aE, v, aF, aG, w, x, aH, aI int64
	var aJ, y, z, aK, aL, A, aM, aN, aO, aP, B, aQ, C float64
	D = m.G0
	b = D - 2416
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(E-(b+368)) < 131073 {
		goto g
	}
	Fn8678(m, b+368)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
g:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	c = k + l1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+480)))
	if l|128 != 195 {
		goto b
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(c)+472))
	e = k + base.I32_trunc_sat_f64_u(aJ)
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if G != 1 {
		goto b
	}
	if l != 195 {
		goto k
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	f = H
l:
	if f == 46 {
		goto m
	}
	n = f & 65503
	if n == 69 {
		goto n
	}
	if n != 88 {
		goto b
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+432)))
	y = *(*float64)(unsafe.Add(a, uint32(c)+424))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = base.I64_extend_i32_u(g)
	Fn5927(m, b+320, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if g&127 != 67 {
		goto o
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if Z&4294967167 != 67 {
		goto c
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ad
	Fn10122(m, b+352, b+224, b+208)
	a = m.M
p:
	aP = *(*float64)(unsafe.Add(a, uint32(b)+352))
	s = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*uint8)(unsafe.Add(a, uint32(c)+432)) = uint8(s)
	*(*float64)(unsafe.Add(a, uint32(c)+424)) = aP
	if uint32(base.I32_wrap_i64(s)) < 3 {
		goto h
	}
	Fn10056(m, l1)
	a = m.M
h:
	V = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+416)) = uint8(V)
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = 4691421914478936064
	Fn10056(m, l1)
	a = m.M
	t = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
d:
	m.G0 = b + 2416
	return
a:
	return
b:
	B = *(*float64)(unsafe.Add(a, uint32(c)+456))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = B
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+464)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = base.I64_extend_i32_u(j)
	if j != 4 {
		goto q
	}
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = u
	aD = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aE
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	Fn9070(m, b+336, 2, b+48, b+32)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
r:
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = w
	x = 4693146704625532928
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	aH = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b))) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aI
	Fn5928(m, l0, l1, b+16, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto d
k:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	f = I
	goto l
c:
	az = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aC
	Fn9559(m, b+352, b+256, b+240)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto p
o:
	if g != 1 {
		goto c
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if ay != 1 {
		goto c
	}
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+432)) = uint8(T)
	aO = *(*float64)(unsafe.Add(a, uint32(b)+320))
	*(*float64)(unsafe.Add(a, uint32(c)+424)) = base.F64_add(y, aO)
	goto h
n:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+432)))
	A = *(*float64)(unsafe.Add(a, uint32(c)+424))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = base.I64_extend_i32_u(i)
	Fn5927(m, b+320, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if i&127 != 67 {
		goto s
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if ao&4294967167 != 67 {
		goto e
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = as
	Fn10122(m, b+352, b+160, b+144)
	a = m.M
t:
	aN = *(*float64)(unsafe.Add(a, uint32(b)+352))
	q = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*uint8)(unsafe.Add(a, uint32(c)+432)) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(c)+424)) = aN
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto i
	}
	Fn10056(m, l1)
	a = m.M
i:
	S = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+416)) = uint8(S)
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = 4693147666698207232
	Fn10056(m, l1)
	a = m.M
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	goto d
m:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+432)))
	z = *(*float64)(unsafe.Add(a, uint32(c)+424))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = base.I64_extend_i32_u(h)
	Fn5927(m, b+320, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if h&127 != 67 {
		goto u
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if ae&4294967167 != 67 {
		goto f
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ai
	Fn10122(m, b+352, b+96, b+80)
	a = m.M
v:
	aL = *(*float64)(unsafe.Add(a, uint32(b)+352))
	o = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*uint8)(unsafe.Add(a, uint32(c)+432)) = uint8(o)
	*(*float64)(unsafe.Add(a, uint32(c)+424)) = aL
	if uint32(base.I32_wrap_i64(o)) < 3 {
		goto j
	}
	Fn10056(m, l1)
	a = m.M
j:
	O = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+416)) = uint8(O)
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = 4693147529259253760
	Fn10056(m, l1)
	a = m.M
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	goto d
f:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = an
	Fn9559(m, b+352, b+128, b+112)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto v
u:
	if h != 1 {
		goto f
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if aj != 1 {
		goto f
	}
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+432)) = uint8(L)
	aK = *(*float64)(unsafe.Add(a, uint32(b)+320))
	*(*float64)(unsafe.Add(a, uint32(c)+424)) = base.F64_add(z, aK)
	goto j
e:
	au = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ax
	Fn9559(m, b+352, b+192, b+176)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto t
s:
	if i != 1 {
		goto e
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if at != 1 {
		goto e
	}
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+432)) = uint8(Q)
	aM = *(*float64)(unsafe.Add(a, uint32(b)+320))
	*(*float64)(unsafe.Add(a, uint32(c)+424)) = base.F64_add(A, aM)
	goto i
q:
	if j == 1 {
		C = B
		goto w
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	Fn9067(m, b+288, b+64)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+288))
	C = aQ
w:
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_mul(C, float64(0))
	goto r
}
func Fn6106(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var P, b, Q, R, S, T, U, V, W, X, Y, k, r, s, h, Z int32
	var t, aa, ab, f, i, ac, d, u, ad, ae, af, ag, ah, ai, aj, ak int32
	var c, al, am, an, ao, l, n, v, ap, aq, ar, as, w, x, j, at int64
	var au, av, aw, ax, y, ay, o, az, aA, z, aB, aC, aD, aE, aF, aG int64
	var aH, aI, aJ, A, aK, aL, aM, aN, aO, aP, aQ, aR, B, C, D, aS int64
	var p, E, F, G, H, aT, q, I, J, aU, aV int64
	var K, L, aW, aX, e, aY, aZ, g, a0, N, O float64
	P = m.G0
	b = P - 2528
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Q-(b+464)) < 131073 {
		goto d
	}
	Fn8678(m, b+464)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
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
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S != 0 {
		goto l
	}
	Fn9120(m, b+448, 2)
	a = m.M
	al = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l3))) = am
l:
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ao
	Fn10157(m, b+2512, b+272, 710344, 5434080)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l
	Fn6096(m, b+2512, b+256)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	if 1 < uint64(v+-1) {
		goto m
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) == 1 {
		goto e
	}
f:
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ax
	Fn10157(m, b+2512, b+160, 392, 5438184)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = y
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ay
	aX = *(*float64)(unsafe.Add(a, uint32(b)+448))
	o = y
	e = aX
n:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(l1)
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	r = k + l1
	az = int64(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[27]))))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = az
	aY = *(*float64)(unsafe.Add(a, uint32(r)+uint32(_consts[28])))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aY
	aZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Fn9120(m, b+384, 2)
	a = m.M
	g = *(*float64)(unsafe.Add(a, uint32(b)+384))
	s = base.I32_trunc_sat_f64_u(g)
	h = k + s
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(aA)
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = aZ
	Z = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(Z)
	t = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[29])))
	if t != 0 {
		goto o
	}
	aa = Fn10115(m, 710720)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(aa)
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	aB = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aD
	Fn9394(m, b+2512, b+144, 2469840, b+128)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
p:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aF
	f = b + 304
	i = b + 112
	ac = m.G0
	d = ac - 48
	m.G0 = d
	u = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if u == 6 {
		goto q
	}
	if u != 33 {
		goto r
	}
	aG = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aH
	Fn8721(m, d+32, d+16)
	a = m.M
	aI = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = aJ
	Fn8779(m, f, d)
	a = m.M
g:
	m.G0 = d + 48
	A = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(A+-1) {
		goto s
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+304))
	O = float64(0)
	if base.F64_gt(N, O)|base.F64_lt(N, O) == 1 {
		goto h
	}
i:
	Fn10017(m, 42, 243456)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = as
	Fn6107(m, b+416, l1, b+224)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = x
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = w
	at = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = au
	Fn9870(m, b+2512, b+208, b+192, b+176)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	aW = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	o = av
	e = aW
	goto n
m:
	if v == 0 {
		goto f
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aq
	V = Fn10003(m, b+240)
	a = m.M
	if V == 0 {
		goto f
	}
	goto e
o:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(t)
	goto p
q:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	a0 = *(*float64)(unsafe.Add(a, uint32(i)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+base.I32_trunc_sat_f64_u(a0))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[30]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(af)>>4) & 1)
	goto g
r:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto g
h:
	Fn9120(m, b+368, 4)
	a = m.M
	aM = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aN
	Fn10157(m, b+352, b+80, 376, 5438256)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aR
	Fn9306(m, b+2512, b+64, b+48)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	B = o + -1
	if 3 < uint64(B) {
		goto b
	}
	switch base.I32_wrap_i64(B) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto t
	}
	C = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(C) {
		goto u
	}
	D = C
v:
	p = D
j:
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = p
	E = *(*int64)(unsafe.Add(a, uint32(b)+392))
	F = E + -1
	if 3 < uint64(F) {
		goto c
	}
	switch base.I32_wrap_i64(F) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto w
	}
	G = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(G) {
		goto x
	}
	H = G
y:
	q = H
k:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	I = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	aU = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aV
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	Fn9895(m, l0, b+32, b+16, b, 2, b+288)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.G0 = b + 2528
	return
s:
	if A == 0 {
		goto i
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aL
	ag = Fn10003(m, b+96)
	a = m.M
	if ag == 0 {
		goto i
	}
	goto h
b:
	p = o<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto j
t:
	if base.F64_ge(e, float64(0)) == 0 {
		goto z
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
z:
	aS = Fn9997(m, e)
	a = m.M
	p = aS
	goto j
u:
	D = 9221120237041090560
	goto v
c:
	q = E<<43 | base.I64_extend_i32_u(s) | -2251799813685248
	goto k
w:
	if base.F64_ge(g, float64(0)) == 0 {
		goto A
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto c
	}
A:
	aT = Fn9997(m, g)
	a = m.M
	q = aT
	goto k
x:
	H = 9221120237041090560
	goto y
}
func Fn6212(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var C, b, D, E, F, G, H, I, J, K, L, N, k, l, O, P int32
	var Q, R, S, T, U, n, o, V, p, f, g, W, X, Y, d, Z int32
	var q, aa, ab, ac int32
	var c, r, ad, ae, h, af, s, t, ag, ah, ai, aj, ak, al, am, an int64
	var u, ao, ap, i, aq, v, w, ar, as, at, au, av, aw, ax, ay, x int64
	var az, aA, j, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, y, aL, aM int64
	var aN, e, aO, aP, aQ, aR int64
	var z, A, aS, aT, aU, aV, B, aW, aX float64
	C = m.G0
	b = C - 2576
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(D-(b+528)) < 131073 {
		goto b
	}
	Fn8678(m, b+528)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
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
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
e:
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(r+-1) {
		goto f
	}
	z = *(*float64)(unsafe.Add(a, uint32(l3)))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto c
	}
d:
	P = *(*int32)(unsafe.Add(a, _consts[31]))
	if P != 0 {
		goto g
	}
	Q = Fn10115(m, 478456)
	a = m.M
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(Q)
	R = Fn10115(m, 478480)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(R)
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = i
	aq = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aq
	Fn9552(m, b+432, b+240)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	v = 4684437129424535552
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = v
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = w
	ar = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = au
	Fn9136(m, b+432, b+224, b+208, b+192, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aw
	Fn9552(m, b+432, b+176)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, _consts[31])) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, _consts[32])) = ay
g:
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	o = n + l1
	x = int64(*(*uint8)(unsafe.Add(a, uint32(o)+144)))
	aU = *(*float64)(unsafe.Add(a, uint32(o)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = x
	az = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = az
	Fn10157(m, b+432, b+160, 125840, 4314912)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+440))
	aV = *(*float64)(unsafe.Add(a, uint32(b)+432))
	p = 4314984
	f = 35131536
	j = aA
	B = aV
	g = n
h:
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
	aB = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aB
	Fn10157(m, b+448, b+144, 220888, p)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aH
	Fn9870(m, b+512, b+128, b+112, b+96)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aJ
	Fn10157(m, b+480, b+80, 225600, 4315056)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aW = *(*float64)(unsafe.Add(a, uint32(b)+480))
	aK = *(*int64)(unsafe.Add(a, uint32(b)+488))
	Fn9120(m, b+464, 2)
	a = m.M
	aX = *(*float64)(unsafe.Add(a, uint32(b)+464))
	d = g + base.I32_trunc_sat_f64_u(aX)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aK)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = aW
	Z = 1
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(Z)
	q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[33])))
	if q != 0 {
		goto i
	}
	aa = Fn10115(m, 478504)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(aa)
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	aL = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	Fn9394(m, b+432, b+64, 2292720, b+48)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
j:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e
	aO = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b))) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aR
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		m.G0 = b + 2576
		return
	}
a:
	return
c:
	H = *(*int32)(unsafe.Add(a, _consts[34]))
	if H != 0 {
		goto k
	}
	I = Fn10115(m, 478304)
	a = m.M
	h = 72
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(I)
	J = Fn10115(m, 478328)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(J)
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = h
	af = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = af
	Fn9552(m, b+432, b+336)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	s = 4684437129424535552
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = s
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = t
	ag = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aj
	Fn9136(m, b+432, b+320, b+304, b+288, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = al
	Fn9552(m, b+432, b+272)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, _consts[34])) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, _consts[35])) = an
k:
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	l = k + l1
	u = int64(*(*uint8)(unsafe.Add(a, uint32(l)+144)))
	aS = *(*float64)(unsafe.Add(a, uint32(l)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = u
	ao = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ao
	Fn10157(m, b+432, b+256, 125840, 4314768)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+440))
	aT = *(*float64)(unsafe.Add(a, uint32(b)+432))
	p = 4314840
	f = 35131520
	j = ap
	B = aT
	g = k
	goto h
f:
	if r == 0 {
		goto d
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ae
	G = Fn10003(m, b+352)
	a = m.M
	if G == 0 {
		goto d
	}
	goto c
i:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(q)
	goto j
}
func Fn6240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var w, b, x, y, z, A, B, C, D, E, F, G, H, I, J, d int32
	var K, e, L, N, O, P, Q int32
	var c, f, R, S, g, T, U, V, W, X, Y, Z, aa, ab, ac, ad int64
	var ae, af, h, i, j, ag, ah, ai, aj, k, ak, al, am, an, ao, ap int64
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int64
	var aG, aH, l, n, aI, aJ, aK, o, aL, aM, aN, aO, aP, aQ, aR, aS int64
	var aT, aU, aV, aW, aX, aY, aZ int64
	var p, q, r, s, t, u, a0, v float64
	w = m.G0
	b = w - 2656
	m.G0 = b
	if 33030144 <= uint32(b+608) {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(x-(b+608)) < 131073 {
		goto d
	}
	Fn8678(m, b+608)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	f = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(f+-1) {
		goto k
	}
	p = *(*float64)(unsafe.Add(a, uint32(l5)))
	q = float64(0)
	if base.F64_gt(p, q)|base.F64_lt(p, q) == 1 {
		goto e
	}
b:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if B == 0 {
		goto l
	}
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
	Fn10004(m, l0, b+16, b)
	a = m.M
c:
	m.G0 = b + 2656
	return
a:
	return
f:
	ab = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if ab&4294967167 != 67 {
		goto m
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ad
n:
	h = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = h
	i = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = i
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = 4686388487685931008
	Fn10143(m, b+592, 3, b+480)
	a = m.M
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aj
	Fn9878(m, b+464, b+368, b+352)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if 1 < uint64(k+-1) {
		goto o
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+464))
	u = float64(0)
	if base.F64_gt(t, u)|base.F64_lt(t, u) == 1 {
		goto g
	}
h:
	aO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aT
	Fn9873(m, b+528, b+96, b+80, b+64)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
i:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Q == 0 {
		goto p
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aX
	Fn10004(m, l0, b+48, b+32)
	a = m.M
	goto c
e:
	g = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(g+-1) {
		goto q
	}
	r = *(*float64)(unsafe.Add(a, uint32(l3)))
	s = float64(0)
	if base.F64_gt(r, s)|base.F64_lt(r, s) != 1 {
		goto b
	}
	goto f
k:
	if f == 0 {
		goto b
	}
	R = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = S
	z = Fn10003(m, b+416)
	a = m.M
	if z == 0 {
		goto b
	}
	goto e
q:
	if g == 0 {
		goto b
	}
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = U
	A = Fn10003(m, b+400)
	a = m.M
	if A != 0 {
		goto f
	}
	goto b
l:
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	goto c
m:
	ae = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = af
	Fn9072(m, b+528, b+384)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto n
g:
	am = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = an
	F = Fn10129(m, b+320, 208064, 7)
	a = m.M
	if F == 0 {
		goto r
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = at
	Fn9878(m, b+560, b+304, b+288)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ax
	Fn9891(m, b+544, b+272, b+256)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aD
	Fn9873(m, b+528, b+240, b+224, b+208)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto i
o:
	if k == 0 {
		goto h
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = al
	E = Fn10003(m, b+336)
	a = m.M
	if E == 0 {
		goto h
	}
	goto g
r:
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aH
	Fn9878(m, b+576, b+192, b+176)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if l == 0 {
		goto j
	}
	if l != 7 {
		goto s
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+576))
	if base.I32_trunc_sat_f64_u(a0) == 0 {
		goto j
	}
s:
	d = 0
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	e = Fn10106(m, d, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K+e))) = d
	v = base.F64_convert_i32_u(e)
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = v
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	aI = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aK
	Fn9212(m, b+528, b+160, b+144)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = v
	o = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	aL = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aN
	Fn9899(m, b+528, b+128, b+112)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto i
j:
	Fn10017(m, 42, 97192)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aZ
	goto c
}
func Fn6261(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var y, b, z, A, B, C, D, h, E, F, G, H, I, i, J, K int32
	var L, N, O, P, Q, R, f, S int32
	var c, j, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int64
	var ah, ai, aj, d, ak, al, am, an, ao, ap, aq, ar, as, at, au, av int64
	var aw, ax, ay, az, aA, aB, aC, k, g, aD, aE, aF, aG, aH, aI, aJ int64
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, l, aU, aV, aW, aX int64
	var aY, aZ, n, a0, o, p, q, a1, r, a2, s, t, u, a3, e, v float64
	var w, x float64
	y = m.G0
	b = y - 2496
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(z-(b+432)) < 131073 {
		goto d
	}
	Fn8678(m, b+432)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if j == c {
		goto e
	}
	if j != 7 {
		goto k
	}
	aY = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(aY) == 0 {
		goto e
	}
k:
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = U
	Fn10157(m, b+416, b+336, 149184, 4413552)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = W
	Fn10157(m, b+2480, b+320, 97168, 4413624)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+2488))
	if D != 0 {
		goto f
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	h = base.I32_trunc_sat_f64_u(aZ)
	if h != 0 {
		goto f
	}
	if h != 0 {
		goto l
	}
	n = float64(1)
m:
	d = 2
	o = n
n:
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	if 1 < uint64(d+-1) {
		goto o
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+400))
	q = float64(0)
	if base.F64_gt(p, q)|base.F64_lt(p, q) == 1 {
		goto g
	}
b:
	g = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	aD = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aD
	if 1 < uint64(g+-1) {
		goto p
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+400))
	u = float64(0)
	if base.F64_gt(t, u)|base.F64_lt(t, u) == 1 {
		goto h
	}
c:
	m.G0 = b + 2496
	return
a:
	return
e:
	Fn10017(m, 42, 96968)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	X = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aa
	Fn10157(m, l0, b+304, 97168, 4413696)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ai
	Fn6262(m, b+2480, l1, b+288, b+272, b+256, b+240)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	d = aj
	o = a0
	goto n
l:
	n = float64(0)
	goto m
g:
	am = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = an
	Fn10157(m, b+2480, b+208, 511736, 4413768)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ap
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if I != 0 {
		goto i
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(l0)))
	i = base.I32_trunc_sat_f64_u(a1)
	if i != 0 {
		goto i
	}
	if i != 0 {
		goto q
	}
	r = float64(1)
r:
	k = 2
	s = r
s:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = s
	goto b
o:
	if d == 0 {
		goto b
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = al
	G = Fn10003(m, b+224)
	a = m.M
	if G == 0 {
		goto b
	}
	goto g
i:
	aq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = at
	Fn10157(m, b+368, b+192, 511736, 4413840)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(l4)))
	av = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aw = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = au
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aB
	Fn6262(m, b+2480, l1, b+176, b+160, b+144, b+128)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	k = aC
	s = a2
	goto s
q:
	r = float64(0)
	goto r
h:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aH
	Fn10157(m, b+2480, b+96, 511752, 4413912)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 2
	O = *(*int32)(unsafe.Add(a, uint32(b)+2488))
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	if O|base.I32_trunc_sat_f64_u(a3) != 0 {
		goto t
	}
	e = float64(1)
u:
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = e
	v = float64(0)
	if base.F64_gt(e, v)|base.F64_lt(e, v) != 0 {
		goto v
	}
	aI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aL
	Fn10157(m, b+352, b+80, 511752, 4413984)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(l4)))
	aN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aO = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aM
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aT
	Fn6262(m, b+2480, l1, b+64, b+48, b+32, b+16)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	if 1 < uint64(l+-1) {
		goto w
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	x = float64(0)
	f = base.F64_gt(w, x) | base.F64_lt(w, x) ^ 1
j:
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(f)
v:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aX
	goto c
p:
	if g == 0 {
		goto c
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aF
	L = Fn10003(m, b+112)
	a = m.M
	if L == 0 {
		goto c
	}
	goto h
t:
	e = float64(0)
	goto u
w:
	if base.B2i32(l == 0) != 0 {
		f = 1
		goto j
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	R = Fn10003(m, b)
	a = m.M
	f = base.B2i32(R == 0)
	goto j
}
func Fn6856(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var R, b, S, T, U, c, V, W, j, X, Y, Z, p, aa, ab, ac int32
	var ad, ae, af, ag, ah, k, ai, aj, ak int32
	var q, al, r, s, t, u, am, v, w, x, y, z, an, h, A, B float64
	var l, f, C, ao, d float64
	var D, E, ap, aq, ar, F, as, at, au, av, aw, ax, G, ay, az, H int64
	var I, aA, aB, J, K, aC, aD, L, aE, aF, aG, aH, N, O, aI, aJ int64
	var aK, aL, n, aM, aN, aO, aP, aQ, aR, i, P, aS, aT, Q, o, g int64
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, e int64
	R = m.G0
	b = R - 2464
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(S-(b+400)) < 131073 {
		goto e
	}
	Fn8678(m, b+400)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 37
	q = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = q
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = D
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	c = U + l1
	E = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	al = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = E
	ap = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ap
	Fn10157(m, b+352, b+304, 130592, 4108920)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ar
	W = Fn10129(m, b+288, 3152, 5)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = q
	r = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 37
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(F)
	j = base.I32_wrap_i64(F)
	if uint32(j) < 3 {
		goto k
	}
	Fn10056(m, l1)
	a = m.M
k:
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = at
	Fn10157(m, b+384, b+272, 97816, 4108992)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ax
	Fn9881(m, b+320, b+256, b+240)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(G+-1) {
		goto l
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+320))
	t = float64(0)
	if base.F64_gt(s, t)|base.F64_lt(s, t) == 1 {
		goto f
	}
g:
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aB
	Fn10157(m, b+2448, b+208, 103912, 4109064)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = J
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aD
	Fn9881(m, b+368, b+192, b+176)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if 1 < uint64(L+-1) {
		goto m
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+368))
	x = float64(0)
	if base.F64_gt(w, x)|base.F64_lt(w, x) != 1 {
		goto d
	}
h:
	n = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = n
	aM = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aM
	if 1 < uint64(n+-1) {
		goto n
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+368))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) == 1 {
		goto i
	}
j:
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aR
	Fn6845(m, b+2448, b+80)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	i = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = h
	if 1 < uint64(i+-1) {
		goto o
	}
	A = float64(0)
	k = base.F64_gt(h, A) | base.F64_lt(h, A) ^ 1
p:
	if k != 0 {
		goto q
	}
	B = base.F64_convert_i32_s(W)
r:
	if k != 0 {
		goto s
	}
	Q = 2
t:
	l = B
	o = Q
u:
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = l
	f = l
	g = o
v:
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = g
	if 1 < uint64(g+-1) {
		goto w
	}
	C = float64(0)
	if base.F64_gt(f, C)|base.F64_lt(f, C) != 1 {
		goto c
	}
	d = f
	e = g
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	m.G0 = b + 2464
	return
a:
	return
f:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if p == 0 {
		goto x
	}
	H = 2
	u = float64(0)
	if p != 7 {
		d = u
		e = H
		goto b
	}
	am = *(*float64)(unsafe.Add(a, uint32(c)+24))
	if base.I32_trunc_sat_f64_u(am) != 0 {
		d = u
		e = H
		goto b
	}
x:
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = r
	I = 2
	v = float64(0)
	if uint32(j) < 3 {
		d = v
		e = I
		goto b
	}
	Fn10056(m, l1)
	a = m.M
	d = v
	e = I
	goto b
l:
	if G == 0 {
		goto g
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = az
	Z = Fn10003(m, b+224)
	a = m.M
	if Z == 0 {
		goto g
	}
	goto f
d:
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aH
	Fn10157(m, b+2448, b+144, 106808, 4109136)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = N
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aJ
	Fn9881(m, b+2448, b+128, b+112)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aL
	goto h
m:
	if L == 0 {
		goto d
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aF
	ac = Fn10003(m, b+160)
	a = m.M
	if ac != 0 {
		goto h
	}
	goto d
i:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+360))
	an = *(*float64)(unsafe.Add(a, uint32(b)+352))
	f = an
	g = aP
	goto v
n:
	if n == 0 {
		goto j
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aO
	af = Fn10003(m, b+96)
	a = m.M
	if af == 0 {
		goto j
	}
	goto i
o:
	P = 0
	if i == P {
		l = h
		o = P
		goto u
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	ah = Fn10003(m, b+64)
	a = m.M
	k = base.B2i32(ah == 0)
	goto p
q:
	B = h
	goto r
s:
	Q = i
	goto t
c:
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aX
	Fn10157(m, b+336, b+32, 107416, 4109424)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	Fn9881(m, b+2448, b+16, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	ao = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	d = ao
	e = a2
	goto b
w:
	if g == 0 {
		goto c
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aV
	ai = Fn10003(m, b+48)
	a = m.M
	if ai != 0 {
		d = f
		e = g
		goto b
	}
	goto c
	goto c
}
func Fn6912(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var J, b, K, L, N, O, P, Q, f, g, R, c, l, S, T, U int32
	var V, n, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var e, ah, ai, aj, ak, h, al, am, an, ao, ap, i, aq, ar, as, at int64
	var au, av, o, aw, ax, ay, az, aA, aB, p, q, aC, aD, r, s, t int64
	var aE, j, u, v, aF, aG, w, aH, aI, x, y, aJ, aK, z, A, B int64
	var aL, aM, aN, aO, C, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int64
	var a0, a1 int64
	var k, a2, d, a3, D, E, F, G, a4, H, I float64
	J = m.G0
	b = J - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(K-(b+448)) < 131073 {
		goto e
	}
	Fn8678(m, b+448)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
e:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ai
	Fn10157(m, b+416, b+312, 721928, 5485344)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ak
	Fn10157(m, b+400, b+296, 722064, 5485416)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if h == 0 {
		goto m
	}
	k = *(*float64)(unsafe.Add(a, uint32(l4)))
	if h != 7 {
		i = h
		d = k
		goto f
	}
	if base.I32_trunc_sat_f64_u(k) != 0 {
		i = h
		d = k
		goto f
	}
m:
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = am
	Fn10157(m, b+384, b+280, 721928, 5485488)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ao
	Fn10157(m, b+368, b+264, 722080, 5485560)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+376))
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+368))
	i = ap
	d = a2
f:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ar
	f = b + 352
	g = b + 248
	R = m.G0
	c = R - 48
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if l == 6 {
		goto n
	}
	if l != 33 {
		goto o
	}
	as = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = as
	at = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = at
	Fn8721(m, c+32, c+16)
	a = m.M
	au = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = au
	av = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = av
	Fn8779(m, f, c)
	a = m.M
g:
	m.G0 = c + 48
	o = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if 1 < uint64(o+-1) {
		goto p
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+352))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) == 1 {
		goto h
	}
i:
	Fn10017(m, 42, 243456)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
n:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	a3 = *(*float64)(unsafe.Add(a, uint32(g)))
	T = *(*int32)(unsafe.Add(a, uint32(S+base.I32_trunc_sat_f64_u(a3))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[30]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(U)>>4) & 1)
	goto g
o:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto g
h:
	n = b + 336
	Fn9120(m, n, 4)
	a = m.M
	ay = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aB
	Fn10157(m, n, b+216, 376, 5485632)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = q
	aC = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = p
	Fn9306(m, b+336, b+200, b+184)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	r = i + -1
	if 3 < uint64(r) {
		goto c
	}
	switch base.I32_wrap_i64(r) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto q
	}
	s = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(s) {
		goto r
	}
	t = s
s:
	j = t
j:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = j
	u = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = v
	aF = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = v
	Fn9895(m, b+432, b+168, b+152, b+136, 1, b+328)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(w+-1) {
		goto t
	}
	F = *(*float64)(unsafe.Add(a, uint32(l4)))
	G = float64(0)
	if base.F64_gt(F, G)|base.F64_lt(F, G) == 1 {
		goto k
	}
b:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aO
	Fn10157(m, b+336, b+72, 721928, 5485776)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = C
	aP = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aP
	if base.I32_wrap_i64(C) == 0 {
		goto u
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aT
	Fn9166(m, b+336, b+56, 317016, b+40, 5485848, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aV
d:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ae == 0 {
		goto v
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aZ
	Fn10004(m, l0, b+24, b+8)
	a = m.M
w:
	m.G0 = b + 2496
	return
p:
	if o == 0 {
		goto i
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ax
	V = Fn10003(m, b+232)
	a = m.M
	if V == 0 {
		goto i
	}
	goto h
c:
	j = i<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto j
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
x:
	aE = Fn9997(m, d)
	a = m.M
	j = aE
	goto j
r:
	t = 9221120237041090560
	goto s
u:
	Fn10017(m, 42, 96824)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	x = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if x == 0 {
		goto y
	}
	if x != 7 {
		goto l
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(a4) != 0 {
		goto l
	}
y:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = y
z:
	B = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(B+-1) {
		goto A
	}
	H = *(*float64)(unsafe.Add(a, uint32(b)+416))
	I = float64(0)
	if base.F64_gt(H, I)|base.F64_lt(H, I) == 1 {
		goto b
	}
	goto d
t:
	if w == 0 {
		goto b
	}
	aH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aI
	Z = Fn10003(m, b+120)
	a = m.M
	if Z == 0 {
		goto b
	}
	goto k
l:
	aJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aK
	Fn10157(m, b+336, b+104, 317016, 5485704)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = z
	goto z
A:
	if B == 0 {
		goto d
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aM
	ab = Fn10003(m, b+88)
	a = m.M
	if ab == 0 {
		goto d
	}
	goto b
v:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a1
	goto w
}
func Fn7335(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, b, t, u, f, c, e, g, h, i, v, w, x, y, z, A int32
	var d, B, C, D, E, F, G, H, I, J, K, L, N, O, P, Q int32
	var R, S, T, U, V, W, X, Y int32
	var j, k, l, Z, n, o, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int64
	var ak, al, p, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay int64
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, q, r, aJ, aK, aL, aM int64
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int64
	var a3, a4 float64
	s = m.G0
	b = s - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(t-(b+416)) < 131073 {
		goto b
	}
	Fn8678(m, b+416)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = j
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	c = Fn10114(m, l1, 1)
	a = m.M
	e = f + c
	a3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = a3
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(k)
	g = base.I32_wrap_i64(k)
	if uint32(g) < 3 {
		goto c
	}
	Fn10056(m, c)
	a = m.M
c:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 37
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(h)
	i = f + h
	l = int64(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[36]))))
	a4 = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[37])))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = l
	Z = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = Z
	Fn10157(m, b+368, b+320, 127168, 5644104)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	aa = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = af
	Fn9876(m, b+336, b+304, b+288, b+272, b+256)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aj
	Fn9166(m, b+400, b+240, 758112, b+224, 5644176, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = al
	Fn10157(m, b+336, b+208, 721928, 5644248)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = p
	am = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = am
	if base.I32_wrap_i64(p) == 0 {
		goto e
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aq
	Fn9166(m, b+384, b+192, 722080, b+176, 5644320, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = as
	A = 0
	d = *(*int32)(unsafe.Add(a, _consts[11]))
	B = Fn10113(m, d+6401, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(B)
	C = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if C == A {
		goto f
	}
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aw
	Fn9166(m, b+336, b+160, 758120, b+144, 5644968, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aA
	E = Fn10113(m, d+6403, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(E)
	F = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if F == 0 {
		goto g
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aE
	Fn9166(m, b+336, b+128, 758184, b+112, 5645616, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aI
	Fn10157(m, b+336, b+96, 721928, 5645688)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	I = Fn10113(m, d+6406, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(I)
	J = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if J == 0 {
		goto h
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	Fn9166(m, b+352, b+80, 244040, b+64, 5647128, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aO
	L = Fn10113(m, d+6407, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(L)
	N = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if N == 0 {
		goto i
	}
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aS
	Fn9166(m, b+336, b+48, 45304, b+32, 5647776, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aW
	P = Fn10113(m, d+6408, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(P)
	Q = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if Q == 0 {
		goto j
	}
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b))) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a0
	Fn9166(m, b+336, b+16, 513560, b, 5648136, 1)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a1
		a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = a2
		m.G0 = b + 2464
		return
	}
a:
	return
j:
	Fn10017(m, 42, 96824)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn10017(m, 42, 96824)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn10017(m, 42, 96824)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn10017(m, 42, 96824)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 96824)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 96824)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn10017(m, 42, 96824)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7945(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var B, a, C, D, E, d, F, G, H, I, J, K, L, N, O, P int32
	var Q, R, S, T, U, V int32
	var c, i, j, W, X, Y, Z, aa, ab, ac, ad, g, ae, k, l, n int64
	var af, ag, ah, ai, aj, ak, al, am, e, an, ao, f, o, p, ap, aq int64
	var ar, as, at, au, q, r, h, av, s, t, u, v, aw, ax, ay, az int64
	var w, aA, aB, aC, aD, aE, aF, x int64
	var aG, aH, y, aI, aJ, z, aK, A float64
	B = m.G0
	a = B - 2672
	m.G0 = a
	if 33030144 <= uint32(a+624) {
		goto b
	}
	C = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(C-(a+624)) < 131073 {
		goto b
	}
	Fn8678(m, a+624)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = c
	E = *(*int32)(unsafe.Add(b, _consts[0]))
	d = E + l1
	aG = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[38])))
	*(*float64)(unsafe.Add(b, uint32(a)+592)) = aG
	i = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[39]))))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = i
	j = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[40]))))
	aH = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[41])))
	*(*float64)(unsafe.Add(b, uint32(a)+576)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = i
	W = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = c
	X = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	Y = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = j
	Z = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = X
	Fn9876(m, a+608, a+384, a+368, a+352, a+336)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = ab
	Fn10157(m, a+560, a+320, 210600, 5848944)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ad
	Fn9067(m, a+464, a+304)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = g
	y = *(*float64)(unsafe.Add(b, uint32(a)+464))
	*(*float64)(unsafe.Add(b, uint32(a)+544)) = y
	ae = int64(*(*uint32)(unsafe.Add(b, uint32(a)+616)))
	if base.I32_wrap_i64(g) != 4 {
		goto c
	}
	k = 195
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = k
	l = 4683343939988619264
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = k
	Fn9085(m, a+528, a+288)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
d:
	af = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = ai
	Fn9558(m, a+512, a+272, a+256)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
e:
	if ae == 0 {
		goto f
	}
	aj = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = am
	Fn9166(m, a+464, a+240, 210600, a+224, 5849016, 1)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = e
	an = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = e
	Fn9881(m, a+464, a+208, a+192)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	aI = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[38])))
	*(*float64)(unsafe.Add(b, uint32(a)+592)) = aI
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = f
	o = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[39]))))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = o
	aJ = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[41])))
	p = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[40]))))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = p
	*(*float64)(unsafe.Add(b, uint32(a)+576)) = aJ
	ap = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	ar = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = p
	as = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aq
	Fn9876(m, a+496, a+176, a+160, a+144, a+128)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = au
	Fn10157(m, a+464, a+112, 210600, 5849088)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = q
	Fn9067(m, a+464, a+96)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = h
	z = *(*float64)(unsafe.Add(b, uint32(a)+464))
	*(*float64)(unsafe.Add(b, uint32(a)+544)) = z
	av = int64(*(*uint32)(unsafe.Add(b, uint32(a)+504)))
	if base.I32_wrap_i64(h) != 4 {
		goto g
	}
	s = 4683343939988619264
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = s
	t = 195
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = t
	Fn9085(m, a+464, a+64)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = v
	aw = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = u
	Fn9070(m, a+464, 1, a+48, a+32)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = az
h:
	if av == 0 {
		goto i
	}
	aC = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a))) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aF
	Fn9166(m, a+464, a+16, 210600, a, 5849160, 1)
	b = m.M
	T = m.ExcPending
	if T == 0 {
		x = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = x
		*(*int64)(unsafe.Add(b, uint32(l0))) = x
		m.G0 = a + 2672
		return
	}
a:
	return
c:
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = 4607182418800017408
	n = 1
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = n
	if g != n {
		goto d
	}
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+512)) = base.F64_add(y, float64(1))
	goto e
i:
	Fn10017(m, 42, 96824)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 96824)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = 4607182418800017408
	w = 1
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = w
	if h == w {
		A = z
		goto j
	}
	aA = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aB
	Fn9067(m, a+464, a+80)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aK = *(*float64)(unsafe.Add(b, uint32(a)+464))
	A = aK
j:
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+512)) = base.F64_add(A, float64(-1))
	goto h
}
func Fn8119(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var G, b, H, I, J, K, L, e, h, c, N, O, P, i, Q, R int32
	var S, j, T, U, V, k, W, X, Y, l, Z, aa, ab, ac, n, ad int32
	var ae, af int32
	var d, o, ag, ah, p, q, ai, aj, ak, al, r, am, an, s, t, ao int64
	var ap, u, v, aq, ar, w, x, as, at, y, au, av, aw, ax, z, A int64
	var ay, az, B, C, aA, f, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int64
	var aL, aM, aN, aO int64
	var D, E, aP, aQ, g, F, aR float64
	G = m.G0
	b = G - 2608
	m.G0 = b
	if 33030144 <= uint32(b+560) {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(H-(b+560)) < 131073 {
		goto f
	}
	Fn8678(m, b+560)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	o = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(o+-1) {
		goto g
	}
	D = *(*float64)(unsafe.Add(a, uint32(l4)))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) != 1 {
		goto e
	}
h:
	ak = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = al
	Fn10157(m, b+544, b+336, 97528, 2625864)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if e|128 != 195 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	aP = *(*float64)(unsafe.Add(a, uint32(b)+544))
	c = h + base.I32_trunc_sat_f64_u(aP)
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	switch N + -7 {
	case 0:
		goto i
	default:
	case 4:
		goto j
	case 6:
		goto k
	case 7:
		goto l
	}
a:
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ac == 0 {
		goto m
	}
	z = 2
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = z
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = az
	Fn10004(m, l0, b+48, b+32)
	a = m.M
c:
	m.G0 = b + 2608
	return
b:
	return
e:
	K = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if K == 0 {
		goto n
	}
	p = 2
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = p
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	ai = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto c
g:
	if o == 0 {
		goto e
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ah
	J = Fn10003(m, b+352)
	a = m.M
	if J != 0 {
		goto h
	}
	goto e
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
d:
	B = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(B == 0) == 0 {
		goto o
	}
	g = float64(1)
p:
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = g
	F = float64(0)
	if base.F64_gt(g, F)|base.F64_lt(g, F) != 0 {
		goto q
	}
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 37
	n = h + l1
	aR = *(*float64)(unsafe.Add(a, uint32(n)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = aR
	C = int64(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	aA = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aA
	Fn10157(m, b+496, b+160, 6328, 2626008)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	aB = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aG
	Fn9876(m, b+384, b+144, b+128, b+112, b+96)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aI
q:
	af = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if af == 0 {
		goto r
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto c
j:
	if e != 195 {
		goto s
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	l = X
t:
	if l != 80 {
		goto a
	}
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = x
	as = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = at
	y = 4681491262895816704
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = x
	Z = Fn10130(m, b+320, b+304)
	a = m.M
	if Z == 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = av
	Fn10157(m, b+528, b+288, 98312, 2625936)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ax
	ab = Fn10129(m, b+272, 98232, 14)
	a = m.M
	if ab != 0 {
		goto d
	}
	goto a
k:
	if e != 195 {
		goto u
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	k = U
v:
	if k != 84 {
		goto a
	}
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = v
	aq = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ar
	w = 4681489613628375040
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = v
	W = Fn10130(m, b+256, b+240)
	a = m.M
	if W == 0 {
		goto a
	}
	goto d
i:
	if e != 195 {
		goto w
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	j = R
x:
	if j != 80 {
		goto a
	}
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = t
	ao = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ap
	u = 4681488514116747264
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	T = Fn10130(m, b+224, b+208)
	a = m.M
	if T != 0 {
		goto d
	}
	goto a
l:
	if e != 195 {
		goto y
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	i = O
z:
	if i != 66 {
		goto a
	}
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = r
	am = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = an
	s = 4681486864849305600
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = r
	Q = Fn10130(m, b+192, b+176)
	a = m.M
	if Q != 0 {
		goto d
	}
	goto a
y:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	i = P
	goto z
w:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	j = S
	goto x
u:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	k = V
	goto v
s:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	l = Y
	goto t
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
o:
	aQ = *(*float64)(unsafe.Add(a, uint32(l5)))
	g = base.F64_convert_i32_u(base.B2i32(B == 7) & base.B2i32(base.I32_trunc_sat_f64_u(aQ) == 0))
	goto p
r:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aO
	goto c
}
func Fn8137(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var H, b, I, J, K, i, c, L, d, f, N, p, j, O, q, P int32
	var Q, R, S, T, U, r, h, V, s, W, X, Y, Z, aa, ab, ac int32
	var t, e, ad, ae, u, af, ag, ah, ai, aj, ak, al, am, an int32
	var g, v, ao, ap, aq, w, x, ar, as, at, au, y, l, k, av, aw int64
	var ax, ay, az, aA, aB, aC, aD, aE, z, aF, aG, aH, aI, aJ, aK, aL int64
	var n, aM, o, aN, aO, A, aP, aQ, aR, B, aS, aT, aU, aV, C int64
	var aW, aX, aY, D, E, F, G float64
	_ = K
	H = m.G0
	b = H - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(I-(b+448)) < 131073 {
		goto b
	}
	Fn8678(m, b+448)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = g
	K = 0
	i = *(*int32)(unsafe.Add(a, _consts[11]))
	c = Fn10114(m, l1, 3)
	a = m.M
	L = Fn10113(m, i+4446, c)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	f = c + d
	N = 6
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(N)
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = base.F64_convert_i32_u(L)
	Fn10056(m, c)
	a = m.M
	p = 2
	Fn9120(m, b+416, p)
	a = m.M
	aW = *(*float64)(unsafe.Add(a, uint32(b)+416))
	j = d + base.I32_trunc_sat_f64_u(aW)
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4607182418800017408
	O = 1
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(O)
	q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[42])))
	if q != 0 {
		goto c
	}
	P = Fn10115(m, 513056)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(P)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = v
	ao = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aq
	Fn9394(m, b+432, b+256, 2310648, b+240)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
d:
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = w
	x = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = x
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = w
	at = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = au
	Fn9304(m, b+432, b+224, b+208, b+192)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = y
	l = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = y
	if base.I32_wrap_i64(l) == 0 {
		goto e
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = k
	Fn9166(m, b+400, b+176, 513104, b+160, 4401312, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if T == 0 {
		goto f
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aA
	Fn9166(m, b+384, b+144, 513080, b+128, 4401384, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aC
	r = 2
	Fn9120(m, b+304, r)
	a = m.M
	aD = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aE
	aX = *(*float64)(unsafe.Add(a, uint32(b)+416))
	h = d + base.I32_trunc_sat_f64_u(aX)
	V = 257
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(V)
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 0
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(r)
	s = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[43])))
	if s != 0 {
		goto g
	}
	W = Fn10115(m, 513160)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(W)
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	aF = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aH
	Fn9394(m, b+304, b+112, 2310720, b+96)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
h:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if Y == 0 {
		goto i
	}
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aL
	Fn9166(m, b+304, b+80, 513104, b+64, 4401456, 1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = n
	aM = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aM
	aY = *(*float64)(unsafe.Add(a, uint32(b)+400))
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(n)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = aY
	if uint32(base.I32_wrap_i64(n)) < 3 {
		goto j
	}
	Fn10056(m, c)
	a = m.M
j:
	aa = Fn10113(m, i+4448, c)
	a = m.M
	o = 6
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = o
	D = base.F64_convert_i32_u(aa)
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = D
	ab = Fn10113(m, i+4449, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = o
	E = base.F64_convert_i32_u(ab)
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = E
	ac = Fn10113(m, i+4450, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = o
	F = base.F64_convert_i32_u(ac)
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = F
	t = 3
	Fn9120(m, b+304, t)
	a = m.M
	aN = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aO
	G = *(*float64)(unsafe.Add(a, uint32(b)+384))
	e = d + base.I32_trunc_sat_f64_u(G)
	ad = 6
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(ad)
	ae = 1542
	*(*uint16)(unsafe.Add(a, uint32(e)+17)) = uint16(ae)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = D
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = E
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = F
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(t)
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44])))
	if u != 0 {
		goto k
	}
	af = Fn10115(m, 513344)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(af)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	aP = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aR
	Fn9394(m, b+304, b+48, 2310792, b+32)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
l:
	B = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*uint8)(unsafe.Add(a, uint32(f)+48)) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = G
	if uint32(base.I32_wrap_i64(B)) < 3 {
		goto m
	}
	Fn10056(m, c)
	a = m.M
m:
	Fn8138(m, b+368, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai == 0 {
		goto n
	}
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aV
	Fn9166(m, b+432, b+16, 513080, b, 4404624, 1)
	a = m.M
	aj = m.ExcPending
	if aj == 0 {
		C = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
		*(*int64)(unsafe.Add(a, uint32(l0))) = C
		m.G0 = b + 2496
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(q)
	goto d
n:
	Fn10017(m, 42, 96824)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn10017(m, 42, 96824)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 96824)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 96824)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(s)
	goto h
k:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(u)
	goto l
}
func Fn8408(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var s, b, t, u, v, w, x, d, y, z, A, B, C, D, E, F int32
	var G, H, I, J int32
	var c, g, K, L, e, N, O, h, i, P, Q, R, S, T, f, U int64
	var V, j, W, X, Y, Z, k, aa, ab, ac, ad, ae, af, ag, ah, ai int64
	var aj, ak, al, am, an, ao, l, ap, aq, ar, as, at, au, av, aw, ax int64
	var ay, az, aA, aB, n, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int64
	var aN, aO, o int64
	var aP, p, aQ, aR, q, r, aS, aT, aU float64
	s = m.G0
	b = s - 2704
	m.G0 = b
	if 33030144 <= uint32(b+656) {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(t-(b+656)) < 131073 {
		goto e
	}
	Fn8678(m, b+656)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
e:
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
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if g == c {
		goto c
	}
	if g != 7 {
		goto i
	}
	aP = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.I32_trunc_sat_f64_u(aP) == 0 {
		goto c
	}
i:
	K = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = L
	Fn10157(m, b+608, b+432, 97528, 2761368)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = e
	p = *(*float64)(unsafe.Add(a, uint32(b)+608))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = p
	if e == 0 {
		goto c
	}
	if e != 7 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(p) != 0 {
		goto f
	}
c:
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w == 0 {
		goto j
	}
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
d:
	m.G0 = b + 2704
	return
a:
	return
f:
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	d = x + l1
	i = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	aQ = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = i
	P = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = P
	Fn10157(m, b+592, b+416, 128456, 2761440)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = T
	Fn9878(m, b+640, b+400, b+384)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if f == 0 {
		goto b
	}
	if f != 7 {
		goto k
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+640))
	if base.I32_trunc_sat_f64_u(aR) == 0 {
		goto b
	}
k:
	if base.I32_wrap_i64(f) != 6 {
		goto l
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = V
	Fn8778(m, b+464, b+240)
	a = m.M
	j = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if 1 < uint64(j+-1) {
		goto m
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+464))
	r = float64(0)
	if base.F64_gt(q, r)|base.F64_lt(q, r) == 1 {
		goto g
	}
h:
	n = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	aU = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	aC = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aC
	Fn10157(m, b+560, b+80, 128456, 2761656)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aM
	Fn9933(m, b+496, b+64, b+48, b+32, b+16, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	J = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if J == 0 {
		goto n
	}
	aN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aO
	goto d
j:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	goto d
l:
	an = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ao
	Fn10157(m, b+512, b+368, 96720, 6191952)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	aT = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aT
	l = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = l
	ap = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ap
	Fn10157(m, b+480, b+352, 128456, 6192024)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aB
	Fn9924(m, b+448, b+336, b+320, b+304, b+288, b+272, b+256)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
g:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Z
	Fn10157(m, b+576, b+208, 96720, 2761512)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	aS = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = aS
	k = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	aa = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aa
	Fn10157(m, b+528, b+192, 128456, 2761584)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = am
	Fn9924(m, b+496, b+176, b+160, b+144, b+128, b+112, b+96)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
m:
	if j == 0 {
		goto h
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = X
	A = Fn10003(m, b+224)
	a = m.M
	if A == 0 {
		goto h
	}
	goto g
n:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	goto d
}
func Fn8802(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, O, P, Q, R, t, e, u, v, w, S, T, U, V, x, W int64
	var X, Y, f, y, z, Z, aa, ab, ac, ad, ae, af, ag, j, ah, ai int64
	var aj, g, A, B, C, ak, al, am, an, ao, ap int64
	var aq, b, ar, as, D, at, d, E, au, av, aw, k, ax, ay, az, F int32
	var aA, h, aB, G, l, n, o, aC, aD, aE, i, p, H, I, aF, q int32
	var r, J, K, aG, aH, aI, aJ, L, aK, s, aL, aM, aN, N, aO, aP int32
	var aQ int32
	var aR, aS, aT, aU, aV, aW, aX, aY float64
	c = 0
	aq = m.G0
	b = aq - 416
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ar != 11 {
		goto g
	}
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = P
	Fn8795(m, b+384, b+256)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 72
	aR = *(*float64)(unsafe.Add(a, uint32(b)+384))
	D = base.I32_trunc_sat_f64_u(aR)
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(D)
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = R
	Fn8931(m, b+288, b+240)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 11
	aS = *(*float64)(unsafe.Add(a, uint32(b)+288))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aS))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	aT = *(*float64)(unsafe.Add(a, uint32(l1)))
	E = d + base.I32_trunc_sat_f64_u(aT)
	au = *(*int32)(unsafe.Add(a, uint32(E)))
	av = *(*int32)(unsafe.Add(a, uint32(d+au)))
	aw = *(*int32)(unsafe.Add(a, uint32(E)+16))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_sub(base.F64_convert_i32_u(av), base.F64_convert_i32_s(aw))
	k = d + D
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(ax) < 2 {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 1 < uint32(ay) {
		goto i
	}
h:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = t
b:
	v = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = w
	S = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = v
	aA = Fn10148(m, b+224, b+208)
	a = m.M
	if 0 < aA {
		goto j
	}
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = V
	aU = *(*float64)(unsafe.Add(a, uint32(b)+352))
	h = d + base.I32_trunc_sat_f64_u(aU)
	aB = *(*int32)(unsafe.Add(a, uint32(h)+20))
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	l = G
	n = aB
	o = G
k:
	if l != o {
		goto l
	}
	i = n
	p = l
m:
	H = d + p
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I <= i {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(H)+4))
	q = d + (aF + i<<3)
	r = i
n:
	f = *(*int64)(unsafe.Add(a, uint32(q)))
	if f != -1 {
		goto o
	}
	J = r + 1
	if I != J {
		q = q + 8
		r = J
		goto n
	}
c:
	m.G0 = b + 416
	return
g:
	Fn10017(m, 42, 61800)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
i:
	az = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e = *(*int64)(unsafe.Add(a, uint32(d+az)+8))
	if e == 0 {
		u = 0
		*(*int64)(unsafe.Add(a, uint32(b)+296)) = u
		*(*int64)(unsafe.Add(a, uint32(b)+288)) = u
		goto b
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(b)+296)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
		goto b
	}
	if e&4398046511104 != 0 {
		F = b + 288
		*(*int64)(unsafe.Add(a, uint32(F)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(F))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto b
j:
	af = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ag
	Fn8932(m, b+288, b+192)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	j = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = j
	aW = *(*float64)(unsafe.Add(a, uint32(b)+288))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aW))
	L = Fn10106(m, 0, 1)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(L)
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	ah = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aj
	Fn8933(m, b+288, b+176, b+160)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aX = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if base.F64_eq(aX, float64(0)) != 0 {
		goto c
	}
	s = d + L
p:
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	if aL == 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if aM == 0 {
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(s)+4))
	g = *(*int64)(unsafe.Add(a, uint32(d+aN)))
	if g == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(g) {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = g
e:
	B = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = C
	ak = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	Fn8801(m, b+288, b+144, b+128)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ap
	Fn8933(m, b+288, b+112, b+96)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aY = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if base.F64_ne(aY, float64(0)) != 0 {
		goto p
	}
	goto c
l:
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_s(o)
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	aC = Fn8894(m, b+80, b+64, n)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	i = aC
	p = aE
	goto m
o:
	if 18444492273895866367 < uint64(f) {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f
f:
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = z
	Z = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	Fn9041(m, b+288, b+48, b+32)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aV = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if base.F64_eq(aV, float64(0)) != 0 {
		goto s
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	Fn8801(m, b+288, b+16, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
s:
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	l = aI
	n = r + 1
	o = p
	goto k
r:
	if f&4398046511104 != 0 {
		K = b + 288
		*(*int64)(unsafe.Add(a, uint32(K)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(K))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto f
d:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = A
	goto e
q:
	if g&4398046511104 != 0 {
		N = b + 288
		*(*int64)(unsafe.Add(a, uint32(N)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(N))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto e
}
func Fn8944(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var y, ac, b, z, A, j, o, B, ad, ae, af, C, D, E, ag, ah int32
	var F, p, q, h, G, ai, aj, H, ak, I, al, J, K, L, c, i int32
	var r, am, an, ao, N, ap, aq, s, t, ar, as, at, O, au, av, aw int32
	var ax, ay, az, u, v, aA, aB, aC, P, aD, Q, R, w, S, T, aE int32
	var x, aF, aG int32
	var k, aH, aI, aJ, aK, e, aL, aM, f, U, aN, aO, l, aP, aQ, aR int64
	var aS, V, aT, aU, W, X, aV, aW, d, Y, Z, aX, aY, n, aZ, a0 int64
	var a1, a2, aa, g, ab, a3, a4, a5 int64
	var a6, a7 float64
	_, _, _, _, _ = af, ah, ai, ap, ay
	y = 0
	ac = m.G0
	b = ac - 480
	m.G0 = b
	z = -1
	A = y
	j = y
k:
	if z == 1 {
		L = A
		c = j
		goto g
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = k
	aH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aI
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o&-129 == 67 {
		goto h
	}
	if o < 6 {
		goto h
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(l1)))
	B = 0
	if base.B2i32(o == 7)&base.B2i32(base.I32_trunc_sat_f64_u(a6) == B) == B {
		goto l
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = j
	Fn10017(m, 42, 60088)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a5
	m.G0 = b + 480
	return
m:
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+216)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto b
a:
	aD = int32(m.ExcTag)
	a3 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aD == 0 {
		goto n
	}
	m.ExcPending = 1
o:
	return
g:
	if L != 0 {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	r = i + c
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(am) < 2 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(an) <= 1 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(r)+4))
	e = *(*int64)(unsafe.Add(a, uint32(i+ao)+8))
	if e == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(e) {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e
d:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aU
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[45]))) = 2
	*(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[46]))) = 9012078337589248
	W = 72
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = W
	X = 4701760416156483584
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = X
	aV = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aW
	Fn9212(m, b+360, b+128, b+112)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	Y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = Y
	Z = 4701760416156483584
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = c
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	Fn9894(m, b+440, b+96, b+80, b+64, b+48)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = c
	aZ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b))) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a2
	Fn9870(m, b+280, b+32, b+16, b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = 0
	az = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, _consts[47])) = az + -1
	u = i
r:
	v = u + c
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if aA == 0 {
		goto s
	}
	aB = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if aB != 0 {
		goto t
	}
s:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aa
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = j
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aK
	Fn8769(m, b+408, b+192)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = 0
	C = *(*int32)(unsafe.Add(a, _consts[47]))
	D = C + 1
	*(*int32)(unsafe.Add(a, _consts[47])) = D
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+408))
	E = base.I32_trunc_sat_f64_u(a7)
	ag = *(*int32)(unsafe.Add(a, _consts[48]))
	if C < ag {
		I = D
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = E
	ah = 0
	F = *(*int32)(unsafe.Add(a, _consts[47]))
	p = *(*int32)(unsafe.Add(a, _consts[48]))
	if F <= p {
		G = p
		goto u
	}
	q = p
v:
	if q != 0 {
		goto w
	}
	h = 8
x:
	if h < F {
		q = h
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[48])) = h
	G = h
u:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[49]))
	H = Fn8674(m, aj, G*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[49])) = H
	if H != 0 {
		goto y
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	al = *(*int32)(unsafe.Add(a, _consts[49]))
	J = al + I*164 + -164
	K = b + 212
	if K == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	L = 0
	c = E
	goto g
y:
	ak = *(*int32)(unsafe.Add(a, _consts[47]))
	I = ak
	goto i
w:
	h = q << 1
	goto x
z:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = V
	goto d
p:
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, _consts[47])) = aq + -1
	aL = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aL
	aM = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aM
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	t = s + c
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(ar) < 3 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if uint32(as) <= 2 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)+4))
	f = *(*int64)(unsafe.Add(a, uint32(s+at)+16))
	if f == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(f) {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f
f:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aO
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = c
	aP = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	aR = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aS
	Fn9870(m, b+232, b+176, b+160, b+144)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	u = s
	goto r
q:
	if e&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+476)) = c
		N = b + 392
		*(*int64)(unsafe.Add(a, uint32(N)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(N))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+392)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto d
e:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = U
	goto f
A:
	if f&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+476)) = c
		O = b + 264
		*(*int64)(unsafe.Add(a, uint32(O)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(O))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+264)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto f
t:
	aC = *(*int32)(unsafe.Add(a, uint32(v)+4))
	g = *(*int64)(unsafe.Add(a, uint32(u+aC)))
	if g == 0 {
		ab = 0
		*(*int64)(unsafe.Add(a, uint32(b)+224)) = ab
		*(*int64)(unsafe.Add(a, uint32(b)+216)) = ab
		goto b
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(b)+224)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
		goto b
	}
	if g&4398046511104 == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = c
	P = b + 216
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(P))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
	goto b
n:
	Q = int32(a3)
	m.G0 = b
	R = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	w = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = b + 212
	T = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if T == 0 {
		goto j
	}
	if S == 0 {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if aE == S {
		goto B
	}
	x = 0
C:
	if x != 0 {
		aF = *(*int32)(unsafe.Add(a, uint32(b)+476))
		z = x
		A = R
		j = aF
		goto k
	}
	Fn66(m, w, R)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	x = T
	goto C
}
func Fn9078(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var d, e, c, s, t, u, v, i, j, k, l, f, w, x, y, z int64
	var n, A, B, o, C, D, E, F, G, H int64
	var I, a, g, J, K, L, N, O, P, Q, R, S int32
	var T, h, U, V, p, q, r float64
	d = 0
	I = m.G0
	a = I - 288
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = d
	e = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if e == d {
		goto b
	}
	if e != 7 {
		goto e
	}
	T = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.I32_trunc_sat_f64_u(T) == 0 {
		goto b
	}
e:
	g = base.I32_wrap_i64(e)
	if uint32(g+-1) < 2 {
		goto c
	}
	if g == 195 {
		goto c
	}
	if g != 67 {
		goto f
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = c
	s = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = s
	t = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = t
	Fn8968(m, a+240, a+160, a+144, a+128)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
g:
	i = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = i
	j = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = j
	k = 4641803840935428096
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = k
	l = 195
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = k
	Fn9293(m, a+256, a+112, a+96)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+264))
	if base.I32_wrap_i64(f) != 1 {
		goto d
	}
	h = *(*float64)(unsafe.Add(b, uint32(a)+256))
	*(*float64)(unsafe.Add(b, uint32(a)+240)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = f
	if f != 1 {
		goto h
	}
	p = h
	q = h
i:
	r = base.F64_sub(q, p)
	if base.F64_eq(r, r) != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
j:
	m.G0 = a + 288
	return
k:
	Fn10017(m, 42, 63264)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn10017(m, 42, 4816)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	u = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = v
	goto g
a:
	return
d:
	n = 195
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = n
	A = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = B
	o = 4678925552512401408
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = n
	Fn9290(m, a+208, a+48, a+32)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(b, uint32(a)+216))
	if P != 6 {
		goto k
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a))) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = F
	Fn9881(m, a+192, a+16, a)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(l0))) = H
	goto j
h:
	w = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = x
	Fn9067(m, a+272, a+80)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = z
	U = *(*float64)(unsafe.Add(b, uint32(a)+272))
	Fn9067(m, a+256, a+64)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	V = *(*float64)(unsafe.Add(b, uint32(a)+256))
	p = V
	q = U
	goto i
}
func Fn9268(m *base.Module, l0 int32) {
	a := m.M
	var av, aw, b, j, A, ax, ay, az, aA, aB, aC, aD, K, L, k, aE int32
	var aF, B, d, aG, aH, aI, aJ, aK, aL, aM, N, e, C, n, aN, aO int32
	var aP, aQ, aR, aS, aT, O, D, o, aU, aV, aW, aX, aY, aZ, a0, P int32
	var Q, a1, R, S, f, E, a2, a3, a4, a5, a6, a7, a8, c, g, F int32
	var a9, ba, p, T, bb, bc, q, U, bd, be, V, bf, bg, G, bh, bi int32
	var r, W, bj, bk, s, X, bl, bm, Y, bn, l, t, H, u, bo, bp int32
	var bq, I, Z, br, bs, bt int32
	var aa, bu, bv, ab, v, bw, bx, by, ac, w, bz, bA, bB, ad, ae, af int64
	var ag, ah, ai, aj, ak, bC, bD, bE, bF, bG, bH, bI, al, am, an, ao int64
	var ap, aq int64
	var bJ, bK, bL, h, x, bM, bN, bO, bP, bQ, bR, bS, bT, bU, J, ar float64
	var bV, as, at, i, bW, bX, au, bY, bZ, y, z float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = av, ay, aB, aH, aK, aO, aR, aV, aY, a2, a9, bb, bf, bh, bj, bn
	_ = bp
	av = 0
	aw = m.G0
	b = aw - 432
	m.G0 = b
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aa
	j = *(*int32)(unsafe.Add(a, _consts[52]))
	A = *(*int32)(unsafe.Add(a, _consts[53]))
	if A <= j {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, _consts[53]))
	if ax <= j {
		K = -1
		goto e
	}
	bJ = *(*float64)(unsafe.Add(a, _consts[54]))
	if base.F64_eq(bJ, float64(0)) != 0 {
		goto p
	}
	ay = 0
	az = *(*int32)(unsafe.Add(a, _consts[0]))
	bK = *(*float64)(unsafe.Add(a, _consts[55]))
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(az+base.I32_trunc_sat_f64_u(bK)+j<<1)+4)))
	L = aA
q:
	if L != 60 {
		goto d
	}
	k = j + 1
	*(*int32)(unsafe.Add(a, _consts[52])) = k
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = 0
	if A <= k {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	B = A
	d = k
	h = float64(0)
	x = float64(1)
r:
	aG = *(*int32)(unsafe.Add(a, _consts[53]))
	if aG <= d {
		N = -1
		goto g
	}
	bM = *(*float64)(unsafe.Add(a, _consts[54]))
	if base.F64_eq(bM, float64(0)) != 0 {
		goto s
	}
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	bN = *(*float64)(unsafe.Add(a, _consts[55]))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(aI+base.I32_trunc_sat_f64_u(bN)+d<<1)+4)))
	e = aJ
t:
	if e == 62 {
		goto u
	}
	if e == -1 {
		goto f
	}
	if e&-1024 != 55296 {
		goto v
	}
	C = 1
	n = d + C
	if B <= n {
		c = e
		i = h
		g = C
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, _consts[53]))
	if aN <= n {
		O = -1
		goto h
	}
	bP = *(*float64)(unsafe.Add(a, _consts[54]))
	if base.F64_eq(bP, float64(0)) != 0 {
		goto w
	}
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	bQ = *(*float64)(unsafe.Add(a, _consts[55]))
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(aP+base.I32_trunc_sat_f64_u(bQ)+n<<1)+4)))
	D = aQ
x:
	if D&-1024 != 56320 {
		c = e
		i = h
		g = C
		goto b
	}
	c = e<<10 + D + -56613888
	i = h
	g = 2
b:
	if base.F64_eq(x, float64(0)) != 0 {
		goto y
	}
	F = b + 400
	a9 = 0
	ba = *(*int32)(unsafe.Add(a, _consts[56]))
	p = *(*int32)(unsafe.Add(a, _consts[57]))
	T = Fn9486(m, 32)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(F))) = 0
	if T < 1 {
		goto i
	}
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[0]))
	bW = *(*float64)(unsafe.Add(a, _consts[58]))
	q = bc + (base.I32_trunc_sat_f64_u(bW) + p<<3)
	U = p
z:
	bd = *(*int32)(unsafe.Add(a, uint32(q)))
	if c < bd {
		goto j
	}
	be = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if be < c {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(F))) = 4607182418800017408
i:
	bf = 0
	*(*int32)(unsafe.Add(a, _consts[56])) = ba
	*(*int32)(unsafe.Add(a, _consts[57])) = p
	bX = *(*float64)(unsafe.Add(a, uint32(b)+400))
	l = c
	y = i
	z = bX
	t = g
c:
	if base.F64_eq(z, float64(0)) != 0 {
		goto A
	}
	H = Fn10049(m, aF, 72)
	a = m.M
	u = aE + H
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = H + 16
	*(*int32)(unsafe.Add(a, uint32(u))) = 1
	if l != 0 {
		goto B
	}
	aj = -2243003720663040
C:
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = aj
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(H)
	ak = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ak
	bC = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bC
	Fn9100(m, b+352, b+64)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bG
	Fn9234(m, b+416, b+48, b+32)
	a = m.M
	bp = 0
	bq = *(*int32)(unsafe.Add(a, _consts[52]))
	I = bq + t
	*(*int32)(unsafe.Add(a, _consts[52])) = I
	bH = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bI
	Z = *(*int32)(unsafe.Add(a, _consts[53]))
	if I < Z {
		B = Z
		d = I
		h = y
		x = float64(0)
		goto r
	}
f:
	al = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = al
	am = 4676307615326666752
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = al
	Fn9243(m, b, b+16)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ap
	aq = 4676303217280155648
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ap
	Fn9243(m, b, b+224)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	L = K
	goto q
p:
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	bL = *(*float64)(unsafe.Add(a, _consts[55]))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC+base.I32_trunc_sat_f64_u(bL)+j)+4)))
	K = aD
	goto e
A:
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = an
	ao = 4676313112884805632
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ao
	*(*int64)(unsafe.Add(a, uint32(b))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = an
	Fn9243(m, b, b)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	ah = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ah
	ai = 4676318610442944512
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ah
	Fn9243(m, b, b+112)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = af
	ag = 4676313112884805632
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = af
	Fn9243(m, b, b+80)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ad
	ae = 4676313112884805632
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ad
	Fn9243(m, b, b+96)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, _consts[52])) = d + 1
	if k == d {
		goto D
	}
	if base.F64_eq(h, float64(0)) != 0 {
		goto F
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bv
l:
	m.G0 = b + 432
	return
g:
	e = N
	goto t
s:
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	bO = *(*float64)(unsafe.Add(a, _consts[55]))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL+base.I32_trunc_sat_f64_u(bO)+d)+4)))
	N = aM
	goto g
v:
	if e == 92 {
		goto G
	}
	f = e
	J = h
	E = 1
H:
	if 127 < uint32(f) {
		c = f
		i = J
		g = E
		goto b
	}
	ar = float64(0)
	l = f
	y = J
	z = base.F64_convert_i32_u((base.F64_gt(x, ar)|base.F64_lt(x, ar)^-1)&base.B2i32(uint32(f+-48) < 10) | (base.B2i32(f == 36) | base.B2i32(f == 95) | base.B2i32(uint32(f|32+-97) < 26)))
	t = E
	goto c
h:
	D = O
	goto x
w:
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	bR = *(*float64)(unsafe.Add(a, _consts[55]))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aS+base.I32_trunc_sat_f64_u(bR)+n)+4)))
	O = aT
	goto h
G:
	o = d + 1
	if B <= o {
		goto k
	}
	aU = *(*int32)(unsafe.Add(a, _consts[53]))
	if aU <= o {
		P = -1
		goto m
	}
	bS = *(*float64)(unsafe.Add(a, _consts[54]))
	if base.F64_eq(bS, float64(0)) != 0 {
		goto I
	}
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[0]))
	bT = *(*float64)(unsafe.Add(a, _consts[55]))
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(aW+base.I32_trunc_sat_f64_u(bT)+o<<1)+4)))
	Q = aX
J:
	if Q != 117 {
		goto k
	}
	a1 = 0
	*(*int32)(unsafe.Add(a, _consts[52])) = d + 2
	R = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, _consts[59])) = R | 16
	S = Fn8928(m, 117)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[59])) = R
	if S <= -1 {
		goto E
	}
	f = S
	J = float64(1)
	E = a1
	goto H
m:
	Q = P
	goto J
I:
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	bU = *(*float64)(unsafe.Add(a, _consts[55]))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+base.I32_trunc_sat_f64_u(bU)+o)+4)))
	P = a0
	goto m
F:
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[60]))
	bV = *(*float64)(unsafe.Add(a, _consts[55]))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bV))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 0
	as = base.F64_convert_i32_s(d)
	at = base.F64_convert_i32_s(k)
	if a3 != 195 {
		goto K
	}
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = at
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = as
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ab
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = v
	bw = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	bx = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = by
	Fn9531(m, l0, b+160, b+144, b+128)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto l
K:
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = at
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = as
	ac = 67
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ac
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = w
	bz = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = w
	bA = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bB
	Fn9566(m, l0, b+208, b+192, b+176)
	a = m.M
	a5 = m.ExcPending
	if a5 == 0 {
		goto l
	}
a:
	return
y:
	bg = base.B2i32(c&2147483646 == 8204)
	if bg == 0 {
		goto L
	}
	if c&2147483646 == 8204 {
		goto M
	}
	au = float64(0)
N:
	l = c
	y = i
	z = au
	t = g
	goto c
j:
	V = U + 1
	if V < T+p {
		q = q + 8
		U = V
		goto z
	}
	goto i
L:
	G = b + 416
	bh = 0
	bi = *(*int32)(unsafe.Add(a, _consts[56]))
	r = *(*int32)(unsafe.Add(a, _consts[57]))
	W = Fn9486(m, 31)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(G))) = 0
	if W < 1 {
		goto n
	}
	bj = 0
	bk = *(*int32)(unsafe.Add(a, _consts[0]))
	bY = *(*float64)(unsafe.Add(a, _consts[58]))
	s = bk + (base.I32_trunc_sat_f64_u(bY) + r<<3)
	X = r
O:
	bl = *(*int32)(unsafe.Add(a, uint32(s)))
	if c < bl {
		goto o
	}
	bm = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if bm < c {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(G))) = 4607182418800017408
n:
	bn = 0
	*(*int32)(unsafe.Add(a, _consts[56])) = bi
	*(*int32)(unsafe.Add(a, _consts[57])) = r
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+416))
	l = c
	y = i
	z = bZ
	t = g
	goto c
M:
	au = float64(1)
	goto N
o:
	Y = X + 1
	if Y < W+r {
		s = s + 8
		X = Y
		goto O
	}
	goto n
B:
	aj = base.I64_reinterpret_f64(base.F64_convert_i32_u(l))
	goto C
}
func Fn9774(m *base.Module, l0 int32) {
	a := m.M
	var af, b, ag, ah, ai, aj, g, ak, v, w, p, x, e, y, q, al int32
	var am, an, z, ao, ap, aq, A, l, ar, as, B, n, C, r, at, au int32
	var i, D, E, av, aw, ax, F, G, H, I, J, ay, K, L, az, aA int32
	var aB, aC int32
	var c, N, aD, aE, O, f, aF, s, P, aG, aH, o, aI, aJ, aK, aL int64
	var aM, Q, R, S, T, U, aN, aO, aP, aQ, V, W, aR, aS, aT, aU int64
	var X, Y, aV, aW, aX, aY, Z, aa, aZ, a0, a1, a2 int64
	var a3, a4, d, a5, a6, ab, a7, t, j, h, k, a8, ac, u, ad, ae float64
	var a9 float64
	af = m.G0
	b = af - 2512
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ag-(b+448)) < 131073 {
		goto d
	}
	Fn8678(m, b+448)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	N = 7
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	aD = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aD
	aE = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aE
	Fn9870(m, l0, b+272, b+256, b+240)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	a3 = *(*float64)(unsafe.Add(a, _consts[63]))
	ak = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(a3))))
	if ak == aj {
		goto e
	}
	O = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	a4 = *(*float64)(unsafe.Add(a, uint32(l0)))
	v = base.I32_trunc_sat_f64_u(a4)
	w = g + v
	p = base.I32_wrap_i64(O)
	d = float64(0)
l:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = d
	if base.F64_gt(d, float64(-1)) == 0 {
		goto f
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto f
	}
	e = base.I32_trunc_sat_f64_u(d)
m:
	if 2147483646 < uint32(e) {
		goto g
	}
	if base.F64_ne(d, base.F64_convert_i32_u(e)) != 0 {
		goto g
	}
	a5 = *(*float64)(unsafe.Add(a, _consts[63]))
	y = base.I32_trunc_sat_f64_u(a5)
	q = g + y
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(al) <= uint32(e) {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(am) <= uint32(e) {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(q)+4))
	f = *(*int64)(unsafe.Add(a, uint32(g+an+e<<3)))
	if f == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(f) {
		goto n
	}
	o = 1
	t = base.F64_reinterpret_i64(f)
h:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = t
	Q = o
o:
	if base.I32_wrap_i64(Q) != 1 {
		goto p
	}
	if p == 72 {
		goto q
	}
	if p == 81 {
		goto r
	}
	if p != 0 {
		goto s
	}
	Fn10017(m, 42, 1103048)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
t:
	Fn10017(m, 42, 1103048)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = b + 2512
	return
f:
	if base.F64_gt(d, float64(0)) != 0 {
		goto u
	}
	x = 0
v:
	e = x
	goto m
u:
	x = -1
	goto v
g:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aJ
	aK = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aK
	aL = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aL
	Fn9290(m, b+416, b+224, b+208)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aM = int64(*(*uint32)(unsafe.Add(a, uint32(b)+424)))
	Q = aM
	goto o
c:
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(y)
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = P
	aG = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aG
	Fn9424(m, b+2496, b+192, e)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	o = aH
	t = a7
	goto h
n:
	if f&4398046511104 == 0 {
		goto w
	}
	z = b + 2496
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	s = aF
	ab = a6
x:
	if base.I32_wrap_i64(s) != 0 {
		o = s
		t = ab
		goto h
	}
	goto c
w:
	s = int64(uint64(f)>>43) & 255
	ab = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto x
b:
	ae = base.F64_add(d, float64(1))
	a9 = *(*float64)(unsafe.Add(a, _consts[63]))
	aB = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(a9))))
	if base.F64_lt(ae, base.F64_convert_i32_u(aB)) != 0 {
		d = ae
		goto l
	}
	goto e
p:
	if O&4294967295 == 0 {
		goto t
	}
	Z = 2
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Z
	aa = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aa
	aZ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	a0 = *(*int64)(unsafe.Add(a, uint32(l0)))
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aZ
	Fn9292(m, b+2496, b+176, b+160, b+144)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
s:
	X = 2
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = X
	Y = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Y
	aV = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	aW = *(*int64)(unsafe.Add(a, uint32(l0)))
	aX = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aY
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aV
	Fn9292(m, b+2496, b+32, b+16, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
r:
	V = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = V
	W = 2
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = V
	Fn9062(m, b+320, b+128)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+320))
	k = *(*float64)(unsafe.Add(a, uint32(b)+416))
	if base.F64_gt(k, float64(-1)) == 0 {
		goto i
	}
	if base.F64_lt(k, float64(4.294967296e+09)) == 0 {
		goto i
	}
	n = base.I32_trunc_sat_f64_u(k)
y:
	if base.F64_ne(k, base.F64_convert_i32_u(n)) != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(w)))
	if C != -1 {
		J = C
		goto z
	}
	aR = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aS
	r = b + 112
	at = 0
	au = m.G0
	i = au - 16
	m.G0 = i
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	a8 = *(*float64)(unsafe.Add(a, uint32(r)))
	E = D + base.I32_trunc_sat_f64_u(a8)
	av = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(E)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(av-aw+D)))
	if ax&2147483647 == 2147483646 {
		I = at
		goto A
	}
	aT = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(i))) = aU
	F = Fn9061(m, i)
	a = m.M
	G = 0
	if G < F {
		goto B
	}
	H = G
C:
	I = H
A:
	m.G0 = i + 16
	J = I
z:
	if uint32(J) <= uint32(n) {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto D
	}
	L = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
E:
	*(*uint8)(unsafe.Add(a, uint32(g+ay+n)+4)) = uint8(L)
	goto b
q:
	j = *(*float64)(unsafe.Add(a, uint32(b)+416))
	if base.F64_gt(j, float64(-1)) == 0 {
		goto j
	}
	if base.F64_lt(j, float64(4.294967296e+09)) == 0 {
		goto j
	}
	l = base.I32_trunc_sat_f64_u(j)
F:
	if 2147483646 < uint32(l) {
		goto k
	}
	if base.F64_ne(j, base.F64_convert_i32_u(l)) != 0 {
		goto k
	}
	R = 2
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = R
	S = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	Fn10112(m, v, l, b+48)
	a = m.M
	goto b
j:
	if base.F64_gt(j, float64(0)) != 0 {
		goto G
	}
	A = 0
H:
	l = A
	goto F
G:
	A = -1
	goto H
k:
	T = 2
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = T
	U = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = U
	aN = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	aO = *(*int64)(unsafe.Add(a, uint32(l0)))
	aP = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aN
	Fn9292(m, b+2496, b+96, b+80, b+64)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
i:
	if base.F64_gt(k, float64(0)) != 0 {
		goto I
	}
	B = 0
J:
	n = B
	goto y
I:
	B = -1
	goto J
B:
	H = F
	goto C
D:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		K = 0
		goto K
	}
	ac = float64(4.294967296e+09)
	u = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), ac)), h)
	if base.F64_lt(u, float64(0)) != 0 {
		goto L
	}
	ad = u
M:
	K = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ad))
K:
	L = K
	goto E
L:
	ad = base.F64_add(u, ac)
	goto M
}
func Fn9799(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var J, b, K, L, r, s, h, i, N, O, P, Q, R, t, u, e int32
	var S, T, U, v, V, W, X, Y, Z, aa, j, ab, w int32
	var d, x, ac, g, ad, ae, y, z, af, ag, ah, ai, l, f, aj, ak int64
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, A, B int64
	var az, C, aA, aB, aC, aD, D, aE, aF, aG, aH, E, aI, n, aJ, aK int64
	var aL, aM, aN, aO, aP, aQ, aR, o int64
	var aS, aT, F, k, c, G, H, I, p, aU, aV, aW, q float64
	_ = N
	J = m.G0
	b = J - 2432
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(K-(b+352)) < 131073 {
		goto f
	}
	Fn8678(m, b+352)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	aS = *(*float64)(unsafe.Add(a, uint32(l1)))
	s = base.I32_trunc_sat_f64_u(aS)
	h = r + s
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aT = *(*float64)(unsafe.Add(a, uint32(l2)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = base.B2i32(i != 72)
	F = float64(0)
	k = F
	g = x
	c = F
k:
	if i != 72 {
		goto l
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	H = base.F64_convert_i32_u(O)
m:
	if base.F64_lt(c, H) != 0 {
		goto g
	}
n:
	if g&-129 != 67 {
		goto o
	}
	j = -32
p:
	ab = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[65])))
	if ab != base.I32_trunc_sat_f64_u(k) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[66]))) = 0
q:
	w = j + 4
	if w != 0 {
		j = w
		goto p
	}
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*float64)(unsafe.Add(a, uint32(l0))) = k
	m.G0 = b + 2432
	return
a:
	return
g:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = c
	I = float64(0)
	t = base.F64_gt(c, I) | base.F64_lt(c, I)
	if t != 0 {
		goto r
	}
	l = 195
s:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = l
	if t != 0 {
		goto t
	}
	p = float64(0)
u:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = p
	if i != 72 {
		goto v
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto h
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto h
	}
	e = base.I32_trunc_sat_f64_u(c)
w:
	if 2147483646 < uint32(e) {
		goto i
	}
	if base.F64_ne(c, base.F64_convert_i32_u(e)) != 0 {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(S) <= uint32(e) {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(T) <= uint32(e) {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f = *(*int64)(unsafe.Add(a, uint32(r+U+e<<3)))
	if f == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(f) {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = f
c:
	B = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = B
	az = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = az
	if base.I32_wrap_i64(B) != 0 {
		goto y
	}
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(s)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	aA = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aA
	Fn9424(m, b+272, b+96, e)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
y:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aC
d:
	if l != 1 {
		goto j
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if aD != 1 {
		goto j
	}
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = D
	aU = *(*float64)(unsafe.Add(a, uint32(b)+288))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_add(p, aU)
	n = D
z:
	if g&4294967167 != 67 {
		goto A
	}
	if n&4294967167 != 67 {
		goto e
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aM
	Fn10122(m, b+2416, b+16, b)
	a = m.M
B:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	aW = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	q = aW
	o = aR
C:
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = q
	k = q
	g = o
	c = base.F64_add(c, float64(1))
	goto k
D:
	af = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ai
	Q = Fn10149(m, b+224, b+208)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != -1 {
		goto n
	}
	goto g
l:
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ae
	Fn9872(m, b+2416, b+240)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	y = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = G
	z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = z
	if y != z {
		goto D
	}
	H = G
	goto m
r:
	l = ac
	goto s
t:
	p = aT
	goto u
b:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = A
	goto c
v:
	if i&-129 != 67 {
		goto E
	}
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aq
	Fn9060(m, b+2416, b+160, b+144)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = as
	goto d
h:
	if base.F64_gt(c, float64(0)) != 0 {
		goto F
	}
	u = 0
G:
	e = u
	goto w
F:
	u = -1
	goto G
i:
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = am
	Fn9878(m, b+288, b+128, b+112)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto d
x:
	if f&4398046511104 != 0 {
		v = b + 2416
		*(*int64)(unsafe.Add(a, uint32(v)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(v))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto c
E:
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aw
	Fn9878(m, b+2416, b+192, b+176)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ay
	goto d
j:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aH
	Fn9558(m, b+2416, b+80, b+64)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = E
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aI
	n = E
	goto z
e:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aQ
	Fn9559(m, b+2416, b+48, b+32)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto B
A:
	if g != 1 {
		goto e
	}
	if n != 1 {
		goto e
	}
	aV = *(*float64)(unsafe.Add(a, uint32(b)+272))
	q = base.F64_add(k, aV)
	o = 1
	goto C
}
func Fn9942(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, p, q, d, r, s, t, u, v, w, x, y, z, A, B int32
	var C, D, E, F, G, H, I, J, K int32
	var c, L, N, O, P, Q, R, S, T, U, V, e, W, X, Y, Z int64
	var aa, ab, ac, ad, ae, af, ag, ah, f, ai, aj, ak, al, am, an, ao int64
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int64
	var aF, g, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int64
	var aU, aV, aW, aX, aY, aZ, a0, a1 int64
	var h, i, j, k, a2, l, n float64
	o = m.G0
	b = o - 2624
	m.G0 = b
	if 33030144 <= uint32(b+576) {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(p-(b+576)) < 131073 {
		goto f
	}
	Fn8678(m, b+576)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
f:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch d + -11 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	if d == 72 {
		goto m
	}
	if d == 81 {
		goto n
	}
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	Fn10157(m, b+528, b+48, 1236640, 6362600)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.G0 = b + 2624
	return
a:
	return
g:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a1
	goto b
c:
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aZ
	Fn9610(m, b+560, b+64)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto g
h:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aX
	goto b
d:
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aV
	Fn9539(m, b+560, b+176)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto h
n:
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aF
	Fn8778(m, b+480, b+464)
	a = m.M
	g = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if 1 < uint64(g+-1) {
		goto o
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+480))
	n = float64(0)
	if base.F64_gt(l, n)|base.F64_lt(l, n) == 1 {
		goto e
	}
i:
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aR
	Fn9630(m, b+560, b+368)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
p:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aT
	goto b
m:
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	a2 = *(*float64)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(A+base.I32_trunc_sat_f64_u(a2))+12))
	if B == z {
		goto q
	}
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = at
	Fn10157(m, b+544, b+352, 1236640, 6357128)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = az
	Fn9870(m, b+560, b+336, b+320, b+304)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
r:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aD
	goto b
l:
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ah
	Fn8778(m, b+496, b+272)
	a = m.M
	f = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if 1 < uint64(f+-1) {
		goto s
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+496))
	k = float64(0)
	if base.F64_gt(j, k)|base.F64_lt(j, k) == 1 {
		goto j
	}
	goto d
k:
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = V
	Fn8778(m, b+512, b+160)
	a = m.M
	e = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if 1 < uint64(e+-1) {
		goto t
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+512))
	i = float64(0)
	if base.F64_gt(h, i)|base.F64_lt(h, i) != 1 {
		goto c
	}
u:
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Z
	Fn10157(m, b+544, b+128, 1236640, 6356984)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = af
	Fn9870(m, b+560, b+112, b+96, b+80)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
t:
	if e == 0 {
		goto c
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = X
	t = Fn10003(m, b+144)
	a = m.M
	if t == 0 {
		goto c
	}
	goto u
j:
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = al
	Fn10157(m, b+544, b+240, 1236640, 6357056)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ar
	Fn9870(m, b+560, b+224, b+208, b+192)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto h
s:
	if f == 0 {
		goto d
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aj
	w = Fn10003(m, b+256)
	a = m.M
	if w == 0 {
		goto d
	}
	goto j
q:
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aB
	Fn9520(m, b+560, b+288)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto r
e:
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aJ
	Fn10157(m, b+544, b+432, 1236640, 6357200)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aP
	Fn9870(m, b+560, b+416, b+400, b+384)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto p
o:
	if g == 0 {
		goto i
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aH
	F = Fn10003(m, b+448)
	a = m.M
	if F == 0 {
		goto i
	}
	goto e
	goto e
}
