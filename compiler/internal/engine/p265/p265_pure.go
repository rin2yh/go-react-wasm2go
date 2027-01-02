package p265

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p264"
	"unsafe"
)

func Fn274(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var V, b, W, X, Y, Z, c, r, s, e, aa, f, n, ab, t, u int32
	var v, ac, ad, g, ae, h, o, af, w, x, y, ag, ah, ai, z, i int32
	var aj, j, p, ak, A, B, C, al, am, an, D, k, ao, l, q, ap int32
	var E, F, G, aq, ar, as int32
	var d, H, I, at, au, av, aw, ax, ay, az, aA, aB, aC, J, K, L int64
	var N, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int64
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, O, P, a1, a2, a3, a4, a5 int64
	var a6, a7, a8, Q, R, S, T, a9, ba, bb, bc, U int64
	var bd, be, bf, bg, bh, bi, bj, bk, bl float64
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
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if H == d {
		goto h
	}
	if H != 7 {
		goto c
	}
	bd = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(bd) != 0 {
		goto c
	}
h:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = I
i:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ay
	Z = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	r = Fn10129(m, b+288, 102344, 23)
	a = m.M
	if r != 0 {
		goto j
	}
	s = 0
	be = *(*float64)(unsafe.Add(a, uint32(l2)))
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if az == 7 {
		goto k
	}
	e = s
l:
	if e == 0 {
		f = s
		goto m
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = aa
m:
	if f == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[2])))
	if int32(uint32(n)>>16) != f {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	t = c + ab
	u = n & 65535
	v = u << 3
	aA = int64(*(*uint8)(unsafe.Add(a, uint32(t+u+v&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aA
	bf = *(*float64)(unsafe.Add(a, uint32(t+v+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = bf
n:
	J = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = K
	L = 4630826316843712512
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = L
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = J
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aD
	Fn9870(m, b+352, b+256, b+240, b+224)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
j:
	bg = *(*float64)(unsafe.Add(a, uint32(l2)))
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aF == 7 {
		goto o
	}
	g = 0
p:
	if g == 0 {
		h = Z
		goto q
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = ae
q:
	if h == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[3])))
	if int32(uint32(o)>>16) != h {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	w = c + af
	x = o & 65535
	y = x << 3
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aG
	bh = *(*float64)(unsafe.Add(a, uint32(w+y+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = bh
r:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aM
	Fn10157(m, b+368, b+192, 133880, 3950160)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	aR = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aP
	Fn9870(m, b+352, b+176, b+160, b+144)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	z = 0
	bi = *(*float64)(unsafe.Add(a, uint32(l2)))
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aT == 7 {
		goto s
	}
	i = z
t:
	if i == 0 {
		j = z
		goto u
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aj
u:
	if j == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[4])))
	if int32(uint32(p)>>16) != j {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	A = c + ak
	B = p & 65535
	C = B << 3
	aU = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aU
	bj = *(*float64)(unsafe.Add(a, uint32(A+C+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = bj
v:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a0
	Fn10157(m, b+352, b+112, 127912, 3950304)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = P
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a3
	Fn9870(m, b+352, b+96, b+80, b+64)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if r != 0 {
		goto w
	}
	D = 0
	bk = *(*float64)(unsafe.Add(a, uint32(l2)))
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a5 == 7 {
		goto x
	}
	k = D
y:
	if k == 0 {
		l = D
		goto z
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = ao
z:
	if l == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[5])))
	if int32(uint32(q)>>16) != l {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	E = c + ap
	F = q & 65535
	G = F << 3
	a6 = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a6
	bl = *(*float64)(unsafe.Add(a, uint32(E+G+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = bl
A:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = R
	S = 4630967054332067840
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = S
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a9
	Fn9870(m, b+352, b+32, b+16, b)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
w:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if as == 0 {
		goto B
	}
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bc
C:
	m.G0 = b + 2464
	return
a:
	return
c:
	at = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = au
	Fn10157(m, b+384, b+304, 97528, 3949944)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aw
	goto i
k:
	e = base.I32_trunc_sat_f64_u(be)
	goto l
d:
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aC
	Fn9162(m, b+352, b+272, 444056, 3950016)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto n
o:
	g = base.I32_trunc_sat_f64_u(bg)
	goto p
e:
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aI
	Fn9162(m, b+352, b+208, 443768, 3950088)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto r
s:
	i = base.I32_trunc_sat_f64_u(bi)
	goto t
f:
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aW
	Fn9162(m, b+352, b+128, 443768, 3950232)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto v
x:
	k = base.I32_trunc_sat_f64_u(bk)
	goto y
g:
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a8
	Fn9162(m, b+352, b+48, 444056, 3950376)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto A
B:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
	goto C
}
func Fn481(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var z, b, A, B, i, C, D, E, F, G, H, I, J, K, L, N int32
	var O, P, j, d, Q, R, S, T, U, e, f, k, l, V int32
	var c, W, X, Y, Z, aa, ab, ac, ad, g, ae, af, ag, ah, ai, aj int64
	var n, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, h int64
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, o, p, q, aI, r, aJ int64
	var aK, aL, aM, aN, aO, s, aP, aQ, aR, aS, aT, aU, aV, aW, aX, t int64
	var aY, aZ, a0 int64
	var a1, u, v, a2, a3, w, a4, x, y, a5 float64
	z = m.G0
	b = z - 2688
	m.G0 = b
	if 33030144 <= uint32(b+640) {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(A-(b+640)) < 131073 {
		goto d
	}
	Fn8678(m, b+640)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	c = 0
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
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i&-129 != 67 {
		goto k
	}
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = X
e:
	o = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 37
	p = *(*int64)(unsafe.Add(a, uint32(b)+608))
	w = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = w
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	d = j + l1
	q = int64(*(*uint8)(unsafe.Add(a, uint32(d)+176)))
	a4 = *(*float64)(unsafe.Add(a, uint32(d)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = q
	aI = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aI
	Fn9900(m, b+544, b+160, b+144)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if 1 < uint64(r+-1) {
		goto l
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+544))
	y = float64(0)
	if base.F64_gt(x, y)|base.F64_lt(x, y) != 1 {
		goto b
	}
f:
	Fn9120(m, b+464, 2)
	a = m.M
	aU = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aV
	U = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	e = Fn10049(m, U, 72)
	a = m.M
	f = j + e
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	k = 16
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e + k
	l = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	aW = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aX
	Fn10109(m, e, l, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(e)
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	aY = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b))) = a0
	Fn9309(m, l0, b+k, b)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		m.G0 = b + 2688
		return
	}
a:
	return
k:
	if i == 81 {
		goto m
	}
	if i != 72 {
		goto n
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	a1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	E = *(*int32)(unsafe.Add(a, uint32(D+base.I32_trunc_sat_f64_u(a1))+12))
	if E == C {
		goto o
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = Z
	Fn10157(m, b+560, b+320, 97264, 4377624)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ad
	Fn9881(m, b+576, b+304, b+288)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
p:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ah
g:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if aC != 1 {
		goto h
	}
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aD != 1 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 1
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+592))
	a3 = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_add(a2, a3)
	goto e
i:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aB
	goto g
c:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = h
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = h
	Fn9179(m, b+576, b+352, b+336)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto i
n:
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = at
	Fn10157(m, b+528, b+240, 97264, 6247320)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ax
	Fn9881(m, b+592, b+224, b+208)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto g
m:
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aj
	Fn8778(m, b+496, b+432)
	a = m.M
	n = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if 1 < uint64(n+-1) {
		goto q
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+496))
	v = float64(0)
	if base.F64_gt(u, v)|base.F64_lt(u, v) == 1 {
		goto j
	}
	goto c
o:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = g
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	Fn9192(m, b+576, b+272, b+256)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto p
j:
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = an
	Fn10157(m, b+560, b+400, 97264, 4377696)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ar
	Fn9881(m, b+576, b+384, b+368)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto i
q:
	if n == 0 {
		goto c
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = al
	I = Fn10003(m, b+416)
	a = m.M
	if I == 0 {
		goto c
	}
	goto j
h:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aH
	Fn9558(m, b+608, b+192, b+176)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto e
b:
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aO
	Fn480(m, b+544, l1, b+112, b+96)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = w
	s = int64(*(*uint8)(unsafe.Add(a, uint32(d)+176)))
	a5 = *(*float64)(unsafe.Add(a, uint32(d)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	aP = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aT
	Fn9901(m, b+464, b+80, b+64, b+48)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto f
l:
	if r == 0 {
		goto b
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aK
	R = Fn10003(m, b+128)
	a = m.M
	if R != 0 {
		goto f
	}
	goto b
	goto b
}
func Fn498(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var E, b, F, G, l, e, H, I, J, o, f, K, p, L, N, O int32
	var P, Q, g, i, R, d, q, S, T, U, V, W, X, Y, Z, aa int32
	var ab int32
	var c, r, ac, ad, ae, af, ag, s, j, ah, ai, aj, ak, al, am, t int64
	var an, ao, ap, u, aq, ar, as, at, au, av, aw, k, ax, ay, az, aA int64
	var aB, aC, aD, aE, v, aF, aG, aH, aI, w, aJ, aK, aL, aM, aN, aO int64
	var aP, aQ, x, y, z, aR, n, A, B, aS, aT, aU, aV, aW, aX, aY int64
	var aZ int64
	var a0, a1, a2, a3, a4, a5, a6, a7, h, a8, C, D float64
	E = m.G0
	b = E - 2736
	m.G0 = b
	if 33030144 <= uint32(b+688) {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(F-(b+688)) < 131073 {
		goto c
	}
	Fn8678(m, b+688)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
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
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	e = l + l1
	r = int64(*(*uint8)(unsafe.Add(a, uint32(e)+3168)))
	a0 = *(*float64)(unsafe.Add(a, uint32(e)+3160))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	ac = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	ad = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ae
	Fn9870(m, b+672, b+408, b+392, b+376)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ag
	Fn10157(m, b+496, b+360, 721928, 5494272)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = s
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+496))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = a1
	if base.I32_wrap_i64(s) == 0 {
		goto h
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = j
	ah = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = j
	Fn9166(m, b+496, b+344, 473728, b+328, 5494344, 1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(e)+2672)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aj
	a2 = *(*float64)(unsafe.Add(a, uint32(e)+2664))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = a2
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ak
	a3 = *(*float64)(unsafe.Add(a, uint32(e)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = a3
	a4 = *(*float64)(unsafe.Add(a, uint32(l5)))
	al = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+672))
	am = *(*int64)(unsafe.Add(a, uint32(b)+680))
	o = 3
	Fn9120(m, b+624, o)
	a = m.M
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	f = l + base.I32_trunc_sat_f64_u(a6)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(am)
	K = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(K)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(al)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4694469004796887040
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = a5
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = a4
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[7])))
	if p != 0 {
		goto i
	}
	L = Fn10115(m, 725672)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(L)
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = t
	an = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ap
	Fn9394(m, b+496, b+312, 2482368, b+296)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
j:
	a7 = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[8])))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = a7
	u = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[9]))))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = u
	aq = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aq
	Fn10157(m, b+592, b+280, 721384, 5494416)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aw
	Fn9870(m, b+576, b+264, b+248, b+232)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	ax = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aC
	Fn9876(m, b+496, b+216, b+200, b+184, b+168)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aE
	v = *(*int64)(unsafe.Add(a, uint32(b)+504))
	h = *(*float64)(unsafe.Add(a, uint32(b)+496))
	g = b + 432
	i = b + 152
	R = m.G0
	d = R - 48
	m.G0 = d
	q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if q == 6 {
		goto k
	}
	if q != 33 {
		goto l
	}
	aF = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aG
	Fn8721(m, d+32, d+16)
	a = m.M
	aH = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = aI
	Fn8779(m, g, d)
	a = m.M
d:
	m.G0 = d + 48
	w = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if 1 < uint64(w+-1) {
		goto m
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+432))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	Fn10017(m, 42, 96824)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(p)
	goto j
k:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	a8 = *(*float64)(unsafe.Add(a, uint32(i)))
	T = *(*int32)(unsafe.Add(a, uint32(S+base.I32_trunc_sat_f64_u(a8))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[10]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(U)>>4) & 1)
	goto d
l:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto d
e:
	Fn9120(m, b+560, 4)
	a = m.M
	aL = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aM
	Fn10157(m, b+544, b+120, 376, 5494488)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aQ
	Fn9306(m, b+496, b+104, b+88)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	x = v + -1
	if 3 < uint64(x) {
		goto b
	}
	switch base.I32_wrap_i64(x) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto n
	}
	y = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(y) {
		goto o
	}
	z = y
p:
	n = z
g:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = n
	A = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	aS = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	Fn9895(m, b+528, b+72, b+56, b+40, 1, b+424)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Z == 0 {
		goto q
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aX
	Fn10004(m, l0, b+24, b+8)
	a = m.M
r:
	m.G0 = b + 2736
	return
m:
	if w == 0 {
		goto f
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aK
	V = Fn10003(m, b+136)
	a = m.M
	if V == 0 {
		goto f
	}
	goto e
b:
	n = v<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto g
n:
	if base.F64_ge(h, float64(0)) == 0 {
		goto s
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto b
	}
s:
	aR = Fn9997(m, h)
	a = m.M
	n = aR
	goto g
o:
	z = 9221120237041090560
	goto p
q:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aZ
	goto r
}
func Fn1178(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var H, b, I, J, h, d, K, L, N, O, P, Q, k, R, q, r int32
	var f, s, l, S, T, U, t, V, W, X, Y, Z, aa, ab, ac int32
	var c, u, v, ad, ae, af, ag, ah, ai, w, x, y, aj, ak, al, am int64
	var z, A, i, an, ao, ap, aq, B, ar, g, as, n, C, at, au, av int64
	var aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, j, aH, aI, aJ, aK int64
	var aL, aM, aN, aO, aP, D, E, aQ, aR int64
	var aS, aT, aU, aV, aW, o, e, aX, aY, aZ, a0, F, a1, p, a2, G float64
	H = m.G0
	b = H - 2640
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(I-(b+592)) < 131073 {
		goto e
	}
	Fn8678(m, b+592)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	d = h + l1
	aS = *(*float64)(unsafe.Add(a, uint32(d)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = aS
	u = int64(*(*uint8)(unsafe.Add(a, uint32(d)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = u
	v = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[11]))))
	aT = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[12])))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = u
	ad = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = v
	ag = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ae
	Fn9876(m, b+544, b+384, b+368, b+352, b+336)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if L != 72 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 1
	aU = *(*float64)(unsafe.Add(a, uint32(b)+544))
	N = *(*int32)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(aU))))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(N)
	k = b + 528
f:
	aW = *(*float64)(unsafe.Add(a, uint32(k)))
	o = base.F64_add(aW, float64(-1))
l:
	if base.F64_ge(o, float64(0)) == 0 {
		goto g
	}
	e = o
m:
	aX = *(*float64)(unsafe.Add(a, uint32(d)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = aX
	z = int64(*(*uint8)(unsafe.Add(a, uint32(d)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = z
	A = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[11]))))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = A
	aY = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[12])))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = aY
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = i
	an = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = A
	aq = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aq
	Fn9876(m, b+464, b+256, b+240, b+224, b+208)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = B
	ar = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = e
	q = base.I32_wrap_i64(B)
	if q != 72 {
		goto n
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto h
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto h
	}
	f = base.I32_trunc_sat_f64_u(e)
o:
	if 2147483646 < uint32(f) {
		goto i
	}
	if base.F64_ne(e, base.F64_convert_i32_u(f)) != 0 {
		goto i
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+544))
	s = base.I32_trunc_sat_f64_u(aZ)
	l = h + s
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(S) <= uint32(f) {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(T) <= uint32(f) {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)+4))
	g = *(*int64)(unsafe.Add(a, uint32(h+U+f<<3)))
	if g == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(g) {
		goto p
	}
	j = 1
	p = base.F64_reinterpret_i64(g)
j:
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	aH = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aJ
	Fn9900(m, b+496, b+80, b+64)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if aa != 0 {
		goto q
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.I32_trunc_sat_f64_u(a2) == 0 {
		goto r
	}
q:
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ab == 0 {
		goto s
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aN
	Fn10004(m, l0, b+48, b+32)
	a = m.M
d:
	m.G0 = b + 2640
	return
a:
	return
k:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ai
	Fn9872(m, b+528, b+320)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if base.I32_wrap_i64(w) != 4 {
		goto t
	}
	x = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = x
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = y
	aj = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = y
	Fn9070(m, b+464, 1, b+288, b+272)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	aV = *(*float64)(unsafe.Add(a, uint32(b)+464))
	o = aV
	goto l
t:
	if w == 1 {
		k = b + 528
		goto f
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = am
	Fn9067(m, b+464, b+304)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	k = b + 464
	goto f
g:
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ac == 0 {
		goto u
	}
	D = 7
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = D
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aR
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto d
c:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+472))
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+464))
	j = aG
	p = a1
	goto j
n:
	if q&-129 != 67 {
		goto v
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aB
	Fn9060(m, b+464, b+160, b+144)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto c
h:
	if base.F64_gt(e, float64(0)) != 0 {
		goto w
	}
	r = 0
x:
	f = r
	goto o
w:
	r = -1
	goto x
i:
	au = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ax
	Fn9878(m, b+464, b+128, b+112)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto c
b:
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(s)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	at = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = at
	Fn9424(m, b+464, b+96, f)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto c
p:
	if g&4398046511104 == 0 {
		goto y
	}
	t = b + 464
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(t))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
	as = *(*int64)(unsafe.Add(a, uint32(b)+472))
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+464))
	n = as
	F = a0
z:
	if base.I32_wrap_i64(n) != 0 {
		j = n
		p = F
		goto j
	}
	goto b
y:
	n = int64(uint64(g)>>43) & 255
	F = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto z
v:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aF
	Fn9878(m, b+464, b+192, b+176)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto c
r:
	G = base.F64_add(e, float64(-1))
	if base.F64_ge(G, float64(0)) != 0 {
		e = G
		goto m
	}
	goto g
s:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aP
	goto d
u:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
}
func Fn1841(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, b, F, G, h, H, i, I, J, K, L, N, j, O, P, Q int32
	var f, d, R, S, T, U, V, W, X, Y, Z, aa, k, ab, ac, ad int32
	var ae, g, e, af int32
	var c, ag, ah, l, n, o, ai, aj, ak, al, am, an, ao, p, q, r int64
	var ap, aq, ar, as, at, au, av, aw, ax, s, ay, az, aA, aB, t, u int64
	var v, aC, aD, aE, aF, aG, aH, aI, w, x, y, aJ, aK, aL, aM, aN int64
	var aO, aP, z, A, B, aQ, aR, aS, aT, aU, aV, aW int64
	var aX, C, D float64
	E = m.G0
	b = E - 2672
	m.G0 = b
	if 33030144 <= uint32(b+624) {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(F-(b+624)) < 131073 {
		goto d
	}
	Fn8678(m, b+624)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 81 {
		goto g
	}
	if h != 72 {
		goto h
	}
	H = 0
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = *(*float64)(unsafe.Add(a, uint32(l3)))
	I = *(*int32)(unsafe.Add(a, uint32(i+base.I32_trunc_sat_f64_u(aX))+12))
	if I == H {
		goto i
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ah
	Fn10157(m, b+592, b+224, 221528, 6138600)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, _consts[13]))
	L = Fn10113(m, K+8300, l1)
	a = m.M
	l = 6
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = l
	n = 4693311631369699328
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = n
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = o
	ai = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ai
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(L)
	aj = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = o
	am = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ak
	Fn9876(m, b+608, b+208, b+192, b+176, b+160)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
j:
	au = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(l0))) = av
e:
	m.G0 = b + 2672
	return
a:
	return
f:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aW
	goto e
b:
	k = 0
	ab = *(*int32)(unsafe.Add(a, _consts[13]))
	ac = Fn10113(m, ab+8300, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(ac)
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	g = Fn10049(m, ae, 72)
	a = m.M
	e = ad + g
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	aO = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aP
	Fn10109(m, g, k, b+304)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = -536561673765112
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = z
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = A
	B = 4693311631369699328
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(g)
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	aS = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = A
	aU = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aQ
	Fn8959(m, b+608, b+288, b+272, b+256, b+240)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto f
h:
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	Fn10157(m, b+560, b+64, 221528, 6325872)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, _consts[13]))
	Z = Fn10113(m, Y+8300, l1)
	a = m.M
	w = 6
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = w
	x = 4693311631369699328
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = x
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = y
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aJ
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(Z)
	aK = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	aN = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aL
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto e
g:
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ax
	Fn8778(m, b+496, b+416)
	a = m.M
	s = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if 1 < uint64(s+-1) {
		goto k
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+496))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto c
	}
	goto b
i:
	j = 0
	O = *(*int32)(unsafe.Add(a, _consts[13]))
	P = Fn10113(m, O+8300, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(P)
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	f = Fn10049(m, Q, 72)
	a = m.M
	d = i + f
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	an = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ao
	Fn10109(m, f, j, b+144)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = -536561673765112
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = p
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = q
	r = 4693311631369699328
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(f)
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	ar = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	at = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ap
	Fn9194(m, b+608, b+128, b+112, b+96, b+80)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto j
c:
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aB
	Fn10157(m, b+592, b+384, 221528, 6138672)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, _consts[13]))
	V = Fn10113(m, U+8300, l1)
	a = m.M
	t = 6
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = t
	u = 4693311631369699328
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = u
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = v
	aC = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aC
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(V)
	aD = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = v
	aG = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aE
	Fn9876(m, b+608, b+368, b+352, b+336, b+320)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto f
k:
	if s == 0 {
		goto b
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = az
	S = Fn10003(m, b+400)
	a = m.M
	if S == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn1938(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var O, b, P, Q, d, f, R, S, o, g, r, T, U, V, W, p int32
	var h, s, X, Y, Z, aa, q, i, t, ab, ac, u, e, v, ad, ae int32
	var c, w, af, k, x, j, y, z, ag, ah, ai, A, aj, ak, al, B int64
	var am, an, l, C, D, ao, ap, aq, E, ar, as, at, F, au, av, n int64
	var G, H, aw, ax, ay, I, az, aA, aB, aC, J, aD, aE, aF int64
	var aG, aH, K, aI, aJ, L, aK, aL, N, aM float64
	O = m.G0
	b = O - 2752
	m.G0 = b
	if 33030144 <= uint32(b+704) {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(P-(b+704)) < 131073 {
		goto b
	}
	Fn8678(m, b+704)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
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
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	f = d + l1
	w = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	aG = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = w
	af = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = af
	Fn10157(m, b+672, b+336, 129072, 2712048)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = k
	x = 4681860698802749440
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = x
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = j
	y = 4682310948814323712
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = j
	z = 4682000336779476992
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = j
	ag = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	Fn9933(m, b+656, b+320, b+304, b+288, b+272, b+256)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aH = *(*float64)(unsafe.Add(a, uint32(b)+656))
	ai = *(*int64)(unsafe.Add(a, uint32(b)+664))
	o = 2
	Fn9120(m, b+656, o)
	a = m.M
	K = *(*float64)(unsafe.Add(a, uint32(b)+656))
	g = d + base.I32_trunc_sat_f64_u(K)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(ai)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = aH
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(o)
	r = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[14])))
	if r != 0 {
		goto c
	}
	T = Fn10115(m, 136112)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(T)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = A
	aj = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = al
	Fn9394(m, b+464, b+240, 2111856, b+224)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
d:
	aI = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = aI
	B = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = B
	am = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+664))
	Fn10157(m, b+624, b+208, 129440, 2712120)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = l
	C = 4681373615151644672
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = C
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	ao = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ap
	Fn9870(m, b+464, b+192, b+176, b+160)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+464))
	aq = *(*int64)(unsafe.Add(a, uint32(b)+472))
	p = 2
	Fn9120(m, b+608, p)
	a = m.M
	L = *(*float64)(unsafe.Add(a, uint32(b)+608))
	h = d + base.I32_trunc_sat_f64_u(L)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(aq)
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = aJ
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(p)
	s = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[15])))
	if s != 0 {
		goto e
	}
	X = Fn10115(m, 136144)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(X)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = E
	ar = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = at
	Fn9394(m, b+464, b+144, 2111928, b+128)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
f:
	aK = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = aK
	F = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = F
	au = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+616))
	Fn10157(m, b+576, b+112, 128800, 2712192)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = n
	G = 4681653990616727552
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = G
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	aw = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ax
	Fn9870(m, b+464, b+96, b+80, b+64)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aL = *(*float64)(unsafe.Add(a, uint32(b)+464))
	ay = *(*int64)(unsafe.Add(a, uint32(b)+472))
	q = 2
	Fn9120(m, b+560, q)
	a = m.M
	N = *(*float64)(unsafe.Add(a, uint32(b)+560))
	i = d + base.I32_trunc_sat_f64_u(N)
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(ay)
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(q)
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = aL
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(q)
	t = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[16])))
	if t != 0 {
		goto g
	}
	ab = Fn10115(m, 136176)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(ab)
	I = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	az = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aB
	Fn9394(m, b+464, b+48, 2112000, b+32)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
h:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+568))
	u = 3
	Fn9120(m, l0, u)
	a = m.M
	aM = *(*float64)(unsafe.Add(a, uint32(l0)))
	e = d + base.I32_trunc_sat_f64_u(aM)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(av)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(an)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(aC)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = K
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = L
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = N
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(u)
	v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[17])))
	if v != 0 {
		goto i
	}
	ad = Fn10115(m, 136224)
	a = m.M
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(ad)
	aD = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	Fn9394(m, b+464, b+16, 2112072, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
j:
	m.G0 = b + 2752
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(r)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(s)
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(t)
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(v)
	goto j
}
func Fn2032(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var E, b, F, G, H, j, e, k, f, I, l, J, K, L, n, d int32
	var N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac int32
	var g, ad, ae int32
	var c, af, ag, o, ah, ai, aj, p, q, ak, al, am, an, ao, ap, aq int64
	var ar, r, as, at, au, av, aw, s, ax, ay, az, aA, aB, t, aC, aD int64
	var aE, aF, aG, u, aH, aI, aJ, aK, aL, v, aM, aN, aO, aP, aQ, w int64
	var aR, aS, aT, aU, aV, x, h, y, z, A, i, B, C, D int64
	var aW, aX, aY float64
	E = m.G0
	b = E - 2672
	m.G0 = b
	if 33030144 <= uint32(b+624) {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(F-(b+624)) < 131073 {
		goto b
	}
	Fn8678(m, b+624)
	a = m.M
	G = m.ExcPending
	if G != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	H = 0
	j = 2
	e = Fn10114(m, H, j)
	a = m.M
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ag
	Fn9120(m, b+592, j)
	a = m.M
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	aW = *(*float64)(unsafe.Add(a, uint32(b)+592))
	f = k + base.I32_trunc_sat_f64_u(aW)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4607182418800017408
	I = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(I)
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[18])))
	if l != 0 {
		goto c
	}
	J = Fn10115(m, 448408)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(J)
	o = 72
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = o
	ah = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aj
	Fn9394(m, b+448, b+352, 2263848, b+336)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
d:
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = p
	q = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = q
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = p
	am = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = an
	Fn9304(m, b+448, b+320, b+304, b+288)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	n = 0
	d = *(*int32)(unsafe.Add(a, _consts[13]))
	N = Fn10113(m, d+3285, n)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(N)
	O = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if O == n {
		goto e
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ar
	Fn9166(m, b+608, b+272, 98232, b+256, 3968088, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn10113(m, d+3286, 0)
	a = m.M
	r = 6
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(Q)
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = r
	Fn9166(m, b+448, b+240, 100696, b+224, 3968376, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aw
	S = Fn10113(m, d+3287, e)
	a = m.M
	s = 6
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(S)
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = s
	Fn9166(m, b+448, b+208, 100736, b+192, 3969096, 1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aB
	U = Fn10113(m, d+3283, 0)
	a = m.M
	t = 6
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(U)
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = t
	Fn9166(m, b+448, b+176, 102760, b+160, 3969600, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aG
	W = Fn10113(m, d+3288, 0)
	a = m.M
	u = 6
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(W)
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = u
	Fn9166(m, b+448, b+144, 104904, b+128, 3969888, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aL
	Y = Fn10113(m, d+3289, 0)
	a = m.M
	v = 6
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(Y)
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	Fn9166(m, b+448, b+112, 98296, b+96, 3970392, 1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aQ
	aa = Fn10113(m, d+3284, 0)
	a = m.M
	w = 6
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(aa)
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	Fn9166(m, b+448, b+80, 98256, b+64, 3971184, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aV
	x = 4691449952025444352
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = x
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = h
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	Fn9329(m, b+448, b+48, b+32)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aX = *(*float64)(unsafe.Add(a, uint32(b)+448))
	g = k + e
	z = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(z)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = aX
	if uint32(base.I32_wrap_i64(z)) < 3 {
		goto f
	}
	Fn10056(m, e)
	a = m.M
f:
	A = 4691450501781258240
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = A
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = i
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	Fn9329(m, b+448, b+16, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aY = *(*float64)(unsafe.Add(a, uint32(b)+448))
	C = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(C)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = aY
	if uint32(base.I32_wrap_i64(C)) < 3 {
		goto g
	}
	Fn10056(m, e)
	a = m.M
g:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	m.G0 = b + 2672
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(l)
	goto d
e:
	Fn10017(m, 42, 96824)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2053(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var O, b, P, Q, u, d, e, f, R, g, t, S, v, w, x, T int32
	var U, h, V, y, z, W, X, A, i, j, B, Y, k, l, C, Z int32
	var n, aa, ab, D, ac, ad, ae, af int32
	var c, E, ag, ah, ai, F, G, aj, ak, al, am, o, H, an, ao, ap int64
	var aq, ar, I, as, J, at, au, av, K, aw, p, ax, ay, az, aA, q int64
	var aB, aC, L, aD, aE, aF, r, aG, aH, aI, aJ, aK, aL, aM, aN, aO int64
	var aP, aQ, aR, aS, aT int64
	var N, aU, aV, aW, aX, aY, s, aZ, a0 float64
	O = m.G0
	b = O - 2800
	m.G0 = b
	if 33030144 <= uint32(b+752) {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(P-(b+752)) < 131073 {
		goto b
	}
	Fn8678(m, b+752)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	u = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = d + l1
	N = *(*float64)(unsafe.Add(a, uint32(e)+72))
	E = int64(*(*uint8)(unsafe.Add(a, uint32(e)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = N
	if E == 7 {
		goto d
	}
	f = u
e:
	if f == 0 {
		g = u
		goto f
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(d+f)+6)))
	g = R
f:
	if g == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(d+g<<2&28)+uint32(_consts[19])))
	if int32(uint32(t)>>16) != g {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(d+f)+12))
	v = d + S
	w = t & 65535
	x = w << 3
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ag
	aU = *(*float64)(unsafe.Add(a, uint32(v+x+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = aU
g:
	F = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = F
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ak
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	h = d + U
	aV = *(*float64)(unsafe.Add(a, uint32(h)+1592))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = aV
	al = int64(*(*uint8)(unsafe.Add(a, uint32(h)+1600)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = al
	aW = *(*float64)(unsafe.Add(a, uint32(h)+1608))
	am = int64(*(*uint8)(unsafe.Add(a, uint32(h)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = am
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = aW
	Fn9120(m, b+640, 2)
	a = m.M
	aX = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = aX
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = o
	H = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = H
	an = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = o
	ap = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = H
	ar = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ar
	Fn9876(m, b+608, b+352, b+336, b+320, b+304)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	y = 0
	z = Fn10106(m, y, 3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+z))) = y
	aY = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = aY
	I = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = I
	as = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = I
	Fn10157(m, b+576, b+288, 430584, 5788464)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	s = base.F64_convert_i32_u(z)
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = s
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = J
	at = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = av
	Fn9212(m, b+496, b+272, b+256)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	i = Fn10049(m, A, 72)
	a = m.M
	j = d + i
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = i + 16
	B = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = B
	aZ = *(*float64)(unsafe.Add(a, uint32(e)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = aZ
	K = int64(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = K
	aw = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = K
	Fn10109(m, i, B, b+240)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(i)
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	ax = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ay
	Fn9301(m, b+496, b+224, b+208)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	k = Fn10049(m, A, 72)
	a = m.M
	l = d + k
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = k + 16
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = C
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aA
	Fn10109(m, k, C, b+192)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(k)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = q
	aB = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aC
	Fn9301(m, b+496, b+176, b+160)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn9120(m, b+560, 2)
	a = m.M
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+560))
	n = d + base.I32_trunc_sat_f64_u(a0)
	aa = 72
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(aa)
	*(*float64)(unsafe.Add(a, uint32(n)+24)) = s
	ab = 1
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(ab)
	D = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[20])))
	if D != 0 {
		goto h
	}
	ac = Fn10115(m, 836440)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(ac)
	L = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	aD = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aF
	Fn9394(m, b+496, b+144, 2530752, b+128)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
i:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = r
	aG = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	aI = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aL
	Fn9876(m, b+544, b+112, b+96, b+80, b+64)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b))) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aT
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		m.G0 = b + 2800
		return
	}
a:
	return
d:
	f = base.I32_trunc_sat_f64_u(N)
	goto e
c:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ai
	Fn9162(m, b+592, b+368, 316032, 5788392)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto g
h:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(D)
	goto i
}
func Fn2154(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var L, b, N, O, d, e, p, q, P, Q, R, r, j, s, t, S int32
	var T, U, V, W, u, X, Y, Z, aa, k, ab, v, ac, ad, ae, af int32
	var ag int32
	var c, l, w, ah, ai, aj, x, ak, al, am, y, z, an, ao, ap, g int64
	var aq, ar, as, at, au, av, aw, f, A, ax, ay, az, aA, B, aB, C int64
	var D, n, aC, aD, aE, E, aF, aG, aH, aI, F, G, h, aJ, aK, aL int64
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int64
	var o, a1, H, I, a2, a3, a4, i, a5, a6, J, K, a7, a8 float64
	L = m.G0
	b = L - 2688
	m.G0 = b
	if 33030144 <= uint32(b+640) {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(N-(b+640)) < 131073 {
		goto d
	}
	Fn8678(m, b+640)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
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
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = d + l1
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(p)
	q = d + p
	w = int64(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	a1 = *(*float64)(unsafe.Add(a, uint32(q)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = w
	ah = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ah
	Fn10157(m, b+576, b+384, 758112, 5644392)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aj
	Fn10157(m, b+560, b+368, 45304, 5644464)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if 1 < uint64(x+-1) {
		goto h
	}
	H = *(*float64)(unsafe.Add(a, uint32(b)+560))
	I = float64(0)
	if base.F64_gt(H, I)|base.F64_lt(H, I) == 1 {
		goto e
	}
	f = l
	i = o
b:
	a5 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = i
	A = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = A
	ax = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aA = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	Fn9044(m, b+448, b+240, b+224, b+208)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	u = d + W
	a6 = *(*float64)(unsafe.Add(a, uint32(u)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = a6
	B = int64(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = B
	aB = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aB
	Fn10157(m, b+432, b+192, 758112, 5644680)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	Fn10157(m, b+432, b+176, 513560, 5644752)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = n
	aC = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aC
	if 1 < uint64(n+-1) {
		goto i
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+560))
	K = float64(0)
	if base.F64_gt(J, K)|base.F64_lt(J, K) == 1 {
		goto f
	}
g:
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ag == 0 {
		goto j
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aY
	Fn10004(m, l0, b+16, b)
	a = m.M
c:
	m.G0 = b + 2688
	return
a:
	return
e:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	j = d + r
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	t = d + s
	a2 = *(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[21])))
	am = int64(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[22]))))
	y = int64(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	a3 = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = a3
	z = 37
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(r)
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(s)
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = am
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = a2
	an = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = an
	Fn10157(m, b+480, b+336, 758112, 5644536)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ap
	Fn10157(m, b+464, b+320, 45304, 5644608)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g
	aq = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = av
	Fn9876(m, b+432, b+304, b+288, b+272, b+256)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+440))
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+432))
	f = aw
	i = a4
	goto b
h:
	if x == 0 {
		f = l
		i = o
		goto b
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = al
	R = Fn10003(m, b+352)
	a = m.M
	if R == 0 {
		f = l
		i = o
		goto b
	}
	goto e
f:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	k = d + aa
	a7 = *(*float64)(unsafe.Add(a, uint32(k)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = a7
	E = int64(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = E
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	v = d + ab
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[22]))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aF
	a8 = *(*float64)(unsafe.Add(a, uint32(v)+uint32(_consts[21])))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = a8
	aG = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = E
	Fn10157(m, b+496, b+144, 758112, 5644824)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aI
	Fn10157(m, b+432, b+128, 513560, 5644896)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = G
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = G
	aL = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	Fn9876(m, b+432, b+112, b+96, b+80, b+64)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aO
	af = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if af == 0 {
		goto k
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aS
	Fn10004(m, l0, b+48, b+32)
	a = m.M
	goto c
i:
	if n == 0 {
		goto g
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aE
	Z = Fn10003(m, b+160)
	a = m.M
	if Z == 0 {
		goto g
	}
	goto f
k:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aU
	goto c
j:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a0
	goto c
}
func Fn2793(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var C, b, D, E, i, h, F, G, H, I, J, K, L, N, j, k int32
	var l, d, f, O, P, Q, R, S, T, U, V, e, g, n, W, X int32
	var Y, Z, aa int32
	var c, o, p, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an int64
	var ao, ap, aq, ar, as, at, au, av, aw, q, ax, ay, az, aA, aB, aC int64
	var aD, aE, aF, r, aG, aH, aI, s, t, aJ, aK, aL, aM, u, v, aN int64
	var aO, aP, aQ, aR, aS, w, aT, x, y, aU, aV, aW, aX, aY, aZ, z int64
	var A, B float64
	C = m.G0
	b = C - 2624
	m.G0 = b
	if 33030144 <= uint32(b+576) {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(D-(b+576)) < 131073 {
		goto d
	}
	Fn8678(m, b+576)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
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
	A = *(*float64)(unsafe.Add(a, uint32(l2)))
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	B = *(*float64)(unsafe.Add(a, uint32(l3)))
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if p != 1 {
		goto e
	}
	if o != 1 {
		goto b
	}
	if base.F64_ne(A, B) != 0 {
		goto b
	}
c:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	m.G0 = b + 2624
	return
a:
	return
f:
	Fn10017(m, 42, 96824)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn10017(m, 42, 96824)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ak
	Fn10157(m, b+560, b+336, 244576, 5151696)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = am
	I = *(*int32)(unsafe.Add(a, uint32(b)+568))
	Fn10157(m, b+544, b+320, 244576, 5151768)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ao
	Fn10157(m, b+528, b+304, 128016, 5151840)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aq
	Fn10157(m, b+512, b+288, 244576, 5151912)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = as
	Fn10157(m, b+496, b+272, 128016, 5151984)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	l = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	d = Fn10049(m, l, 72)
	a = m.M
	f = k + d
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	at = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = au
	Fn10109(m, d, j, b+256)
	a = m.M
	av = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aw
	Fn10109(m, d, 1, b+240)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(d)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	ax = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ax
	Fn8762(m, b+480, b+224)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = az
	Fn3499(m, b+464, l1, b+208)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if I == 0 {
		goto g
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aD
	Fn9166(m, b+432, b+192, 128016, b+176, 5152056, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aF
	Fn10157(m, b+432, b+160, 244576, 5152128)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = r
	aG = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aI
	Fn10157(m, b+432, b+144, 244576, 5152200)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = s
	Fn10157(m, b+432, b+128, 128040, 5152272)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aM
	Fn10157(m, b+432, b+112, 244576, 5152344)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = u
	Fn10157(m, b+432, b+96, 128040, 5152416)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aO
	e = Fn10049(m, l, 72)
	a = m.M
	g = k + e
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e + 16
	n = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	aP = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aQ
	Fn10109(m, e, n, b+80)
	a = m.M
	aR = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	Fn10109(m, e, 1, b+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(e)
	w = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	aT = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aT
	Fn8761(m, b+432, b+48)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	Fn3499(m, b+432, l1, b+32)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aV
	if base.I32_wrap_i64(r) == 0 {
		goto f
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b))) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aZ
	Fn9166(m, b+432, b+16, 128040, b, 5152488, 1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto c
e:
	i = base.I32_wrap_i64(o)
	h = base.I32_wrap_i64(p)
	if h&-129 != 67 {
		goto h
	}
	if i&-129 == 67 {
		goto i
	}
h:
	if h != i {
		goto b
	}
	if h != 4 {
		goto j
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ae
	F = Fn10146(m, b+400, b+384)
	a = m.M
	if F != 0 {
		goto b
	}
	goto c
i:
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ai
	G = Fn10130(m, b+368, b+352)
	a = m.M
	if G != 0 {
		goto c
	}
	goto b
j:
	if base.I32_trunc_sat_f64_u(A) != base.I32_trunc_sat_f64_u(B) {
		goto b
	}
	goto c
	goto c
}
func Fn3366(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Y, b, Z, aa, ab, ac, r, c, e, ad, f, l, ae, s, t, u int32
	var af, v, g, ag, h, n, ah, w, x, y, ai, aj, z, o, ak, al int32
	var A, am, B, an, C, i, ao, j, p, ap, D, E, F, aq, ar, as int32
	var d, G, H, at, au, I, av, aw, ax, ay, az, aA, aB, aC, aD, aE int64
	var aF, aG, aH, aI, J, K, aJ, aK, L, N, aL, aM, aN, aO, aP, aQ int64
	var aR, aS, O, aT, P, aU, aV, aW, aX, aY, aZ, a0, Q, R, S, T int64
	var a1, a2, a3, a4, a5, a6 int64
	var q, U, V, a7, a8, a9, ba, W, X, bb, bc, bd, be, k float64
	Y = m.G0
	b = Y - 2512
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Z-(b+464)) < 131073 {
		goto e
	}
	Fn8678(m, b+464)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
e:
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
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	G = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = G
	H = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = H
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = H
	Fn9906(m, b+352, b+288, b+272)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if 1 < uint64(I+-1) {
		goto k
	}
	q = float64(0)
	U = *(*float64)(unsafe.Add(a, uint32(b)+352))
	if base.F64_gt(U, q)|base.F64_lt(U, q) == 1 {
		goto f
	}
	k = q
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = k
	m.G0 = b + 2512
	return
a:
	return
f:
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ay
	r = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	a7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if az == 7 {
		goto l
	}
	e = r
m:
	if e == 0 {
		f = r
		goto n
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = ad
n:
	if f == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[23])))
	if int32(uint32(l)>>16) != f {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	s = c + ae
	t = l & 65535
	u = t << 3
	aA = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aA
	a8 = *(*float64)(unsafe.Add(a, uint32(s+u+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = a8
o:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aE
	v = 0
	a9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aF == 7 {
		goto p
	}
	g = v
q:
	if g == 0 {
		h = v
		goto r
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = ag
r:
	if h == 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[24])))
	if int32(uint32(n)>>16) != h {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	w = c + ah
	x = n & 65535
	y = x << 3
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aG
	ba = *(*float64)(unsafe.Add(a, uint32(w+y+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = ba
s:
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = J
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aK
	Fn9881(m, b+304, b+208, b+192)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	W = *(*float64)(unsafe.Add(a, uint32(l3)))
	X = *(*float64)(unsafe.Add(a, uint32(b)+304))
	N = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if N != 1 {
		goto t
	}
	if L != 1 {
		goto b
	}
	if base.F64_eq(X, W) != 0 {
		goto c
	}
b:
	A = c + l1
	bb = *(*float64)(unsafe.Add(a, uint32(A)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = bb
	O = int64(*(*uint8)(unsafe.Add(a, uint32(A)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = O
	aT = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aT
	Fn10157(m, b+368, b+96, 234824, 3115824)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
u:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aW
	C = 0
	bd = *(*float64)(unsafe.Add(a, uint32(l2)))
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aX == 7 {
		goto v
	}
	i = C
w:
	if i == 0 {
		j = C
		goto x
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = ao
x:
	if j == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[25])))
	if int32(uint32(p)>>16) != j {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	D = c + ap
	E = p & 65535
	F = E << 3
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aY
	be = *(*float64)(unsafe.Add(a, uint32(D+F+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = be
j:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	Fn10157(m, b+320, b+64, 262944, 3115968)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = T
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	Fn9876(m, b+320, b+48, b+32, b+16, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	k = float64(1)
	goto d
k:
	V = float64(0)
	if I == 0 {
		k = V
		goto d
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aw
	ac = Fn10003(m, b+256)
	a = m.M
	if ac == 0 {
		k = V
		goto d
	}
	goto f
l:
	e = base.I32_trunc_sat_f64_u(a7)
	goto m
g:
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aC
	Fn9162(m, b+320, b+240, 245448, 3115608)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto o
p:
	g = base.I32_trunc_sat_f64_u(a9)
	goto q
h:
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aI
	Fn9162(m, b+320, b+224, 264792, 3115680)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto s
c:
	B = c + l1
	bc = *(*float64)(unsafe.Add(a, uint32(B)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = bc
	P = int64(*(*uint8)(unsafe.Add(a, uint32(B)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = P
	aU = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aU
	Fn10157(m, b+368, b+112, 237056, 3115752)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto u
t:
	z = base.I32_wrap_i64(L)
	o = base.I32_wrap_i64(N)
	if o&-129 != 67 {
		goto y
	}
	if z&-129 == 67 {
		goto z
	}
y:
	if o != z {
		goto b
	}
	if o != 4 {
		goto A
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aO
	ak = Fn10146(m, b+176, b+160)
	a = m.M
	if ak == 0 {
		goto c
	}
	goto b
A:
	if base.I32_trunc_sat_f64_u(X) == base.I32_trunc_sat_f64_u(W) {
		goto c
	}
	goto b
z:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aS
	al = Fn10130(m, b+144, b+128)
	a = m.M
	if al == 0 {
		goto b
	}
	goto c
v:
	i = base.I32_trunc_sat_f64_u(bd)
	goto w
i:
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a0
	Fn9162(m, b+320, b+80, 245536, 3115896)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn3436(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var A, a, B, C, k, d, e, D, f, i, E, l, n, o, F, G int32
	var p, H, I, J, q, K, L, N, O, P, Q, R, S, T, U, V int32
	var W, X, Y, Z int32
	var c, aa, ab, ac, ad, ae, r, af, j, ag, ah, ai, aj, ak, al, am int64
	var an, g, ao, ap, aq, ar, as, at, au, av, s, aw, ax, ay, az, aA int64
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, h, aO, aP int64
	var aQ, aR, aS, aT, t, aU, aV, u, v, aW, aX, aY, aZ, a0, a1, w int64
	var x int64
	var a2, a3, a4, y, z, a5 float64
	A = m.G0
	a = A - 2672
	m.G0 = a
	if 33030144 <= uint32(a+624) {
		goto d
	}
	B = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(B-(a+624)) < 131073 {
		goto d
	}
	Fn8678(m, a+624)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(l0))) = c
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = c
	k = 0
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	a2 = *(*float64)(unsafe.Add(b, uint32(l1)))
	aa = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if aa == 7 {
		goto j
	}
	e = k
k:
	if e == 0 {
		f = k
		goto l
	}
	D = int32(*(*uint16)(unsafe.Add(b, uint32(d+e)+6)))
	f = D
l:
	if f == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(b, uint32(d+f<<2&28)+uint32(_consts[26])))
	if int32(uint32(i)>>16) != f {
		goto e
	}
	E = *(*int32)(unsafe.Add(b, uint32(d+e)+12))
	l = d + E
	n = i & 65535
	o = n << 3
	ab = int64(*(*uint8)(unsafe.Add(b, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = ab
	a3 = *(*float64)(unsafe.Add(b, uint32(l+o+i&65528)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+496)) = a3
m:
	ae = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ae
	r = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(l0))) = r
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = r
	af = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = af
	Fn10157(m, a+592, a+400, 243488, 5467704)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(b, uint32(a)+600))
	if j == 0 {
		goto f
	}
	a4 = *(*float64)(unsafe.Add(b, uint32(a)+592))
	p = base.I32_trunc_sat_f64_u(a4)
	if j != 7 {
		goto n
	}
	if p == 0 {
		goto f
	}
n:
	H = 0
	I = *(*int32)(unsafe.Add(b, _consts[13]))
	J = Fn10113(m, I+5264, H)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+576)) = base.F64_convert_i32_u(J)
	q = base.I32_wrap_i64(j)
	if q == 81 {
		goto o
	}
	if q != 72 {
		goto p
	}
	K = *(*int32)(unsafe.Add(b, uint32(d+p)+12))
	if K == 0 {
		goto q
	}
	ag = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = ah
	Fn10157(m, a+528, a+240, 129848, 5467848)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = an
	Fn9870(m, a+544, a+224, a+208, a+192)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
r:
	as = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = at
g:
	t = 1
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = t
	aU = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aV
	u = 0
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = t
	Fn9878(m, a+608, a+64, a+48)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+616))
	if v == 0 {
		goto b
	}
	if v != 7 {
		goto s
	}
	a5 = *(*float64)(unsafe.Add(b, uint32(a)+608))
	if base.I32_trunc_sat_f64_u(a5) == 0 {
		goto b
	}
s:
	aW = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aX
	Fn10157(m, l0, a+32, 139696, 5467992)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aZ
	Y = Fn10129(m, a+16, 268376, 5)
	b = m.M
	if Y == 0 {
		goto b
	}
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a))) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = a1
	Fn10157(m, a+496, a, 128032, 5468064)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = x
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = w
	*(*int64)(unsafe.Add(b, uint32(l0))) = x
t:
	m.G0 = a + 2672
	return
a:
	return
j:
	e = base.I32_trunc_sat_f64_u(a2)
	goto k
e:
	ac = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = ad
	Fn9162(m, a+496, a+416, 149184, 5467632)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto m
h:
	aS = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = aT
	goto g
c:
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = h
	aO = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = h
	Fn9052(m, a+544, a+288, a+272, a+256)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto h
f:
	Fn10017(m, 42, 97192)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aG = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aH
	Fn10157(m, a+512, a+128, 129848, 6290592)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aN
	Fn9870(m, a+560, a+112, a+96, a+80)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto g
o:
	au = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = av
	Fn8778(m, a+464, a+384)
	b = m.M
	s = *(*int64)(unsafe.Add(b, uint32(a)+472))
	if 1 < uint64(s+-1) {
		goto u
	}
	y = *(*float64)(unsafe.Add(b, uint32(a)+464))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) == 1 {
		goto i
	}
	goto c
q:
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = g
	ao = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = g
	Fn8724(m, a+544, a+176, a+160, a+144)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto r
i:
	ay = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = az
	Fn10157(m, a+528, a+352, 129848, 5467920)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = aF
	Fn9870(m, a+544, a+336, a+320, a+304)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto h
u:
	if s == 0 {
		goto c
	}
	aw = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = ax
	P = Fn10003(m, a+368)
	b = m.M
	if P == 0 {
		goto c
	}
	goto i
b:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	goto t
}
func Fn3881(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var y, a, z, A, B, C, D, E, F, G, H, I, J, K, L, g int32
	var N, O, P, Q, e, R, S, T, U, V int32
	var c, W, X, Y, Z, aa, ab, h, ac, ad, ae, af, ag, ah, ai, aj int64
	var ak, al, am, an, i, ao, ap, aq, ar, as, at, j, au, av, aw, f int64
	var ax, ay, az, aA, k, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int64
	var aM, aN, aO, aP, aQ, aR, l, n, o, d, p, q, r, aS, aT, aU int64
	var aV int64
	var s, t, u, v, aW, w, x float64
	y = m.G0
	a = y - 2784
	m.G0 = a
	if 33030144 <= uint32(a+736) {
		goto d
	}
	z = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(z-(a+736)) < 131073 {
		goto d
	}
	Fn8678(m, a+736)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
d:
	c = 0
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
	W = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = W
	X = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = X
	Fn10157(m, a+720, a+416, 104176, 4289784)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = ab
	Fn9881(m, a+608, a+400, a+384)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(b, uint32(a)+616))
	if 1 < uint64(h+-1) {
		goto j
	}
	s = *(*float64)(unsafe.Add(b, uint32(a)+608))
	t = float64(0)
	if base.F64_gt(s, t)|base.F64_lt(s, t) == 1 {
		goto e
	}
f:
	ai = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aj
	Fn10157(m, a+704, a+320, 107440, 4290000)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = al
	am = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = am
	an = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = an
	Fn9881(m, a+592, a+304, a+288)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(b, uint32(a)+600))
	if 1 < uint64(i+-1) {
		goto k
	}
	u = *(*float64)(unsafe.Add(b, uint32(a)+592))
	v = float64(0)
	if base.F64_gt(u, v)|base.F64_lt(u, v) == 1 {
		goto g
	}
h:
	aJ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aK
	Fn10157(m, a+688, a+112, 214592, 4290288)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aM
	Fn10157(m, a+656, a+96, 97528, 4290360)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(b, uint32(a)+664))
	if aN&4294967167 != 67 {
		goto l
	}
	aO = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = aP
i:
	l = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = l
	n = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = n
	o = 195
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = 4691876974853881856
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = o
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = d
	Fn10143(m, a+624, 3, a+496)
	b = m.M
	p = 6
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = d
	q = 7
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = d
	r = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = d
	aS = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aT
	Fn9118(m, a+480, a+64, a+48, a+32, a+16)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a))) = aV
	Fn10015(m, a)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	aH = *(*int64)(unsafe.Add(b, uint32(e)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(e)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = aI
	m.G0 = a + 2784
	return
e:
	ae = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = af
	Fn10157(m, a+704, a+352, 214592, 4289856)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ah
	Fn10157(m, a+688, a+336, 368, 4289928)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = a + 688
	goto b
j:
	if h == 0 {
		goto f
	}
	ac = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = ad
	D = Fn10003(m, a+368)
	b = m.M
	if D == 0 {
		goto f
	}
	goto e
g:
	aq = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = ar
	Fn10157(m, a+688, a+256, 214592, 4290072)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = at
	Fn10157(m, a+656, a+240, 3152, 4290144)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+688)) = base.F64_convert_i32_u(l1)
	L = *(*int32)(unsafe.Add(b, _consts[0]))
	g = L + l1
	j = int64(*(*uint8)(unsafe.Add(b, uint32(g)+32)))
	au = *(*int64)(unsafe.Add(b, uint32(a)+656))
	aW = *(*float64)(unsafe.Add(b, uint32(g)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+656)) = aW
	av = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = j
	aw = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aw
	Fn10157(m, a+640, a+224, 112680, 4290216)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = f
	ax = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = aA
	Fn9870(m, a+576, a+208, a+192, a+176)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+584))
	if 1 < uint64(k+-1) {
		goto m
	}
	w = *(*float64)(unsafe.Add(b, uint32(a)+576))
	x = float64(0)
	if base.F64_gt(w, x)|base.F64_lt(w, x) != 1 {
		goto c
	}
	e = a + 672
	goto b
k:
	if i == 0 {
		goto h
	}
	ao = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = ap
	I = Fn10003(m, a+272)
	b = m.M
	if I == 0 {
		goto h
	}
	goto g
c:
	aD = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aG
	Fn9887(m, a+544, a+144, a+128)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	e = a + 672
	goto b
m:
	if k == 0 {
		goto c
	}
	aB = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aC
	P = Fn10003(m, a+160)
	b = m.M
	if P == 0 {
		goto c
	}
	e = a + 672
	goto b
l:
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aR
	Fn9072(m, a+544, a+80)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn4731(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var K, a, L, N, f, g, d, O, h, P, Q, R, S, T, c, U int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	var al, am int32
	var i, j, an, ao, ap, k, l, aq, ar, as, at, n, au, e, av, aw int64
	var ax, ay, o, az, p, q, aA, aB, aC, aD, r, s, t, aE, aF, aG int64
	var u, v, w, aH, aI, aJ, x, y, z, aK, aL, aM, A, B, C, aN int64
	var aO, aP, D, E, F, aQ, aR, aS, G, H, I, aT, aU, aV, aW, aX int64
	var aY, aZ, J int64
	var a0 float64
	K = m.G0
	a = K - 2864
	m.G0 = a
	if 33030144 <= uint32(a+816) {
		goto b
	}
	L = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(L-(a+816)) < 131073 {
		goto b
	}
	Fn8678(m, a+816)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = i
	f = 2
	Fn9120(m, a+784, f)
	b = m.M
	g = *(*int32)(unsafe.Add(b, _consts[0]))
	a0 = *(*float64)(unsafe.Add(b, uint32(a)+784))
	d = g + base.I32_trunc_sat_f64_u(a0)
	*(*uint8)(unsafe.Add(b, uint32(d)+16)) = uint8(f)
	*(*int64)(unsafe.Add(b, uint32(d)+24)) = 4607182418800017408
	O = 1
	*(*uint16)(unsafe.Add(b, uint32(d))) = uint16(O)
	h = *(*int32)(unsafe.Add(b, uint32(g)+uint32(_consts[27])))
	if h != 0 {
		goto c
	}
	P = Fn10115(m, 431112)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+752)) = base.F64_convert_i32_u(P)
	j = 72
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = j
	an = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = ap
	Fn9394(m, a+800, a+480, 2253840, a+464)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
d:
	k = 195
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = k
	l = 4681387359046991872
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = l
	aq = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = k
	as = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = at
	Fn9304(m, a+800, a+448, a+432, a+416)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = n
	au = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = au
	if base.I32_wrap_i64(n) == 0 {
		goto e
	}
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = e
	av = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = e
	Fn9166(m, a+720, a+400, 6328, a+384, 3695784, 1)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = ay
	T = 0
	c = *(*int32)(unsafe.Add(b, _consts[13]))
	U = Fn10113(m, c+2635, T)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+768)) = base.F64_convert_i32_u(U)
	o = 6
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = o
	az = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = az
	Fn10157(m, a+800, a+368, 376, 3698232)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	p = 195
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = p
	q = 4645322278144311296
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = p
	aA = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aD
	Fn9136(m, a+720, a+352, a+336, a+320, 0)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = Fn10113(m, c+2636, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+656)) = base.F64_convert_i32_u(X)
	r = 195
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = r
	s = 4691152946446991360
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = s
	t = 6
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = t
	aE = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aG
	Fn9430(m, a+720, a+304, a+288, a+272)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = Fn10113(m, c+2637, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+624)) = base.F64_convert_i32_u(Z)
	u = 195
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = u
	v = 4691153633641758720
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = v
	w = 6
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = w
	aH = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aJ
	Fn9430(m, a+720, a+256, a+240, a+224)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = Fn10113(m, c+2638, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+592)) = base.F64_convert_i32_u(ab)
	x = 195
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = x
	y = 4691152671569084416
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = y
	z = 6
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = z
	aK = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aM
	Fn9430(m, a+720, a+208, a+192, a+176)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = Fn10113(m, c+2639, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+560)) = base.F64_convert_i32_u(ad)
	A = 195
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = A
	B = 4691152396691177472
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = B
	C = 6
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = C
	aN = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aP
	Fn9430(m, a+720, a+160, a+144, a+128)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = Fn10113(m, c+2640, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+528)) = base.F64_convert_i32_u(af)
	D = 195
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = D
	E = 4691154183397572608
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = E
	F = 6
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = F
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aS
	Fn9430(m, a+720, a+112, a+96, a+80)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = Fn10113(m, c+2641, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+496)) = base.F64_convert_i32_u(ah)
	G = 195
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = G
	H = 4691154458275479552
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = H
	I = 6
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = I
	aT = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aV
	Fn9430(m, a+720, a+64, a+48, a+32)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if aj == 0 {
		goto f
	}
	aW = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a))) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aZ
	Fn9166(m, a+720, a+16, 6328, a, 3699888, 1)
	b = m.M
	ak = m.ExcPending
	if ak == 0 {
		J = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = J
		*(*int64)(unsafe.Add(b, uint32(l0))) = J
		m.G0 = a + 2864
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(b, uint32(d)+6)) = uint16(h)
	goto d
f:
	Fn10017(m, 42, 96824)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 96824)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5010(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var A, a, B, C, j, e, l, D, n, o, E, p, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, f, T, U, V, W int32
	var c, k, X, g, q, r, Y, Z, aa, ab, ac, ad, h, ae, af, ag int64
	var ah, ai, aj, ak, s, al, am, t, u, an, ao, ap, aq, ar, as, at int64
	var au, av, aw, ax, ay, az, aA, i, aB, aC, aD, aE, aF, aG, aH, aI int64
	var aJ, aK, aL, aM, d, aN, aO, aP, aQ, aR, aS, aT, aU, v int64
	var w, x, aV, y, z, aW, aX, aY, aZ float64
	_ = T
	A = m.G0
	a = A - 2752
	m.G0 = a
	if 33030144 <= uint32(a+704) {
		goto c
	}
	B = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(B-(a+704)) < 131073 {
		goto c
	}
	Fn8678(m, a+704)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = c
	j = *(*int32)(unsafe.Add(b, _consts[0]))
	e = j + l1
	l = int32(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	w = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+688)) = w
	k = base.I64_extend_i32_u(l) & 255
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = k
	*(*float64)(unsafe.Add(b, uint32(a)+672)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = k
	X = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = X
	Fn10157(m, a+576, a+448, 135176, 4772616)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = g
	x = *(*float64)(unsafe.Add(b, uint32(a)+576))
	*(*float64)(unsafe.Add(b, uint32(a)+656)) = x
	if g == 0 {
		goto d
	}
	n = base.I32_trunc_sat_f64_u(x)
	if g != 7 {
		goto h
	}
	if n == 0 {
		goto d
	}
h:
	o = *(*int32)(unsafe.Add(b, _consts[13]))
	E = Fn10113(m, o+7726, l1)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+640)) = base.F64_convert_i32_u(E)
	p = base.I32_wrap_i64(g)
	if p == 81 {
		goto i
	}
	if p != 72 {
		goto j
	}
	F = *(*int32)(unsafe.Add(b, uint32(j+n)+12))
	if F == 0 {
		goto k
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = q
	Fn10157(m, a+592, a+288, 97256, 4772976)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = ad
	Fn9870(m, a+576, a+272, a+256, a+240)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
l:
	aV = *(*float64)(unsafe.Add(b, uint32(a)+576))
	ai = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = ai
	*(*float64)(unsafe.Add(b, uint32(a)+624)) = aV
e:
	if l&255 == 0 {
		goto m
	}
	aG = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aJ
	Fn9166(m, a+576, a+112, 135176, a+96, 4773120, 1)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(b, uint32(e)))
	f = j + S
	aK = int64(*(*uint8)(unsafe.Add(b, uint32(f)+16)))
	aL = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = 37
	aX = *(*float64)(unsafe.Add(b, uint32(f)+8))
	aY = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+624)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = aL
	*(*float64)(unsafe.Add(b, uint32(a)+672)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = aK
	*(*float64)(unsafe.Add(b, uint32(a)+640)) = aX
	aM = int64(*(*uint8)(unsafe.Add(b, uint32(f)+48)))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = aM
	aZ = *(*float64)(unsafe.Add(b, uint32(f)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+608)) = aZ
	T = Fn10113(m, o+7721, l1)
	b = m.M
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = d
	U = *(*int32)(unsafe.Add(b, uint32(f)))
	aN = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = d
	aP = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a))) = aU
	Fn5009(m, a+464, a+80, U, a+64, a+48, a+32, a+16, a)
	b = m.M
	V = m.ExcPending
	if V == 0 {
		v = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = v
		*(*int64)(unsafe.Add(b, uint32(l0))) = v
		m.G0 = a + 2752
		return
	}
a:
	return
f:
	aW = *(*float64)(unsafe.Add(b, uint32(a)+576))
	aF = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = aF
	*(*float64)(unsafe.Add(b, uint32(a)+624)) = aW
	goto e
b:
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = i
	aB = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = i
	Fn9106(m, a+576, a+336, a+320, a+304)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto f
d:
	Fn10017(m, 42, 97192)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	at = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = au
	Fn10157(m, a+560, a+176, 97256, 6272808)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aA
	Fn9870(m, a+624, a+160, a+144, a+128)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto e
i:
	aj = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = ak
	Fn8778(m, a+528, a+432)
	b = m.M
	s = *(*int64)(unsafe.Add(b, uint32(a)+536))
	if 1 < uint64(s+-1) {
		goto n
	}
	y = *(*float64)(unsafe.Add(b, uint32(a)+528))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) == 1 {
		goto g
	}
	goto b
k:
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = h
	ae = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = h
	Fn8733(m, a+576, a+224, a+208, a+192)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto l
g:
	t = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = t
	Fn10157(m, a+592, a+400, 97256, 4773048)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = as
	Fn9870(m, a+576, a+384, a+368, a+352)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto f
n:
	if s == 0 {
		goto b
	}
	al = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = am
	J = Fn10003(m, a+416)
	b = m.M
	if J == 0 {
		goto b
	}
	goto g
m:
	Fn10017(m, 42, 96824)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5630(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ai, b, aj, ak, al, e, D, j, l, am, d, E, an, ao, ap, aq int32
	var ar, as, at, au, k, av, F, s, t, u, aw, ax, ay, n, v, G int32
	var H, az, I, aA, aB, w, x, y, J, K, L, N, aC, O, P, z int32
	var o, aD, aE, aF, aG, f, Q, aH, p, A, aI, aJ, aK, R, aL, S int32
	var aM, aN, aO, aP int32
	var c, T, U, V, W, aQ, aR, aS, aT, aU, X, aV, aW, aX, aY, aZ int64
	var a0, a1, a2, Y, Z, a3, a4, a5, a6, a7, a8, a9, ba, aa, bb, bc int64
	var bd, g, ab, be, bf, i, bg, bh, bi, bj, bk, bl, q, h, bm, B int64
	var ac, bn, bo, r, ad, ae, bp, bq int64
	var br, bs, af, ag, bt, bu, ah, bv, C float64
	ai = m.G0
	b = ai - 2608
	m.G0 = b
	if 33030144 <= uint32(b+560) {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aj-(b+560)) < 131073 {
		goto c
	}
	Fn8678(m, b+560)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	T = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = T
	U = 6
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	V = 7
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	Fn9121(m, b+544, b+328, b+312, b+296)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	D = e + l1
	br = *(*float64)(unsafe.Add(a, uint32(D)+uint32(_consts[28])))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = br
	W = int64(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[29]))))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = W
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aQ
	j = b + 416
	l = b + 280
	am = m.G0
	d = am - 48
	m.G0 = d
	E = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if E == 6 {
		goto k
	}
	if E != 33 {
		goto l
	}
	aR = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aS
	Fn8721(m, d+32, d+16)
	a = m.M
	aT = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = aU
	Fn8779(m, j, d)
	a = m.M
d:
	m.G0 = d + 48
	X = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(X+-1) {
		goto m
	}
	af = *(*float64)(unsafe.Add(a, uint32(b)+416))
	ag = float64(0)
	if base.F64_gt(af, ag)|base.F64_lt(af, ag) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
k:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	bs = *(*float64)(unsafe.Add(a, uint32(l)))
	ao = *(*int32)(unsafe.Add(a, uint32(an+base.I32_trunc_sat_f64_u(bs))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[10]))))
	*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_convert_i32_u(int32(uint32(ap)>>4) & 1)
	goto d
l:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	goto d
e:
	Fn9120(m, b+512, 4)
	a = m.M
	aX = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aY
	Fn10157(m, b+496, b+248, 376, 5270856)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a2
	Fn9306(m, b+400, b+232, b+216)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = -2251799813685248
	Y = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Z
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Z
	Fn9895(m, b+480, b+200, b+184, b+168, 0, b+392)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ba
	Fn5615(m, b+400, b+152, b+136, b+120)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bt = *(*float64)(unsafe.Add(a, uint32(b)+544))
	k = e + base.I32_trunc_sat_f64_u(bt)
	av = *(*int32)(unsafe.Add(a, uint32(k)+20))
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	s = av
	t = F
	u = F
n:
	if t != u {
		goto o
	}
	n = s
	v = t
p:
	G = e + v
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if H <= n {
		goto q
	}
	az = *(*int32)(unsafe.Add(a, uint32(G)+4))
	I = n << 3
	aA = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(e+aA)+4))
	w = n
	x = e + (az + I)
	y = e + (aB + I)
r:
	g = *(*int64)(unsafe.Add(a, uint32(x)))
	if g != -1 {
		goto s
	}
	J = 8
	K = w + 1
	if H != K {
		w = K
		x = x + J
		y = y + J
		goto r
	}
q:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
	m.G0 = b + 2608
	return
m:
	if X == 0 {
		goto f
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aW
	aq = Fn10003(m, b+264)
	a = m.M
	if aq == 0 {
		goto f
	}
	goto e
g:
	Fn10017(m, 42, 96824)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*float64)(unsafe.Add(a, uint32(b)+376)) = base.F64_convert_i32_s(u)
	aa = 72
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aa
	bb = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	bd = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bd
	aw = Fn8894(m, b+104, b+88, s)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(k)))
	n = aw
	v = ay
	goto p
s:
	if 18444492273895866367 < uint64(g) {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = g
h:
	be = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bf
	i = *(*int64)(unsafe.Add(a, uint32(y)))
	if 18444492273895866367 < uint64(i) {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = i
i:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bh
	aC = 2
	O = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1)+uint32(_consts[30]))))
	z = O * 12
	o = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[31])))
	aD = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[32])))
	if uint32(aD) <= uint32(o) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[31]))) = o + P
	aE = *(*int32)(unsafe.Add(a, _consts[33]))
	aF = 72
	*(*uint8)(unsafe.Add(a, uint32(aE+int32(uint32(o)>>4)))) = uint8(aF)
	f = o
w:
	Q = 0
	aH = *(*int32)(unsafe.Add(a, _consts[0]))
	p = aH + f
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(p))) = Q
	bi = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	Fn10109(m, f, 0, b+72)
	a = m.M
	bk = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bl
	Fn10109(m, f, 1, b+56)
	a = m.M
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = q
	A = e + f
	aI = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(aI) < 2 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if uint32(aJ) < 2 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)+4))
	h = *(*int64)(unsafe.Add(a, uint32(e+aK)+8))
	if h == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(h) {
		goto x
	}
	r = 1
	C = base.F64_reinterpret_i64(h)
j:
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = r
	if base.I32_wrap_i64(r) == 0 {
		goto g
	}
	S = 1
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ad
	ae = 7
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ae
	bp = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae
	Fn9166(m, b+400, b+24, 594632, b+8, 5270928, S)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(k)))
	s = w + S
	t = aN
	u = v
	goto n
t:
	if g&4398046511104 != 0 {
		L = b + 400
		*(*int64)(unsafe.Add(a, uint32(L)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(L))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto h
u:
	if i&4398046511104 != 0 {
		N = b + 400
		*(*int64)(unsafe.Add(a, uint32(N)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(N))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto i
v:
	aG = Fn10019(m, P, 72)
	a = m.M
	f = aG
	goto w
b:
	*(*float64)(unsafe.Add(a, uint32(b)+360)) = base.F64_convert_i32_u(f)
	ac = 72
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ac
	bn = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bn
	Fn9424(m, b+400, b+40, 1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+408))
	bv = *(*float64)(unsafe.Add(a, uint32(b)+400))
	r = bo
	C = bv
	goto j
x:
	if h&4398046511104 == 0 {
		goto y
	}
	R = b + 400
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(R))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
	bm = *(*int64)(unsafe.Add(a, uint32(b)+408))
	bu = *(*float64)(unsafe.Add(a, uint32(b)+400))
	B = bm
	ah = bu
z:
	if base.I32_wrap_i64(B) != 0 {
		r = B
		C = ah
		goto j
	}
	goto b
y:
	B = int64(uint64(h)>>43) & 255
	ah = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto z
	goto g
}
func Fn5753(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, g, Z, aa, ab, l, n, ac, t, ad, ae, af, ag, o, u, e int64
	var v, w, ah, x, ai, aj, ak, y, f, z, A, al, am, B, C, D int64
	var E, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int64
	var F int64
	var aC, b, p, aD, aE, G, aF, aG, aH, i, aI, aJ, aK, aL, H, j int32
	var c, I, J, q, K, aM, aN, L, aO, aP, N, r, aQ, aR, aS, O int32
	var aT, k, aU, aV, P, aW, aX, aY, Q, aZ, s, R, h, a0, S, a1 int32
	var T, U, a2, a3, a4, a5 int32
	var a6, V, W, a7, X, Y, a8 float64
	_ = aJ
	d = 0
	aC = m.G0
	b = aC - 304
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	p = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if p != 0 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	if 1 <= aD {
		goto j
	}
	l = -2251799813685248
k:
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
g:
	n = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	ac = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ac
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	V = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if base.I32_wrap_i64(n) == 72 {
		goto l
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ae
	Fn9115(m, b+272, b+160)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ag
	Fn10116(m, b+144)
	a = m.M
l:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	H = aL
	o = n
	j = base.I32_trunc_sat_f64_u(V)
	c = 0
	W = V
m:
	I = H
n:
	switch I + -1 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
	if base.I32_wrap_i64(o) != 72 {
		goto q
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	q = J + j
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	if K <= c {
		goto e
	}
	if uint32(K) <= uint32(c) {
		goto r
	}
	aM = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(c) < uint32(aM) {
		goto s
	}
r:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = u
c:
	w = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = w
	ah = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ah
	if base.I32_wrap_i64(w) != 0 {
		goto t
	}
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(j)
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	ai = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ai
	Fn9424(m, b+240, b+48, c)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
t:
	k = c + 1
f:
	B = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	Fn10157(m, b+208, b+32, 139696, 4708752)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	aV = Fn10129(m, b+16, 102208, 10)
	a = m.M
	if aV == 0 {
		goto u
	}
	s = b + 256
	R = 1
v:
	*(*int64)(unsafe.Add(a, uint32(l1)+176)) = o
	*(*float64)(unsafe.Add(a, uint32(l1)+168)) = W
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = R
	ar = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l1)+184)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l1)+192)) = as
	*(*int32)(unsafe.Add(a, uint32(l1)+204)) = j
	*(*int32)(unsafe.Add(a, uint32(l1)+200)) = k
	at = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = at
	au = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = au
	h = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	if h == 0 {
		goto b
	}
	a0 = 0
	S = *(*int32)(unsafe.Add(a, _consts[34]))
	if S == a0 {
		goto b
	}
	if uint32(h) < uint32(S) {
		goto w
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[35]))
	T = int32(uint32(h) >> 5)
	U = a1 + T&134217472 + T&224
	av = *(*int64)(unsafe.Add(a, uint32(U)))
	aw = *(*int64)(unsafe.Add(a, uint32(U)+16))
	if av&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(h)>>4)))%64))&(aw^-1) == 0 {
		goto b
	}
w:
	a2 = *(*int32)(unsafe.Add(a, _consts[36]))
	a3 = 1
	*(*uint8)(unsafe.Add(a, uint32(a2+int32(uint32(h)>>9)))) = uint8(a3)
b:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	m.G0 = b + 304
	return
i:
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aa
	if 3 <= uint32(p) {
		goto x
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+204))
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+176))
	a6 = *(*float64)(unsafe.Add(a, uint32(l1)+168))
	H = p
	o = ab
	j = aF
	c = aG
	W = a6
	goto m
j:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	g = *(*int64)(unsafe.Add(a, uint32(l1+aE)+168))
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(b)+216)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+208)) = g
		goto g
	}
	if g&4398046511104 == 0 {
		l = g
		goto k
	}
	G = b + 208
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(G))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
	goto g
x:
	aH = m.G0
	i = aH - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 33554495
	*(*int32)(unsafe.Add(a, uint32(i))) = 33554836
	aI = *(*int32)(unsafe.Add(a, _consts[37]))
	aJ = Fn9991(m, aI, 33554854, i)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	az = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if az != 0 {
		goto y
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+272))
	if base.I32_trunc_sat_f64_u(a8) == 0 {
		goto b
	}
y:
	Fn10117(m)
	a = m.M
	aA = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aB
	Fn9116(m, b+208, b+64)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ay
	Fn10015(m, b+112)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = aq
	Fn10157(m, b+224, b, 594416, 4708824)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	s = b + 224
	R = 2
	goto v
h:
	Q = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = Q
	I = Q
	goto n
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = 0
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if aY != 0 {
		goto z
	}
	goto h
o:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = P
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if aW == P {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	an = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ao
	Fn10015(m, b+128)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ak
	Fn9207(m, b+240, b+96)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+272))
	r = N + base.I32_trunc_sat_f64_u(a7)
	aQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(aQ) < 3 {
		goto A
	}
	aR = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if 2 < uint32(aR) {
		goto B
	}
A:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = y
d:
	A = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if 1 < uint64(A+-1) {
		goto C
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+176))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) != 1 {
		k = c
		goto f
	}
	goto e
s:
	aN = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e = *(*int64)(unsafe.Add(a, uint32(J+aN+c<<3)))
	if e == 0 {
		v = 0
		*(*int64)(unsafe.Add(a, uint32(b)+216)) = v
		*(*int64)(unsafe.Add(a, uint32(b)+208)) = v
		goto c
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(b)+216)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
		goto c
	}
	if e&4398046511104 != 0 {
		L = b + 208
		*(*int64)(unsafe.Add(a, uint32(L)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(L))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto c
B:
	aS = *(*int32)(unsafe.Add(a, uint32(r)+4))
	f = *(*int64)(unsafe.Add(a, uint32(N+aS)+16))
	if f == 0 {
		z = 0
		*(*int64)(unsafe.Add(a, uint32(b)+184)) = z
		*(*int64)(unsafe.Add(a, uint32(b)+176)) = z
		goto d
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
		goto d
	}
	if f&4398046511104 != 0 {
		O = b + 176
		*(*int64)(unsafe.Add(a, uint32(O)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(O))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto d
C:
	if A == 0 {
		k = c
		goto f
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = am
	aT = Fn10003(m, b+80)
	a = m.M
	if aT != 0 {
		goto e
	}
	k = c
	goto f
}
func Fn5929(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var F, a, G, H, I, j, c, J, K, L, N, O, P, Q, R, S int32
	var T, U, d, V, k, W, X, g, e, Y, Z, aa, ab, ac, ad, ae int32
	var h, l, af, ag, ah, ai, aj, ak, al, n, am, an, ao, ap, aq, ar int64
	var as, at, au, av, aw, ax, ay, az, aA, o, aB, p, q, aC, aD, aE int64
	var aF, r, aG, aH, s, t, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int64
	var aS, aT, aU, f, u, v, aV, w, i, x, y, aW, aX, aY, aZ, a0 int64
	var a1, a2, a3, a4 int64
	var a5, z, A, B, a6, C, D, a7, a8, E, a9 float64
	F = m.G0
	a = F - 2656
	m.G0 = a
	if 33030144 <= uint32(a+608) {
		goto c
	}
	G = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(G-(a+608)) < 131073 {
		goto c
	}
	Fn8678(m, a+608)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = 195
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = h
	Fn5921(m, a+576, l1)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, _consts[0]))
	c = j + l1
	l = int64(*(*uint8)(unsafe.Add(b, uint32(c)+576)))
	a5 = *(*float64)(unsafe.Add(b, uint32(c)+568))
	*(*float64)(unsafe.Add(b, uint32(a)+544)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = 37
	z = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(b, uint32(a)+560)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = l
	af = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = af
	Fn10157(m, a+528, a+384, 569688, 4489944)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = al
	Fn9870(m, a+496, a+368, a+352, a+336)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(b, uint32(a)+504))
	if 1 < uint64(n+-1) {
		goto i
	}
	A = *(*float64)(unsafe.Add(b, uint32(a)+496))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) == 1 {
		goto d
	}
e:
	Fn5922(m, a+512, l1)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = a2
	Fn5925(m, a+480, l1, a+16)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a))) = a4
	Fn10015(m, a)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	Fn5922(m, a+560, l1)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(b, uint32(a)+568))
	if ao&4294967167 != 67 {
		goto j
	}
	ap = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = as
	Fn10122(m, a+544, a+272, a+256)
	b = m.M
k:
	ax = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = ay
	Fn5921(m, a+464, l1)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = aA
	o = int64(*(*uint8)(unsafe.Add(b, uint32(c)+576)))
	a6 = *(*float64)(unsafe.Add(b, uint32(c)+568))
	*(*float64)(unsafe.Add(b, uint32(a)+544)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+560)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = o
	aB = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aB
	Fn10157(m, a+464, a+240, 569688, 4490016)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = p
	aC = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aF
	Fn9870(m, a+448, a+224, a+208, a+192)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+456))
	if 1 < uint64(r+-1) {
		goto l
	}
	C = *(*float64)(unsafe.Add(b, uint32(a)+448))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto f
	}
g:
	Fn5922(m, a+512, l1)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aY
	Fn5925(m, a+432, l1, a+48)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = a0
	Fn10015(m, a+32)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if n == 0 {
		goto e
	}
	am = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = an
	L = Fn10003(m, a+320)
	b = m.M
	if L == 0 {
		goto e
	}
	goto d
j:
	at = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = aw
	Fn9559(m, a+544, a+304, a+288)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto k
f:
	Fn5922(m, a+560, l1)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+568))
	t = *(*int64)(unsafe.Add(b, uint32(a)+600))
	if t&4294967167 != 67 {
		goto m
	}
	if s&4294967167 != 67 {
		goto b
	}
	aI = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aL
	Fn10122(m, a+464, a+128, a+112)
	b = m.M
	aM = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = aN
h:
	aU = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = aU
	f = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = f
	E = *(*float64)(unsafe.Add(b, uint32(a)+592))
	if f&-129 != 67 {
		goto n
	}
	d = -32
o:
	V = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[39])))
	if V != base.I32_trunc_sat_f64_u(E) {
		goto p
	}
	*(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[40]))) = 0
p:
	k = d + 4
	if k != 0 {
		d = k
		goto o
	}
n:
	*(*float64)(unsafe.Add(b, uint32(a)+560)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = f
	u = 4625196817309499392
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = u
	v = 1
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = v
	aV = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aV
	a9 = Fn9549(m, a+96, a+80)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(b, _consts[6])))
	g = Fn10049(m, X, 72)
	b = m.M
	e = j + g
	*(*int64)(unsafe.Add(b, uint32(e)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = g + 16
	*(*int32)(unsafe.Add(b, uint32(e))) = 1
	w = base.I64_reinterpret_f64(a9)
	if 18444492273895866367 < uint64(w) {
		goto q
	}
	i = w
r:
	if i == 0 {
		goto s
	}
	x = i
t:
	*(*int64)(unsafe.Add(b, uint32(e)+16)) = x
	*(*float64)(unsafe.Add(b, uint32(a)+400)) = base.F64_convert_i32_u(g)
	y = 72
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = y
	aW = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aW
	Fn9100(m, l0, a+64)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.G0 = a + 2656
	return
l:
	if r == 0 {
		goto g
	}
	aG = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aH
	S = Fn10003(m, a+176)
	b = m.M
	if S == 0 {
		goto g
	}
	goto f
b:
	aO = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aR
	Fn9559(m, a+464, a+160, a+144)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = aT
	goto h
m:
	if t != 1 {
		goto b
	}
	if s != 1 {
		goto b
	}
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = 1
	a7 = *(*float64)(unsafe.Add(b, uint32(a)+592))
	a8 = *(*float64)(unsafe.Add(b, uint32(a)+560))
	*(*float64)(unsafe.Add(b, uint32(a)+544)) = base.F64_add(a7, a8)
	goto h
q:
	i = 9221120237041090560
	goto r
s:
	x = -2243003720663040
	goto t
}
func Fn6172(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var N, b, O, P, Q, R, S, h, l, j, c, n, T, U, o, V int32
	var k, W, X, Y, p, Z, aa, ab, e, ac, ad, ae, af, ag, ah int32
	var d, q, r, s, t, u, ai, aj, ak, al, f, am, an, ao, ap, g int64
	var v, w, aq, ar, as, at, au, x, y, av, z, aw, A, B, i, ax int64
	var ay, az, aA, C, aB, aC, aD, aE, D, aF, aG, E, F, aH, aI, aJ int64
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS int64
	var aT, aU, G, H, aV, I, J, K, L float64
	N = m.G0
	b = N - 2624
	m.G0 = b
	if 33030144 <= uint32(b+576) {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, _consts[1]))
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
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	q = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = q
	r = 6
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	s = 7
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	Fn8869(m, l0, b+336, b+320, b+304)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = t
	aT = *(*float64)(unsafe.Add(a, uint32(l1)))
	u = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if u == 72 {
		goto l
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aj
	Fn9115(m, b+560, b+288)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = al
	Fn10116(m, b+272)
	a = m.M
l:
	S = 0
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	l = base.I32_trunc_sat_f64_u(aT)
	j = h + l
	c = S
b:
	if u != 72 {
		goto m
	}
	n = *(*int32)(unsafe.Add(a, uint32(j)))
	if n <= c {
		goto c
	}
	if uint32(n) <= uint32(c) {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(T) <= uint32(c) {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)+4))
	f = *(*int64)(unsafe.Add(a, uint32(h+U+c<<3)))
	if f == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(f) {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = f
e:
	y = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = y
	av = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = av
	if base.I32_wrap_i64(y) != 0 {
		goto o
	}
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(l)
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = z
	aw = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aw
	Fn9424(m, b+528, b+208, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
o:
	e = c + 1
f:
	A = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = B
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = i
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = A
	Fn9870(m, b+400, b+192, b+176, b+160)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if 1 < uint64(C+-1) {
		goto p
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+400))
	J = float64(0)
	if base.F64_gt(I, J)|base.F64_lt(I, J) != 1 {
		c = e
		goto b
	}
q:
	aD = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aE
	Fn8778(m, b+368, b+128)
	a = m.M
	D = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if 1 < uint64(D+-1) {
		goto r
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+368))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) == 1 {
		goto g
	}
k:
	aP = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b))) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aS
	Fn8871(m, b+448, b+16, b)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		c = e
		goto b
	}
a:
	return
d:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = x
	goto e
c:
	as = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if as != 0 {
		goto s
	}
	aV = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if base.I32_trunc_sat_f64_u(aV) == 0 {
		goto t
	}
s:
	Fn10117(m)
	a = m.M
	at = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = au
	Fn9116(m, b+448, b+224)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
t:
	m.G0 = b + 2624
	return
m:
	am = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = an
	Fn9207(m, b+448, b+256)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ap
	aU = *(*float64)(unsafe.Add(a, uint32(b)+560))
	k = h + base.I32_trunc_sat_f64_u(aU)
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(W) < 3 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(X) <= 2 {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k)+4))
	g = *(*int64)(unsafe.Add(a, uint32(h+Y)+16))
	if g == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(g) {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = g
i:
	w = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(w+-1) {
		goto v
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+416))
	H = float64(0)
	if base.F64_gt(G, H)|base.F64_lt(G, H) != 1 {
		e = c
		goto f
	}
	goto c
n:
	if f&4398046511104 != 0 {
		o = b + 448
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto e
h:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = v
	goto i
u:
	if g&4398046511104 != 0 {
		p = b + 416
		*(*int64)(unsafe.Add(a, uint32(p)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(p))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto i
v:
	if w == 0 {
		e = c
		goto f
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ar
	Z = Fn10003(m, b+240)
	a = m.M
	if Z == 0 {
		e = c
		goto f
	}
	goto c
p:
	if C == 0 {
		c = e
		goto b
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aC
	ad = Fn10003(m, b+144)
	a = m.M
	if ad == 0 {
		c = e
		goto b
	}
	goto q
g:
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = E
	F = 4676515423024316416
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = F
	aH = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	Fn9303(m, b+512, b+96, b+80, -130334799)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	aM = *(*int64)(unsafe.Add(a, uint32(l0)))
	aN = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aL
	Fn9870(m, b+448, b+64, b+48, b+32)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	c = e
	goto b
r:
	if D == 0 {
		goto k
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aG
	ae = Fn10003(m, b+112)
	a = m.M
	if ae == 0 {
		goto k
	}
	goto g
	goto g
}
func Fn6726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var I, b, J, K, L, k, e, g, l, N, O, n, P, Q, R, h int32
	var S, i, j, f, T, U, o, V, W, p, d, X, Y, q, Z, aa int32
	var ab, ac int32
	var c, r, s, t, ad, ae, af, ag, ah, ai, u, aj, ak, al, am, an int64
	var v, ao, w, x, ap, aq, ar, as, y, at, au, av, aw, ax, ay, az int64
	var z, A, B, aA, C, D, aB, aC, aD, aE, aF, E, F, aG, aH, aI int64
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int64
	var aX, aY, aZ, a0, G, H, a1, a2, a3 float64
	I = m.G0
	b = I - 2672
	m.G0 = b
	if 33030144 <= uint32(b+624) {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(J-(b+624)) < 131073 {
		goto b
	}
	Fn8678(m, b+624)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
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
	r = 6
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = r
	s = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = s
	t = 7
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	ad = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ae
	Fn9121(m, b+608, b+336, b+320, b+304)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	aX = *(*float64)(unsafe.Add(a, uint32(b)+608))
	af = *(*int64)(unsafe.Add(a, uint32(b)+616))
	ag = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ah
	k = 2
	Fn9120(m, b+592, k)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	aY = *(*float64)(unsafe.Add(a, uint32(b)+592))
	g = e + base.I32_trunc_sat_f64_u(aY)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(af)
	ai = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(ai)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = aX
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+608))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = aZ
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(k)
	l = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[41])))
	if l != 0 {
		goto d
	}
	N = Fn10115(m, 843944)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(N)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = u
	aj = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = al
	Fn9394(m, b+448, b+288, 2540400, b+272)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
e:
	am = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0))) = an
	n = e + l1
	a0 = *(*float64)(unsafe.Add(a, uint32(n)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = a0
	v = int64(*(*uint8)(unsafe.Add(a, uint32(n)+1120)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = v
	ao = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ao
	Fn10157(m, b+448, b+256, 487464, 5863416)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = w
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = as
	Fn9886(m, b+432, b+240, b+224)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if 1 < uint64(y+-1) {
		goto f
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+432))
	H = float64(0)
	h = base.F64_gt(G, H) | base.F64_lt(G, H) ^ 1
c:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(h)
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if av&4294967167 != 67 {
		goto g
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ax
h:
	z = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = A
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = 4695496910729904128
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = 4695497391766241280
	i = 3
	Fn10143(m, b+448, i, b+384)
	a = m.M
	aA = *(*int64)(unsafe.Add(a, uint32(b)+456))
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+448))
	j = Fn10106(m, 0, 2)
	a = m.M
	Fn9120(m, b+528, i)
	a = m.M
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+528))
	f = e + base.I32_trunc_sat_f64_u(a2)
	T = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(T)
	U = 1799
	*(*uint16)(unsafe.Add(a, uint32(f)+17)) = uint16(U)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4688354277037441024
	C = 0
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = C
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(i)
	o = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[42])))
	if o != 0 {
		goto i
	}
	V = Fn10115(m, 844056)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(V)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	aB = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aD
	Fn9394(m, b+448, b+176, 2540472, b+160)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
j:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aF
	Fn10112(m, j, 0, b+144)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+j))) = 1
	p = 4
	Fn9120(m, b+512, p)
	a = m.M
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+512))
	d = e + base.I32_trunc_sat_f64_u(a3)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aA)
	X = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(X)
	Y = 1864
	*(*uint16)(unsafe.Add(a, uint32(d)+18)) = uint16(Y)
	E = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = E
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = a1
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = base.F64_convert_i32_u(j)
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = E
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[43])))
	if q != 0 {
		goto k
	}
	Z = Fn10115(m, 844096)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(Z)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = F
	aG = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aI
	Fn9394(m, b+448, b+128, 2540544, b+112)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
l:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aQ
	Fn9876(m, b+448, b+96, b+80, b+64, b+48)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	Fn9901(m, b+448, b+32, b+16, b)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		m.G0 = b + 2672
		return
	}
a:
	return
d:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(l)
	goto e
f:
	if base.B2i32(y == 0) != 0 {
		h = 1
		goto c
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = au
	R = Fn10003(m, b+208)
	a = m.M
	h = base.B2i32(R == 0)
	goto c
g:
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = az
	Fn9072(m, b+448, b+192)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(o)
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(q)
	goto l
}
func Fn6727(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var D, b, E, F, G, H, I, k, l, J, K, L, e, n, o, p int32
	var q, f, N, g, O, r, P, Q, R, S, T, s, d, U, V, t int32
	var W, X int32
	var c, u, Y, Z, aa, ab, ac, ad, j, ae, af, ag, v, w, x, ah int64
	var ai, aj, ak, al, am, an, ao, ap, h, aq, ar, as, at, au, av, y int64
	var aw, ax, ay, i, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int64
	var aL, aM, aN, aO, z, A, aP, aQ, aR, aS, B, aT, aU, aV int64
	var aW, aX, aY, aZ, C, a0, a1, a2, a3, a4, a5 float64
	D = m.G0
	b = D - 2656
	m.G0 = b
	if 33030144 <= uint32(b+608) {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(E-(b+608)) < 131073 {
		goto b
	}
	Fn8678(m, b+608)
	a = m.M
	F = m.ExcPending
	if F != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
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
	u = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if base.I32_wrap_i64(u) == 0 {
		goto c
	}
	if u != 7 {
		goto e
	}
	aW = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(aW) == 0 {
		goto c
	}
e:
	Y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = Z
f:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ad
	Fn10157(m, b+432, b+336, 624512, 5867232)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = j
	ae = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ae
	if j == 0 {
		goto d
	}
	if j != 7 {
		goto g
	}
	aX = *(*float64)(unsafe.Add(a, uint32(b)+576))
	if base.I32_trunc_sat_f64_u(aX) == 0 {
		goto d
	}
g:
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ag
	Fn10157(m, b+544, b+320, 624512, 5867304)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	l = k + l1
	aY = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[44])))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = aY
	v = 4695508249443565568
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = v
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = w
	x = int64(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[45]))))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = x
	ah = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = x
	aj = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aj
	Fn6725(m, b+560, l1, b+304, b+288, b+272)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+568)))
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+560))
	e = k
	n = K
	C = aZ
h:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = an
	o = 0
	p = 2
	q = Fn10106(m, o, p)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 37
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(l1)
	*(*int32)(unsafe.Add(a, uint32(e+q))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(q)
	f = e + l1
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(f)+1600)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ao
	a0 = *(*float64)(unsafe.Add(a, uint32(f)+1592))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = a0
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(f)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ap
	a1 = *(*float64)(unsafe.Add(a, uint32(f)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = a1
	Fn9120(m, b+496, p)
	a = m.M
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	aq = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = av
	Fn9876(m, b+480, b+256, b+240, b+224, b+208)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn9120(m, b+464, 2)
	a = m.M
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+464))
	g = e + base.I32_trunc_sat_f64_u(a2)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(n)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = C
	O = 1
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(O)
	r = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[46])))
	if r != 0 {
		goto i
	}
	P = Fn10115(m, 852040)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(P)
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = y
	aw = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ay
	Fn9394(m, b+432, b+192, 2551200, b+176)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
j:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = i
	az = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	aB = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aE
	Fn9876(m, b+448, b+160, b+144, b+128, b+112)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aM
	Fn6726(m, b+432, l1, b+96, b+80, b+64, b+48)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aO
	Fn10157(m, b+432, b+32, 127960, 5867376)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = z
	aP = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aQ
	s = 4
	Fn9120(m, l0, s)
	a = m.M
	a3 = *(*float64)(unsafe.Add(a, uint32(l0)))
	d = e + base.I32_trunc_sat_f64_u(a3)
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = a4
	U = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(U)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4683902491895529472
	aR = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(aR)
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+544))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = a5
	aS = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(aS)
	V = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(V)
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(s)
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[47])))
	if t != 0 {
		goto k
	}
	W = Fn10115(m, 852064)
	a = m.M
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(W)
	aT = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn9394(m, b+432, b+16, 2551272, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
l:
	m.G0 = b + 2656
	return
a:
	return
c:
	Fn6723(m, b+576, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto f
d:
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	e = L
	n = 7
	C = float64(0)
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(r)
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(t)
	goto l
}
func Fn6828(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Y, b, Z, aa, ab, ac, ad, r, e, f, ae, g, l, af, s, t int32
	var u, ag, v, ah, d, w, h, ai, i, n, aj, x, y, z, ak, al int32
	var am, an, ao, ap, aq, A, j, ar, k, o, as, B, C, D, at, au int32
	var av int32
	var c, E, F, aw, ax, G, ay, az, aA, aB, aC, aD, aE, aF, aG, p int64
	var H, I, J, K, aH, aI, aJ, aK, aL, aM, aN, L, N, aO, aP, q int64
	var aQ, O, P, aR, aS, aT, aU, Q, aV, aW, aX, aY, aZ, a0, a1, a2 int64
	var a3, a4, R, S, a5, a6, T int64
	var U, V, a7, a8, a9, ba, W, bb, X, bc, bd float64
	Y = m.G0
	b = Y - 2544
	m.G0 = b
	if 33030144 <= uint32(b+496) {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Z-(b+496)) < 131073 {
		goto b
	}
	Fn8678(m, b+496)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
b:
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
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = E
	F = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = F
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = F
	Fn9906(m, b+400, b+304, b+288)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if 1 < uint64(G+-1) {
		goto i
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+400))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) == 1 {
		goto c
	}
d:
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aB
	r = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	a7 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aC == 7 {
		goto j
	}
	f = r
k:
	if f == 0 {
		g = r
		goto l
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(e+f)+6)))
	g = ae
l:
	if g == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(e+g<<2&28)+uint32(_consts[48])))
	if int32(uint32(l)>>16) != g {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(e+f)+12))
	s = e + af
	t = l & 65535
	u = t << 3
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	p = aD
	v = s + u + l&65528 + 8
m:
	a8 = *(*float64)(unsafe.Add(a, uint32(v)))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = p
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = H
	I = 7
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = I
	J = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = J
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	aH = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aI
	Fn9876(m, b+368, b+240, b+224, b+208, b+192)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	d = e
n:
	w = 0
	a9 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aK == 7 {
		goto o
	}
	h = w
p:
	if h == 0 {
		i = w
		goto q
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(d+h)+6)))
	i = ai
q:
	if i == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(d+i<<2&28)+uint32(_consts[49])))
	if int32(uint32(n)>>16) != i {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d+h)+12))
	x = d + aj
	y = n & 65535
	z = y << 3
	aL = int64(*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aL
	ba = *(*float64)(unsafe.Add(a, uint32(x+z+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = ba
r:
	L = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = L
	Fn10157(m, b+464, b+160, 125312, 3061896)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aP
	Fn9067(m, b+368, b+144)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = q
	W = *(*float64)(unsafe.Add(a, uint32(b)+368))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = W
	aQ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+488)))
	if base.I32_wrap_i64(q) != 4 {
		goto s
	}
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = O
	P = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = O
	Fn9085(m, b+432, b+112)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aU
	Fn9070(m, b+416, 1, b+96, b+80)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
t:
	if aQ == 0 {
		goto u
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a0
	Fn9166(m, b+368, b+64, 125312, b+48, 3061968, 1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	A = 0
	bc = *(*float64)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a1 == 7 {
		goto v
	}
	j = A
w:
	if j == 0 {
		k = A
		goto x
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(d+j)+6)))
	k = ar
x:
	if k == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(d+k<<2&28)+uint32(_consts[50])))
	if int32(uint32(o)>>16) != k {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(d+j)+12))
	B = d + as
	C = o & 65535
	D = C << 3
	a2 = int64(*(*uint8)(unsafe.Add(a, uint32(B+C+D&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a2
	bd = *(*float64)(unsafe.Add(a, uint32(B+D+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = bd
h:
	R = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a6
	Fn9881(m, b+368, b+16, b)
	a = m.M
	au = m.ExcPending
	if au == 0 {
		T = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
		*(*int64)(unsafe.Add(a, uint32(l0))) = T
		m.G0 = b + 2544
		return
	}
a:
	return
c:
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	d = ad
	goto n
i:
	if G == 0 {
		goto d
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = az
	ac = Fn10003(m, b+272)
	a = m.M
	if ac == 0 {
		goto d
	}
	goto c
j:
	f = base.I32_trunc_sat_f64_u(a7)
	goto k
e:
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aF
	Fn9162(m, b+368, b+256, 227976, 3061752)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+376))
	p = aG
	v = b + 368
	goto m
o:
	h = base.I32_trunc_sat_f64_u(a9)
	goto p
f:
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aN
	Fn9162(m, b+368, b+176, 245536, 3061824)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto r
s:
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = 4607182418800017408
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Q
	if q == Q {
		X = W
		goto y
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aW
	Fn9067(m, b+368, b+128)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bb = *(*float64)(unsafe.Add(a, uint32(b)+368))
	X = bb
y:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_add(X, float64(-1))
	goto t
u:
	Fn10017(m, 42, 96824)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	j = base.I32_trunc_sat_f64_u(bc)
	goto w
g:
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a4
	Fn9162(m, b+368, b+32, 265808, 3062040)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn6867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var V, b, W, X, Y, Z, aa, c, u, ab, ac, ad, ae, i, e, j int32
	var v, af, f, k, w, ag, g, l, x, ah, h, n, y, ai, aj, z int32
	var A, q, o, ak, al, am, an, d, B, ao, p, r, ap int32
	var C, D, aq, ar, E, F, as, at, G, H, au, av, I, aw, ax, ay int64
	var az, aA, aB, aC, aD, aE, J, K, aF, aG, aH, aI, aJ, aK, L, aL int64
	var aM, aN, aO, aP, N, aQ, aR, aS, aT, aU, O, aV, aW, aX, aY, aZ int64
	var a0, a1, P, a2, a3, a4, Q, s, R, S, t, T, a5, a6, a7, a8 int64
	var a9, ba int64
	var bb, bc, bd, U float64
	V = m.G0
	b = V - 2784
	m.G0 = b
	if 33030144 <= uint32(b+736) {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(W-(b+736)) < 131073 {
		goto b
	}
	Fn8678(m, b+736)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = C
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = D
	aq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = D
	Fn9878(m, b+720, b+432, b+416)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = E
	F = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = F
	as = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = E
	Fn9878(m, b+704, b+400, b+384)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	G = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = G
	H = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = H
	au = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = G
	Fn9878(m, b+688, b+368, b+352)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 37
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	u = c + l1
	bb = *(*float64)(unsafe.Add(a, uint32(u)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = bb
	I = int64(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = I
	aw = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aw
	Fn10157(m, b+624, b+336, 581512, 4493616)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ay
	Fn10157(m, b+608, b+320, 581568, 4493688)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aE
	Fn9870(m, b+592, b+304, b+288, b+272)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = J
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = J
	aF = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aG
	Fn9878(m, b+672, b+256, b+240)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	e = Fn10049(m, i, 72)
	a = m.M
	j = c + e
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = e + 16
	v = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = v
	aH = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aI
	Fn10109(m, e, v, b+224)
	a = m.M
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aK
	Fn10109(m, e, 1, b+208)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(e)
	L = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = L
	aL = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aL
	Fn8762(m, b+656, b+192)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	f = Fn10049(m, i, 72)
	a = m.M
	k = c + f
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = f + 16
	w = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	aM = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aN
	Fn10109(m, f, w, b+176)
	a = m.M
	aO = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aP
	Fn10109(m, f, 1, b+160)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(f)
	N = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = N
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aQ
	Fn8762(m, b+496, b+144)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	bc = *(*float64)(unsafe.Add(a, uint32(b)+496))
	g = Fn10049(m, i, 72)
	a = m.M
	l = c + g
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = g + 16
	x = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = x
	aR = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aS
	Fn10109(m, g, x, b+128)
	a = m.M
	aT = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aU
	Fn10109(m, g, 1, b+112)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(g)
	O = 72
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = O
	aV = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aV
	Fn8761(m, b+496, b+96)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aX
	h = Fn10049(m, i, 72)
	a = m.M
	n = c + h
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = h + 16
	y = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = y
	aY = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aZ
	Fn10109(m, h, y, b+80)
	a = m.M
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a1
	Fn10109(m, h, 1, b+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(h)
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a2
	Fn8761(m, b+496, b+48)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	bd = *(*float64)(unsafe.Add(a, uint32(b)+496))
	U = base.F64_add(base.F64_mul(bd, float64(-0.00392156862745098)), float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = U
	aj = 3
	z = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[30]))))
	q = z * 12
	o = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[31])))
	ak = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[32])))
	if uint32(ak) <= uint32(o) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[31]))) = o + A
	al = *(*int32)(unsafe.Add(a, _consts[33]))
	am = 72
	*(*uint8)(unsafe.Add(a, uint32(al+int32(uint32(o)>>4)))) = uint8(am)
	d = o
d:
	B = 0
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	p = ao + d
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(p))) = B
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a4
	Fn10109(m, d, 0, b+32)
	a = m.M
	r = c + d
	Q = base.I64_reinterpret_f64(base.F64_mul(base.F64_mul(bc, float64(0.00392156862745098)), float64(100)))
	if 18444492273895866367 < uint64(Q) {
		goto e
	}
	s = Q
f:
	if s == 0 {
		goto g
	}
	R = s
h:
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = R
	S = base.I64_reinterpret_f64(base.F64_mul(U, float64(100)))
	if 18444492273895866367 < uint64(S) {
		goto i
	}
	t = S
j:
	if t == 0 {
		goto k
	}
	T = t
l:
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = T
	*(*int32)(unsafe.Add(a, uint32(r))) = 3
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(d)
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 72
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ap == 0 {
		goto m
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a8
	Fn10004(m, l0, b+16, b)
	a = m.M
n:
	m.G0 = b + 2784
	return
a:
	return
c:
	an = Fn10019(m, A, 72)
	a = m.M
	d = an
	goto d
e:
	s = 9221120237041090560
	goto f
g:
	R = -2243003720663040
	goto h
i:
	t = 9221120237041090560
	goto j
k:
	T = -2243003720663040
	goto l
m:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ba
	goto n
}
func Fn6922(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, b, F, G, f, c, H, I, J, K, k, L, l, g, N, n int32
	var O, P, Q, o, R, S, p, d, T, U, q, V, W, X, Y, Z int32
	var aa, ab, ac, r, e, ad, s, ae, af int32
	var h, ag, t, u, v, ah, ai, aj, ak, al, am, an, ao, i, ap, aq int64
	var ar, as, at, au, av, w, aw, ax, ay, az, aA, j, aB, aC, aD, aE int64
	var aF, aG, aH, x, aI, aJ, aK, aL, aM, aN, aO, y, aP, z, A, aQ int64
	var aR, aS, aT, B, aU, aV, aW int64
	var aX, aY, aZ, C, a0, a1, a2, D, a3, a4, a5, a6, a7, a8, a9, ba float64
	var bb float64
	E = m.G0
	b = E - 2688
	m.G0 = b
	if 33030144 <= uint32(b+640) {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(F-(b+640)) < 131073 {
		goto b
	}
	Fn8678(m, b+640)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = h
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	c = f + l1
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	aX = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ag
	t = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	aY = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = t
	u = 4683747185878106112
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = u
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = u
	ah = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ah
	Fn9900(m, b+560, b+336, b+320)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = al
	Fn3523(m, b+624, I, b+304, b+288)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	am = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	aZ = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 37
	C = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = C
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	k = f + K
	an = int64(*(*uint8)(unsafe.Add(a, uint32(k)+1616)))
	a0 = *(*float64)(unsafe.Add(a, uint32(k)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = an
	Fn9120(m, b+544, 2)
	a = m.M
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ao
	a1 = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(l0))) = a1
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = i
	ap = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = au
	Fn9876(m, b+528, b+272, b+256, b+240, b+224)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+528))
	av = *(*int64)(unsafe.Add(a, uint32(b)+536))
	l = 2
	Fn9120(m, b+528, l)
	a = m.M
	D = *(*float64)(unsafe.Add(a, uint32(b)+528))
	g = f + base.I32_trunc_sat_f64_u(D)
	N = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(av)
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = a2
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4693357261102252032
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(l)
	n = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[52])))
	if n != 0 {
		goto c
	}
	O = Fn10115(m, 612592)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(O)
	w = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = w
	aw = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ay
	Fn9394(m, b+416, b+208, 2368896, b+192)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
d:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	o = f + Q
	az = int64(*(*uint8)(unsafe.Add(a, uint32(o)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = az
	a3 = *(*float64)(unsafe.Add(a, uint32(o)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = a3
	aA = *(*int64)(unsafe.Add(a, uint32(b)+536))
	Fn9120(m, b+496, 2)
	a = m.M
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	aB = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aG
	Fn9876(m, b+416, b+176, b+160, b+144, b+128)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+416))
	aH = *(*int64)(unsafe.Add(a, uint32(b)+424))
	a5 = *(*float64)(unsafe.Add(a, uint32(c)+56))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	p = 5
	Fn9120(m, b+480, p)
	a = m.M
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	d = f + base.I32_trunc_sat_f64_u(a6)
	T = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(T)
	U = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(U)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(aA)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(aH)
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = D
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4693360284759228416
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = a4
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 0
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = a5
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[53])))
	if q != 0 {
		goto e
	}
	V = Fn10115(m, 612624)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(V)
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	aI = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aK
	Fn9394(m, b+416, b+112, 2368968, b+96)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
f:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	aL = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aO
	Fn6915(m, b+416, X, b+80, b+64)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = a7
	y = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	aP = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aP
	Fn10157(m, b+592, b+48, 111736, 4607520)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = z
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = A
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+600))
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+592))
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	Fn3499(m, b+416, aa, b+32)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aS
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 37
	a9 = *(*float64)(unsafe.Add(a, uint32(c)+56))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	r = 5
	Fn9120(m, l0, r)
	a = m.M
	ba = *(*float64)(unsafe.Add(a, uint32(l0)))
	e = f + base.I32_trunc_sat_f64_u(ba)
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 4693384474015039488
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4686656218767294464
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = a8
	ad = 50115
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(ad)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(aQ)
	bb = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = bb
	aT = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(aT)
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(ac)
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = a9
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(r)
	s = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[54])))
	if s != 0 {
		goto g
	}
	ae = Fn10115(m, 612680)
	a = m.M
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(ae)
	aU = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn9394(m, b+416, b+16, 2369040, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
h:
	m.G0 = b + 2688
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(n)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(q)
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(s)
	goto h
}
func Fn7000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, b, F, G, p, c, e, H, f, n, I, q, r, s, J, t int32
	var K, L, N, O, g, P, u, Q, R, S, h, T, v, U, V, W int32
	var i, j, w, X, Y, k, Z, x, aa, ab, ac, ad, y, ae int32
	var d, af, ag, ah, ai, aj, ak, al, o, am, an, ao, ap, aq, ar, as int64
	var at, au, av, z, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int64
	var A, aI, aJ, aK, aL, aM, B, aN, aO, aP, aQ, aR, aS, aT, C, aU int64
	var aV, aW, aX, aY, aZ, a0, a1, a2, l, D, a3, a4, a5 int64
	var a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg float64
	E = m.G0
	b = E - 2624
	m.G0 = b
	if 33030144 <= uint32(b+576) {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(F-(b+576)) < 131073 {
		goto b
	}
	Fn8678(m, b+576)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ag
	p = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	a6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ah == 7 {
		goto e
	}
	e = p
f:
	if e == 0 {
		f = p
		goto g
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = H
g:
	if f == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[55])))
	if int32(uint32(n)>>16) != f {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	q = c + I
	r = n & 65535
	s = r << 3
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	t = q + s + n&65528 + 8
	o = ai
h:
	a7 = *(*float64)(unsafe.Add(a, uint32(t)))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = o
	am = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aq
	Fn9870(m, b+560, b+352, b+336, b+320)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if L != 72 {
		goto i
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	N = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(a8))+12))
	if N == 0 {
		goto j
	}
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = au
	Fn10157(m, b+512, b+208, 111680, 3713208)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+560))
	av = *(*int64)(unsafe.Add(a, uint32(b)+568))
	Fn9120(m, b+496, 2)
	a = m.M
	ba = *(*float64)(unsafe.Add(a, uint32(b)+496))
	g = c + base.I32_trunc_sat_f64_u(ba)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(av)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = a9
	P = 1
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(P)
	u = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[56])))
	if u != 0 {
		goto k
	}
	Q = Fn10115(m, 433768)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(Q)
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = z
	aw = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ay
	Fn9394(m, b+464, b+192, 2254704, b+176)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
l:
	az = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	aD = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aB
	Fn9870(m, b+464, b+160, b+144, b+128)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
d:
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 37
	ad = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	y = c + ad
	bg = *(*float64)(unsafe.Add(a, uint32(y)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = bg
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = l
	D = int64(*(*uint8)(unsafe.Add(a, uint32(y)+320)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b))) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a5
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		m.G0 = b + 2624
		return
	}
a:
	return
e:
	e = base.I32_trunc_sat_f64_u(a6)
	goto f
c:
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ak
	Fn9162(m, b+464, b+368, 433736, 3713136)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+472))
	t = b + 464
	o = al
	goto h
i:
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aR
	Fn10157(m, b+464, b+304, 111680, 6213840)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aS
	bd = *(*float64)(unsafe.Add(a, uint32(b)+464))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = bd
	be = *(*float64)(unsafe.Add(a, uint32(b)+560))
	aT = *(*int64)(unsafe.Add(a, uint32(b)+568))
	Fn9120(m, b+480, 2)
	a = m.M
	bf = *(*float64)(unsafe.Add(a, uint32(b)+480))
	k = c + base.I32_trunc_sat_f64_u(bf)
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(aT)
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = be
	Z = 1
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(Z)
	x = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[57])))
	if x != 0 {
		goto m
	}
	aa = Fn10115(m, 904624)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(aa)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = C
	aU = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aW
	Fn9394(m, b+464, b+288, 3713280, b+272)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
n:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aZ
	Fn9870(m, b+544, b+256, b+240, b+224)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto d
j:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aG
	Fn9120(m, b+512, 2)
	a = m.M
	bb = *(*float64)(unsafe.Add(a, uint32(b)+512))
	h = c + base.I32_trunc_sat_f64_u(bb)
	aH = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(aH)
	bc = *(*float64)(unsafe.Add(a, uint32(b)+528))
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = bc
	T = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(T)
	v = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[58])))
	if v != 0 {
		goto o
	}
	U = Fn10115(m, 433792)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(U)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	aI = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aK
	Fn9394(m, b+464, b+112, 2254776, b+96)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
p:
	W = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	i = Fn10049(m, W, 72)
	a = m.M
	j = c + i
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = i + 16
	w = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	aL = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aM
	Fn10109(m, i, w, b+80)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(i)
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	aP = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aN
	Fn9301(m, b+464, b+64, b+48)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto d
k:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(u)
	goto l
o:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(v)
	goto p
m:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(x)
	goto n
}
func Fn7246(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var A, b, B, C, D, f, n, E, F, G, H, I, J, K, L, d int32
	var e, o, p, N, O, P, Q, R int32
	var c, q, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af int64
	var r, s, g, h, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int64
	var as, at, au, av, aw, ax, ay, az, t, u, i, j, aA, aB, aC, aD int64
	var v, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS int64
	var aT, aU, w, x, k, l, aV, aW, aX, aY, aZ, a0, a1, a2, y int64
	var z float64
	A = m.G0
	b = A - 2736
	m.G0 = b
	if 33030144 <= uint32(b+688) {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(B-(b+688)) < 131073 {
		goto b
	}
	Fn8678(m, b+688)
	a = m.M
	C = m.ExcPending
	if C != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4691518808941133824
e:
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	n = f + l1
	q = int64(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = q
	z = *(*float64)(unsafe.Add(a, uint32(n)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = z
	if q != 72 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(z))+12))
	if E == 0 {
		goto g
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = T
	Fn10157(m, b+640, b+160, 111680, 4666632)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if U&4294967167 != 67 {
		goto h
	}
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = W
i:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ab&4294967167 != 67 {
		goto j
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ad
k:
	r = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = s
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = g
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = h
	ag = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = g
	Fn10143(m, b+576, 5, b+448)
	a = m.M
	ai = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = an
	Fn9870(m, b+528, b+112, b+96, b+80)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
c:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	m.G0 = b + 2736
	return
a:
	return
f:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aI
	Fn10157(m, b+608, b+256, 111680, 6268272)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aJ&4294967167 != 67 {
		goto l
	}
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aL
m:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aQ&4294967167 != 67 {
		goto n
	}
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aS
d:
	w = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = x
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = k
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = l
	aV = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	Fn10143(m, b+544, 5, b+272)
	a = m.M
	aX = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a2
	Fn9870(m, b+592, b+208, b+192, b+176)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto c
g:
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ao&4294967167 != 67 {
		goto o
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aq
p:
	at = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if av&4294967167 != 67 {
		goto q
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ax
r:
	t = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = u
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = i
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = j
	aA = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = i
	Fn10143(m, b+624, 5, b+368)
	a = m.M
	L = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	d = Fn10049(m, L, 72)
	a = m.M
	e = f + d
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	o = 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d + o
	p = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	aC = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aD
	Fn10109(m, d, p, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(d)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	aE = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = aG
	Fn9301(m, b+592, b+o, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto c
h:
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Y
	Fn9072(m, b+592, b+144)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto i
j:
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = af
	Fn9072(m, b+528, b+128)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto k
o:
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	Fn9072(m, b+592, b+64)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto p
q:
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = az
	Fn9072(m, b+592, b+48)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto r
l:
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aN
	Fn9072(m, b+592, b+240)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto m
n:
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aU
	Fn9072(m, b+592, b+224)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn7286(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var C, b, D, E, i, h, F, G, H, I, J, K, L, N, j, k int32
	var l, d, f, O, P, Q, R, S, T, U, V, e, g, n, W, X int32
	var Y, Z, aa int32
	var c, o, p, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an int64
	var ao, ap, aq, ar, as, at, au, av, aw, q, ax, ay, az, aA, aB, aC int64
	var aD, aE, aF, r, aG, aH, aI, s, t, aJ, aK, aL, aM, u, v, aN int64
	var aO, aP, aQ, aR, aS, w, aT, x, y, aU, aV, aW, aX, aY, aZ, z int64
	var A, B float64
	C = m.G0
	b = C - 2624
	m.G0 = b
	if 33030144 <= uint32(b+576) {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(D-(b+576)) < 131073 {
		goto d
	}
	Fn8678(m, b+576)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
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
	A = *(*float64)(unsafe.Add(a, uint32(l2)))
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	B = *(*float64)(unsafe.Add(a, uint32(l3)))
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if p != 1 {
		goto e
	}
	if o != 1 {
		goto b
	}
	if base.F64_ne(A, B) != 0 {
		goto b
	}
c:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	m.G0 = b + 2624
	return
a:
	return
f:
	Fn10017(m, 42, 96824)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn10017(m, 42, 96824)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ak
	Fn10157(m, b+560, b+336, 244576, 5127720)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = am
	I = *(*int32)(unsafe.Add(a, uint32(b)+568))
	Fn10157(m, b+544, b+320, 244576, 5127792)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ao
	Fn10157(m, b+528, b+304, 128016, 5127864)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aq
	Fn10157(m, b+512, b+288, 244576, 5127936)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = as
	Fn10157(m, b+496, b+272, 128016, 5128008)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	l = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	d = Fn10049(m, l, 72)
	a = m.M
	f = k + d
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	at = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = au
	Fn10109(m, d, j, b+256)
	a = m.M
	av = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aw
	Fn10109(m, d, 1, b+240)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(d)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	ax = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ax
	Fn8762(m, b+480, b+224)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = az
	Fn3499(m, b+464, l1, b+208)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if I == 0 {
		goto g
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aD
	Fn9166(m, b+432, b+192, 128016, b+176, 5128080, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aF
	Fn10157(m, b+432, b+160, 244576, 5128152)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = r
	aG = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aI
	Fn10157(m, b+432, b+144, 244576, 5128224)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = s
	Fn10157(m, b+432, b+128, 128040, 5128296)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aM
	Fn10157(m, b+432, b+112, 244576, 5128368)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = u
	Fn10157(m, b+432, b+96, 128040, 5128440)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aO
	e = Fn10049(m, l, 72)
	a = m.M
	g = k + e
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e + 16
	n = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	aP = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aQ
	Fn10109(m, e, n, b+80)
	a = m.M
	aR = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	Fn10109(m, e, 1, b+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(e)
	w = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	aT = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aT
	Fn8761(m, b+432, b+48)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	Fn3499(m, b+432, l1, b+32)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aV
	if base.I32_wrap_i64(r) == 0 {
		goto f
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b))) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aZ
	Fn9166(m, b+432, b+16, 128040, b, 5128512, 1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto c
e:
	i = base.I32_wrap_i64(o)
	h = base.I32_wrap_i64(p)
	if h&-129 != 67 {
		goto h
	}
	if i&-129 == 67 {
		goto i
	}
h:
	if h != i {
		goto b
	}
	if h != 4 {
		goto j
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ae
	F = Fn10146(m, b+400, b+384)
	a = m.M
	if F != 0 {
		goto b
	}
	goto c
i:
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ai
	G = Fn10130(m, b+368, b+352)
	a = m.M
	if G != 0 {
		goto c
	}
	goto b
j:
	if base.I32_trunc_sat_f64_u(A) != base.I32_trunc_sat_f64_u(B) {
		goto b
	}
	goto c
	goto c
}
func Fn7357(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var C, b, D, E, F, G, H, I, h, i, f, g, J, d, j, K int32
	var L, N, O, P, Q, k, R, S, l, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad int32
	var c, n, ae, af, o, p, q, ag, ah, r, ai, aj, ak, al, am, s int64
	var an, ao, ap, aq, ar, as, at, au, t, u, av, aw, ax, ay, az, aA int64
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, e, aM, aN, aO, aP int64
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, v, w, aZ, a0, a1, a2, a3 int64
	var a4, a5, a6, a7, a8 int64
	var a9, x, y, z, ba, bb, A, B, bc, bd, be float64
	_ = Y
	C = m.G0
	b = C - 2688
	m.G0 = b
	if 33030144 <= uint32(b+640) {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(D-(b+640)) < 131073 {
		goto c
	}
	Fn8678(m, b+640)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	n = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	if n != 72 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 1
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	a9 = *(*float64)(unsafe.Add(a, uint32(l4)))
	G = *(*int32)(unsafe.Add(a, uint32(F+base.I32_trunc_sat_f64_u(a9))))
	x = base.F64_convert_i32_u(G)
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = x
	z = x
l:
	if base.F64_eq(z, float64(0)) != 0 {
		goto d
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(l1)
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	i = h + l1
	r = int64(*(*uint8)(unsafe.Add(a, uint32(i)+336)))
	ba = *(*float64)(unsafe.Add(a, uint32(i)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = r
	ai = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ai
	f = b + 480
	g = b + 392
	J = m.G0
	d = J - 48
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if j == 6 {
		goto m
	}
	if j != 33 {
		goto n
	}
	aj = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ak
	Fn8721(m, d+32, d+16)
	a = m.M
	al = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = am
	Fn8779(m, f, d)
	a = m.M
f:
	m.G0 = d + 48
	s = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if 1 < uint64(s+-1) {
		goto o
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+480))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) == 1 {
		goto g
	}
h:
	Fn10017(m, 42, 243456)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	m.G0 = b + 2688
	return
d:
	I = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if I == 0 {
		goto p
	}
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = p
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	Fn10004(m, l0, b+24, b+8)
	a = m.M
	goto b
q:
	if base.I32_wrap_i64(o) != 1 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(y) != 0 {
		goto e
	}
	goto d
k:
	ae = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = af
	Fn9872(m, b+624, b+408)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+624))
	o = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if o != 1 {
		goto q
	}
	z = y
	goto l
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
m:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	bb = *(*float64)(unsafe.Add(a, uint32(g)))
	L = *(*int32)(unsafe.Add(a, uint32(K+base.I32_trunc_sat_f64_u(bb))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[10]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(N)>>4) & 1)
	goto f
n:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto f
g:
	Fn9120(m, b+576, 4)
	a = m.M
	ap = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aq
	Fn10157(m, b+560, b+360, 376, 3747408)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = au
	Fn9306(m, b+512, b+344, b+328)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = -2251799813685248
	t = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = u
	av = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = u
	k = 0
	Fn9895(m, b+608, b+312, b+296, b+280, k, b+472)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = 0
	S = *(*int32)(unsafe.Add(a, _consts[13]))
	bc = *(*float64)(unsafe.Add(a, uint32(l4)))
	l = k
r:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ay
	if n != 72 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 1
	T = *(*int32)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(bc))))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(T)
t:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if aB != 1 {
		goto i
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if aC != 1 {
		goto i
	}
	bd = *(*float64)(unsafe.Add(a, uint32(b)+544))
	be = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.F64_lt(bd, be) != 0 {
		goto j
	}
u:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aY
	Fn10157(m, b+456, b+216, 436000, 3747984)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = v
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a0
	Fn9881(m, b+456, b+200, b+184)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a2
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ac == 0 {
		goto v
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a6
	Fn10004(m, l0, b+168, b+152)
	a = m.M
	goto b
o:
	if s == 0 {
		goto h
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ao
	O = Fn10003(m, b+376)
	a = m.M
	if O == 0 {
		goto h
	}
	goto g
s:
	az = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aA
	Fn9872(m, b+592, b+264)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto t
j:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aK
	X = Fn10115(m, 436016)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(X)
	if l&1 != 0 {
		goto w
	}
	Y = Fn10113(m, S+2766, l1)
	a = m.M
w:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aL
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
	aM = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	aN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aU
	Fn7358(m, b+456, b+136, l1, b+120, b+104, b+88, b+72, b+56, b+40)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aW
	l = 1
	goto r
i:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aG
	V = Fn10149(m, b+248, b+232)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != -1 {
		goto u
	}
	goto j
v:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a8
	goto b
}
func Fn7629(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var I, b, J, K, e, d, L, l, N, O, f, u, n, P, o, Q int32
	var R, S, T, v, U, V, W, X, Y, Z, g, h, w, x, aa, ab int32
	var ac int32
	var c, ad, ae, y, z, A, af, ag, ah, ai, aj, ak, al, i, j, B int64
	var C, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA int64
	var aB, aC, aD, aE, D, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP int64
	var E int64
	var p, F, aQ, G, q, r, s, t, aR, H, k, aS, aT, aU float64
	I = m.G0
	b = I - 2608
	m.G0 = b
	if 33030144 <= uint32(b+544) {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(J-(b+544)) < 131073 {
		goto e
	}
	Fn8678(m, b+544)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
e:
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
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	d = e + l1
	L = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(L)
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = c
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	p = *(*float64)(unsafe.Add(a, uint32(d)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = base.I64_extend_i32_u(l) & 255
	if 1 < uint32((l+-1)&255) {
		goto l
	}
	F = float64(0)
	if base.F64_gt(p, F)|base.F64_lt(p, F) == 1 {
		goto f
	}
b:
	G = *(*float64)(unsafe.Add(a, uint32(d)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = G
	f = int32(*(*uint8)(unsafe.Add(a, uint32(d)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = base.I64_extend_i32_u(f)
	if f == 0 {
		goto g
	}
	u = base.I32_trunc_sat_f64_u(G)
	if f != 7 {
		goto m
	}
	if u == 0 {
		goto g
	}
m:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+112)))
	q = *(*float64)(unsafe.Add(a, uint32(d)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = base.I64_extend_i32_u(n) & 255
	if 1 < uint32((n+-1)&255) {
		goto n
	}
	r = float64(0)
	if base.F64_gt(q, r)|base.F64_lt(q, r) != 1 {
		goto c
	}
	H = r
o:
	k = H
	i = 195
h:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	v = e + T
	aS = *(*float64)(unsafe.Add(a, uint32(v)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = aS
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = k
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = j
	B = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = B
	aT = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aT
	C = int64(*(*uint8)(unsafe.Add(a, uint32(v)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = C
	am = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = i
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = B
	Fn9876(m, b+448, b+256, b+240, b+224, b+208)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if i != 1 {
		goto i
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if aq != 1 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 1
	aU = *(*float64)(unsafe.Add(a, uint32(b)+448))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_add(k, aU)
p:
	if f != 72 {
		goto q
	}
	W = *(*int32)(unsafe.Add(a, uint32(e+u)+12))
	if W == 0 {
		goto r
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aw
	Fn10157(m, b+416, b+96, 111680, 3904152)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
	Fn9870(m, b+2592, b+80, b+64, b+48)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
d:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	m.G0 = b + 2608
	return
a:
	return
j:
	k = float64(0)
	i = 195
	goto h
g:
	Fn10017(m, 42, 97192)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn10017(m, 42, 96824)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(l1)
	y = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = y
	aQ = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = aQ
	if y == 0 {
		goto s
	}
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = z
	A = 2
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = A
	af = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = A
	Fn9166(m, b+2592, b+320, 446744, b+304, 3904080, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
l:
	if l&255 == 0 {
		goto b
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ae
	N = Fn10003(m, b+336)
	a = m.M
	if N == 0 {
		goto b
	}
	goto f
c:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	s = *(*float64)(unsafe.Add(a, uint32(d)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = base.I64_extend_i32_u(o) & 255
	if 1 < uint32((o+-1)&255) {
		goto t
	}
	t = float64(0)
	if base.F64_gt(s, t)|base.F64_lt(s, t) == 1 {
		H = t
		goto o
	}
k:
	al = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	aR = *(*float64)(unsafe.Add(a, uint32(d)+24))
	k = aR
	i = al
	goto h
n:
	if n&255 == 0 {
		goto c
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ai
	P = Fn10003(m, b+288)
	a = m.M
	if P != 0 {
		goto j
	}
	goto c
t:
	if o&255 == 0 {
		goto k
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ak
	Q = Fn10003(m, b+272)
	a = m.M
	if Q != 0 {
		goto j
	}
	goto k
i:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = au
	Fn9558(m, b+432, b+192, b+176)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto p
q:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aJ
	Fn10157(m, b+400, b+160, 111680, 6222912)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aP
	Fn9870(m, b+2592, b+144, b+128, b+112)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto d
r:
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	g = Fn10049(m, Z, 72)
	a = m.M
	h = e + g
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	w = 16
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g + w
	x = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = x
	aD = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aE
	Fn10109(m, g, x, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(g)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	aF = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = aH
	Fn9301(m, b+2592, b+w, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn7689(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var K, b, L, N, e, c, d, j, k, O, P, Q, R, S, T, U int32
	var l, n, V, i, W, X, o, p, Y, Z, aa, ab, ac, ad, ae, af int32
	var ag, ah int32
	var f, q, r, ai, s, t, aj, ak, al, am, an, ao, ap, aq, u, ar int64
	var as, v, at, au, w, av, x, y, aw, ax, ay, az, aA, aB, aC, z int64
	var g, A, B, aD, aE, aF, aG, aH, aI, aJ, aK, C, D, E, h, F int64
	var G, aL, aM, aN, aO, aP, aQ, aR, H, I, aS, aT, aU, aV, J int64
	var aW, aX, aY, aZ float64
	K = m.G0
	b = K - 2656
	m.G0 = b
	if 33030144 <= uint32(b+608) {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(L-(b+608)) < 131073 {
		goto b
	}
	Fn8678(m, b+608)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = f
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	c = Fn10114(m, l1, 1)
	a = m.M
	d = e + c
	aW = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = aW
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(q)
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto c
	}
	Fn10056(m, c)
	a = m.M
c:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 37
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(j)
	k = e + j
	r = int64(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[59]))))
	aX = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[60])))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = r
	ai = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ai
	Fn10157(m, b+560, b+400, 127168, 5620272)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = s
	aj = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ao
	Fn9876(m, b+512, b+384, b+368, b+352, b+336)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aq
	Fn10157(m, b+592, b+320, 721928, 5620344)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if R == 0 {
		goto d
	}
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = u
	ar = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = as
	v = 4683538553546735616
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = u
	Fn9166(m, b+576, b+304, 740440, b+288, 5620416, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = au
	Fn10157(m, b+512, b+272, 721928, 5620488)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = w
	av = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = av
	if base.I32_wrap_i64(w) == 0 {
		goto e
	}
	x = 4683538553546735616
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = x
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = y
	aw = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = y
	Fn9166(m, b+512, b+256, 740456, b+240, 5620560, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 37
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(l)
	n = e + l
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[61]))))
	aY = *(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[62])))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aA
	Fn10157(m, b+512, b+224, 721928, 5620632)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aC
	i = *(*int32)(unsafe.Add(a, _consts[13]))
	W = Fn10113(m, i+6333, c)
	a = m.M
	z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = z
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = g
	A = 4691882197534113792
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = A
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(W)
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	aD = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = z
	aH = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aH
	Fn9933(m, b+512, b+208, b+192, b+176, b+160, b+144)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 37
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(o)
	p = e + o
	aI = int64(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[61]))))
	aZ = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[62])))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aK
	Fn10157(m, b+512, b+128, 721928, 5621136)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = C
	Z = Fn10113(m, i+6334, c)
	a = m.M
	E = 6
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = E
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = h
	F = 4683978083319939072
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = F
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(Z)
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	aL = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	aP = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aP
	Fn9933(m, b+512, b+112, b+96, b+80, b+64, b+48)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aR
	Fn10157(m, b+512, b+32, 721928, 5621496)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = H
	ac = Fn10113(m, i+6335, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(ac)
	ad = *(*int32)(unsafe.Add(a, uint32(b)+584))
	if ad == 0 {
		goto f
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b))) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aV
	Fn9166(m, b+544, b+16, 244040, b, 5622504, 1)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		J = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
		*(*int64)(unsafe.Add(a, uint32(l0))) = J
		m.G0 = b + 2656
		return
	}
a:
	return
f:
	Fn10017(m, 42, 96824)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 96824)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn10017(m, 42, 96824)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Q, b, R, S, e, T, t, U, V, W, X, Y, Z, aa, ab, ac int32
	var ad, u, v, w, c, x, ae, af, g, i, ag, d, y, ah, ai, aj int32
	var ak, al, am, an, z, j, ao, k, n, ap, A, B, C, aq, D, ar int32
	var as int32
	var f, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, l, o, aE, aF int64
	var aG, aH, aI, aJ, aK, E, aL, aM, aN, aO, aP, aQ, aR, aS, aT, F int64
	var aU, aV, aW, aX, aY, aZ, a0, a1, G, H, I, J, a2, p, K, L int64
	var a3, a4, a5, a6, a7, a8, a9, q, ba, bb, bc, bd, be int64
	var bf, bg, bh, r, s, bi, bj, N, h, bk, O, P, bl, bm float64
	Q = m.G0
	b = Q - 2528
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(R-(b+480)) < 131073 {
		goto c
	}
	Fn8678(m, b+480)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
c:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	T = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	t = e + T
	at = int64(*(*uint8)(unsafe.Add(a, uint32(t)+1136)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = at
	bf = *(*float64)(unsafe.Add(a, uint32(t)+1128))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bf
	au = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = av
	Fn10157(m, b+384, b+328, 593440, 5479656)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+392))
	bg = *(*float64)(unsafe.Add(a, uint32(b)+384))
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ay
	Fn10157(m, b+384, b+312, 592328, 5479728)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+392))
	bh = *(*float64)(unsafe.Add(a, uint32(b)+384))
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W != 5 {
		goto j
	}
	aA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aB
	Fn9238(m, b+384, b+280)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
k:
	r = *(*float64)(unsafe.Add(a, uint32(b)+384))
	l = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if l == 0 {
		goto l
	}
	if l != 7 {
		s = r
		o = l
		goto d
	}
	if base.I32_trunc_sat_f64_u(r) != 0 {
		s = r
		o = l
		goto d
	}
l:
	s = float64(0)
	o = 7
d:
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aF
	Fn10157(m, b+384, b+264, 592360, 5479872)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+392))
	bi = *(*float64)(unsafe.Add(a, uint32(b)+384))
	aH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aI
	Fn10157(m, b+384, b+248, 128032, 5479944)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if ab != 5 {
		goto m
	}
	u = 7
	N = float64(0)
n:
	v = 5
	Fn9120(m, b+432, v)
	a = m.M
	h = *(*float64)(unsafe.Add(a, uint32(b)+432))
	w = base.I32_trunc_sat_f64_u(h)
	c = e + w
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(aG)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aw)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(az)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(u)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = bh
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = bg
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = s
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = bi
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = N
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(v)
	x = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[63])))
	if x != 0 {
		goto o
	}
	ae = Fn10115(m, 721080)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(ae)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	aL = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aN
	Fn9394(m, b+384, b+216, 2475528, b+200)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
p:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aP
	g = b + 352
	i = b + 184
	ag = m.G0
	d = ag - 48
	m.G0 = d
	y = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if y == 6 {
		goto q
	}
	if y != 33 {
		goto r
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aR
	Fn8721(m, d+32, d+16)
	a = m.M
	aS = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = aT
	Fn8779(m, g, d)
	a = m.M
e:
	m.G0 = d + 48
	F = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if 1 < uint64(F+-1) {
		goto s
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+352))
	P = float64(0)
	if base.F64_gt(O, P)|base.F64_lt(O, P) == 1 {
		goto f
	}
g:
	Fn10017(m, 42, 243456)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
j:
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aD
	Fn10157(m, b+384, b+296, 592344, 5479800)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto k
m:
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aK
	Fn10157(m, b+384, b+232, 128032, 5480016)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+392)))
	bj = *(*float64)(unsafe.Add(a, uint32(b)+384))
	u = ad
	N = bj
	goto n
o:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(x)
	goto p
q:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	bk = *(*float64)(unsafe.Add(a, uint32(i)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+base.I32_trunc_sat_f64_u(bk))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[10]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(aj)>>4) & 1)
	goto e
r:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto e
f:
	Fn9120(m, b+416, 2)
	a = m.M
	aW = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aX
	Fn10157(m, b+400, b+152, 376, 5480088)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a1
	Fn9306(m, b+384, b+136, b+120)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+440))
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
	p = J
h:
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = p
	K = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = L
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = L
	Fn9895(m, b+464, b+104, b+88, b+72, 1, b+344)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	z = 0
	bl = *(*float64)(unsafe.Add(a, uint32(l2)))
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a5 == 7 {
		goto w
	}
	j = z
x:
	if j == 0 {
		k = z
		goto y
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(e+j)+6)))
	k = ao
y:
	if k == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(e+k<<2&28)+uint32(_consts[64])))
	if int32(uint32(n)>>16) != k {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e+j)+12))
	A = e + ap
	B = n & 65535
	C = B << 3
	a6 = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	D = A + C + n&65528 + 8
	q = a6
z:
	bm = *(*float64)(unsafe.Add(a, uint32(D)))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	ba = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	bd = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bb
	Fn9870(m, l0, b+40, b+24, b+8)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.G0 = b + 2528
	return
s:
	if F == 0 {
		goto g
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aV
	ak = Fn10003(m, b+168)
	a = m.M
	if ak == 0 {
		goto g
	}
	goto f
b:
	p = G<<43 | base.I64_extend_i32_u(w) | -2251799813685248
	goto h
t:
	if base.F64_ge(h, float64(0)) == 0 {
		goto A
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto b
	}
A:
	a2 = Fn9997(m, h)
	a = m.M
	p = a2
	goto h
u:
	J = 9221120237041090560
	goto v
w:
	j = base.I32_trunc_sat_f64_u(bl)
	goto x
i:
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a8
	Fn9162(m, b+384, b+56, 639584, 5480160)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	D = b + 384
	q = a9
	goto z
}
func Fn8279(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ac, b, ad, ae, y, c, e, af, f, p, ag, z, A, B, ah, C int32
	var g, ai, h, q, aj, D, E, F, ak, al, am, an, G, ao, ap, aq int32
	var H, i, ar, j, r, as, I, J, K, at, au, L, k, av, l, s int32
	var aw, N, O, P, ax, ay int32
	var d, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, Q, R, aJ, S, aK int64
	var aL, T, aM, aN, aO, aP, aQ, U, aR, aS, aT, aU, t, u, V, n int64
	var W, aV, aW, aX, aY, aZ, a0, v, w, X, o, Y, a1, a2, Z int64
	var a3, a4, a5, a6, a7, x, a8, aa, ab, a9, ba, bb, bc float64
	ac = m.G0
	b = ac - 2480
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ad-(b+432)) < 131073 {
		goto c
	}
	Fn8678(m, b+432)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	y = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	a3 = *(*float64)(unsafe.Add(a, uint32(l1)))
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if az == 7 {
		goto k
	}
	e = y
l:
	if e == 0 {
		f = y
		goto m
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = af
m:
	if f == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[65])))
	if int32(uint32(p)>>16) != f {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	z = c + ag
	A = p & 65535
	B = A << 3
	aA = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aA
	a4 = *(*float64)(unsafe.Add(a, uint32(z+B+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = a4
n:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aE
	C = 0
	a5 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aF == 7 {
		goto o
	}
	g = C
p:
	if g == 0 {
		h = C
		goto q
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = ai
q:
	if h == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[66])))
	if int32(uint32(q)>>16) != h {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	D = c + aj
	E = q & 65535
	F = E << 3
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aG
	a6 = *(*float64)(unsafe.Add(a, uint32(D+F+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = a6
r:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Q
	Fn10157(m, b+384, b+224, 125312, 3030144)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if aJ != 1 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 1
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+384))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_add(a7, float64(1))
t:
	an = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if an != 195 {
		goto b
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if aM != 1 {
		goto b
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+368))
	if base.F64_ge(x, float64(0)) == 0 {
		goto b
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+416))
	G = c + base.I32_trunc_sat_f64_u(a8)
	ao = *(*int32)(unsafe.Add(a, uint32(G)))
	if base.F64_lt(x, base.F64_convert_i32_s(ao)) == 0 {
		goto b
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(G+base.I32_trunc_sat_f64_u(x))+4)))
	ab = base.F64_convert_i32_u(ap)
u:
	if base.F64_eq(ab, float64(61)) != 0 {
		goto f
	}
g:
	L = 0
	bb = *(*float64)(unsafe.Add(a, uint32(l1)))
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aX == 7 {
		goto v
	}
	k = L
w:
	if k == 0 {
		l = L
		goto x
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = av
x:
	if l == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[67])))
	if int32(uint32(s)>>16) != l {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	N = c + aw
	O = s & 65535
	P = O << 3
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aY
	bc = *(*float64)(unsafe.Add(a, uint32(N+P+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = bc
i:
	v = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = v
	X = 4633078116657397760
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = X
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = o
	Y = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = w
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Fn9876(m, b+352, b+128, b+112, b+96, b+80)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
y:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	m.G0 = b + 2480
	return
a:
	return
k:
	e = base.I32_trunc_sat_f64_u(a3)
	goto l
d:
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aC
	Fn9162(m, b+352, b+256, 45304, 3030000)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto n
o:
	g = base.I32_trunc_sat_f64_u(a5)
	goto p
e:
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aI
	Fn9162(m, b+352, b+240, 245536, 3030072)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto r
s:
	S = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = S
	aK = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aL
	T = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = S
	Fn9558(m, b+368, b+208, b+192)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto t
f:
	H = 0
	a9 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aR == 7 {
		goto z
	}
	i = H
A:
	if i == 0 {
		j = H
		goto B
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = ar
B:
	if j == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[68])))
	if int32(uint32(r)>>16) != j {
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	I = c + as
	J = r & 65535
	K = J << 3
	aS = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aS
	ba = *(*float64)(unsafe.Add(a, uint32(I+K+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = ba
C:
	t = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = t
	V = 4629418941960159232
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = V
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = n
	W = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	Fn9876(m, b+352, b+48, b+32, b+16, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto y
D:
	if base.I32_wrap_i64(U) != 1 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(aa) != 61 {
		goto g
	}
	goto f
b:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aQ
	Fn9869(m, b+352, b+176, b+160)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+352))
	U = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if U != 1 {
		goto D
	}
	ab = aa
	goto u
z:
	i = base.I32_trunc_sat_f64_u(a9)
	goto A
j:
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aU
	Fn9162(m, b+352, b+64, 265416, 3030216)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto C
v:
	k = base.I32_trunc_sat_f64_u(bb)
	goto w
h:
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a0
	Fn9162(m, b+352, b+144, 265416, 3030288)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn9132(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, x, H, ae, af, y, ag, ah, ai, aj, ak, g, I, J, al, am int64
	var z, K, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA int64
	var aB, aC, aD, L, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP int64
	var aQ, b, A, aR, aS, aT, aU, n, o, N, aV, p, q, h, O, P int32
	var i, B, Q, R, C, S, T, U, D, r, V, aW, s, t, j, W int32
	var X, k, E, Y, Z, F, aa, ab, ac, G, aX, aY, aZ int32
	var a0, ad, a1, u, a2, v, e, c, a3, w, f, d float64
	l = 0
	aQ = m.G0
	b = aQ - 336
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = l
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if A&-129 == 67 {
		goto d
	}
	if A < 6 {
		goto d
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(A == 7)&base.B2i32(base.I32_trunc_sat_f64_u(a0) == 0) != 0 {
		goto d
	}
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = x
	H = 4645181540655955968
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = H
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = x
	Fn9303(m, b+272, b+192, b+176, -2059810993)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+272))
	y = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if base.I32_wrap_i64(y) != 0 {
		goto o
	}
	if base.I32_trunc_sat_f64_u(ad) == 0 {
		g = x
		u = float64(48168)
		goto p
	}
o:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = y
	if y&4294967167 != 67 {
		goto q
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ah
r:
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+304))
	ak = *(*int64)(unsafe.Add(a, uint32(b)+312))
	g = ak
	u = a1
p:
	I = 4645603753121021952
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = I
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = J
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	Fn9303(m, b+320, b+144, b+128, 1841185875)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = z
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = K
	if base.I32_wrap_i64(z) != 0 {
		goto g
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+256))
	if base.I32_trunc_sat_f64_u(a2) != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = 0
s:
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	o = n + base.I32_trunc_sat_f64_u(u)
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	if N != -1 {
		D = N
		goto h
	}
	v = float64(0)
	aV = *(*int32)(unsafe.Add(a, uint32(o)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	q = *(*int32)(unsafe.Add(a, uint32(n+(aV-p)+-4)))
	if q < 0 {
		c = v
		goto b
	}
	h = base.I32_wrap_i64(g)
	if 83 <= h {
		goto t
	}
	i = 1
e:
	B = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if -1 < B {
		goto u
	}
	if q < p {
		c = v
		goto b
	}
	e = base.F64_floor(base.F64_div(base.F64_convert_i32_s(q-p), base.F64_convert_i32_u(i)))
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto i
	}
	C = base.I32_trunc_sat_f64_s(e)
v:
	if C < 0 {
		c = v
		goto b
	}
	S = C
w:
	c = base.F64_convert_i32_u(S)
b:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto j
	}
	D = base.I32_trunc_sat_f64_s(c)
h:
	if D != 0 {
		goto x
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = av
k:
	m.G0 = b + 336
	return
d:
	Fn10017(m, 42, 59624)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
q:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aj
	Fn9072(m, b+304, b+160)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto r
g:
	an = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if an&4294967167 != 67 {
		goto y
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ap
z:
	as = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = at
	goto s
y:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ar
	Fn9072(m, b+320, b+112)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto z
t:
	if !(85 <= uint32(h)) {
		i = 2
		goto e
	}
	if !(87 <= uint32(h)) {
		i = 4
		goto e
	}
	if h == 90 {
		goto A
	}
	O = 8
B:
	if h == 89 {
		goto C
	}
	P = O
D:
	i = P
	goto e
A:
	O = 4
	goto B
C:
	P = 2
	goto D
i:
	if base.F64_lt(e, float64(0)) != 0 {
		goto E
	}
	Q = 2147483647
F:
	if base.F64_ne(e, e) != 0 {
		goto G
	}
	R = Q
H:
	C = R
	goto v
u:
	if B*i+p <= q {
		S = B
		goto w
	}
	c = v
	goto b
E:
	Q = -2147483648
	goto F
G:
	R = 0
	goto H
j:
	if base.F64_lt(c, float64(0)) != 0 {
		goto I
	}
	T = 2147483647
J:
	if base.F64_ne(c, c) != 0 {
		goto K
	}
	U = T
L:
	D = U
	goto h
I:
	T = -2147483648
	goto J
K:
	U = 0
	goto L
x:
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+256))
	r = n + base.I32_trunc_sat_f64_u(a3)
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	if V != -1 {
		G = V
		goto l
	}
	w = float64(0)
	aW = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	t = *(*int32)(unsafe.Add(a, uint32(n+(aW-s)+-4)))
	if t < 0 {
		d = w
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if 83 <= j {
		goto M
	}
	k = 1
f:
	E = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if -1 < E {
		goto N
	}
	if t < s {
		d = w
		goto c
	}
	f = base.F64_floor(base.F64_div(base.F64_convert_i32_s(t-s), base.F64_convert_i32_u(k)))
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto m
	}
	F = base.I32_trunc_sat_f64_s(f)
O:
	if F < 0 {
		d = w
		goto c
	}
	aa = F
P:
	d = base.F64_convert_i32_u(aa)
c:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto n
	}
	G = base.I32_trunc_sat_f64_s(d)
l:
	if G != 0 {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*float64)(unsafe.Add(a, uint32(l0))) = u
	goto k
M:
	if !(85 <= uint32(j)) {
		k = 2
		goto f
	}
	if !(87 <= uint32(j)) {
		k = 4
		goto f
	}
	if j == 90 {
		goto R
	}
	W = 8
S:
	if j == 89 {
		goto T
	}
	X = W
U:
	k = X
	goto f
R:
	W = 4
	goto S
T:
	X = 2
	goto U
m:
	if base.F64_lt(f, float64(0)) != 0 {
		goto V
	}
	Y = 2147483647
W:
	if base.F64_ne(f, f) != 0 {
		goto X
	}
	Z = Y
Y:
	F = Z
	goto O
N:
	if E*k+s <= t {
		aa = E
		goto P
	}
	d = w
	goto c
V:
	Y = -2147483648
	goto W
X:
	Z = 0
	goto Y
n:
	if base.F64_lt(d, float64(0)) != 0 {
		goto Z
	}
	ab = 2147483647
aa:
	if base.F64_ne(d, d) != 0 {
		goto ab
	}
	ac = ab
ac:
	G = ac
	goto l
Z:
	ab = -2147483648
	goto aa
ab:
	ac = 0
	goto ac
Q:
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = 4678435170326413312
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g
	if g&4294967167 == 67 {
		goto ad
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ax
	Fn9072(m, b+320, b+96)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = az
ad:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aD
	Fn9234(m, b+320, b+80, b+64)
	a = m.M
	L = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = L
	aE = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aE
	if base.I32_wrap_i64(L) == 4 {
		goto ae
	}
	aF = int64(*(*uint32)(unsafe.Add(a, uint32(b)+264)))
	if aF != 4 {
		goto af
	}
ae:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aJ
	Fn9070(m, b+240, 0, b+16, b)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
ag:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aP
	goto k
af:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aN
	Fn10147(m, b+240, b+48, b+32)
	a = m.M
	goto ag
}
func Fn9318(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, b, d, B, C, D, E, F, n, o, G, H, I, J, p, K int32
	var L, N, q, i, O, P, f, Q, R int32
	var j, S, r, s, e, t, T, U, u, V, g, v, c, W float64
	var X, Y, Z, aa, ab, ac, ad, k, w, ae, af, ag, ah, ai, aj, ak int64
	var l, al, h, x, am, an, ao, ap, aq, ar, as, at, y, au, av, aw int64
	var ax, ay, az, aA, aB, z, aC, aD, aE, aF, aG, aH, aI, aJ int64
	A = m.G0
	b = A - 320
	m.G0 = b
	j = *(*float64)(unsafe.Add(a, uint32(l1)))
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	d = base.I32_wrap_i64(X)
	if d == 7 {
		goto j
	}
	if d != 0 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(j) != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4676836480419627008
f:
	m.G0 = b + 320
	return
d:
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Z
	Fn8719(m, b+304, b+224)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+304))
	if base.F64_eq(S, float64(0)) != 0 {
		goto k
	}
	e = float64(48112)
b:
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ab
	ac = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ac
	ad = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ad
	Fn9290(m, b+304, b+208, b+192)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+304))
	k = *(*int64)(unsafe.Add(a, uint32(b)+312))
	n = base.I32_wrap_i64(k)
	if n|128 == 195 {
		goto l
	}
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = w
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ae
	o = base.I32_wrap_i64(w)
	if o == 7 {
		goto g
	}
	if o != 33 {
		goto m
	}
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ag
	Fn9297(m, b+288, b+160)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	T = *(*float64)(unsafe.Add(a, uint32(b)+288))
	l = ah
	u = T
n:
	if base.I32_wrap_i64(l) != 0 {
		h = l
		g = u
		goto o
	}
p:
	Fn9435(m, b+304, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+312))
	V = *(*float64)(unsafe.Add(a, uint32(b)+304))
	h = al
	g = V
o:
	Fn9435(m, b+256, 7)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = h
	x = *(*int64)(unsafe.Add(a, uint32(b)+264))
	v = *(*float64)(unsafe.Add(a, uint32(b)+256))
	if h != 1 {
		goto q
	}
	f = base.B2i32(x == 1) & base.F64_eq(g, v)
e:
	if base.B2i32(n|base.I32_trunc_sat_f64_u(t) == 0)&f != 1 {
		c = e
		goto a
	}
	switch d + -4 {
	case 0:
		goto r
	case 1:
		goto s
	case 2, 3, 4, 5, 6, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23:
		c = e
		goto a
	case 7:
		goto t
	case 8:
		goto u
	case 9:
		goto v
	case 10:
		goto w
	case 11:
		goto x
	case 24:
		goto y
	case 25:
		goto z
	case 26:
		goto A
	case 27:
		goto B
	case 28:
		goto C
	default:
	}
	switch d + -49 {
	case 0:
		goto D
	case 1:
		goto E
	default:
		c = e
	}
a:
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = 4676898053070782464
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = c
h:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	Fn9234(m, b+240, b+64, b+48)
	a = m.M
	W = *(*float64)(unsafe.Add(a, uint32(b)+240))
	z = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = 4672774884466622464
	if z&4294967167 == 67 {
		goto F
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aD
	Fn9072(m, b+304, b+32)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aF
F:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aJ
	Fn9234(m, l0, b+16, b)
	a = m.M
	goto f
j:
	if base.I32_trunc_sat_f64_u(j) != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4676839778954510336
	goto f
c:
	return
k:
	if d != 6 {
		goto G
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	D = *(*int32)(unsafe.Add(a, uint32(C+base.I32_trunc_sat_f64_u(j))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[10]))))
	if E&7 == 1 {
		goto H
	}
	r = float64(48152)
I:
	e = r
	goto b
G:
	if 9 <= uint32(d+-40) {
		goto J
	}
	e = float64(48168)
	goto b
H:
	r = float64(48128)
	goto I
J:
	if d&-33 == 2 {
		e = float64(48184)
		goto b
	}
	s = float64(48096)
	if 34 < d {
		goto K
	}
	switch d + -9 {
	case 0:
		goto L
	case 1:
		goto M
	default:
	}
	if d != 1 {
		e = s
		goto b
	}
N:
	e = float64(48200)
	goto b
L:
	e = float64(48240)
	goto b
M:
	e = float64(48232)
	goto b
K:
	switch d + -35 {
	case 0:
		goto N
	case 1:
		goto i
	default:
	}
	if d == 67 {
		goto i
	}
	if d != 195 {
		e = s
		goto b
	}
i:
	e = float64(48216)
	goto b
l:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = 4676898053070782464
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k
	if k&4294967167 == 67 {
		goto h
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = av
	Fn9072(m, b+304, b+176)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ax
	goto h
g:
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	U = *(*float64)(unsafe.Add(a, uint32(b)+304))
	p = J + base.I32_trunc_sat_f64_u(U)
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(p)+5)))
	K = *(*int32)(unsafe.Add(a, uint32(p)+8))
	l = ak
	u = base.F64_convert_i32_s(K)
	goto n
m:
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aj
	Fn9295(m, b+304, b+144)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if I != 7 {
		goto p
	}
	goto g
q:
	q = base.I32_wrap_i64(x)
	i = base.I32_wrap_i64(h)
	if i&-129 != 67 {
		goto O
	}
	if q&-129 == 67 {
		am = *(*int64)(unsafe.Add(a, uint32(b)+312))
		*(*int64)(unsafe.Add(a, uint32(b)+104)) = am
		an = *(*int64)(unsafe.Add(a, uint32(b)+304))
		*(*int64)(unsafe.Add(a, uint32(b)+96)) = an
		ao = *(*int64)(unsafe.Add(a, uint32(b)+256))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = ao
		ap = *(*int64)(unsafe.Add(a, uint32(b)+264))
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = ap
		O = Fn10130(m, b+96, b+80)
		a = m.M
		f = base.B2i32(O != 0)
		goto e
	}
O:
	if i != q {
		c = e
		goto a
	}
	if i == 4 {
		aq = *(*int64)(unsafe.Add(a, uint32(b)+312))
		*(*int64)(unsafe.Add(a, uint32(b)+136)) = aq
		ar = *(*int64)(unsafe.Add(a, uint32(b)+304))
		*(*int64)(unsafe.Add(a, uint32(b)+128)) = ar
		as = *(*int64)(unsafe.Add(a, uint32(b)+256))
		*(*int64)(unsafe.Add(a, uint32(b)+112)) = as
		at = *(*int64)(unsafe.Add(a, uint32(b)+264))
		*(*int64)(unsafe.Add(a, uint32(b)+120)) = at
		P = Fn10146(m, b+128, b+112)
		a = m.M
		f = base.B2i32(P == 0)
		goto e
	}
	f = base.B2i32(base.I32_trunc_sat_f64_u(g) == base.I32_trunc_sat_f64_u(v))
	goto e
E:
	c = float64(48472)
	goto a
D:
	c = float64(48448)
	goto a
z:
	c = float64(48424)
	goto a
x:
	c = float64(48408)
	goto a
w:
	c = float64(48384)
	goto a
v:
	c = float64(48368)
	goto a
r:
	c = float64(48352)
	goto a
s:
	c = float64(48336)
	goto a
C:
	c = float64(48320)
	goto a
y:
	c = float64(48304)
	goto a
A:
	c = float64(48288)
	goto a
B:
	c = float64(48272)
	goto a
t:
	c = float64(48264)
	goto a
u:
	c = float64(48256)
	goto a
}
func Fn9729(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var z, a, A, B, C, D, E, F, G, H, I, J, K, L, h, i int32
	var e, N, j, O, P, Q, R, S, T, U, V, W, g, k, d, l int32
	var X, Y, f, Z int32
	var c, n, o, aa, ab, ac, ad, ae, af, ag, ah, p, q, ai, aj, ak int64
	var al, am, an, ao, ap, aq, ar, r, as, at, au, av, aw, s, t, u int64
	var v, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int64
	var aM, aN, aO, aP, aQ, w, x, aR, aS, aT, aU, aV, aW, aX, y, aY int64
	var aZ, a0, a1, a2 int64
	var a3, a4, a5, a6, a7, a8 float64
	z = m.G0
	a = z - 2640
	m.G0 = a
	if 33030144 <= uint32(a+592) {
		goto c
	}
	A = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(A-(a+592)) < 131073 {
		goto c
	}
	Fn8678(m, a+592)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = c
	n = 195
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = n
	o = 4698052519350239232
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = o
	aa = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = o
	Fn9677(m, a+576, a+368, a+352)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ad
	Fn10157(m, a+544, a+336, 1234424, 6349784)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = ah
	Fn10157(m, a+512, a+320, 1234432, 6349856)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = p
	ai = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = aj
	Fn10157(m, a+512, a+304, 2856, 6349928)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(b, uint32(a)+520))
	if G != 72 {
		goto f
	}
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = 1
	H = *(*int32)(unsafe.Add(b, _consts[0]))
	a3 = *(*float64)(unsafe.Add(b, uint32(a)+512))
	I = *(*int32)(unsafe.Add(b, uint32(H+base.I32_trunc_sat_f64_u(a3))))
	*(*float64)(unsafe.Add(b, uint32(a)+496)) = base.F64_convert_i32_u(I)
g:
	am = *(*int64)(unsafe.Add(b, uint32(a)+552))
	if am != 1 {
		goto d
	}
	an = *(*int64)(unsafe.Add(b, uint32(a)+504))
	if an != 1 {
		goto d
	}
	a4 = *(*float64)(unsafe.Add(b, uint32(a)+544))
	a5 = *(*float64)(unsafe.Add(b, uint32(a)+496))
	if base.F64_ge(a4, a5) != 0 {
		goto e
	}
h:
	av = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = aw
	s = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = t
	Fn10157(m, a+400, a+208, 1110536, 6350000)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = u
	ax = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = ay
	Fn10157(m, a+464, a+192, 2856, 6350072)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aG
	Fn9876(m, a+448, a+176, a+160, a+144, a+128)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(b, uint32(a)+552))
	if T == 0 {
		goto i
	}
	aH = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aK
	Fn9166(m, a+400, a+112, 1234432, a+96, 6350144, 1)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aQ
	Fn10157(m, a+400, a+80, 1234432, 6350216)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = x
	aR = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = w
	Fn9793(m, a+480, a+64, a+48, a+32)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	g = 2
	Fn9120(m, a+400, g)
	b = m.M
	aV = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = aW
	k = *(*int32)(unsafe.Add(b, _consts[0]))
	a7 = *(*float64)(unsafe.Add(b, uint32(a)+464))
	d = k + base.I32_trunc_sat_f64_u(a7)
	a8 = *(*float64)(unsafe.Add(b, uint32(a)+480))
	*(*float64)(unsafe.Add(b, uint32(d)+24)) = a8
	aX = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*uint8)(unsafe.Add(b, uint32(d)+16)) = uint8(aX)
	*(*uint8)(unsafe.Add(b, uint32(d)+17)) = uint8(g)
	*(*int64)(unsafe.Add(b, uint32(d)+32)) = 0
	*(*uint16)(unsafe.Add(b, uint32(d))) = uint16(g)
	l = *(*int32)(unsafe.Add(b, uint32(k)+uint32(_consts[71])))
	if l != 0 {
		goto j
	}
	X = Fn10115(m, 1234504)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+384)) = base.F64_convert_i32_u(X)
	y = 72
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = y
	aY = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a))) = a0
	Fn9394(m, a+400, a+16, 6332712, a)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	f = a + 464
b:
	a1 = *(*int64)(unsafe.Add(b, uint32(f)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(f)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = a2
	m.G0 = a + 2640
	return
a:
	return
f:
	ak = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = al
	Fn9872(m, a+496, a+288)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto g
i:
	Fn10017(m, 42, 1103040)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	h = 2
	Fn9120(m, a+480, h)
	b = m.M
	i = *(*int32)(unsafe.Add(b, _consts[0]))
	a6 = *(*float64)(unsafe.Add(b, uint32(a)+480))
	e = i + base.I32_trunc_sat_f64_u(a6)
	N = 512
	*(*uint16)(unsafe.Add(b, uint32(e)+16)) = uint16(N)
	*(*int64)(unsafe.Add(b, uint32(e)+32)) = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(e)+24)) = 0
	*(*uint16)(unsafe.Add(b, uint32(e))) = uint16(h)
	j = *(*int32)(unsafe.Add(b, uint32(i)+uint32(_consts[72])))
	if j != 0 {
		goto k
	}
	O = Fn10115(m, 1234472)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+416)) = base.F64_convert_i32_u(O)
	r = 72
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = r
	as = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = au
	Fn9394(m, a+400, a+240, 6332640, a+224)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	f = a + 480
	goto b
d:
	ao = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = ar
	K = Fn10149(m, a+272, a+256)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if 1 < uint32(K) {
		goto h
	}
	goto e
k:
	*(*uint16)(unsafe.Add(b, uint32(e)+6)) = uint16(j)
	f = a + 480
	goto b
j:
	*(*uint16)(unsafe.Add(b, uint32(d)+6)) = uint16(l)
	f = a + 464
	goto b
}
func Fn9954(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, B, C, D, E, F, G, H, I, J, K, L, N, O, P, Q int32
	var e, R, j, S, T, f, U, V, k, W, X, Y, l, Z, aa, ab int32
	var ac, ad, ae, c, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, bf, bg, i, bh, bi, bj, bk, d, bl, bm, bn int32
	var p, q, r, s, t, u, v, w, g, n, x, y, h, o, z, A int64
	_ = bi
	b = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	if 5738 < b {
		goto i
	}
	if 5502 < b {
		goto j
	}
	if 5284 < b {
		goto k
	}
	if 5227 < b {
		goto l
	}
	switch b + -5190 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto q
	default:
	}
	if b == 3651 {
		goto r
	}
	if b != 4498 {
		goto b
	}
	Fn3636(m, l0, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	return
s:
	bk = m.G0
	d = bk - 32
	m.G0 = d
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if bl != 0 {
		goto t
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	if 1 <= bm {
		goto u
	}
	o = -2251799813685248
v:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
c:
	z = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	m.G0 = d + 32
	return
r:
	Fn4030(m, l0, l1)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	return
b:
	bg = m.G0
	i = bg - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 33554688
	*(*int32)(unsafe.Add(a, uint32(i))) = 33554836
	bh = *(*int32)(unsafe.Add(a, _consts[37]))
	bi = Fn9991(m, bh, 33554854, i)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	if b == 5471 {
		goto s
	}
	goto b
x:
	Fn5735(m, l0, l1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	return
y:
	Fn3008(m, l0, l1)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	return
z:
	Fn3005(m, l0, l1)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	return
A:
	if b != 8934 {
		goto b
	}
	Fn5757(m, l0, l1)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	return
B:
	Fn4510(m, l0, l1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	return
C:
	Fn6021(m, l0, l1)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	return
D:
	Fn8353(m, l0, l1)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	return
E:
	Fn5552(m, l0, l1)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	return
F:
	Fn5753(m, l0, l1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	return
G:
	Fn5752(m, l0, l1)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	return
H:
	Fn5720(m, l0, l1)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	return
I:
	Fn5551(m, l0, l1)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	return
J:
	Fn5541(m, l0, l1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	return
K:
	Fn737(m, l0, l1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	return
L:
	Fn4214(m, l0, l1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	return
M:
	Fn4759(m, l0, l1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	return
N:
	Fn3493(m, l0, l1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	return
O:
	Fn5106(m, l0, l1)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	return
P:
	Fn3701(m, l0, l1)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	return
Q:
	Fn4206(m, l0, l1)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	return
R:
	Fn4844(m, l0, l1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	return
S:
	Fn1271(m, l0, l1)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	return
T:
	Fn4666(m, l0, l1)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	return
U:
	Fn1363(m, l0, l1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	return
V:
	Fn3148(m, l0, l1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	return
W:
	Fn1118(m, l0, l1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	return
X:
	Fn2039(m, l0, l1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	return
Y:
	Fn6865(m, l0, l1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	return
Z:
	Fn1116(m, l0, l1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	return
aa:
	Fn1115(m, l0, l1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	return
ab:
	Fn5429(m, l0, l1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	return
ac:
	Fn3283(m, l0, l1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	return
ad:
	Fn5047(m, l0, l1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	return
ae:
	Fn3092(m, l0, l1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	return
af:
	Fn2237(m, l0, l1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	return
ag:
	Fn2038(m, l0, l1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	return
ah:
	Fn1719(m, l0, l1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	return
ai:
	Fn3282(m, l0, l1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	return
aj:
	Fn4339(m, l0, l1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	return
ak:
	Fn2142(m, l0, l1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	return
al:
	Fn3190(m, l0, l1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	return
am:
	Fn6262(m, l0, l1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	return
an:
	Fn6261(m, l0, l1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	return
ao:
	Fn6256(m, l0, l1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	return
ap:
	Fn6249(m, l0, l1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	return
aq:
	if b != 5602 {
		goto b
	}
	Fn6247(m, l0, l1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	return
ar:
	Fn7328(m, l0, l1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	return
as:
	Fn1406(m, l0, l1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	return
at:
	Fn7008(m, l0, l1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	return
au:
	Fn1578(m, l0, l1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	return
av:
	Fn2336(m, l0, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	return
aw:
	Fn2335(m, l0, l1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	return
ax:
	Fn2334(m, l0, l1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	return
ay:
	Fn2333(m, l0, l1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	return
az:
	Fn2332(m, l0, l1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	return
aA:
	Fn4982(m, l0, l1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	return
aB:
	Fn1577(m, l0, l1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	return
aC:
	Fn1576(m, l0, l1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	return
aD:
	Fn1572(m, l0, l1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	return
aE:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if ai != 0 {
		goto aF
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	return
aG:
	ae = m.G0
	c = ae - 32
	m.G0 = c
	af = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if af != 0 {
		goto aH
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	if 1 <= ag {
		goto aI
	}
	n = -2251799813685248
aJ:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
d:
	x = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	m.G0 = c + 32
	return
aK:
	Fn4829(m, l0, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	return
aL:
	Fn2612(m, l0, l1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	return
q:
	Y = m.G0
	l = Y - 16
	m.G0 = l
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if Z != 0 {
		goto aM
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	if aa < 1 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	v = *(*int64)(unsafe.Add(a, uint32(l1+ab)+168))
	w = -2247401767174144
	if v&w != w {
		goto e
	}
	Fn9998(m, l, v)
	a = m.M
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	m.G0 = l + 16
	return
p:
	Fn4654(m, l0, l1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	return
o:
	Q = m.G0
	e = Q - 16
	m.G0 = e
	R = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if R != 0 {
		goto aN
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	if j < 1 {
		f = j
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	p = *(*int64)(unsafe.Add(a, uint32(l1+S)+168))
	q = -2247401767174144
	if p&q != q {
		f = j
		goto f
	}
	Fn9998(m, e, p)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	f = T
f:
	if f < 2 {
		k = f
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	r = *(*int64)(unsafe.Add(a, uint32(l1+U)+176))
	s = -2247401767174144
	if r&s != s {
		k = f
		goto g
	}
	Fn9998(m, e, r)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	k = V
g:
	if k < 3 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	t = *(*int64)(unsafe.Add(a, uint32(l1+W)+184))
	u = -2247401767174144
	if t&u != u {
		goto h
	}
	Fn9998(m, e, t)
	a = m.M
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	m.G0 = e + 16
	return
n:
	Fn3734(m, l0, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	return
m:
	Fn1200(m, l0, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return
i:
	if 8016 < b {
		goto aO
	}
	if 6034 < b {
		goto aP
	}
	if 5882 < b {
		goto aQ
	}
	if 5822 < b {
		goto aR
	}
	if b == 5739 {
		goto ac
	}
	if b != 5750 {
		goto b
	}
	Fn3478(m, l0, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return
j:
	if 5703 < b {
		goto aS
	}
	if 5617 < b {
		goto aT
	}
	if 5593 < b {
		goto aU
	}
	if b == 5503 {
		goto at
	}
	if b != 5585 {
		goto b
	}
	Fn1207(m, l0, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return
k:
	if 5470 < b {
		goto aV
	}
	switch b + -5285 {
	case 0:
		goto aE
	case 1, 2, 3, 4, 5, 7:
		goto b
	case 6:
		goto aD
	case 8:
		goto aC
	case 9:
		goto aB
	default:
	}
	if b == 5306 {
		goto aA
	}
	if b != 5342 {
		goto b
	}
	Fn7846(m, l0, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return
l:
	if 5255 < b {
		goto aW
	}
	if b == 5228 {
		goto aL
	}
	if b != 5248 {
		goto b
	}
	Fn6637(m, l0, l1)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		return
	}
a:
	return
aW:
	if b == 5256 {
		goto aK
	}
	if b == 5265 {
		goto aG
	}
	if b != 5279 {
		goto b
	}
	Fn3472(m, l0, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return
aV:
	switch b + -5484 {
	case 0:
		goto az
	case 1, 2, 3, 5, 6, 7, 11:
		goto b
	case 4:
		goto ay
	case 8:
		goto ax
	case 9:
		goto aw
	case 10:
		goto av
	case 12:
		goto au
	default:
		goto w
	}
aS:
	switch b + -5717 {
	case 0:
		goto aj
	case 1, 3, 4, 5, 7, 8, 9, 11, 14, 15:
		goto b
	case 2:
		goto ai
	case 6:
		goto ah
	case 10:
		goto ag
	case 12:
		goto af
	case 13:
		goto ae
	case 16:
		goto ad
	default:
	}
	switch b + -5704 {
	case 0:
		goto al
	default:
		goto b
	case 4:
		goto ak
	}
aT:
	switch b + -5656 {
	case 0:
		goto ao
	case 1, 2, 4, 5:
		goto b
	case 3:
		goto an
	case 6:
		goto am
	default:
	}
	if b == 5618 {
		goto ap
	}
	if b != 5638 {
		goto b
	}
	Fn6255(m, l0, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return
aU:
	switch b + -5594 {
	case 0:
		goto as
	case 1:
		goto ar
	default:
		goto aq
	}
aO:
	if 8506 < b {
		goto aX
	}
	switch b + -8484 {
	case 0:
		goto J
	case 1:
		goto I
	case 2:
		goto H
	case 3:
		goto G
	case 4:
		goto F
	case 5:
		goto b
	case 6:
		goto E
	case 7:
		goto D
	default:
	}
	switch b + -8017 {
	case 0:
		goto P
	default:
		goto b
	case 2:
		goto O
	case 6:
		goto N
	case 8:
		goto M
	case 12:
		goto L
	case 14:
		goto K
	}
aP:
	if 7146 < b {
		goto aY
	}
	if 7136 < b {
		goto aZ
	}
	if b == 6035 {
		goto W
	}
	if b == 7122 {
		goto V
	}
	if b != 7129 {
		goto b
	}
	Fn1362(m, l0, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return
aQ:
	switch b + -5883 {
	case 0:
		goto aa
	case 1:
		goto Z
	case 2, 3, 4:
		goto b
	case 5:
		goto Y
	default:
	}
	if b == 5899 {
		goto X
	}
	if b != 5906 {
		goto b
	}
	Fn3044(m, l0, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return
aR:
	if b == 5823 {
		goto ab
	}
	if b != 5834 {
		goto b
	}
	Fn282(m, l0, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return
aY:
	switch b + -7147 {
	case 0:
		goto S
	case 1, 2:
		goto b
	case 3:
		goto R
	default:
	}
	if b == 7295 {
		goto Q
	}
	if b != 7540 {
		goto b
	}
	Fn2347(m, l0, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	return
aZ:
	switch b + -7137 {
	case 0:
		goto U
	default:
		goto b
	case 3:
		goto T
	}
aX:
	if 9459 < b {
		goto a0
	}
	switch b + -8507 {
	case 0:
		goto C
	case 1:
		goto b
	case 2:
		goto B
	default:
		goto A
	}
a0:
	switch b + -9460 {
	case 0:
		goto z
	case 1, 2, 3:
		goto b
	case 4:
		goto y
	default:
	}
	if b == 9585 {
		goto x
	}
	if b != 9745 {
		goto b
	}
	Fn6114(m, l0, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	return
aN:
	Fn10020(m, 33554495)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	Fn10020(m, 33554495)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	Fn10020(m, 33554495)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	g = *(*int64)(unsafe.Add(a, uint32(l1+ah)+168))
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(c))) = g
		goto d
	}
	if g&4398046511104 == 0 {
		n = g
		goto aJ
	}
	Fn9998(m, c, g)
	a = m.M
	goto d
aF:
	Fn10020(m, 33554495)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn10020(m, 33554495)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	h = *(*int64)(unsafe.Add(a, uint32(l1+bn)+168))
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(d))) = h
		goto c
	}
	if h&4398046511104 == 0 {
		o = h
		goto v
	}
	Fn9998(m, d, h)
	a = m.M
	goto c
}
func Fn10022(m *base.Module, l0 int64) {
	a := m.M
	var f, b, g, h, d, c, i int32
	var j, e int64
	_ = i
	f = m.G0
	b = f - 16
	m.G0 = b
	j = *(*int64)(unsafe.Add(a, _consts[73]))
	if uint64(l0) <= uint64(j) {
		goto a
	}
	e = l0&-1048576 + 1048576
	if 1073741825 <= uint64(l0) {
		goto b
	}
	*(*int64)(unsafe.Add(a, _consts[73])) = e
a:
	m.G0 = b + 16
	return
b:
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	g = *(*int32)(unsafe.Add(a, _consts[37]))
	h = m.G0
	d = 16
	c = h - d
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	i = Fn9976(m, g, 33554974, b)
	a = m.M
	m.G0 = c + d
	Fn9989(m)
	a = m.M
	Fn9843(m)
	a = m.M
	Fn9820(m, 1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
