package p264

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p263"
	"unsafe"
)

func Fn130(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ak, b, al, am, z, c, f, an, g, r, ao, A, B, C, D, ap int32
	var E, F, h, aq, i, s, ar, G, H, I, as, J, j, at, k, t int32
	var au, K, L, N, av, aw, O, d, ax, l, u, ay, P, Q, R, S int32
	var az, T, n, aA, o, v, aB, U, V, W, aC, aD, aE, p, w, aF int32
	var X, Y, Z, aa, aG, aH, aI int32
	var e, q, aJ, ab, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int64
	var aW, aX, ac, ad, aY, aZ, ae, a0, a1, a2, a3, a4, a5, a6, a7, x int64
	var a8, af, a9, ba, ag, ah, ai, bb, bc, bd, be, bf, bg, aj int64
	var bh, bi, y, bj, bk, bl, bm, bn, bo, bp, bq float64
	ak = m.G0
	b = ak - 2320
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(al-(b+240)) < 131073 {
		goto b
	}
	Fn8678(m, b+240)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(q) == 0 {
		goto m
	}
	z = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bh = *(*float64)(unsafe.Add(a, uint32(l2)))
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aJ == 7 {
		goto n
	}
	f = z
o:
	if f == 0 {
		g = z
		goto p
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = an
p:
	if g == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[2])))
	if int32(uint32(r)>>16) != g {
		goto c
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	A = c + ao
	B = r & 65535
	C = 3
	D = B << (uint(C) % 32)
	bi = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(A+D+r&65528)+8)) = bi
	*(*uint8)(unsafe.Add(a, uint32(A+B+D&524224))) = uint8(ab)
	if uint32(base.I32_wrap_i64(ab)) < uint32(C) {
		goto d
	}
	Fn10056(m, f)
	a = m.M
d:
	E = 0
	y = *(*float64)(unsafe.Add(a, uint32(l2)))
	F = base.I32_trunc_sat_f64_u(y)
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aO == 7 {
		goto q
	}
	h = E
r:
	if h == 0 {
		i = E
		goto s
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = aq
s:
	if i == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[3])))
	if int32(uint32(s)>>16) != i {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	G = c + ar
	H = s & 65535
	I = H << 3
	aP = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = aP
	bj = *(*float64)(unsafe.Add(a, uint32(G+I+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = bj
t:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aT
	J = 0
	bk = *(*float64)(unsafe.Add(a, uint32(l2)))
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aU == 7 {
		goto u
	}
	j = J
v:
	if j == 0 {
		k = J
		goto w
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = at
w:
	if k == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[4])))
	if int32(uint32(t)>>16) != k {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	K = c + au
	L = t & 65535
	N = L << 3
	aV = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = aV
	bl = *(*float64)(unsafe.Add(a, uint32(K+N+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = bl
x:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ad
	aY = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ac
	Fn9878(m, b+192, b+112, b+96)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = y
	O = 0
	if q == 7 {
		goto y
	}
	d = O
z:
	if d == 0 {
		l = O
		goto A
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	l = ax
A:
	if l == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[5])))
	if int32(uint32(u)>>16) != l {
		goto g
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+200))
	ay = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	P = c + ay
	Q = u & 65535
	R = 3
	S = Q << (uint(R) % 32)
	bm = *(*float64)(unsafe.Add(a, uint32(b)+192))
	*(*float64)(unsafe.Add(a, uint32(P+S+u&65528)+8)) = bm
	*(*uint8)(unsafe.Add(a, uint32(P+Q+S&524224))) = uint8(ae)
	if uint32(base.I32_wrap_i64(ae)) < uint32(R) {
		goto h
	}
	Fn10056(m, d)
	a = m.M
h:
	T = 0
	bn = *(*float64)(unsafe.Add(a, uint32(l2)))
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a4 == 7 {
		goto B
	}
	n = T
C:
	if n == 0 {
		o = T
		goto D
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = aA
D:
	if o == 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[6])))
	if int32(uint32(v)>>16) != o {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	U = c + aB
	V = v & 65535
	W = V << 3
	a5 = int64(*(*uint8)(unsafe.Add(a, uint32(U+V+W&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = a5
	bo = *(*float64)(unsafe.Add(a, uint32(U+W+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = bo
E:
	x = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = x
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a8
	if x == 0 {
		goto F
	}
	if x != 7 {
		goto j
	}
	bp = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if base.I32_trunc_sat_f64_u(bp) != 0 {
		goto j
	}
F:
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = af
G:
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = y
	if d != 0 {
		goto H
	}
	p = 0
I:
	if p == 0 {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[7])))
	if int32(uint32(w)>>16) != p {
		goto k
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+216))
	aF = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	X = c + aF
	Y = w & 65535
	Z = 3
	aa = Y << (uint(Z) % 32)
	bq = *(*float64)(unsafe.Add(a, uint32(b)+208))
	*(*float64)(unsafe.Add(a, uint32(X+aa+w&65528)+8)) = bq
	*(*uint8)(unsafe.Add(a, uint32(X+Y+aa&524224))) = uint8(ai)
	if uint32(base.I32_wrap_i64(ai)) < uint32(Z) {
		goto l
	}
	Fn10056(m, d)
	a = m.M
l:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aH == 0 {
		goto J
	}
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bg
K:
	m.G0 = b + 2320
	return
a:
	return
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
	f = base.I32_trunc_sat_f64_u(bh)
	goto o
c:
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aN
	Fn9166(m, b+2304, b+176, 130592, b+160, 4189056, 1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto d
q:
	h = F
	goto r
e:
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aR
	Fn9162(m, b+2304, b+144, 430904, 4189128)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto t
u:
	j = base.I32_trunc_sat_f64_u(bk)
	goto v
f:
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aX
	Fn9162(m, b+2304, b+128, 130592, 4189200)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto x
y:
	d = F
	goto z
g:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a3
	Fn9166(m, b+2304, b+80, 214592, b+64, 4189272, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto h
B:
	n = base.I32_trunc_sat_f64_u(bn)
	goto C
i:
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a7
	Fn9162(m, b+2304, b+48, 214592, 4189344)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto E
j:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ba
	Fn10157(m, b+2304, b+32, 97528, 4189416)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ag
	goto G
H:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	p = aE
	goto I
k:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = be
	Fn9166(m, b+2304, b+16, 97528, b, 4189488, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto l
J:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(l0))) = aj
	goto K
}
func Fn375(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var J, b, K, L, N, O, h, c, P, Q, R, S, T, U, V, W int32
	var X, Y, o, j, p, f, Z, q, aa, ab, ac int32
	var d, ad, ae, af, ag, r, s, t, ah, u, ai, aj, v, ak, al, am int64
	var i, w, an, ao, ap, aq, ar, as, at, k, x, au, av, aw, e, ax int64
	var ay, az, aA, aB, aC, aD, aE, aF, aG, y, z, A, B, C, aH, aI int64
	var aJ, aK, aL, aM, aN, aO, aP, D, aQ, aR, aS, aT, aU, E, aV, aW int64
	var aX, aY, aZ int64
	var l, a0, F, G, a1, n, a2, H, a3, a4, g, a5, I, a6, a7, a8 float64
	J = m.G0
	b = J - 2624
	m.G0 = b
	if 33030144 <= uint32(b+576) {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(K-(b+576)) < 131073 {
		goto d
	}
	Fn8678(m, b+576)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ae
	Fn10157(m, b+544, b+352, 214592, 4288704)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ag
	Fn10157(m, b+528, b+336, 368, 4288776)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 37
	l = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = l
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	r = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	s = *(*int64)(unsafe.Add(a, uint32(b)+528))
	a0 = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = a0
	t = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = r
	ah = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ah
	Fn9900(m, l0, b+320, b+304)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 1 < uint64(u+-1) {
		goto g
	}
	F = *(*float64)(unsafe.Add(a, uint32(l0)))
	G = float64(0)
	if base.F64_gt(F, G)|base.F64_lt(F, G) != 1 {
		goto c
	}
e:
	m.G0 = b + 2624
	return
a:
	return
c:
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = l
	v = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	a1 = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = v
	ak = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = am
	Fn9900(m, b+448, b+272, b+256)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if i == 0 {
		goto h
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+448))
	if i != 7 {
		e = i
		g = n
		goto b
	}
	if base.I32_trunc_sat_f64_u(n) != 0 {
		e = i
		g = n
		goto b
	}
h:
	a2 = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = a2
	w = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = w
	an = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = an
	Fn10157(m, b+464, b+240, 433120, 4288848)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = at
	Fn9870(m, b+512, b+224, b+208, b+192)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	k = 0
	H = float64(0)
	x = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if x == k {
		e = k
		g = H
		goto b
	}
	if x != 7 {
		goto i
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.I32_trunc_sat_f64_u(a3) == 0 {
		e = k
		g = H
		goto b
	}
i:
	au = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = av
	Fn10157(m, b+448, b+176, 139696, 4288920)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+456))
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+448))
	e = aw
	g = a4
b:
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e
	ax = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ax
	if base.I32_wrap_i64(e) != 0 {
		goto f
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if base.I32_trunc_sat_f64_u(a5) != 0 {
		goto f
	}
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aB
	Fn10157(m, b+496, b+80, 454800, 4288992)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if aC&4294967167 != 67 {
		goto j
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aE
k:
	y = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = z
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = 4691874913269579776
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = 4691875325586440192
	Fn10143(m, b+448, 3, b+400)
	a = m.M
	B = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = C
	aH = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aJ
	Fn9870(m, b+384, b+48, b+32, b+16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b))) = aM
	Fn10015(m, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if u == 0 {
		goto c
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aj
	Q = Fn10003(m, b+288)
	a = m.M
	if Q != 0 {
		goto e
	}
	goto c
f:
	o = 0
	j = 2
	p = Fn10106(m, o, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+p))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 72
	I = base.F64_convert_i32_u(p)
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = I
	aN = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aO
	Fn9120(m, b+496, j)
	a = m.M
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+496))
	f = h + base.I32_trunc_sat_f64_u(a6)
	Z = 72
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(Z)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = I
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+528))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = a7
	aP = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(aP)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(j)
	q = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[8])))
	if q != 0 {
		goto l
	}
	aa = Fn10115(m, 473360)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(aa)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = D
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aS
	Fn9394(m, b+448, b+160, 2290488, b+144)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
m:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = l
	E = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	a8 = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = E
	aV = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aZ
	Fn9901(m, b+448, b+128, b+112, b+96)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto e
j:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	Fn9072(m, b+448, b+64)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto k
l:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(q)
	goto m
}
func Fn713(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ac, b, ad, ae, t, c, d, af, e, o, ag, u, v, w, ah, ai int32
	var x, f, aj, g, p, ak, y, z, A, al, am, B, h, an, i, q int32
	var ao, C, D, E, ap, aq, F, j, ar, k, r, as, G, H, I, at int32
	var au, J, l, av, n, s, aw, K, L, N, ax, ay, az, aA int32
	var O, aB, aC, aD, aE, aF, aG, P, Q, R, S, aH, aI, aJ, aK, aL int64
	var aM, T, U, aN, aO, aP, aQ, aR, aS, aT, aU, V, W, X, Y, aV int64
	var aW, aX, aY, aZ, a0, Z, aa, a1, a2, a3, a4, a5, a6, a7, a8, a9 int64
	var ba, bb, bc, bd, be, bf, bg, bh, bi, ab int64
	var bj, bk, bl, bm, bn, bo, bp, bq, br, bs float64
	ac = m.G0
	b = ac - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ad-(b+400)) < 131073 {
		goto b
	}
	Fn8678(m, b+400)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
b:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = O
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aC
	t = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bj = *(*float64)(unsafe.Add(a, uint32(l2)))
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aD == 7 {
		goto h
	}
	d = t
i:
	if d == 0 {
		e = t
		goto j
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = af
j:
	if e == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[9])))
	if int32(uint32(o)>>16) != e {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	u = c + ag
	v = o & 65535
	w = v << 3
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(u+v+w&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aE
	bk = *(*float64)(unsafe.Add(a, uint32(u+w+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = bk
k:
	P = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Q
	R = 4631107791820423168
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = R
	S = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = P
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aH
	Fn9870(m, b+336, b+272, b+256, b+240)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	x = 0
	bl = *(*float64)(unsafe.Add(a, uint32(l2)))
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aJ == 7 {
		goto l
	}
	f = x
m:
	if f == 0 {
		g = x
		goto n
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = aj
n:
	if g == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[10])))
	if int32(uint32(p)>>16) != g {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	y = c + ak
	z = p & 65535
	A = z << 3
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aK
	bm = *(*float64)(unsafe.Add(a, uint32(y+A+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = bm
o:
	T = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = T
	aN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aO
	Fn9881(m, b+336, b+208, b+192)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aQ
	B = 0
	bn = *(*float64)(unsafe.Add(a, uint32(l2)))
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aR == 7 {
		goto p
	}
	h = B
q:
	if h == 0 {
		i = B
		goto r
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = an
r:
	if i == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[11])))
	if int32(uint32(q)>>16) != i {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	C = c + ao
	D = q & 65535
	E = D << 3
	aS = int64(*(*uint8)(unsafe.Add(a, uint32(C+D+E&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aS
	bo = *(*float64)(unsafe.Add(a, uint32(C+E+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = bo
s:
	V = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = W
	X = 4687769474290417664
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = X
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = V
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aV
	Fn9870(m, b+336, b+160, b+144, b+128)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	F = 0
	bp = *(*float64)(unsafe.Add(a, uint32(l2)))
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aX == 7 {
		goto t
	}
	j = F
u:
	if j == 0 {
		k = F
		goto v
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = ar
v:
	if k == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[12])))
	if int32(uint32(r)>>16) != k {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	G = c + as
	H = r & 65535
	I = H << 3
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aY
	bq = *(*float64)(unsafe.Add(a, uint32(G+I+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = bq
w:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a2
	Fn9881(m, b+336, b+96, b+80)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	J = 0
	br = *(*float64)(unsafe.Add(a, uint32(l2)))
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a3 == 7 {
		goto x
	}
	l = J
y:
	if l == 0 {
		n = J
		goto z
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = av
z:
	if n == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[13])))
	if int32(uint32(s)>>16) != n {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	K = c + aw
	L = s & 65535
	N = L << 3
	a4 = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a4
	bs = *(*float64)(unsafe.Add(a, uint32(K+N+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = bs
A:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ba
	Fn10157(m, b+352, b+48, 136600, 3892272)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	bf = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bd
	Fn9870(m, b+336, b+32, b+16, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aA == 0 {
		goto B
	}
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bi
C:
	m.G0 = b + 2448
	return
a:
	return
h:
	d = base.I32_trunc_sat_f64_u(bj)
	goto i
c:
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aG
	Fn9162(m, b+336, b+288, 444056, 3891912)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto k
l:
	f = base.I32_trunc_sat_f64_u(bl)
	goto m
d:
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aM
	Fn9162(m, b+336, b+224, 444040, 3891984)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto o
p:
	h = base.I32_trunc_sat_f64_u(bn)
	goto q
e:
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aU
	Fn9162(m, b+336, b+176, 444072, 3892056)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto s
t:
	j = base.I32_trunc_sat_f64_u(bp)
	goto u
f:
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a0
	Fn9162(m, b+336, b+112, 444040, 3892128)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto w
x:
	l = base.I32_trunc_sat_f64_u(br)
	goto y
g:
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a6
	Fn9162(m, b+336, b+64, 443768, 3892200)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto A
B:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
	goto C
}
func Fn903(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var u, a, v, w, x, y, d, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O int32
	var c, P, Q, g, R, S, T, h, U, V, i, W, X, j, k, Y int64
	var Z, aa, ab, ac, ad, ae, af, l, n, ag, ah, ai, aj, ak, al, am int64
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, o int64
	var aC, aD, aE, aF, aG, aH, aI, p, aJ, aK, aL, aM, aN, aO, q, r int64
	var f, aP, aQ, e, aR, aS, aT, aU, aV, aW int64
	var aX, aY, s, t, aZ float64
	u = m.G0
	a = u - 2784
	m.G0 = a
	if 33030144 <= uint32(a+736) {
		goto b
	}
	v = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(v-(a+736)) < 131073 {
		goto b
	}
	Fn8678(m, a+736)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	c = 0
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
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = c
	P = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = Q
	Fn904(m, l0, a, a+384)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, _consts[0]))
	d = y + l1
	aX = *(*float64)(unsafe.Add(b, uint32(d)+1640))
	*(*float64)(unsafe.Add(b, uint32(a)+720)) = aX
	g = int64(*(*uint8)(unsafe.Add(b, uint32(d)+1648)))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = g
	R = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = R
	Fn10157(m, a+704, a+368, 6328, 5466696)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = T
	h = int64(*(*uint8)(unsafe.Add(b, uint32(d)+1664)))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = h
	aY = *(*float64)(unsafe.Add(b, uint32(d)+1656))
	*(*float64)(unsafe.Add(b, uint32(a)+672)) = aY
	if h != 9 {
		goto f
	}
	U = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = V
	Fn8778(m, a+512, a+272)
	b = m.M
	i = *(*int64)(unsafe.Add(b, uint32(a)+520))
	if 1 < uint64(i+-1) {
		goto g
	}
	s = *(*float64)(unsafe.Add(b, uint32(a)+512))
	t = float64(0)
	if base.F64_gt(s, t)|base.F64_lt(s, t) == 1 {
		goto c
	}
d:
	aq = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = ar
	Fn10157(m, a+624, a+160, 368, 5466912)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = av
	Fn8800(m, a+640, a+144, a+128)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
h:
	aw = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = ax
i:
	ay = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aB
	Fn10157(m, a+496, a+112, 368, 5466984)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = o
	aC = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = aC
	if o&4294967167 != 67 {
		goto j
	}
	aD = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = aE
k:
	aH = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = aI
	p = int64(*(*uint8)(unsafe.Add(b, uint32(d)+1664)))
	aZ = *(*float64)(unsafe.Add(b, uint32(d)+1656))
	*(*float64)(unsafe.Add(b, uint32(a)+592)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = p
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aJ
	Fn9896(m, a+576, a+80)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(b, uint32(a)+584))
	if aK&4294967167 != 67 {
		goto l
	}
	aL = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = aM
e:
	q = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = r
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = 4694435538411716608
	aP = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = 4694435813289623552
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = q
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = f
	Fn10143(m, a+544, 5, a+416)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = e
	aR = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a))) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aW
	Fn9876(m, a+496, a+48, a+32, a+16, a)
	b = m.M
	O = m.ExcPending
	if O == 0 {
		m.G0 = a + 2784
		return
	}
a:
	return
f:
	l = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = l
	n = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = l
	Fn10157(m, a+560, a+352, 97168, 6290448)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aj
	Fn10157(m, a+528, a+336, 368, 6290520)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ap
	Fn9870(m, a+656, a+320, a+304, a+288)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto i
c:
	j = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = j
	k = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = j
	Fn10157(m, a+608, a+240, 97168, 5466768)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = Z
	Fn10157(m, a+592, a+224, 368, 5466840)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = af
	Fn9870(m, a+640, a+208, a+192, a+176)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto h
g:
	if i == 0 {
		goto d
	}
	W = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = X
	A = Fn10003(m, a+256)
	b = m.M
	if A == 0 {
		goto d
	}
	goto c
j:
	aF = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aG
	Fn9072(m, a+496, a+96)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto k
l:
	aN = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aO
	Fn9072(m, a+496, a+64)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn985(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var u, b, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var f, j, d, J, k, K, L, N, O, P, Q, g, R, S, T int32
	var c, U, V, l, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int64
	var ai, aj, ak, al, am, an, ao, n, ap, aq, o, ar, as, at, au, av int64
	var aw, ax, ay, p, az, q, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int64
	var aK, h, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int64
	var aZ, a0 int64
	var a1, a2, a3, a4, a5, a6, a7, r, e, s, i, t float64
	u = m.G0
	b = u - 2640
	m.G0 = b
	if 33030144 <= uint32(b+576) {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(v-(b+576)) < 131073 {
		goto b
	}
	Fn8678(m, b+576)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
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
	U = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = V
	Fn10157(m, b+2624, b+384, 682440, 5194032)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	if l == 0 {
		goto c
	}
	if l != 7 {
		goto h
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	if base.I32_trunc_sat_f64_u(a1) == 0 {
		goto c
	}
h:
	W = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = X
	Fn10157(m, b+560, b+368, 682440, 5194104)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = Z
	Fn10157(m, b+544, b+352, 111736, 5194176)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ad
	Fn9886(m, l0, b+336, b+320)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
i:
	m.G0 = b + 2640
	return
a:
	return
c:
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = af
	Fn10157(m, b+560, b+304, 621704, 5194248)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ah
	Fn10157(m, b+544, b+288, 128040, 5194320)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = al
	Fn10157(m, b+512, b+272, 621704, 5194392)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = an
	Fn10157(m, b+496, b+256, 128016, 5194464)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if ao != 1 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 1
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+496))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_add(a2, float64(1))
k:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if ar != 1 {
		goto d
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if as != 1 {
		goto d
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+544))
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+432))
	if base.F64_gt(a3, a4) != 0 {
		goto e
	}
l:
	f = 0
m:
	if f != 0 {
		goto n
	}
	e = base.F64_convert_i32_u(f)
f:
	s = float64(0)
	g = base.F64_gt(e, s) | base.F64_lt(e, s) ^ 1
g:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 2
	i = base.F64_convert_i32_u(g)
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = i
	t = float64(0)
	if base.F64_gt(i, t)|base.F64_lt(i, t) != 0 {
		goto o
	}
	aN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	Fn10157(m, b+2624, b+48, 682496, 5194752)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aS
	Fn10157(m, b+528, b+32, 111736, 5194824)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	Fn9886(m, b+2624, b+16, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aY
o:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a0
	goto i
j:
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = n
	ap = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aq
	o = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = n
	Fn9558(m, b+432, b+240, b+224)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto k
p:
	if base.B2i32(h == 0) == 0 {
		goto q
	}
	g = 1
	goto g
e:
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ay
	Fn10157(m, b+2624, b+176, 268120, 5194536)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	if base.B2i32(p == 0) == 0 {
		goto r
	}
	e = float64(0)
	goto f
d:
	at = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aw
	G = Fn10149(m, b+208, b+192)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 1 {
		goto l
	}
	goto e
r:
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	f = base.B2i32(p != 7) | base.B2i32(base.I32_trunc_sat_f64_u(a5) != 0)
	goto m
n:
	a6 = *(*float64)(unsafe.Add(a, uint32(l3)))
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	Fn9120(m, b+480, 2)
	a = m.M
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	d = j + base.I32_trunc_sat_f64_u(a7)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(az)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = a6
	J = 1
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(J)
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[14])))
	if k != 0 {
		goto s
	}
	K = Fn10115(m, 682472)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(K)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	aA = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aC
	Fn9394(m, b+2624, b+160, 2439816, b+144)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
t:
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aE
	Fn10157(m, b+464, b+128, 268120, 5194608)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aG
	Fn10157(m, b+448, b+112, 244576, 5194680)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aK
	Fn977(m, b+2624, b+96, b+80)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	h = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = r
	if 1 < uint64(h+-1) {
		goto p
	}
	e = r
	goto f
s:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(k)
	goto t
q:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aM
	Q = Fn10003(m, b+64)
	a = m.M
	g = base.B2i32(Q == 0)
	goto g
}
func Fn1055(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var Q, a, R, S, k, d, l, n, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, o, e, af, f, i, ag, p, q, r, ah, ai, aj int32
	var c, ak, al, am, an, ao, ap, s, t, u, v, w, x, aq, ar, as int64
	var at, y, au, av, z, aw, ax, A, g, B, C, D, E, F, ay, az int64
	var G, aA, aB, aC, aD, j, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int64
	var aO, H, I, J, h, K, aP, aQ, aR, aS, aT, aU, aV, aW int64
	var L, N, O, P, aX, aY float64
	_ = U
	Q = m.G0
	a = Q - 2752
	m.G0 = a
	if 33030144 <= uint32(a+704) {
		goto d
	}
	R = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(R-(a+704)) < 131073 {
		goto d
	}
	Fn8678(m, a+704)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = c
	k = 0
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	l = Fn10106(m, k, 2)
	b = m.M
	n = d + l
	*(*int32)(unsafe.Add(b, uint32(n))) = k
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = 72
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+672)) = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(b, uint32(a)+688)) = base.F64_convert_i32_u(l)
	T = *(*int32)(unsafe.Add(b, _consts[15]))
	U = Fn10113(m, T+2652, l1)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = c
	V = *(*int32)(unsafe.Add(b, uint32(d+l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = c
	ak = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = c
	am = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = am
	an = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ap
	Fn1054(m, a+544, a+400, V, a+384, a+368, a+352, a+336)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(b, uint32(n)+12))
	if X == 0 {
		goto i
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = t
	u = 4681420344395825152
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = u
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = v
	Fn9303(m, a+608, a+320, a+304, -2121884290)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	w = 195
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = w
	x = 4664559333583880192
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = w
	aq = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = at
	Fn9870(m, a+672, a+288, a+272, a+256)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
j:
	aw = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = ax
	A = 4691089037333626880
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = A
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = g
	B = 0
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = g
	Fn9329(m, a+544, a+208, a+192)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = D
	E = 0
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = E
	F = 195
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = F
	ay = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = C
	Fn9898(m, a+624, a+176, a+160, a+144)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+632))
	if 1 < uint64(G+-1) {
		goto k
	}
	L = *(*float64)(unsafe.Add(b, uint32(a)+624))
	N = float64(0)
	if base.F64_gt(L, N)|base.F64_lt(L, N) != 1 {
		goto b
	}
e:
	j = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = j
	aE = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = aE
	if 1 < uint64(j+-1) {
		goto l
	}
	O = *(*float64)(unsafe.Add(b, uint32(a)+624))
	P = float64(0)
	if base.F64_gt(O, P)|base.F64_lt(O, P) != 1 {
		goto c
	}
f:
	aH = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = aK
	o = 0
	aX = *(*float64)(unsafe.Add(b, uint32(l2)))
	aL = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if aL == 7 {
		goto m
	}
	e = o
n:
	if e == 0 {
		f = o
		goto o
	}
	af = int32(*(*uint16)(unsafe.Add(b, uint32(d+e)+6)))
	f = af
o:
	if f == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(b, uint32(d+f<<2&28)+uint32(_consts[16])))
	if int32(uint32(i)>>16) != f {
		goto g
	}
	ag = *(*int32)(unsafe.Add(b, uint32(d+e)+12))
	p = d + ag
	q = i & 65535
	r = q << 3
	aM = int64(*(*uint8)(unsafe.Add(b, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = aM
	aY = *(*float64)(unsafe.Add(b, uint32(p+r+i&65528)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+544)) = aY
h:
	H = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = H
	J = 0
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = J
	h = 1
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = h
	K = 4626322717216342016
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = h
	aP = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = K
	Fn9874(m, a+592, a+80, a+64, a+48)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	aU = *(*int64)(unsafe.Add(b, uint32(l2)))
	aV = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a))) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aT
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	aj = m.ExcPending
	if aj == 0 {
		m.G0 = a + 2752
		return
	}
a:
	return
i:
	y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = y
	au = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = av
	z = 4664559333583880192
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = y
	Fn9192(m, a+672, a+240, a+224)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto j
b:
	aC = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = aD
	goto e
k:
	if G == 0 {
		goto b
	}
	aA = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aB
	ad = Fn10003(m, a+128)
	b = m.M
	if ad != 0 {
		goto e
	}
	goto b
c:
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = 4691199125935357952
	goto f
l:
	if j == 0 {
		goto c
	}
	aF = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aG
	ae = Fn10003(m, a+112)
	b = m.M
	if ae != 0 {
		goto f
	}
	goto c
m:
	e = base.I32_trunc_sat_f64_u(aX)
	goto n
g:
	aN = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aO
	Fn9162(m, a+544, a+96, 433816, 3716952)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn1130(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var P, b, Q, R, l, d, e, S, f, j, T, n, o, p, U, V int32
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, q, g, ah, h, k int32
	var ai, r, s, t, aj, ak, al, am, an, ao, ap int32
	var c, aq, ar, as, at, u, au, av, aw, v, ax, ay, az, aA, aB, aC int64
	var aD, aE, aF, aG, w, aH, aI, aJ, aK, aL, aM, aN, aO, x, y, z int64
	var A, aP, aQ, aR, aS, i, B, aT, aU, aV, aW, C, D, E, F, aX int64
	var aY, aZ, a0, G, H, I, a1, a2, J int64
	var a3, a4, a5, K, L, N, O, a6, a7, a8, a9 float64
	P = m.G0
	b = P - 2544
	m.G0 = b
	if 33030144 <= uint32(b+496) {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Q-(b+496)) < 131073 {
		goto e
	}
	Fn8678(m, b+496)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
e:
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
	l = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	a3 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aq == 7 {
		goto j
	}
	e = l
k:
	if e == 0 {
		f = l
		goto l
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = S
l:
	if f == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[17])))
	if int32(uint32(j)>>16) != f {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	n = d + T
	o = j & 65535
	p = o << 3
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(n+o+p&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ar
	a4 = *(*float64)(unsafe.Add(a, uint32(n+p+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = a4
m:
	u = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = u
	au = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = au
	if base.I32_wrap_i64(u) != 72 {
		goto n
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	V = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(a5))))
	L = base.F64_convert_i32_u(V)
o:
	if base.F64_ne(L, float64(0)) != 0 {
		goto c
	}
b:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	m.G0 = b + 2544
	return
a:
	return
j:
	e = base.I32_trunc_sat_f64_u(a3)
	goto k
f:
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = at
	Fn9162(m, b+384, b+320, 677776, 6030960)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto m
p:
	Fn10017(m, 42, 96824)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn10017(m, 42, 97192)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ax = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ay
	Fn10157(m, b+464, b+288, 626656, 6031032)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aA
	Fn10157(m, b+448, b+272, 183536, 6031104)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aC
	Fn10157(m, b+432, b+256, 593888, 6031176)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aG
	Fn9886(m, b+368, b+240, b+224)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if 1 < uint64(w+-1) {
		goto q
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+368))
	O = float64(0)
	if base.F64_gt(N, O)|base.F64_lt(N, O) == 1 {
		goto h
	}
	goto b
r:
	if base.I32_wrap_i64(v) != 1 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(K) == 0 {
		goto b
	}
	goto c
n:
	av = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aw
	Fn9872(m, b+384, b+304)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+384))
	v = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if v != 1 {
		goto r
	}
	L = K
	goto o
h:
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aK
	Fn10157(m, b+384, b+192, 626656, 6031248)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aO
	Fn10157(m, b+384, b+176, 183536, 6031320)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = x
	Fn10157(m, b+384, b+160, 593888, 6031392)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = A
	aP = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	Fn9900(m, b+416, b+144, b+128)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aS
	Fn10157(m, b+384, b+112, 677776, 6031464)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = i
	B = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = B
	if i == 0 {
		goto g
	}
	if i != 7 {
		goto s
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+448))
	if base.I32_trunc_sat_f64_u(a6) == 0 {
		goto g
	}
s:
	q = 0
	a7 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aT == 7 {
		goto t
	}
	g = q
u:
	if g == 0 {
		h = q
		goto v
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(d+g)+6)))
	h = ah
v:
	if h == 0 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(d+h<<2&28)+uint32(_consts[18])))
	if int32(uint32(k)>>16) != h {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d+g)+12))
	r = d + ai
	s = k & 65535
	t = s << 3
	aU = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aU
	a8 = *(*float64)(unsafe.Add(a, uint32(r+t+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = a8
w:
	C = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = D
	E = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = E
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	Fn9940(m, b+400, b+80, b+64)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a0
	Fn9879(m, b+384, b+48, b+32)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if G == 1 {
		goto x
	}
	if base.I32_wrap_i64(G) == 1 {
		goto d
	}
	goto b
q:
	if w == 0 {
		goto b
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aI
	ab = Fn10003(m, b+208)
	a = m.M
	if ab == 0 {
		goto b
	}
	goto h
t:
	g = base.I32_trunc_sat_f64_u(a7)
	goto u
i:
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aW
	Fn9162(m, b+384, b+96, 677776, 6031536)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto w
d:
	am = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if am == 0 {
		goto p
	}
	H = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = H
	I = 2
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = I
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a2
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn9166(m, b+384, b+16, 885016, b, 6031608, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
x:
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+384))
	if base.F64_ne(a9, float64(-1)) != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn1242(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, h, A, B, C int32
	var f, D, E, F, G, H, I, e, J, K, L, N, O, P, i, Q int64
	var R, c, S, T, U, V, j, k, W, X, Y, Z int64
	var d, l, n, o, g, p, q float64
	r = m.G0
	b = r - 2272
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-(b+208)) < 131073 {
		goto d
	}
	Fn8678(m, b+208)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = E
	Fn10157(m, b+192, b+160, 103960, 3732432)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = I
	Fn9881(m, b+2256, b+144, b+128)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	e = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = d
	if 1 < uint64(e+-1) {
		goto h
	}
	l = float64(0)
	if base.F64_gt(d, l)|base.F64_lt(d, l) == 1 {
		goto e
	}
	g = d
	c = e
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*float64)(unsafe.Add(a, uint32(l0))) = g
	if 1 < uint64(c+-1) {
		goto i
	}
	p = *(*float64)(unsafe.Add(a, uint32(l0)))
	q = float64(0)
	if base.F64_gt(p, q)|base.F64_lt(p, q) != 1 {
		goto b
	}
f:
	m.G0 = b + 2272
	return
a:
	return
e:
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	Fn10157(m, l0, b+96, 214592, 3732504)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = P
	Fn10157(m, b+176, b+80, 111736, 3732576)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if 1 < uint64(i+-1) {
		goto j
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+176))
	o = float64(0)
	h = base.F64_gt(n, o) | base.F64_lt(n, o) ^ 1
g:
	g = base.F64_convert_i32_u(h)
	c = 2
	goto c
h:
	if e == 0 {
		g = d
		c = 0
		goto c
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	w = Fn10003(m, b+112)
	a = m.M
	if w == 0 {
		g = d
		c = e
		goto c
	}
	goto e
j:
	if base.B2i32(i == 0) != 0 {
		h = 1
		goto g
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	z = Fn10003(m, b+64)
	a = m.M
	h = base.B2i32(z == 0)
	goto g
b:
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	Fn10157(m, b+2256, b+32, 97816, 3732648)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	Fn9881(m, b+2256, b+16, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	goto f
i:
	if c == 0 {
		goto b
	}
	S = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	A = Fn10003(m, b+48)
	a = m.M
	if A != 0 {
		goto f
	}
	goto b
	goto b
}
func Fn1319(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var I, b, J, K, L, N, o, f, p, q, O, P, Q, r, n, c int32
	var s, R, S, T, U, g, e, t, V, W, X, Y, Z int32
	var h, u, aa, ab, v, ac, ad, ae, af, ag, w, ah, ai, aj, ak, al int64
	var am, i, x, an, ao, ap, aq, ar, as, at, y, j, z, au, av, aw int64
	var ax, A, k, B, ay, az, aA, aB, aC, aD, aE, aF, C, aG, l, aH int64
	var aI, aJ, aK, aL, aM, aN, aO, D, d, E, F, aP, aQ, aR, aS, aT int64
	var aU int64
	var G, H, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 float64
	I = m.G0
	b = I - 2736
	m.G0 = b
	if 33030144 <= uint32(b+688) {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(J-(b+688)) < 131073 {
		goto b
	}
	Fn8678(m, b+688)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = h
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(u+-1) {
		goto f
	}
	G = *(*float64)(unsafe.Add(a, uint32(l2)))
	H = float64(0)
	if base.F64_gt(G, H)|base.F64_lt(G, H) == 1 {
		goto c
	}
d:
	Fn10017(m, 42, 840576)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	N = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if N != 0 {
		goto g
	}
	Fn9120(m, b+672, 2)
	a = m.M
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	aV = *(*float64)(unsafe.Add(a, uint32(b)+672))
	f = o + base.I32_trunc_sat_f64_u(aV)
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 0
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[19])))
	if q != 0 {
		goto h
	}
	O = Fn10115(m, 840552)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(O)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = v
	ac = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ae
	Fn9394(m, b+640, b+432, 2536872, b+416)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
i:
	af = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(l4))) = ag
g:
	w = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if w == 0 {
		goto e
	}
	if w != 7 {
		goto j
	}
	aW = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(aW) == 0 {
		goto e
	}
j:
	ah = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ai
	Fn10157(m, b+640, b+400, 536488, 5848296)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ak
	r = 0
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	c = n + l1
	al = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = al
	aX = *(*float64)(unsafe.Add(a, uint32(c)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = aX
	am = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = am
	aY = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[21])))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = aY
	s = Fn10106(m, r, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n+s))) = r
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = i
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(s)
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = i
	an = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = x
	at = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = at
	Fn9933(m, b+640, b+384, b+368, b+352, b+336, b+320)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(c)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = aZ
	y = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = y
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = j
	z = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[22]))))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = z
	a0 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = j
	au = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = z
	ax = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ax
	Fn9876(m, b+544, b+304, b+288, b+272, b+256)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(c)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = a1
	A = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = A
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = k
	B = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = B
	a2 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[25])))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = k
	ay = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = B
	aB = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aB
	Fn9876(m, b+544, b+240, b+224, b+208, b+192)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aC
	a3 = *(*float64)(unsafe.Add(a, uint32(c)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = a3
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aD
	a4 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[25])))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = a4
	U = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	g = Fn10049(m, U, 72)
	a = m.M
	e = n + g
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g + 16
	t = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	aE = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aF
	Fn10109(m, g, t, b+176)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = -2243003720663040
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(g)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	aG = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aG
	Fn8761(m, b+608, b+160)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	aH = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aK = *(*int64)(unsafe.Add(a, uint32(l3)))
	aL = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aJ
	aN = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aO
	Fn9933(m, b+544, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(c)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = a5
	D = int64(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = D
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	F = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[22]))))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = F
	a6 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	aP = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	Fn9933(m, b+544, b+64, b+48, b+32, b+16, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aU
	m.G0 = b + 2736
	return
f:
	if u == 0 {
		goto d
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ab
	L = Fn10003(m, b+448)
	a = m.M
	if L == 0 {
		goto d
	}
	goto c
h:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(q)
	goto i
e:
	Fn10017(m, 42, 96968)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1431(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ac, b, ad, ae, t, c, d, af, e, o, ag, u, v, w, ah, ai int32
	var x, f, aj, g, p, ak, y, z, A, al, am, B, h, an, i, q int32
	var ao, C, D, E, ap, aq, F, j, ar, k, r, as, G, H, I, at int32
	var au, J, l, av, n, s, aw, K, L, N, ax, ay, az, aA int32
	var O, aB, aC, aD, aE, aF, aG, P, Q, R, S, aH, aI, aJ, aK, aL int64
	var aM, T, U, aN, aO, aP, aQ, aR, aS, aT, aU, V, W, X, Y, aV int64
	var aW, aX, aY, aZ, a0, Z, aa, a1, a2, a3, a4, a5, a6, a7, a8, a9 int64
	var ba, bb, bc, bd, be, bf, bg, bh, bi, ab int64
	var bj, bk, bl, bm, bn, bo, bp, bq, br, bs float64
	ac = m.G0
	b = ac - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ad-(b+400)) < 131073 {
		goto b
	}
	Fn8678(m, b+400)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
b:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = O
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aC
	t = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bj = *(*float64)(unsafe.Add(a, uint32(l2)))
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aD == 7 {
		goto h
	}
	d = t
i:
	if d == 0 {
		e = t
		goto j
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = af
j:
	if e == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[27])))
	if int32(uint32(o)>>16) != e {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	u = c + ag
	v = o & 65535
	w = v << 3
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(u+v+w&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aE
	bk = *(*float64)(unsafe.Add(a, uint32(u+w+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = bk
k:
	P = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Q
	R = 4631107791820423168
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = R
	S = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = P
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aH
	Fn9870(m, b+336, b+272, b+256, b+240)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	x = 0
	bl = *(*float64)(unsafe.Add(a, uint32(l2)))
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aJ == 7 {
		goto l
	}
	f = x
m:
	if f == 0 {
		g = x
		goto n
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = aj
n:
	if g == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[28])))
	if int32(uint32(p)>>16) != g {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	y = c + ak
	z = p & 65535
	A = z << 3
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aK
	bm = *(*float64)(unsafe.Add(a, uint32(y+A+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = bm
o:
	T = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = T
	aN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aO
	Fn9881(m, b+336, b+208, b+192)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aQ
	B = 0
	bn = *(*float64)(unsafe.Add(a, uint32(l2)))
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aR == 7 {
		goto p
	}
	h = B
q:
	if h == 0 {
		i = B
		goto r
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = an
r:
	if i == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[29])))
	if int32(uint32(q)>>16) != i {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	C = c + ao
	D = q & 65535
	E = D << 3
	aS = int64(*(*uint8)(unsafe.Add(a, uint32(C+D+E&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aS
	bo = *(*float64)(unsafe.Add(a, uint32(C+E+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = bo
s:
	V = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = W
	X = 4687769474290417664
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = X
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = V
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aV
	Fn9870(m, b+336, b+160, b+144, b+128)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	F = 0
	bp = *(*float64)(unsafe.Add(a, uint32(l2)))
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aX == 7 {
		goto t
	}
	j = F
u:
	if j == 0 {
		k = F
		goto v
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = ar
v:
	if k == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[30])))
	if int32(uint32(r)>>16) != k {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	G = c + as
	H = r & 65535
	I = H << 3
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aY
	bq = *(*float64)(unsafe.Add(a, uint32(G+I+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = bq
w:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a2
	Fn9881(m, b+336, b+96, b+80)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	J = 0
	br = *(*float64)(unsafe.Add(a, uint32(l2)))
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a3 == 7 {
		goto x
	}
	l = J
y:
	if l == 0 {
		n = J
		goto z
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = av
z:
	if n == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[31])))
	if int32(uint32(s)>>16) != n {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	K = c + aw
	L = s & 65535
	N = L << 3
	a4 = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a4
	bs = *(*float64)(unsafe.Add(a, uint32(K+N+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = bs
A:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ba
	Fn10157(m, b+352, b+48, 147544, 3899544)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	bf = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bd
	Fn9870(m, b+336, b+32, b+16, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aA == 0 {
		goto B
	}
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bi
C:
	m.G0 = b + 2448
	return
a:
	return
h:
	d = base.I32_trunc_sat_f64_u(bj)
	goto i
c:
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aG
	Fn9162(m, b+336, b+288, 444056, 3899184)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto k
l:
	f = base.I32_trunc_sat_f64_u(bl)
	goto m
d:
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aM
	Fn9162(m, b+336, b+224, 444040, 3899256)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto o
p:
	h = base.I32_trunc_sat_f64_u(bn)
	goto q
e:
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aU
	Fn9162(m, b+336, b+176, 444072, 3899328)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto s
t:
	j = base.I32_trunc_sat_f64_u(bp)
	goto u
f:
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a0
	Fn9162(m, b+336, b+112, 444040, 3899400)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto w
x:
	l = base.I32_trunc_sat_f64_u(br)
	goto y
g:
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a6
	Fn9162(m, b+336, b+64, 443768, 3899472)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto A
B:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
	goto C
}
func Fn1793(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var L, a, N, O, P, j, Q, R, t, k, u, i, v, n, S, T int32
	var w, U, V, W, X, x, y, e, z, o, Y, Z, aa, A, ab, ac int32
	var ad, ae, af, ag, B, C, ah, ai int32
	var c, D, aj, ak, al, am, an, ao, f, ap, p, E, aq, ar, g, as int64
	var at, au, av, aw, h, ax, q, F, ay, az, r, aA, aB, aC, aD, aE int64
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU int64
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, l, G, a4, a5 int64
	var a6, a7, H, a8, d, a9, ba, bb, I, bc, s, J, K float64
	L = m.G0
	a = L - 2592
	m.G0 = a
	if 33030144 <= uint32(a+544) {
		goto h
	}
	N = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(N-(a+544)) < 131073 {
		goto h
	}
	Fn8678(m, a+544)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
h:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = c
	D = 7
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = c
	Fn9311(m, l0, a+352, a+336)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = ak
	j = *(*int32)(unsafe.Add(b, _consts[0]))
i:
	al = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = am
	Fn10157(m, a+512, a+320, 430656, 3736032)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ao
	Fn9551(m, a+416, a+304)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	a6 = *(*float64)(unsafe.Add(b, uint32(a)+416))
	t = base.I32_trunc_sat_f64_u(a6)
	k = j + t
	u = *(*int32)(unsafe.Add(b, uint32(k)))
	if u < 1 {
		goto n
	}
	i = 0
	v = u
	n = j
o:
	if uint32(v) <= uint32(i) {
		goto b
	}
	S = *(*int32)(unsafe.Add(b, uint32(k)+8))
	if uint32(S) <= uint32(i) {
		goto b
	}
	T = *(*int32)(unsafe.Add(b, uint32(k)+4))
	f = *(*int64)(unsafe.Add(b, uint32(n+T)))
	if f == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(f) {
		goto p
	}
	d = base.F64_reinterpret_i64(f)
	g = 1
j:
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = g
	*(*float64)(unsafe.Add(b, uint32(a)+496)) = d
	as = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = as
	at = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = g
	Fn8774(m, a+384, a+272, a+256)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(b, uint32(a)+392))
	if W != 2 {
		goto d
	}
	a9 = *(*float64)(unsafe.Add(b, uint32(a)+384))
	if base.I32_trunc_sat_f64_u(a9) != 0 {
		goto d
	}
	av = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aw
	Fn10157(m, a+480, a+240, 430656, 3736104)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(a)+488))
	if x != 72 {
		goto q
	}
	if g != 1 {
		goto e
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto k
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto k
	}
	e = base.I32_trunc_sat_f64_u(d)
r:
	if 2147483646 < uint32(e) {
		goto l
	}
	if base.F64_ne(d, base.F64_convert_i32_u(e)) != 0 {
		goto l
	}
	ba = *(*float64)(unsafe.Add(b, uint32(a)+480))
	z = base.I32_trunc_sat_f64_u(ba)
	o = j + z
	Y = *(*int32)(unsafe.Add(b, uint32(o)))
	if uint32(Y) <= uint32(e) {
		goto c
	}
	Z = *(*int32)(unsafe.Add(b, uint32(o)+8))
	if uint32(Z) <= uint32(e) {
		goto c
	}
	aa = *(*int32)(unsafe.Add(b, uint32(o)+4))
	h = *(*int64)(unsafe.Add(b, uint32(j+aa+e<<3)))
	if h == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(h) {
		goto s
	}
	r = 1
	s = base.F64_reinterpret_i64(h)
m:
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = r
	*(*float64)(unsafe.Add(b, uint32(a)+464)) = s
f:
	if base.I32_wrap_i64(g) != 1 {
		goto t
	}
	aQ = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aV
	Fn9292(m, a+416, a+64, a+48, a+32)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
d:
	B = i + 1
	C = *(*int32)(unsafe.Add(b, uint32(k)))
	if B < C {
		i = B
		v = C
		n = n + 8
		goto o
	}
n:
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = a3
	Fn10157(m, a+416, a+16, 317016, 3736176)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = l
	G = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = l
	if 1 < uint64(l+-1) {
		goto u
	}
	J = *(*float64)(unsafe.Add(b, uint32(a)+512))
	K = float64(0)
	if base.F64_gt(J, K)|base.F64_lt(J, K) == 1 {
		goto i
	}
g:
	m.G0 = a + 2592
	return
a:
	return
b:
	*(*float64)(unsafe.Add(b, uint32(a)+400)) = base.F64_convert_i32_u(t)
	E = 72
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = E
	aq = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = aq
	Fn9424(m, a+416, a+288, i)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(b, uint32(a)+424))
	a8 = *(*float64)(unsafe.Add(b, uint32(a)+416))
	d = a8
	g = ar
	goto j
p:
	if f&4398046511104 == 0 {
		goto v
	}
	w = a + 416
	*(*int64)(unsafe.Add(b, uint32(w)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(w))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	ap = *(*int64)(unsafe.Add(b, uint32(a)+424))
	a7 = *(*float64)(unsafe.Add(b, uint32(a)+416))
	H = a7
	p = ap
w:
	if base.I32_wrap_i64(p) != 0 {
		d = H
		g = p
		goto j
	}
	goto b
v:
	H = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	p = int64(uint64(f)>>43) & 255
	goto w
e:
	aK = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = aN
	Fn9878(m, a+416, a+192, a+176)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = aP
	goto f
q:
	if x&-129 != 67 {
		goto e
	}
	if g != 1 {
		goto e
	}
	aE = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aH
	Fn9060(m, a+416, a+224, a+208)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = aJ
	goto f
k:
	if base.F64_gt(d, float64(0)) != 0 {
		goto x
	}
	y = 0
y:
	e = y
	goto r
x:
	y = -1
	goto y
l:
	aA = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aD
	Fn9878(m, a+464, a+160, a+144)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto f
c:
	*(*float64)(unsafe.Add(b, uint32(a)+368)) = base.F64_convert_i32_u(z)
	F = 72
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = F
	ay = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = ay
	Fn9424(m, a+416, a+128, e)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(b, uint32(a)+424))
	bc = *(*float64)(unsafe.Add(b, uint32(a)+416))
	r = az
	s = bc
	goto m
s:
	if h&4398046511104 == 0 {
		goto z
	}
	A = a + 416
	*(*int64)(unsafe.Add(b, uint32(A)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(A))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
	ax = *(*int64)(unsafe.Add(b, uint32(a)+424))
	bb = *(*float64)(unsafe.Add(b, uint32(a)+416))
	q = ax
	I = bb
A:
	if base.I32_wrap_i64(q) != 0 {
		r = q
		s = I
		goto m
	}
	goto c
z:
	q = int64(uint64(h)>>43) & 255
	I = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto A
t:
	aW = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = a1
	Fn9292(m, a+416, a+112, a+96, a+80)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto d
u:
	if l == 0 {
		goto g
	}
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a))) = a5
	ai = Fn10003(m, a)
	b = m.M
	if ai != 0 {
		goto i
	}
	goto g
	goto g
}
func Fn1995(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, b, G, H, d, i, I, h, J, K, L, N, O, k, P, Q int32
	var R, S, l, j, T, n, e, o, p, U, V, q, c, W, X, r int32
	var Y, Z, aa, ab, ac, ad, ae int32
	var f, s, t, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, u int64
	var ar, as, v, at, au, av, aw, ax, ay, az, w, x, y, z, aA, aB int64
	var aC, aD, A, aE, aF, aG, aH, aI, B, aJ, aK, aL, aM, aN, aO, aP int64
	var aQ, aR, aS, aT, C, g, aU, aV, aW int64
	var aX, aY, aZ, a0, a1, D, a2, a3, a4, a5, E float64
	F = m.G0
	b = F - 2752
	m.G0 = b
	if 33030144 <= uint32(b+704) {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(G-(b+704)) < 131073 {
		goto b
	}
	Fn8678(m, b+704)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = f
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	i = d + l1
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	h = d + I
	aX = *(*float64)(unsafe.Add(a, uint32(h)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = aX
	s = int64(*(*uint8)(unsafe.Add(a, uint32(h)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = s
	t = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[32]))))
	aY = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[33])))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = s
	af = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = t
	ai = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ag
	Fn9876(m, b+624, b+384, b+368, b+352, b+336)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ak
	Fn10157(m, b+608, b+320, 183536, 6060408)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = am
	Fn10157(m, b+592, b+304, 111736, 6060480)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aq
	Fn9900(m, b+688, b+288, b+272)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	k = d + O
	aZ = *(*float64)(unsafe.Add(a, uint32(k)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = aZ
	u = int64(*(*uint8)(unsafe.Add(a, uint32(k)+1120)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = u
	ar = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ar
	Fn10157(m, b+528, b+256, 487464, 6060552)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = as
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+528))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = a0
	v = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if base.B2i32(v == 0) == 0 {
		goto c
	}
	D = float64(0)
d:
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(l1)
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = au
	Fn1976(m, b+608, Q, b+240)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if av&4294967167 != 67 {
		goto e
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ax
f:
	w = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = x
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = y
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = z
	l = b + 528
	Fn10143(m, l, 3, b+480)
	a = m.M
	aA = *(*int64)(unsafe.Add(a, uint32(b)+536))
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+528))
	j = Fn10106(m, 0, 2)
	a = m.M
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aC
	Fn10157(m, l, b+208, 128032, 6060624)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+528))
	aD = *(*int64)(unsafe.Add(a, uint32(b)+536))
	n = 3
	Fn9120(m, b+576, n)
	a = m.M
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+576))
	e = d + base.I32_trunc_sat_f64_u(a4)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(aD)
	o = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = a3
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 4695874592974045184
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(n)
	p = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[34])))
	if p != 0 {
		goto g
	}
	U = Fn10115(m, 887976)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(U)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	aE = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aG
	Fn9394(m, b+528, b+192, 2601888, b+176)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
h:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aI
	Fn10112(m, j, 0, b+160)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+j))) = 1
	q = 4
	Fn9120(m, b+560, q)
	a = m.M
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+560))
	c = d + base.I32_trunc_sat_f64_u(a5)
	W = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(W)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(aA)
	X = 1864
	*(*uint16)(unsafe.Add(a, uint32(c)+18)) = uint16(X)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = a2
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4695873974498754560
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = base.F64_convert_i32_u(j)
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(q)
	r = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[35])))
	if r != 0 {
		goto i
	}
	Y = Fn10115(m, 888016)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(Y)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aL
	Fn9394(m, b+528, b+144, 2601960, b+128)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
j:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aT
	Fn9876(m, b+528, b+112, b+96, b+80, b+64)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, _consts[36]))
	if ab != 0 {
		E = float64(87744)
		goto k
	}
	ac = Fn9340(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	E = base.F64_convert_i32_u(ac)
k:
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = E
	C = 6
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = C
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	aU = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	aW = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aW
	Fn9128(m, l0, b+48, b+32, b+16, b)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		m.G0 = b + 2752
		return
	}
a:
	return
c:
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+688))
	D = base.F64_convert_i32_u(base.B2i32(v != 7) | base.B2i32(base.I32_trunc_sat_f64_u(a1) != 0))
	goto d
e:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = az
	Fn9072(m, b+528, b+224)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(p)
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(r)
	goto j
}
func Fn2074(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var z, b, A, B, f, g, h, C, D, j, E, F, k, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, l, T, U, V, W int32
	var c, n, o, p, X, Y, q, Z, aa, i, ab, ac, ad, ae, af, ag int64
	var ah, ai, d, aj, ak, al, am, an, ao, ap, aq, r, ar, as, at, au int64
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, e, aJ int64
	var aK, aL, aM, aN, aO, aP, aQ, s, aR, aS, aT, t, u, aU, aV, aW int64
	var aX, aY, aZ, a0, a1, a2, a3 int64
	var a4, v, w, a5, x, y, a6 float64
	z = m.G0
	b = z - 2768
	m.G0 = b
	if 33030144 <= uint32(b+720) {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(A-(b+720)) < 131073 {
		goto d
	}
	Fn8678(m, b+720)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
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
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	g = Fn10114(m, l1, 1)
	a = m.M
	h = f + g
	a4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = a4
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(n)
	if uint32(base.I32_wrap_i64(n)) < 3 {
		goto j
	}
	Fn10056(m, g)
	a = m.M
j:
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = o
	p = 4624070917402656768
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = p
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = o
	Fn9906(m, b+592, b+480, b+464)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if 1 < uint64(q+-1) {
		goto k
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+592))
	w = float64(0)
	if base.F64_gt(v, w)|base.F64_lt(v, w) == 1 {
		goto e
	}
f:
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	l = f + S
	a6 = *(*float64)(unsafe.Add(a, uint32(l)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = a6
	s = int64(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s
	aR = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aR
	Fn10157(m, b+688, b+112, 376, 3614784)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aT
	Fn8763(m, b+512, b+96)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = t
	u = 4688571155706019840
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	aU = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aX
	Fn9218(m, b+672, b+80, b+64, b+48)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a3
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
l:
	m.G0 = b + 2768
	return
a:
	return
e:
	i = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if i == 0 {
		goto g
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(l3)))
	j = base.I32_trunc_sat_f64_u(a5)
	if i != 7 {
		goto m
	}
	if j == 0 {
		goto g
	}
m:
	E = *(*int32)(unsafe.Add(a, _consts[15]))
	F = Fn10113(m, E+2430, g)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(F)
	k = base.I32_wrap_i64(i)
	if k == 81 {
		goto n
	}
	if k != 72 {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(f+j)+12))
	if G == 0 {
		goto p
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ac
	Fn10157(m, b+656, b+288, 269488, 3614712)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	ah = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = af
	Fn9870(m, b+672, b+272, b+256, b+240)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
q:
	an = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ao
h:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aQ
	goto l
k:
	if q == 0 {
		goto f
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aa
	D = Fn10003(m, b+448)
	a = m.M
	if D == 0 {
		goto f
	}
	goto e
i:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aO
	goto h
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	Fn9051(m, b+640, b+336, b+320, b+304)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto i
g:
	Fn10017(m, 42, 97192)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aC
	Fn10157(m, b+624, b+176, 269488, 6209016)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	aH = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aF
	Fn9870(m, b+688, b+160, b+144, b+128)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto h
n:
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aq
	Fn8778(m, b+544, b+432)
	a = m.M
	r = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if 1 < uint64(r+-1) {
		goto r
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+544))
	y = float64(0)
	if base.F64_gt(x, y)|base.F64_lt(x, y) == 1 {
		goto c
	}
	goto b
p:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	Fn9187(m, b+672, b+224, b+208, b+192)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto q
c:
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = au
	Fn10157(m, b+608, b+400, 269488, 6208944)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	az = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ax
	Fn9870(m, b+640, b+384, b+368, b+352)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto i
r:
	if r == 0 {
		goto b
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = as
	K = Fn10003(m, b+416)
	a = m.M
	if K == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn2256(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var V, b, W, X, g, e, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int32
	var ai, aj, ak, al, am, an, ao, ap, aq int32
	var f, h, i, d, j, c float64
	var k, l, n, ar, as, o, p, at, au, q, r, av, aw, s, t, ax int64
	var ay, u, v, az, aA, w, x, aB, aC, y, z, aD, aE, A, B, aF int64
	var aG, C, D, aH, aI, E, F, aJ, aK, G, H, aL, aM, I, J, aN int64
	var aO, K, L, aP, aQ, N, O, aR, aS, P, Q, aT, aU, R, S, aV int64
	var aW, T, U, aX, aY int64
	_, _ = Y, Z
	V = m.G0
	b = V - 2864
	m.G0 = b
	if 33030144 <= uint32(b+816) {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(W-(b+816)) < 131073 {
		goto c
	}
	Fn8678(m, b+816)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto d
	}
c:
	f = *(*float64)(unsafe.Add(a, uint32(l1)))
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if k != 1 {
		goto e
	}
	h = float64(1)
	if base.F64_eq(f, float64(9)) != 0 {
		c = h
		goto a
	}
	if base.F64_eq(f, float64(11)) != 0 {
		c = h
		goto a
	}
	if base.F64_eq(f, float64(12)) != 0 {
		c = h
		goto a
	}
	if base.F64_ne(f, float64(32)) != 0 {
		goto b
	}
	c = h
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 2864
	return
d:
	return
b:
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = l
	n = 4639833516098453504
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = n
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = l
	d = float64(1)
	aa = Fn10154(m, b+528, b+512)
	a = m.M
	if aa != 0 {
		c = d
		goto a
	}
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = o
	p = 4663055201677082624
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = p
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = o
	ab = Fn10154(m, b+496, b+480)
	a = m.M
	if ab != 0 {
		c = d
		goto a
	}
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = q
	r = 4665729213955833856
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = r
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = q
	ac = Fn10154(m, b+464, b+448)
	a = m.M
	if ac != 0 {
		c = d
		goto a
	}
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = s
	t = 4665729763711647744
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = t
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = s
	ad = Fn10154(m, b+432, b+416)
	a = m.M
	if ad != 0 {
		c = d
		goto a
	}
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = u
	v = 4665730313467461632
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = v
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = u
	ae = Fn10154(m, b+400, b+384)
	a = m.M
	if ae != 0 {
		c = d
		goto a
	}
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = w
	x = 4665730863223275520
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = x
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = w
	af = Fn10154(m, b+368, b+352)
	a = m.M
	if af != 0 {
		c = d
		goto a
	}
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = y
	z = 4665731412979089408
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = z
	aD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = y
	ag = Fn10154(m, b+336, b+320)
	a = m.M
	if ag != 0 {
		c = d
		goto a
	}
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = A
	B = 4665731962734903296
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = B
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = A
	ah = Fn10154(m, b+304, b+288)
	a = m.M
	if ah != 0 {
		c = d
		goto a
	}
	C = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = C
	D = 4665732512490717184
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = D
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = C
	ai = Fn10154(m, b+272, b+256)
	a = m.M
	if ai != 0 {
		c = d
		goto a
	}
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = E
	F = 4665733062246531072
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = F
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	aj = Fn10154(m, b+240, b+224)
	a = m.M
	if aj != 0 {
		c = d
		goto a
	}
	G = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = G
	H = 4665733612002344960
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = H
	aL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = G
	ak = Fn10154(m, b+208, b+192)
	a = m.M
	if ak != 0 {
		c = d
		goto a
	}
	I = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = I
	J = 4665734161758158848
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = J
	aN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = I
	al = Fn10154(m, b+176, b+160)
	a = m.M
	if al != 0 {
		c = d
		goto a
	}
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = K
	L = 4665734711513972736
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = L
	aP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	am = Fn10154(m, b+144, b+128)
	a = m.M
	if am != 0 {
		c = d
		goto a
	}
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = N
	O = 4665755052479086592
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = O
	aR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	an = Fn10154(m, b+112, b+96)
	a = m.M
	if an != 0 {
		c = d
		goto a
	}
	P = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = P
	Q = 4665781440758153216
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = Q
	aT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	ao = Fn10154(m, b+80, b+64)
	a = m.M
	if ao != 0 {
		c = d
		goto a
	}
	R = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = R
	S = 4667981013769519104
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = S
	aV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	ap = Fn10154(m, b+48, b+32)
	a = m.M
	if ap != 0 {
		c = d
		goto a
	}
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = T
	U = 4679204691026903040
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = U
	aX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aY
	*(*int64)(unsafe.Add(a, uint32(b))) = U
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	aq = Fn10154(m, b+16, b)
	a = m.M
	if aq != 0 {
		goto f
	}
	j = float64(0)
g:
	c = j
	goto a
e:
	g = base.I32_trunc_sat_f64_u(f)
	i = float64(1)
	e = base.I32_wrap_i64(k)
	Y = base.B2i32(e != 1)
	if e != 1 {
		goto h
	}
	if g == 9 {
		c = i
		goto a
	}
h:
	if e != 1 {
		goto i
	}
	if g == 11 {
		c = i
		goto a
	}
i:
	Z = base.B2i32(e != 1)
	if e != 1 {
		goto j
	}
	if g == 12 {
		c = i
		goto a
	}
j:
	if e != 1 {
		goto b
	}
	if g == 32 {
		c = i
		goto a
	}
	goto b
f:
	j = float64(1)
	goto g
}
func Fn2345(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var s, b, t, u, v, w, x, y, e, d, z, A, B, C, D, E int32
	var F, G, H, I, J, K, L, N, O, P, Q, R, S int32
	var c, T, U, V, W, X, Y, Z, aa, ab, f, ac, ad, ae, g, h int64
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int64
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int64
	var i, j, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, k, aV, aW, aX int64
	var aY, aZ, a0, a1, a2, l, n, a3, a4, a5, a6, o, p, a7, a8, a9 int64
	var ba int64
	var q, r, bb, bc, bd, be float64
	s = m.G0
	b = s - 2656
	m.G0 = b
	if 33030144 <= uint32(b+608) {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(t-(b+608)) < 131073 {
		goto d
	}
	Fn8678(m, b+608)
	a = m.M
	u = m.ExcPending
	if u != 0 {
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
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = U
	Fn10157(m, l0, b+480, 427392, 4811928)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Y
	Fn9900(m, b+592, b+464, b+448)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aa
	Fn10157(m, b+576, b+432, 427392, 4812000)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	f = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = f
	ac = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ae
	Fn9900(m, b+576, b+416, b+400)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
e:
	q = *(*float64)(unsafe.Add(a, uint32(b)+592))
	g = *(*int64)(unsafe.Add(a, uint32(b)+584))
	r = *(*float64)(unsafe.Add(a, uint32(b)+576))
	h = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if h != 1 {
		goto k
	}
	if g != 1 {
		goto b
	}
	if base.F64_ne(q, r) != 0 {
		goto b
	}
c:
	an = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ao
	Fn10157(m, b+496, b+320, 111736, 4812648)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		ap = *(*int64)(unsafe.Add(a, uint32(b)+504))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
		aq = *(*int64)(unsafe.Add(a, uint32(b)+496))
		*(*int64)(unsafe.Add(a, uint32(l0))) = aq
		m.G0 = b + 2656
		return
	}
a:
	return
b:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = as
	Fn10157(m, b+496, b+304, 45288, 4812072)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aw
	Fn10157(m, b+560, b+288, 45288, 4812144)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if ax != 1 {
		goto f
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if ay != 1 {
		goto f
	}
	bb = *(*float64)(unsafe.Add(a, uint32(l0)))
	bc = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if base.F64_gt(bb, bc) != 0 {
		goto g
	}
h:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aQ
	Fn10157(m, b+496, b+240, 45288, 4812360)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aU
	Fn10157(m, b+496, b+224, 45288, 4812432)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = k
	aV = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if aW != 1 {
		goto i
	}
	if k != 1 {
		goto i
	}
	bd = *(*float64)(unsafe.Add(a, uint32(l0)))
	be = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if base.F64_gt(bd, be) == 0 {
		goto e
	}
j:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a2
	Fn10157(m, b+496, b+176, 111736, 4812504)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = n
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	Fn9900(m, b+512, b+160, b+144)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a6
	Fn10157(m, b+496, b+128, 427392, 4812576)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a8
	Fn9900(m, b+496, b+112, b+96)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ba
	goto h
k:
	e = base.I32_wrap_i64(g)
	d = base.I32_wrap_i64(h)
	if d&-129 != 67 {
		goto l
	}
	if e&-129 == 67 {
		goto m
	}
l:
	if d != e {
		goto b
	}
	if d != 4 {
		goto n
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ai
	z = Fn10146(m, b+384, b+368)
	a = m.M
	if z != 0 {
		goto b
	}
	goto c
n:
	if base.I32_trunc_sat_f64_u(q) != base.I32_trunc_sat_f64_u(r) {
		goto b
	}
	goto c
m:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = am
	A = Fn10130(m, b+352, b+336)
	a = m.M
	if A != 0 {
		goto c
	}
	goto b
g:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aE
	Fn10157(m, b+528, b+80, 111736, 4812216)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aI
	Fn9900(m, b+544, b+64, b+48)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aK
	Fn10157(m, b+496, b+32, 427392, 4812288)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = i
	j = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	aL = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b))) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aM
	Fn9900(m, b+496, b+16, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aO
	goto b
f:
	az = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aC
	E = Fn10149(m, b+272, b+256)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 1 {
		goto h
	}
	goto g
i:
	aX = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a0
	N = Fn10149(m, b+208, b+192)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 1 {
		goto e
	}
	goto j
	goto j
}
func Fn2373(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var G, b, H, I, f, J, K, L, N, O, P, Q, R, S, T, U int32
	var V, W, X, Y, Z, aa, d, ab, ac int32
	var c, g, h, ad, ae, e, af, ag, ah, ai, aj, ak, al, am, an, i int64
	var ao, ap, aq, ar, as, at, au, av, j, aw, ax, ay, az, k, l, n int64
	var aA, aB, aC, aD, o, p, aE, aF, q, aG, aH, aI, aJ, r, s, aK int64
	var aL, aM, aN, aO, aP, aQ, aR, t, aS, aT, aU, aV, aW, aX, aY, aZ int64
	var a0, a1, u, v int64
	var w, a2, x, y, z, A, B, C, D, E, F float64
	G = m.G0
	b = G - 2640
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(H-(b+592)) < 131073 {
		goto h
	}
	Fn8678(m, b+592)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
h:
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
	w = *(*float64)(unsafe.Add(a, uint32(l1)))
	g = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	a2 = *(*float64)(unsafe.Add(a, uint32(l3)))
	h = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	f = base.I32_wrap_i64(h)
l:
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ae
	Fn10157(m, b+560, b+400, 428544, 4038216)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = e
	af = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = af
	if 1 < uint64(e+-1) {
		goto m
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+560))
	y = float64(0)
	if base.F64_gt(x, y)|base.F64_lt(x, y) == 1 {
		goto i
	}
j:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
d:
	m.G0 = b + 2640
	return
a:
	return
n:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	goto d
i:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aj
	Fn10157(m, b+544, b+368, 104192, 4038288)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = an
	Fn9881(m, b+480, b+352, b+336)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if 1 < uint64(i+-1) {
		goto o
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+480))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) != 1 {
		goto e
	}
f:
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = az
	Fn10157(m, b+448, b+240, 130592, 4038432)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = k
	T = Fn10129(m, b+224, 97168, 4)
	a = m.M
	if T == 0 {
		goto p
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	goto d
m:
	if e == 0 {
		goto j
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ah
	K = Fn10003(m, b+384)
	a = m.M
	if K == 0 {
		goto j
	}
	goto i
g:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aD
	Fn10157(m, b+448, b+208, 103912, 4038504)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	aE = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aF
	Fn9881(m, b+432, b+192, b+176)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if 1 < uint64(q+-1) {
		goto q
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+432))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) == 1 {
		goto k
	}
c:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l2))) = a1
	goto l
e:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ar
	Fn10157(m, b+528, b+304, 99504, 4038360)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = av
	Fn9881(m, b+464, b+288, b+272)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if 1 < uint64(j+-1) {
		goto r
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+464))
	C = float64(0)
	if base.F64_gt(B, C)|base.F64_lt(B, C) == 1 {
		goto f
	}
	goto g
o:
	if i == 0 {
		goto e
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ap
	O = Fn10003(m, b+320)
	a = m.M
	if O != 0 {
		goto f
	}
	goto e
r:
	if j == 0 {
		goto g
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ax
	R = Fn10003(m, b+256)
	a = m.M
	if R == 0 {
		goto g
	}
	goto f
p:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aB
	goto d
b:
	goto n
k:
	if g == 0 {
		goto b
	}
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(a2) != 0)^1 != 0 {
		goto b
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aJ
	Fn10157(m, b+448, b+144, 428544, 4038576)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = r
	Fn10157(m, b+512, b+128, 268120, 4038648)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aL
	Fn10157(m, b+496, b+112, 433120, 4038720)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aR
	Fn9870(m, b+416, b+96, b+80, b+64)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+416))
	t = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if t != 1 {
		goto s
	}
	if h != 1 {
		goto b
	}
	if base.F64_ne(F, w) != 0 {
		goto b
	}
	goto c
q:
	if q == 0 {
		goto c
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aH
	W = Fn10003(m, b+160)
	a = m.M
	if W == 0 {
		goto c
	}
	goto k
s:
	d = base.I32_wrap_i64(t)
	if d&-129 != 67 {
		goto t
	}
	if f&-129 == 67 {
		goto u
	}
t:
	if d != f {
		goto b
	}
	if d != 4 {
		goto v
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aV
	ab = Fn10146(m, b+48, b+32)
	a = m.M
	if ab != 0 {
		goto b
	}
	goto c
v:
	if base.I32_trunc_sat_f64_u(F) != base.I32_trunc_sat_f64_u(w) {
		goto b
	}
	goto c
u:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aZ
	ac = Fn10130(m, b+16, b)
	a = m.M
	if ac != 0 {
		goto c
	}
	goto b
	goto b
}
func Fn3241(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var C, b, D, E, e, f, d, j, F, k, l, G, n, o, H, I int32
	var J, K, p, L, q, N, O, P, Q, R, g, h, r, S, T, U int32
	var V, W, X, Y, Z, aa, ab int32
	var c, s, t, ac, ad, u, ae, af, ag, ah, ai, v, aj, ak, al, am int64
	var an, ao, ap, aq, ar, as, at, w, x, i, au, av, aw, ax, ay, az int64
	var aA, aB, aC, aD, aE, y, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO int64
	var aP, aQ, aR, aS, aT, aU, aV, z, A, aW, aX, aY, aZ, B int64
	var a0, a1, a2, a3, a4, a5 float64
	C = m.G0
	b = C - 2592
	m.G0 = b
	if 33030144 <= uint32(b+544) {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(D-(b+544)) < 131073 {
		goto b
	}
	Fn8678(m, b+544)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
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
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Fn10114(m, l1, 2)
	a = m.M
	d = e + f
	a0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = a0
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(s)
	if uint32(base.I32_wrap_i64(s)) < 3 {
		goto f
	}
	Fn10056(m, f)
	a = m.M
f:
	a1 = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = a1
	t = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(t)
	j = base.I32_wrap_i64(t)
	if uint32(j) < 3 {
		goto g
	}
	Fn10056(m, f)
	a = m.M
g:
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ad
	Fn10157(m, b+528, b+368, 137896, 5578152)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if u == 0 {
		goto h
	}
	if u != 7 {
		goto c
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+528))
	if base.I32_trunc_sat_f64_u(a2) != 0 {
		goto c
	}
h:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 37
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(k)
	l = e + k
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[37]))))
	a3 = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[38])))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ae
	if j == 0 {
		goto i
	}
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ai
	Fn9166(m, b+464, b+352, 137896, b+336, 5578224, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 37
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(n)
	o = e + n
	v = int64(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[39]))))
	a4 = *(*float64)(unsafe.Add(a, uint32(o)+uint32(_consts[40])))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = v
	aj = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aj
	Fn10157(m, b+496, b+320, 127168, 5578296)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ar
	Fn9876(m, b+400, b+304, b+288, b+272, b+256)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = at
	Fn10157(m, b+400, b+240, 721928, 5578368)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = w
	Fn10157(m, b+512, b+224, 747752, 5578440)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = i
	au = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = au
	if i == 0 {
		goto d
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+496))
	p = base.I32_trunc_sat_f64_u(a5)
	if i != 7 {
		goto j
	}
	if p == 0 {
		goto d
	}
j:
	L = 0
	q = *(*int32)(unsafe.Add(a, _consts[15]))
	N = Fn10113(m, q+6203, L)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(N)
	if base.I32_wrap_i64(i) != 72 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(e+p)+12))
	if O == 0 {
		goto l
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aw
	Fn10157(m, b+432, b+144, 111680, 5578728)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aC
	Fn9870(m, b+448, b+128, b+112, b+96)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
e:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aJ
m:
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aV
	Fn10157(m, b+400, b+32, 721928, 5578800)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = z
	W = Fn10113(m, q+6204, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(W)
	X = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if X == 0 {
		goto n
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b))) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aZ
	Fn9166(m, b+480, b+16, 721656, b, 5579448, 1)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		B = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
		*(*int64)(unsafe.Add(a, uint32(l0))) = B
		m.G0 = b + 2592
		return
	}
a:
	return
n:
	Fn10017(m, 42, 96824)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn10017(m, 42, 97192)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn10017(m, 42, 96824)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aL
	Fn10157(m, b+416, b+208, 111680, 6302616)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aR
	Fn9870(m, b+400, b+192, b+176, b+160)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aT
	goto m
l:
	R = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	g = Fn10049(m, R, 72)
	a = m.M
	h = e + g
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g + 16
	r = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	aD = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aE
	Fn10109(m, g, r, b+80)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(g)
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	aF = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aH
	Fn9301(m, b+448, b+64, b+48)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn3338(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var C, b, D, E, e, f, d, j, F, k, l, G, n, o, H, I int32
	var J, K, p, L, q, N, O, P, Q, R, g, h, r, S, T, U int32
	var V, W, X, Y, Z, aa, ab int32
	var c, s, t, ac, ad, u, ae, af, ag, ah, ai, v, aj, ak, al, am int64
	var an, ao, ap, aq, ar, as, at, w, x, i, au, av, aw, ax, ay, az int64
	var aA, aB, aC, aD, aE, y, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO int64
	var aP, aQ, aR, aS, aT, aU, aV, z, A, aW, aX, aY, aZ, B int64
	var a0, a1, a2, a3, a4, a5 float64
	C = m.G0
	b = C - 2592
	m.G0 = b
	if 33030144 <= uint32(b+544) {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(D-(b+544)) < 131073 {
		goto b
	}
	Fn8678(m, b+544)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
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
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Fn10114(m, l1, 2)
	a = m.M
	d = e + f
	a0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = a0
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(s)
	if uint32(base.I32_wrap_i64(s)) < 3 {
		goto f
	}
	Fn10056(m, f)
	a = m.M
f:
	a1 = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = a1
	t = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(t)
	j = base.I32_wrap_i64(t)
	if uint32(j) < 3 {
		goto g
	}
	Fn10056(m, f)
	a = m.M
g:
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ad
	Fn10157(m, b+528, b+368, 137896, 5573976)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if u == 0 {
		goto h
	}
	if u != 7 {
		goto c
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+528))
	if base.I32_trunc_sat_f64_u(a2) != 0 {
		goto c
	}
h:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 37
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(k)
	l = e + k
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[41]))))
	a3 = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[42])))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ae
	if j == 0 {
		goto i
	}
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ai
	Fn9166(m, b+464, b+352, 137896, b+336, 5574048, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 37
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(n)
	o = e + n
	v = int64(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[39]))))
	a4 = *(*float64)(unsafe.Add(a, uint32(o)+uint32(_consts[40])))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = v
	aj = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aj
	Fn10157(m, b+496, b+320, 127168, 5574120)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ar
	Fn9876(m, b+400, b+304, b+288, b+272, b+256)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = at
	Fn10157(m, b+400, b+240, 721928, 5574192)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = w
	Fn10157(m, b+512, b+224, 747752, 5574264)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = i
	au = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = au
	if i == 0 {
		goto d
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+496))
	p = base.I32_trunc_sat_f64_u(a5)
	if i != 7 {
		goto j
	}
	if p == 0 {
		goto d
	}
j:
	L = 0
	q = *(*int32)(unsafe.Add(a, _consts[15]))
	N = Fn10113(m, q+6191, L)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(N)
	if base.I32_wrap_i64(i) != 72 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(e+p)+12))
	if O == 0 {
		goto l
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aw
	Fn10157(m, b+432, b+144, 111680, 5574552)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aC
	Fn9870(m, b+448, b+128, b+112, b+96)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
e:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aJ
m:
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aV
	Fn10157(m, b+400, b+32, 721928, 5574624)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = z
	W = Fn10113(m, q+6192, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(W)
	X = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if X == 0 {
		goto n
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b))) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aZ
	Fn9166(m, b+480, b+16, 721656, b, 5575416, 1)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		B = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
		*(*int64)(unsafe.Add(a, uint32(l0))) = B
		m.G0 = b + 2592
		return
	}
a:
	return
n:
	Fn10017(m, 42, 96824)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn10017(m, 42, 97192)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn10017(m, 42, 96824)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aL
	Fn10157(m, b+416, b+208, 111680, 6301824)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aR
	Fn9870(m, b+400, b+192, b+176, b+160)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aT
	goto m
l:
	R = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	g = Fn10049(m, R, 72)
	a = m.M
	h = e + g
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g + 16
	r = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	aD = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aE
	Fn10109(m, g, r, b+80)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(g)
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	aF = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aH
	Fn9301(m, b+448, b+64, b+48)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn3605(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var R, b, S, T, e, d, c, p, q, U, V, W, X, r, s, j int32
	var Y, Z, aa, ab, ac, k, t, u, v, w, x, ad, ae, g, af, ag int32
	var y, ah, ai, aj, ak, al, am, an, ao, ap int32
	var f, z, A, B, aq, C, D, ar, as, at, au, av, aw, ax, ay, az int64
	var aA, E, aB, F, h, aC, aD, aE, G, H, aF, l, aG, aH, aI, aJ int64
	var aK, aL, i, I, aM, aN, n, aO, aP, aQ, J, K, aR, aS, aT, aU int64
	var L int64
	var aV, aW, aX, aY, aZ, a0, N, a1, O, a2, P, Q, o, a3, a4, a5 float64
	R = m.G0
	b = R - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, _consts[1]))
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
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	d = Fn10114(m, l1, 11)
	a = m.M
	c = e + d
	aV = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = aV
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(z)
	if uint32(base.I32_wrap_i64(z)) < 3 {
		goto e
	}
	Fn10056(m, d)
	a = m.M
e:
	aW = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = aW
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(A)
	if uint32(base.I32_wrap_i64(A)) < 3 {
		goto f
	}
	Fn10056(m, d)
	a = m.M
f:
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 37
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(p)
	q = e + p
	B = int64(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[43]))))
	aX = *(*float64)(unsafe.Add(a, uint32(q)+uint32(_consts[44])))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = B
	aq = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aq
	Fn10157(m, b+336, b+256, 127168, 5593776)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = C
	ar = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aw
	Fn9876(m, b+288, b+240, b+224, b+208, b+192)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ay
	Fn10157(m, b+368, b+176, 721928, 5593848)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aA
	Fn10157(m, b+352, b+160, 244040, 5593920)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aY = *(*float64)(unsafe.Add(a, uint32(b)+352))
	E = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*uint8)(unsafe.Add(a, uint32(c)+176)) = uint8(E)
	*(*float64)(unsafe.Add(a, uint32(c)+168)) = aY
	if uint32(base.I32_wrap_i64(E)) < 3 {
		goto g
	}
	Fn10056(m, d)
	a = m.M
g:
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 37
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(r)
	s = e + r
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[45]))))
	aZ = *(*float64)(unsafe.Add(a, uint32(s)+uint32(_consts[46])))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aB
	j = *(*int32)(unsafe.Add(a, _consts[15]))
	Y = Fn10113(m, j+6255, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(Y)
	F = 6
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = F
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = F
	aC = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aE
	Fn9870(m, b+288, b+144, b+128, b+112)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+288))
	G = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(G)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = a0
	if uint32(base.I32_wrap_i64(G)) < 3 {
		goto h
	}
	Fn10056(m, d)
	a = m.M
h:
	aa = Fn10113(m, j+6256, d)
	a = m.M
	ab = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+144)) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(c)+136)) = base.F64_convert_i32_u(aa)
	Fn10056(m, d)
	a = m.M
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(ac)
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 37
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	N = base.F64_convert_i32_u(k)
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = N
	t = e + k
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[47]))))
	a1 = *(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[48])))
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = a1
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(u)
	if uint32(u) < 3 {
		w = k
		O = N
		goto i
	}
	Fn10056(m, d)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = v
	O = base.F64_convert_i32_u(v)
i:
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = O
	x = e + w
	H = int64(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[49]))))
	a2 = *(*float64)(unsafe.Add(a, uint32(x)+uint32(_consts[50])))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = H
	aF = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aF
	Fn10157(m, b+288, b+96, 755016, 5594784)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	aG = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aG
	if 1 < uint64(l+-1) {
		goto j
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+336))
	Q = float64(0)
	g = base.F64_gt(P, Q) | base.F64_lt(P, Q) ^ 1
c:
	af = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(af)
	o = base.F64_convert_i32_u(g)
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = o
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	y = e + ag
	aJ = int64(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[51]))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aJ
	a3 = *(*float64)(unsafe.Add(a, uint32(y)+uint32(_consts[52])))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = o
	if g != 0 {
		goto k
	}
	ah = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(ah)
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = o
d:
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aN
	Fn10157(m, b+288, b+48, 724624, 5594928)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = n
	aO = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aO
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+368))
	*(*uint8)(unsafe.Add(a, uint32(c)+160)) = uint8(n)
	*(*float64)(unsafe.Add(a, uint32(c)+152)) = a5
	if uint32(base.I32_wrap_i64(n)) < 3 {
		goto l
	}
	Fn10056(m, d)
	a = m.M
l:
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(ak)
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aQ
	Fn10157(m, b+288, b+32, 721928, 5595000)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = J
	am = Fn10113(m, j+6259, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(am)
	an = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if an != 0 {
		goto m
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
j:
	if base.B2i32(l == 0) != 0 {
		g = 1
		goto c
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aI
	ae = Fn10003(m, b+80)
	a = m.M
	g = base.B2i32(ae == 0)
	goto c
k:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aL
	Fn10157(m, b+288, b+64, 3152, 5594856)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = i
	I = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = i
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+368))
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = a4
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto d
	}
	Fn10056(m, d)
	a = m.M
	goto d
m:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b))) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	Fn9166(m, b+320, b+16, 244040, b, 5595648, 1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	L = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
	m.G0 = b + 2432
	return
}
func Fn3766(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var z, b, A, B, C, D, E, F, G, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, U, V int32
	var d, W, e, X, Y, i, Z, aa, ab, ac, ad, ae, f, af, ag, ah int64
	var ai, aj, ak, al, am, an, g, ao, ap, aq, ar, as, j, k, at, au int64
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, l, aF, aG, aH, aI, aJ int64
	var aK, aL, n, o, aM, aN, p, aO, aP, aQ, aR, h, aS, aT, c, aU int64
	var q, r, s, aV, aW, aX, aY int64
	var t, u, aZ, v, w, x, y, a0, a1, a2 float64
	z = m.G0
	b = z - 2592
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(A-(b+528)) < 131073 {
		goto e
	}
	Fn8678(m, b+528)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = W
	e = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e
	t = *(*float64)(unsafe.Add(a, uint32(l3)))
l:
	if 1 < uint64(e+-1) {
		goto m
	}
	u = float64(0)
	if base.F64_gt(t, u)|base.F64_lt(t, u) == 1 {
		goto f
	}
c:
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aE
	Fn10157(m, b+2576, b+128, 97528, 2702400)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = l
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aF
	if l&4294967167 != 67 {
		goto n
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = aH
o:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aL
	n = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if n == 0 {
		goto p
	}
	if n != 7 {
		goto g
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.I32_trunc_sat_f64_u(a0) != 0 {
		goto g
	}
p:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = o
q:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aR
	Fn9072(m, b+448, b+80)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
r:
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = 4683616069116493824
	aS = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = h
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	aU = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aU
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+448))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = 4683617718383935488
	Fn10143(m, b+464, 5, b+368)
	a = m.M
	q = 6
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	r = 7
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	s = 4680777130093576192
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	aV = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aW
	Fn9125(m, b+352, b+64, b+48, b+32, b+16)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = aY
	Fn10015(m, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
f:
	i = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if i == 0 {
		goto h
	}
	if i != 7 {
		goto s
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.I32_trunc_sat_f64_u(aZ) == 0 {
		goto h
	}
s:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aa
	Fn10157(m, b+496, b+272, 97528, 2702040)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ac
	E = Fn10129(m, b+256, 102520, 22)
	a = m.M
	if E == 0 {
		goto t
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ae
	Fn10157(m, b+2576, b+240, 128088, 2702112)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = f
	af = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = af
	if 1 < uint64(f+-1) {
		goto u
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+496))
	w = float64(0)
	if base.F64_gt(v, w)|base.F64_lt(v, w) == 1 {
		goto i
	}
j:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ay
	Fn10157(m, b+2576, b+208, 129200, 2702184)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aA
v:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aC
	goto l
m:
	if e == 0 {
		goto c
	}
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Y
	C = Fn10003(m, b+288)
	a = m.M
	if C == 0 {
		goto c
	}
	goto f
d:
	at = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = au
	Fn10157(m, b+2576, b+144, 111656, 2702328)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aw
	goto v
h:
	Fn10017(m, 42, 96968)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 2592
	return
w:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	goto b
t:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = al
	I = Fn10129(m, b+192, 102472, 24)
	a = m.M
	if I == 0 {
		goto c
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = an
	Fn10157(m, b+2576, b+176, 128088, 2702256)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = g
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ao
	if 1 < uint64(g+-1) {
		goto x
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+496))
	y = float64(0)
	if base.F64_gt(x, y)|base.F64_lt(x, y) == 1 {
		goto k
	}
	goto d
i:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if H == 0 {
		goto w
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aj
	goto b
u:
	if f == 0 {
		goto j
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ah
	G = Fn10003(m, b+224)
	a = m.M
	if G == 0 {
		goto j
	}
	goto i
k:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if L == 0 {
		goto y
	}
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	goto b
x:
	if g == 0 {
		goto d
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aq
	K = Fn10003(m, b+160)
	a = m.M
	if K == 0 {
		goto d
	}
	goto k
y:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	goto b
n:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aJ
	Fn9072(m, b+2576, b+112)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto o
g:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aN
	Fn10157(m, b+2576, b+96, 97528, 2702472)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	p = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = a1
	if p&4294967167 != 67 {
		goto q
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aP
	goto r
}
func Fn4036(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var am, b, an, ao, ap, z, c, e, aq, f, q, ar, A, B, C, as int32
	var at, au, D, E, F, av, G, g, aw, h, r, ax, H, I, J, ay int32
	var az, K, i, aA, j, s, aB, L, N, O, aC, aD, t, k, aE, P int32
	var l, aF, n, u, aG, Q, R, S, aH, aI int32
	var T, aJ, aK, aL, aM, o, U, V, aN, aO, W, aP, aQ, X, aR, aS int64
	var aT, aU, aV, aW, Y, Z, aX, aY, aZ, a0, a1, a2, a3, a4, v, w int64
	var aa, ab, a5, a6, ac, a7, a8, a9, ba, ad, ae, bb, bc, af int64
	var bd, be, bf, d, ag, x, ah, ai, y, aj, ak, al, bg, bh, bi, bj float64
	var p, bk, bl float64
	_ = aE
	am = m.G0
	b = am - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(an-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
d:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ap != 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l2))) = 0
l:
	z = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bd = *(*float64)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aJ == 7 {
		goto m
	}
	e = z
n:
	if e == 0 {
		f = z
		goto o
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = aq
o:
	if f == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[53])))
	if int32(uint32(q)>>16) != f {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	A = c + ar
	B = q & 65535
	C = B << 3
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aK
	be = *(*float64)(unsafe.Add(a, uint32(A+C+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = be
p:
	o = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = o
	U = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = o
	if base.I32_wrap_i64(o) != 4 {
		goto q
	}
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = V
	aN = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aO
	W = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = V
	Fn9070(m, b+288, 6, b+192, b+176)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bf = *(*float64)(unsafe.Add(a, uint32(b)+288))
	y = bf
r:
	aj = float64(0)
	if base.F64_gt(y, aj)|base.F64_lt(y, aj) != 0 {
		goto b
	}
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(X+-1) {
		goto s
	}
	ak = *(*float64)(unsafe.Add(a, uint32(l2)))
	al = float64(0)
	if base.F64_gt(ak, al)|base.F64_lt(ak, al) == 1 {
		goto f
	}
g:
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a0
	K = 0
	bi = *(*float64)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a1 == 7 {
		goto t
	}
	i = K
u:
	if i == 0 {
		j = K
		goto v
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aA
v:
	if j == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[54])))
	if int32(uint32(s)>>16) != j {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	L = c + aB
	N = s & 65535
	O = N << 3
	a2 = int64(*(*uint8)(unsafe.Add(a, uint32(L+N+O&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a2
	bj = *(*float64)(unsafe.Add(a, uint32(L+O+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = bj
w:
	v = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = v
	aa = 2
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aa
	ab = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a5
	Fn9870(m, b+272, b+80, b+64, b+48)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+272))
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if ac != 1 {
		goto x
	}
	if base.F64_eq(p, float64(0)) != 0 {
		goto b
	}
	if base.F64_eq(p, float64(32)) != 0 {
		goto b
	}
	if base.F64_ne(p, float64(10)) != 0 {
		goto c
	}
b:
	af = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(l0))) = af
	m.G0 = b + 2384
	return
a:
	return
m:
	e = base.I32_trunc_sat_f64_u(bd)
	goto n
e:
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aM
	Fn9162(m, b+272, b+224, 450824, 3999552)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto p
q:
	if o == 1 {
		D = b + 304
		goto y
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aQ
	Fn9067(m, b+272, b+208)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	D = b + 272
y:
	d = *(*float64)(unsafe.Add(a, uint32(D)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto z
	}
	F = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
A:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 1
	ai = base.F64_convert_i32_u(F & 3)
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ai
	y = ai
	goto r
z:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		E = 0
		goto B
	}
	ag = float64(4.294967296e+09)
	x = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), ag)), d)
	if base.F64_lt(x, float64(0)) != 0 {
		goto C
	}
	ah = x
D:
	E = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ah))
B:
	F = E
	goto A
C:
	ah = base.F64_add(x, ag)
	goto D
f:
	G = 0
	bg = *(*float64)(unsafe.Add(a, uint32(l1)))
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aT == 7 {
		goto E
	}
	g = G
F:
	if g == 0 {
		h = G
		goto G
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = aw
G:
	if h == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[55])))
	if int32(uint32(r)>>16) != h {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	H = c + ax
	I = r & 65535
	J = I << 3
	aU = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aU
	bh = *(*float64)(unsafe.Add(a, uint32(H+J+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = bh
H:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Y
	aX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aY
	Fn9881(m, b+272, b+128, b+112)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
s:
	if X == 0 {
		goto g
	}
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aS
	av = Fn10003(m, b+160)
	a = m.M
	if av == 0 {
		goto g
	}
	goto f
E:
	g = base.I32_trunc_sat_f64_u(bg)
	goto F
i:
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aW
	Fn9162(m, b+272, b+144, 451128, 3999624)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto H
t:
	i = base.I32_trunc_sat_f64_u(bi)
	goto u
h:
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a4
	Fn9162(m, b+272, b+96, 442024, 3999696)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto w
c:
	P = 0
	bk = *(*float64)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a7 == 7 {
		goto I
	}
	l = P
J:
	if l == 0 {
		n = P
		goto K
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = aF
K:
	if n == 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[56])))
	if int32(uint32(u)>>16) != n {
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	Q = c + aG
	R = u & 65535
	S = R << 3
	a8 = int64(*(*uint8)(unsafe.Add(a, uint32(Q+R+S&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a8
	bl = *(*float64)(unsafe.Add(a, uint32(Q+S+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = bl
k:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
	bb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bc
	Fn9881(m, b+272, b+16, b)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
x:
	t = base.I32_trunc_sat_f64_u(p)
	k = base.I32_wrap_i64(ac)
	aE = base.B2i32(k != 1)
	if k != 1 {
		goto L
	}
	if t == 0 {
		goto b
	}
L:
	if k != 1 {
		goto M
	}
	if t == 32 {
		goto b
	}
M:
	if k != 1 {
		goto c
	}
	if t == 10 {
		goto b
	}
	goto c
I:
	l = base.I32_trunc_sat_f64_u(bk)
	goto J
j:
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ba
	Fn9162(m, b+272, b+32, 451128, 3999768)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn4086(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var v, d, c, f, w, ai, aj, ak, al, am, x, an, ao, y, z, ap int64
	var aq, ar, as, at, au, av, aw, A, B, C, D, E, g, o, F, G int64
	var H, I, J, h, p, K, L, ax, ay, az, aA, q, aB, aC, aD, aE int64
	var aF, aG, aH, aI, aJ, aK, aL, aM int64
	var aN, b, N, O, aO, aP, aQ, P, Q, aR, aS, R, r, s, i, S int32
	var aT, aU, T, aV, U, aW, V, W, X, aX, Y, j, n, aY, e, Z int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, aa int32
	var ab, t, ac, ad, be, u, bf, bg, bh, bi, bj int32
	var bk, bl, ae, af, k, l, ag, ah float64
	_, _, _, _, _ = aQ, aS, aT, bg, bi
	v = 0
	aN = m.G0
	b = aN - 2464
	m.G0 = b
	N = -1
	d = v
	c = v
	O = 0
o:
	if N == 1 {
		X = O
		goto g
	}
	if 33030144 <= uint32(b+400) {
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aO-(b+400)) < 131073 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = c
	Fn8678(m, b+400)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
h:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	aQ = 0
	P = *(*int32)(unsafe.Add(a, _consts[57]))
	Q = P + 1
	*(*int32)(unsafe.Add(a, _consts[57])) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	aR = *(*int32)(unsafe.Add(a, _consts[58]))
	if P < aR {
		U = Q
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = c
	aS = 0
	R = *(*int32)(unsafe.Add(a, _consts[57]))
	r = *(*int32)(unsafe.Add(a, _consts[58]))
	if R <= r {
		S = r
		goto p
	}
	s = r
q:
	if s != 0 {
		goto r
	}
	i = 8
s:
	if i < R {
		s = i
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = i
	S = i
p:
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[59]))
	T = Fn8674(m, aU, S*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[59])) = T
	if T != 0 {
		goto t
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 2464
	return
u:
	bi = 0
	bj = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, _consts[57])) = bj + -1
	goto b
v:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aM
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, _consts[57])) = bh + -1
	goto b
a:
	bd = int32(m.ExcTag)
	aI = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bd == 0 {
		goto w
	}
	m.ExcPending = 1
x:
	return
g:
	if X != 0 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = d
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = aX + l1
	w = int64(*(*uint8)(unsafe.Add(a, uint32(Y)+368)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = w
	bk = *(*float64)(unsafe.Add(a, uint32(Y)+360))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = w
	ai = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ai
	j = b + 288
	n = b + 184
	aY = m.G0
	e = aY - 48
	m.G0 = e
	Z = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if Z == 6 {
		goto z
	}
	if Z != 33 {
		goto A
	}
	aj = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ak
	Fn8721(m, e+32, e+16)
	a = m.M
	al = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = am
	Fn8779(m, j, e)
	a = m.M
j:
	m.G0 = e + 48
	x = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if 1 < uint64(x+-1) {
		goto B
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+288))
	af = float64(0)
	if base.F64_gt(ae, af)|base.F64_lt(ae, af) != 1 {
		goto c
	}
C:
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = c
	Fn9120(m, b+368, 8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = c
	ar = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = as
	Fn10157(m, b+352, b+152, 376, 4237584)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = d
	at = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aw
	Fn9306(m, b+272, b+136, b+120)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	k = *(*float64)(unsafe.Add(a, uint32(l4)))
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	B = A + -1
	if 3 < uint64(B) {
		goto d
	}
	switch base.I32_wrap_i64(B) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto D
	}
	C = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(C) {
		goto E
	}
	D = C
F:
	g = d
	o = D
k:
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = o
	l = *(*float64)(unsafe.Add(a, uint32(l5)))
	F = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	G = F + -1
	if 3 < uint64(G) {
		goto e
	}
	switch base.I32_wrap_i64(G) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto G
	}
	H = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(H) {
		goto H
	}
	I = H
I:
	h = c
	p = I
l:
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = g
	K = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = L
	ax = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = K
	Fn9895(m, b+336, b+104, b+88, b+72, 2, b+256)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = h
	az = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aA
	Fn10157(m, b+320, b+56, 244576, 4237656)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = q
	aB = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aB
	if 1 < uint64(q+-1) {
		goto J
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+320))
	ah = float64(0)
	if base.F64_gt(ag, ah)|base.F64_lt(ag, ah) != 1 {
		goto f
	}
m:
	bc = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bc == 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = h
	aE = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aH
	Fn10004(m, l0, b+24, b+8)
	a = m.M
	goto u
i:
	aW = *(*int32)(unsafe.Add(a, _consts[59]))
	V = aW + U*164 + -164
	W = b + 236
	if W == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	X = 0
	goto g
t:
	aV = *(*int32)(unsafe.Add(a, _consts[57]))
	U = aV
	goto i
r:
	i = s << 1
	goto s
K:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, _consts[57])) = a5 + -1
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a6 == a4 {
		goto L
	}
	y = 7
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = y
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = z
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aq
	Fn10004(m, l0, b+216, b+200)
	a = m.M
	goto b
z:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	bl = *(*float64)(unsafe.Add(a, uint32(n)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+base.I32_trunc_sat_f64_u(bl))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+uint32(_consts[60]))))
	*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_convert_i32_u(int32(uint32(a1)>>4) & 1)
	goto j
A:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	goto j
c:
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = c
	Fn10017(m, 42, 243456)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	if x == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = c
	an = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ao
	a2 = Fn10003(m, b+168)
	a = m.M
	if a2 != 0 {
		goto C
	}
	goto c
L:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
d:
	g = d
	o = A<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto k
D:
	if base.F64_ge(k, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto d
	}
M:
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = c
	E = Fn9997(m, k)
	a = m.M
	g = E
	o = E
	goto k
E:
	D = 9221120237041090560
	goto F
e:
	h = c
	p = F<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto l
G:
	if base.F64_ge(l, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto e
	}
N:
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = c
	J = Fn9997(m, l)
	a = m.M
	h = J
	p = J
	goto l
H:
	I = 9221120237041090560
	goto I
f:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = 4683505568197902336
	goto m
J:
	if q == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = h
	aC = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aD
	bb = Fn10003(m, b+40)
	a = m.M
	if bb != 0 {
		goto m
	}
	goto f
w:
	aa = int32(aI)
	m.G0 = b
	ab = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	t = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = b + 236
	ad = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if ad == 0 {
		goto n
	}
	if ac == 0 {
		goto n
	}
	be = *(*int32)(unsafe.Add(a, uint32(t)))
	if be == ac {
		goto O
	}
	u = 0
P:
	if u != 0 {
		aJ = *(*int64)(unsafe.Add(a, uint32(b)+2456))
		aK = *(*int64)(unsafe.Add(a, uint32(b)+2448))
		N = u
		d = aJ
		c = aK
		O = ab
		goto o
	}
	Fn66(m, t, ab)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	u = ad
	goto P
}
func Fn4178(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var Y, b, Z, aa, d, e, ab, ac, q, l, ad, ae, af, ag, r, n int32
	var ah, ai, s, g, aj, h, o, ak, t, u, v, al, am, an, w, ao int32
	var ap, x, y, p, i, aq, ar, as, at, f, z, au, j, A, k, av int32
	var B, aw, ax, ay int32
	var c, C, az, aA, aB, D, aC, aD, E, F, aE, aF, aG, aH, aI, aJ int64
	var aK, aL, G, aM, aN, aO, H, aP, aQ, I, J, aR, aS, aT, aU, aV int64
	var aW, aX, aY, K, aZ, a0, a1, a2, a3, L, a4, a5, a6, a7, a8, N int64
	var a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, O int64
	var bm, P, Q, R, S, bn, T, U, V, W, X, bo, bp, bq float64
	Y = m.G0
	b = Y - 2608
	m.G0 = b
	if 33030144 <= uint32(b+560) {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Z-(b+560)) < 131073 {
		goto e
	}
	Fn8678(m, b+560)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto d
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
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = d + l1
	C = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	bm = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = C
	az = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aB
	Fn9878(m, b+448, b+384, b+368)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto d
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if 1 < uint64(D+-1) {
		goto i
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+448))
	Q = float64(0)
	if base.F64_gt(P, Q)|base.F64_lt(P, Q) == 1 {
		goto f
	}
b:
	bn = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = bn
	G = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = G
	aM = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aO
	Fn9878(m, b+432, b+272, b+256)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto d
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if 1 < uint64(H+-1) {
		goto j
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+432))
	U = float64(0)
	if base.F64_gt(T, U)|base.F64_lt(T, U) == 1 {
		goto g
	}
a:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	m.G0 = b + 2608
	return
d:
	return
c:
	K = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = K
	X = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = X
	s = 0
	if K == 7 {
		goto k
	}
	g = s
l:
	if g == 0 {
		h = s
		goto m
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(d+g)+6)))
	h = aj
m:
	if h == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(d+h<<2&28)+uint32(_consts[61])))
	if int32(uint32(o)>>16) != h {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d+g)+12))
	t = d + ak
	u = o & 65535
	v = u << 3
	aZ = int64(*(*uint8)(unsafe.Add(a, uint32(t+u+v&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aZ
	bo = *(*float64)(unsafe.Add(a, uint32(t+v+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = bo
n:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a3
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	an = *(*int32)(unsafe.Add(a, uint32(d+am)))
	w = d + an
	bp = *(*float64)(unsafe.Add(a, uint32(w)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = bp
	L = int64(*(*uint8)(unsafe.Add(a, uint32(w)+1232)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = L
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a4
	Fn10157(m, b+480, b+144, 301792, 3489648)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto d
	}
	ap = 2
	x = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[62]))))
	p = x * 12
	i = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[63])))
	aq = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[64])))
	if uint32(aq) <= uint32(i) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[63]))) = i + y
	ar = *(*int32)(unsafe.Add(a, _consts[65]))
	as = 72
	*(*uint8)(unsafe.Add(a, uint32(ar+int32(uint32(i)>>4)))) = uint8(as)
	f = i
p:
	z = 0
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	j = au + f
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(j))) = z
	a5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a6
	Fn10109(m, f, 0, b+128)
	a = m.M
	a7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a8
	A = 1
	Fn10109(m, f, A, b+112)
	a = m.M
	Fn9120(m, b+464, 2)
	a = m.M
	bq = *(*float64)(unsafe.Add(a, uint32(b)+464))
	k = d + base.I32_trunc_sat_f64_u(bq)
	av = 72
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(av)
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = base.F64_convert_i32_u(f)
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(A)
	B = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[66])))
	if B != 0 {
		goto q
	}
	aw = Fn10115(m, 305224)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(aw)
	N = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bb
	Fn9394(m, b+416, b+96, 2223384, b+80)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto d
	}
r:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b))) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bl
	Fn9933(m, b+416, b+64, b+48, b+32, b+16, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto d
	}
	goto a
f:
	R = *(*float64)(unsafe.Add(a, uint32(l3)))
	E = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	S = *(*float64)(unsafe.Add(a, uint32(l5)))
	F = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if F != 1 {
		goto s
	}
	if E != 1 {
		goto b
	}
	if base.F64_ne(R, S) != 0 {
		goto b
	}
	goto c
i:
	if D == 0 {
		goto b
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aD
	ac = Fn10003(m, b+352)
	a = m.M
	if ac == 0 {
		goto b
	}
	goto f
s:
	q = base.I32_wrap_i64(E)
	l = base.I32_wrap_i64(F)
	if l&-129 != 67 {
		goto t
	}
	if q&-129 == 67 {
		goto u
	}
t:
	if l != q {
		goto b
	}
	if l != 4 {
		goto v
	}
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aH
	ad = Fn10146(m, b+336, b+320)
	a = m.M
	if ad != 0 {
		goto b
	}
	goto c
u:
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aL
	ae = Fn10130(m, b+304, b+288)
	a = m.M
	if ae != 0 {
		goto c
	}
	goto b
v:
	if base.I32_trunc_sat_f64_u(R) != base.I32_trunc_sat_f64_u(S) {
		goto b
	}
	goto c
g:
	V = *(*float64)(unsafe.Add(a, uint32(l3)))
	I = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	W = *(*float64)(unsafe.Add(a, uint32(l4)))
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if J != 1 {
		goto w
	}
	if I != 1 {
		goto a
	}
	if base.F64_eq(V, W) != 0 {
		goto c
	}
	goto a
j:
	if H == 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aQ
	ag = Fn10003(m, b+240)
	a = m.M
	if ag == 0 {
		goto a
	}
	goto g
w:
	r = base.I32_wrap_i64(I)
	n = base.I32_wrap_i64(J)
	if n&-129 != 67 {
		goto x
	}
	if r&-129 == 67 {
		goto y
	}
x:
	if n != r {
		goto a
	}
	if n != 4 {
		goto z
	}
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aU
	ah = Fn10146(m, b+224, b+208)
	a = m.M
	if ah == 0 {
		goto c
	}
	goto a
y:
	aV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aY
	ai = Fn10130(m, b+192, b+176)
	a = m.M
	if ai == 0 {
		goto a
	}
	goto c
z:
	if base.I32_trunc_sat_f64_u(V) == base.I32_trunc_sat_f64_u(W) {
		goto c
	}
	goto a
k:
	g = base.I32_trunc_sat_f64_u(X)
	goto l
h:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a1
	Fn9162(m, b+416, b+160, 245448, 3489576)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto d
	}
	goto n
o:
	at = Fn10019(m, y, 72)
	a = m.M
	f = at
	goto p
q:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(B)
	goto r
}
func Fn4487(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var N, b, O, P, Q, f, j, e, R, S, T, o, U, V, W, X int32
	var p, Y, Z, aa, ab, q, ac, r, c, ad, s, ae, af, ag, t, u int32
	var ah, ai int32
	var d, v, g, w, n, aj, x, ak, al, k, y, h, z, A, am, B int64
	var an, C, D, E, i, F, G, ao, H, ap, aq, ar, as, at, au, av int64
	var aw, ax, ay, az, I, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, J int64
	var K, l, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int64
	var aW, L, aX, aY, aZ, a0 float64
	N = m.G0
	b = N - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(O-(b+384)) < 131073 {
		goto f
	}
	Fn8678(m, b+384)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	Q = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	aW = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = base.I32_trunc_sat_f64_u(aW)
	e = f + j
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if R == Q {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if S != 0 {
		goto h
	}
g:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = v
b:
	n = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = n
	aj = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aj
	if base.I32_wrap_i64(n) != 0 {
		k = n
		goto i
	}
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(j)
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = x
	ak = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ak
	Fn9424(m, b+352, b+192, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+360))
	k = al
i:
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = k
	L = *(*float64)(unsafe.Add(a, uint32(b)+352))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = L
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(V) < 2 {
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 < uint32(W) {
		goto k
	}
j:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = y
c:
	A = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = A
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = am
	if base.I32_wrap_i64(A) != 0 {
		goto l
	}
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(j)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = B
	an = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = an
	Fn9424(m, b+320, b+176, 1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
l:
	C = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(Z) < 3 {
		goto m
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 2 < uint32(aa) {
		goto n
	}
m:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = E
d:
	G = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = G
	ao = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ao
	if base.I32_wrap_i64(G) != 0 {
		goto o
	}
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(j)
	H = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = H
	ap = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ap
	Fn9424(m, b+304, b+160, 2)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
o:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ar
	if k&4294967167 != 67 {
		goto p
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = av
	r = 4
	Fn9120(m, b+288, r)
	a = m.M
	aw = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ax
	aX = *(*float64)(unsafe.Add(a, uint32(b)+304))
	c = f + base.I32_trunc_sat_f64_u(aX)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4694448182795436032
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(k)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = L
	ad = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(ad)
	aY = *(*float64)(unsafe.Add(a, uint32(b)+352))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = aY
	ay = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(ay)
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+320))
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = aZ
	az = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(az)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(r)
	s = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[67])))
	if s != 0 {
		goto q
	}
	ae = Fn10115(m, 726408)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(ae)
	I = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	aA = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aC
	Fn9394(m, b+288, b+48, 2483736, b+32)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
r:
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ag == 0 {
		goto s
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aG
	Fn10004(m, l0, b+16, b)
	a = m.M
e:
	m.G0 = b + 2432
	return
a:
	return
h:
	T = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = *(*int64)(unsafe.Add(a, uint32(f+T)))
	if g == 0 {
		w = 0
		*(*int64)(unsafe.Add(a, uint32(b)+296)) = w
		*(*int64)(unsafe.Add(a, uint32(b)+288)) = w
		goto b
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(b)+296)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+288)) = g
		goto b
	}
	if g&4398046511104 != 0 {
		o = b + 288
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto b
k:
	X = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = *(*int64)(unsafe.Add(a, uint32(f+X)+8))
	if h == 0 {
		z = 0
		*(*int64)(unsafe.Add(a, uint32(b)+296)) = z
		*(*int64)(unsafe.Add(a, uint32(b)+288)) = z
		goto c
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(a, uint32(b)+296)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+288)) = h
		goto c
	}
	if h&4398046511104 != 0 {
		p = b + 288
		*(*int64)(unsafe.Add(a, uint32(p)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(p))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto c
n:
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = *(*int64)(unsafe.Add(a, uint32(f+ab)+16))
	if i == 0 {
		F = 0
		*(*int64)(unsafe.Add(a, uint32(b)+296)) = F
		*(*int64)(unsafe.Add(a, uint32(b)+288)) = F
		goto d
	}
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(b)+296)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+288)) = i
		goto d
	}
	if i&4398046511104 != 0 {
		q = b + 288
		*(*int64)(unsafe.Add(a, uint32(q)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(q))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto d
p:
	t = f + l1
	aJ = int64(*(*uint8)(unsafe.Add(a, uint32(t)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aJ
	a0 = *(*float64)(unsafe.Add(a, uint32(t)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = a0
	u = b + 288
	Fn9120(m, u, 2)
	a = m.M
	J = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = K
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	aK = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	aM = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aN
	Fn9876(m, u, b+144, b+128, b+112, b+96)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aP
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ai == 0 {
		goto t
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aT
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto e
q:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(s)
	goto r
s:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aI
	goto e
t:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aV
	goto e
}
func Fn4727(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var U, b, V, W, X, Y, o, e, p, Z, f, g, aa, c, q, ab int32
	var ac, ad, ae, af, h, r, s, k, ag, ah, ai, t, aj, u, l, ak int32
	var al, am, an, ao, v, i, ap, j, n, aq, w, x, y, ar, as, at int32
	var au, av, aw int32
	var d, z, ax, ay, A, az, aA, B, aB, aC, aD, aE, aF, aG, aH, aI int64
	var aJ, C, aK, aL, aM, aN, D, aO, aP, aQ, aR, aS, aT, aU, E, F int64
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, G, H, a7, a8 int64
	var a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, I, bl, J, bm int64
	var bn, bo, bp, bq int64
	var K, L, N, br, O, P, bs, Q, R, S, T, bt float64
	U = m.G0
	b = U - 2608
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(V-(b+528)) < 131073 {
		goto e
	}
	Fn8678(m, b+528)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(z+-1) {
		goto m
	}
	K = *(*float64)(unsafe.Add(a, uint32(l2)))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) == 1 {
		goto f
	}
g:
	Fn10017(m, 42, 282848)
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
f:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aA
	Fn8752(m, b+512, b+368)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	o = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	p = Fn10106(m, o, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+p))) = o
	N = base.F64_convert_i32_u(p)
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = N
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = B
	aB = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aD
	Fn9212(m, b+2592, b+352, b+336)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aF
	f = b + 448
	g = b + 320
	aa = m.G0
	c = aa - 48
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if q == 6 {
		goto n
	}
	if q != 33 {
		goto o
	}
	aG = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aH
	Fn8721(m, c+32, c+16)
	a = m.M
	aI = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = aJ
	Fn8779(m, f, c)
	a = m.M
h:
	m.G0 = c + 48
	C = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if 1 < uint64(C+-1) {
		goto p
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+448))
	P = float64(0)
	if base.F64_gt(O, P)|base.F64_lt(O, P) == 1 {
		goto i
	}
j:
	Fn10017(m, 42, 243880)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if z == 0 {
		goto g
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ay
	X = Fn10003(m, b+384)
	a = m.M
	if X == 0 {
		goto g
	}
	goto f
n:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	br = *(*float64)(unsafe.Add(a, uint32(g)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+base.I32_trunc_sat_f64_u(br))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[60]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(ad)>>4) & 1)
	goto h
o:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto h
i:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aN
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = N
	aO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
	aS = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = D
	Fn9894(m, b+496, b+288, b+272, b+256, b+240)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aU
	h = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if h < 6 {
		goto b
	}
	if h&2147483519 == 67 {
		goto b
	}
	bs = *(*float64)(unsafe.Add(a, uint32(b)+496))
	r = 0
	if base.B2i32(h != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bs) != r) == r {
		goto b
	}
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	Q = *(*float64)(unsafe.Add(a, uint32(l3)))
	R = *(*float64)(unsafe.Add(a, uint32(b)+496))
	F = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if F != 1 {
		goto q
	}
	if E != 1 {
		goto c
	}
	if base.F64_ne(R, Q) != 0 {
		goto c
	}
b:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ao == 0 {
		goto r
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = I
	bl = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bl
	if base.I32_wrap_i64(I) == 0 {
		goto s
	}
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = J
	v = 0
	bt = *(*float64)(unsafe.Add(a, uint32(b)+496))
	bm = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if bm == 7 {
		goto t
	}
	i = v
u:
	if i == 0 {
		j = v
		goto v
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(e+i)+6)))
	j = ap
v:
	if j == 0 {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(e+j<<2&28)+uint32(_consts[68])))
	if int32(uint32(n)>>16) != j {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e+i)+12))
	w = e + aq
	x = n & 65535
	y = x << 3
	*(*int64)(unsafe.Add(a, uint32(w+y+n&65528)+8)) = 0
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))) = uint8(ar)
l:
	m.G0 = b + 2608
	return
p:
	if C == 0 {
		goto j
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aL
	ae = Fn10003(m, b+304)
	a = m.M
	if ae == 0 {
		goto j
	}
	goto i
c:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a4
	Fn10157(m, b+480, b+160, 376, 3117840)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	t = h + -6
	if 27 < uint32(t) {
		goto d
	}
	if int32(1)<<(uint(t)%32)&134217731 == 0 {
		goto d
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a6
	Fn8763(m, b+416, b+144)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+416))
	G = *(*int64)(unsafe.Add(a, uint32(b)+488))
	T = *(*float64)(unsafe.Add(a, uint32(b)+480))
	H = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if H != 1 {
		goto w
	}
	if G != 1 {
		goto b
	}
	if base.F64_eq(S, T) != 0 {
		goto d
	}
	goto b
q:
	s = base.I32_wrap_i64(E)
	k = base.I32_wrap_i64(F)
	if k&-129 != 67 {
		goto x
	}
	if s&-129 == 67 {
		goto y
	}
x:
	if k != s {
		goto c
	}
	if k != 4 {
		goto z
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aY
	ag = Fn10146(m, b+224, b+208)
	a = m.M
	if ag != 0 {
		goto c
	}
	goto b
y:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a2
	ah = Fn10130(m, b+192, b+176)
	a = m.M
	if ah != 0 {
		goto b
	}
	goto c
z:
	if base.I32_trunc_sat_f64_u(R) != base.I32_trunc_sat_f64_u(Q) {
		goto c
	}
	goto b
d:
	bf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bg
	Fn8763(m, b+400, b+64)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bk
	Fn9299(m, b+2592, b+48, b+32)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
w:
	u = base.I32_wrap_i64(G)
	l = base.I32_wrap_i64(H)
	if l&-129 != 67 {
		goto A
	}
	if u&-129 == 67 {
		goto B
	}
A:
	if l != u {
		goto b
	}
	if l != 4 {
		goto C
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ba
	ak = Fn10146(m, b+128, b+112)
	a = m.M
	if ak == 0 {
		goto d
	}
	goto b
B:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = be
	al = Fn10130(m, b+96, b+80)
	a = m.M
	if al == 0 {
		goto b
	}
	goto d
C:
	if base.I32_trunc_sat_f64_u(S) == base.I32_trunc_sat_f64_u(T) {
		goto d
	}
	goto b
s:
	Fn10017(m, 42, 96824)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn10017(m, 43, 262008)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	i = base.I32_trunc_sat_f64_u(bt)
	goto u
k:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b))) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bq
	Fn9166(m, b+2592, b+16, 276920, b, 3117912, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn4750(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var C, b, D, E, e, f, d, j, F, k, l, G, n, o, H, I int32
	var J, K, p, L, q, N, O, P, Q, R, g, h, r, S, T, U int32
	var V, W, X, Y, Z, aa, ab int32
	var c, s, t, ac, ad, u, ae, af, ag, ah, ai, v, aj, ak, al, am int64
	var an, ao, ap, aq, ar, as, at, w, x, i, au, av, aw, ax, ay, az int64
	var aA, aB, aC, aD, aE, y, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO int64
	var aP, aQ, aR, aS, aT, aU, aV, z, A, aW, aX, aY, aZ, B int64
	var a0, a1, a2, a3, a4, a5 float64
	C = m.G0
	b = C - 2592
	m.G0 = b
	if 33030144 <= uint32(b+544) {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(D-(b+544)) < 131073 {
		goto b
	}
	Fn8678(m, b+544)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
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
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Fn10114(m, l1, 2)
	a = m.M
	d = e + f
	a0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = a0
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(s)
	if uint32(base.I32_wrap_i64(s)) < 3 {
		goto f
	}
	Fn10056(m, f)
	a = m.M
f:
	a1 = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = a1
	t = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(t)
	j = base.I32_wrap_i64(t)
	if uint32(j) < 3 {
		goto g
	}
	Fn10056(m, f)
	a = m.M
g:
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ad
	Fn10157(m, b+528, b+368, 137896, 5576784)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if u == 0 {
		goto h
	}
	if u != 7 {
		goto c
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+528))
	if base.I32_trunc_sat_f64_u(a2) != 0 {
		goto c
	}
h:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 37
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(k)
	l = e + k
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[69]))))
	a3 = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[70])))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ae
	if j == 0 {
		goto i
	}
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ai
	Fn9166(m, b+464, b+352, 137896, b+336, 5576856, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 37
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(n)
	o = e + n
	v = int64(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[39]))))
	a4 = *(*float64)(unsafe.Add(a, uint32(o)+uint32(_consts[40])))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = v
	aj = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aj
	Fn10157(m, b+496, b+320, 127168, 5576928)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ar
	Fn9876(m, b+400, b+304, b+288, b+272, b+256)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = at
	Fn10157(m, b+400, b+240, 721928, 5577000)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = w
	Fn10157(m, b+512, b+224, 747752, 5577072)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = i
	au = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = au
	if i == 0 {
		goto d
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+496))
	p = base.I32_trunc_sat_f64_u(a5)
	if i != 7 {
		goto j
	}
	if p == 0 {
		goto d
	}
j:
	L = 0
	q = *(*int32)(unsafe.Add(a, _consts[15]))
	N = Fn10113(m, q+6198, L)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(N)
	if base.I32_wrap_i64(i) != 72 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(e+p)+12))
	if O == 0 {
		goto l
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aw
	Fn10157(m, b+432, b+144, 111680, 5577360)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aC
	Fn9870(m, b+448, b+128, b+112, b+96)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
e:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aJ
m:
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aV
	Fn10157(m, b+400, b+32, 721928, 5577432)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = z
	W = Fn10113(m, q+6199, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(W)
	X = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if X == 0 {
		goto n
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b))) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aZ
	Fn9166(m, b+480, b+16, 721656, b, 5578080, 1)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		B = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
		*(*int64)(unsafe.Add(a, uint32(l0))) = B
		m.G0 = b + 2592
		return
	}
a:
	return
n:
	Fn10017(m, 42, 96824)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn10017(m, 42, 97192)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn10017(m, 42, 96824)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aL
	Fn10157(m, b+416, b+208, 111680, 6302328)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aR
	Fn9870(m, b+400, b+192, b+176, b+160)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aT
	goto m
l:
	R = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	g = Fn10049(m, R, 72)
	a = m.M
	h = e + g
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g + 16
	r = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	aD = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aE
	Fn10109(m, g, r, b+80)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(g)
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	aF = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aH
	Fn9301(m, b+448, b+64, b+48)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn6208(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var L, b, N, O, c, k, P, Q, R, S, T, U, l, e, V, f int32
	var i, W, n, o, p, X, Y, q, g, Z, h, j, aa, r, s, t int32
	var ab, ac, ad, ae int32
	var d, u, af, ag, v, ah, ai, aj, ak, w, x, al, am, an, ao, ap int64
	var aq, ar, as, at, au, av, aw, y, z, ax, ay, az, aA, aB, aC, aD int64
	var aE, aF, aG, aH, aI, A, B, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int64
	var aS, aT, aU, C, D, aV, aW, aX, aY, aZ, a0, E, F, a1, a2, G int64
	var H, a3, a4, a5, a6, a7, a8, I int64
	var a9, J, K, ba, bb, bc, bd float64
	L = m.G0
	b = L - 2688
	m.G0 = b
	if 33030144 <= uint32(b+640) {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(N-(b+640)) < 131073 {
		goto b
	}
	Fn8678(m, b+640)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(l1)
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	k = c + l1
	a9 = *(*float64)(unsafe.Add(a, uint32(k)+88))
	u = int64(*(*uint8)(unsafe.Add(a, uint32(k)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = a9
	if u != 6 {
		goto g
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ag
	Fn8778(m, b+528, b+336)
	a = m.M
	v = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if 1 < uint64(v+-1) {
		goto h
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+528))
	K = float64(0)
	if base.F64_gt(J, K)|base.F64_lt(J, K) == 1 {
		goto c
	}
d:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aI
	A = 2
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = A
	B = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = B
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	Fn9933(m, b+576, b+192, b+176, b+160, b+144, b+128)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
i:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aQ
j:
	l = 0
	ba = *(*float64)(unsafe.Add(a, uint32(l3)))
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aR == 7 {
		goto k
	}
	e = l
l:
	if e == 0 {
		f = l
		goto m
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = V
m:
	if f == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[71])))
	if int32(uint32(i)>>16) != f {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	n = c + W
	o = i & 65535
	p = o << 3
	aS = int64(*(*uint8)(unsafe.Add(a, uint32(n+o+p&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aS
	bb = *(*float64)(unsafe.Add(a, uint32(n+p+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bb
n:
	C = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aW
	Fn9881(m, b+464, b+96, b+80)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	q = 0
	bc = *(*float64)(unsafe.Add(a, uint32(l3)))
	aX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aX == 7 {
		goto o
	}
	g = q
p:
	if g == 0 {
		h = q
		goto q
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = Z
q:
	if h == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[72])))
	if int32(uint32(j)>>16) != h {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	r = c + aa
	s = j & 65535
	t = s << 3
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aY
	bd = *(*float64)(unsafe.Add(a, uint32(r+t+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bd
r:
	E = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = E
	a1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a2
	Fn10157(m, b+464, b+48, 127048, 3842952)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = H
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a5
	Fn9870(m, b+464, b+32, b+16, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ae == 0 {
		goto s
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a8
t:
	m.G0 = b + 2688
	return
a:
	return
g:
	av = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aw
	Fn10157(m, b+544, b+448, 96720, 6219888)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	y = 2
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = y
	z = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = z
	ax = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = y
	Fn9924(m, b+592, b+432, b+416, b+400, b+384, b+368, b+352)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto j
c:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ak
	Fn10157(m, b+560, b+304, 96720, 3842736)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	w = 2
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = w
	x = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = x
	al = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = w
	Fn9924(m, b+576, b+288, b+272, b+256, b+240, b+224, b+208)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto i
h:
	if v == 0 {
		goto d
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ai
	P = Fn10003(m, b+320)
	a = m.M
	if P == 0 {
		goto d
	}
	goto c
k:
	e = base.I32_trunc_sat_f64_u(ba)
	goto l
e:
	aT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aU
	Fn9162(m, b+464, b+112, 444040, 3842808)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto n
o:
	g = base.I32_trunc_sat_f64_u(bc)
	goto p
f:
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a0
	Fn9162(m, b+464, b+64, 443768, 3842880)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto r
s:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	goto t
}
func Fn6694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var P, b, Q, R, v, S, k, i, w, l, n, d, x, T, U, y int32
	var V, W, X, Y, Z, z, aa, g, ab, ac, ad, ae, af, ag, ah, ai int32
	var aj, o, ak int32
	var c, A, al, am, an, ao, e, ap, p, B, aq, ar, q, as, at, r int64
	var f, C, D, au, av, h, aw, ax, ay, E, az, aA, aB, aC, aD, aE int64
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU int64
	var aV, F, G, s, aW, aX, aY, aZ, H, a0, a1, a2, I int64
	var a3, a4, a5, J, a6, t, u, K, L, j, N, a7, O float64
	P = m.G0
	b = P - 2560
	m.G0 = b
	if 33030144 <= uint32(b+496) {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Q-(b+496)) < 131073 {
		goto g
	}
	Fn8678(m, b+496)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
g:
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
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	a3 = *(*float64)(unsafe.Add(a, uint32(l3)))
	A = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	v = 0
	if A == 72 {
		k = v
		goto k
	}
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = am
	Fn9115(m, b+480, b+240)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ao
	Fn10116(m, b+224)
	a = m.M
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	k = base.I32_trunc_sat_f64_u(a4)
k:
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	w = base.I32_trunc_sat_f64_u(a3)
	l = i + w
	n = i + k
	d = v
h:
	if A != 72 {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if x <= d {
		goto c
	}
	if uint32(x) <= uint32(d) {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(T) <= uint32(d) {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e = *(*int64)(unsafe.Add(a, uint32(i+U+d<<3)))
	if e == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(e) {
		goto m
	}
	t = base.F64_reinterpret_i64(e)
	q = 1
i:
	j = t
	g = d + 1
	h = q
d:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = j
	aw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	Fn9900(m, b+2544, b+160, b+144)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	E = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aA
	Fn10157(m, b+448, b+128, 244576, 6019944)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aC
	Fn10157(m, b+432, b+112, 128040, 6020016)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = N
	if E != 1 {
		goto j
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if aD != 1 {
		goto j
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+432))
	if base.F64_ge(N, a7) == 0 {
		d = g
		goto h
	}
n:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if aI&4294967167 != 67 {
		goto o
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = aK
p:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aQ
	Fn10157(m, b+400, b+48, 111736, 6020088)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if aR&4294967167 != 67 {
		goto q
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = aT
r:
	F = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = G
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = 4695844562562711552
	aW = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = 4695844700001665024
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = 4695844906160095232
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	Fn10143(m, b+368, 5, b+256)
	a = m.M
	aY = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aZ
	Fn6688(m, b+2544, l1, b+16)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	o = 1
	H = 2
s:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if a0 != 0 {
		goto t
	}
	if k == 0 {
		goto u
	}
t:
	Fn10117(m)
	a = m.M
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b))) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a2
	Fn9116(m, b+2544, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
u:
	if o != 0 {
		goto v
	}
	I = 2
w:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	if o != 0 {
		goto x
	}
	O = float64(1)
y:
	*(*float64)(unsafe.Add(a, uint32(l0))) = O
	m.G0 = b + 2560
	return
a:
	return
c:
	o = 0
	H = 0
	goto s
l:
	as = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = at
	Fn9207(m, b+2544, b+208)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	u = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(X) < 3 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(Y) <= 2 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)+4))
	f = *(*int64)(unsafe.Add(a, uint32(i+Z)+16))
	if f == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(f) {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
f:
	D = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if 1 < uint64(D+-1) {
		goto A
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+336))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) == 1 {
		goto c
	}
	j = u
	g = d
	h = r
	goto d
b:
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(w)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = B
	aq = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aq
	Fn9424(m, b+2544, b+176, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	t = a6
	q = ar
	goto i
m:
	if e&4398046511104 == 0 {
		goto B
	}
	y = b + 2544
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(y))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	J = a5
	p = ap
C:
	if base.I32_wrap_i64(p) != 0 {
		t = J
		q = p
		goto i
	}
	goto b
B:
	J = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	p = int64(uint64(e)>>43) & 255
	goto C
e:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = C
	goto f
z:
	if f&4398046511104 != 0 {
		z = b + 336
		*(*int64)(unsafe.Add(a, uint32(z)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto f
A:
	if D == 0 {
		j = u
		g = d
		h = r
		goto d
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = av
	aa = Fn10003(m, b+192)
	a = m.M
	if aa != 0 {
		goto c
	}
	j = u
	g = d
	h = r
	goto d
j:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aH
	ae = Fn10149(m, b+96, b+80)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if 1 < uint32(ae) {
		d = g
		goto h
	}
	goto n
o:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aM
	Fn9072(m, b+2544, b+64)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto p
q:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aV
	Fn9072(m, b+2544, b+32)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto r
v:
	I = H
	goto w
x:
	O = float64(0)
	goto y
}
func Fn6822(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var E, b, F, G, h, c, H, I, J, l, f, K, L, n, N, O int32
	var P, Q, o, k, R, p, g, S, T, q, U, V, W, X, r, s int32
	var d, Y, t, Z, aa, ab int32
	var e, ac, ad, ae, af, ag, ah, ai, aj, u, ak, al, am, an, v, w int64
	var x, ao, ap, aq, i, ar, as, at, au, av, aw, ax, ay, az, y, aA int64
	var aB, aC, z, A, aD, aE, aF, aG, j, aH, aI, aJ, aK, aL, aM, aN int64
	var aO, B, aP, aQ, aR int64
	var aS, aT, aU, aV, aW, C, aX, aY, aZ, a0, a1, a2, D, a3, a4 float64
	E = m.G0
	b = E - 2640
	m.G0 = b
	if 33030144 <= uint32(b+544) {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(F-(b+544)) < 131073 {
		goto b
	}
	Fn8678(m, b+544)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	aS = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[73])))
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[74]))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ac
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = aS
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ae
	Fn10157(m, b+2624, b+320, 621792, 4642224)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ai
	Fn2987(m, b+2608, l1, b+304, b+288)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	aT = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	aU = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[73])))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[74]))))
	l = 5
	Fn9120(m, b+432, l)
	a = m.M
	aV = *(*float64)(unsafe.Add(a, uint32(b)+432))
	f = h + base.I32_trunc_sat_f64_u(aV)
	K = 49922
	*(*uint16)(unsafe.Add(a, uint32(f)+18)) = uint16(K)
	L = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(L)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(J)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = aT
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4681760093488807936
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = 4693342142817370112
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = aU
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(l)
	n = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[75])))
	if n != 0 {
		goto c
	}
	N = Fn10115(m, 621816)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = base.F64_convert_i32_u(N)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = u
	ak = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = am
	Fn9394(m, b+2592, b+272, 2378112, b+256)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
d:
	an = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = an
	v = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = v
	if base.I32_wrap_i64(v) == 0 {
		goto e
	}
	w = 4691818425859702784
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = w
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = x
	ao = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = x
	Fn9166(m, b+2624, b+240, 593144, b+224, 4832232, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	aq = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aq
	aW = *(*float64)(unsafe.Add(a, uint32(c)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = aW
	Fn9120(m, b+496, 2)
	a = m.M
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	ar = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aw
	Fn9876(m, b+480, b+208, b+192, b+176, b+160)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	o = 0
	k = Fn10106(m, o, 2)
	a = m.M
	ax = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ay
	Fn10109(m, k, o, b+144)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+k))) = 1
	C = base.F64_convert_i32_u(k)
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 72
	aX = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[73])))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[74]))))
	p = 4
	Fn9120(m, b+448, p)
	a = m.M
	aY = *(*float64)(unsafe.Add(a, uint32(b)+448))
	g = h + base.I32_trunc_sat_f64_u(aY)
	S = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(S)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4681533044337672192
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+480))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = aZ
	az = *(*int64)(unsafe.Add(a, uint32(b)+488))
	T = 72
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(T)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(az)
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(R)
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = C
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = aX
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[76])))
	if q != 0 {
		goto f
	}
	U = Fn10115(m, 642040)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(U)
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	aA = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aC
	Fn9394(m, b+2624, b+128, 2395320, b+112)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
g:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = z
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	Fn3492(m, b+2624, l1, b+96)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(l1)
	aD = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aE
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1616)))
	a1 = *(*float64)(unsafe.Add(a, uint32(c)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aG
	Fn9120(m, b+464, 2)
	a = m.M
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	aH = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aM
	Fn9876(m, b+2624, b+80, b+64, b+48, b+32)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[74]))))
	D = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[73])))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = base.I64_extend_i32_u(r) & 255
	s = 5
	Fn9120(m, l0, s)
	a = m.M
	a3 = *(*float64)(unsafe.Add(a, uint32(l0)))
	d = h + base.I32_trunc_sat_f64_u(a3)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aF)
	aO = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(aO)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(aN)
	Y = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(Y)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = a0
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+512))
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = a4
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = a2
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = D
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = 0
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(s)
	t = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[77])))
	if t != 0 {
		goto h
	}
	Z = Fn10115(m, 642088)
	a = m.M
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(Z)
	aP = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b))) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn9394(m, b+2624, b+16, 2395392, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
i:
	m.G0 = b + 2640
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(n)
	goto d
e:
	Fn10017(m, 42, 96824)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(q)
	goto g
h:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(t)
	goto i
}
func Fn6918(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var G, b, H, I, g, c, J, k, K, l, h, L, n, N, O, P int32
	var o, Q, R, p, e, S, T, q, U, V, W, X, Y, Z, aa, ab int32
	var r, f, s, t, ac, ad int32
	var d, u, ae, af, v, ag, ah, ai, aj, ak, al, w, am, an, ao, ap int64
	var aq, x, i, ar, as, at, au, av, aw, y, ax, ay, z, az, aA, aB int64
	var aC, aD, aE, aF, A, aG, B, C, aH, D, aI, aJ, aK, aL, aM, E int64
	var aN, aO, aP int64
	var j, aQ, aR, aS, aT, F, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 float64
	var a4, a5 float64
	G = m.G0
	b = G - 2656
	m.G0 = b
	if 33030144 <= uint32(b+608) {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(H-(b+608)) < 131073 {
		goto b
	}
	Fn8678(m, b+608)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	u = 37
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = u
	j = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = j
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	c = g + l1
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	aQ = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ae
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	k = g + J
	af = int64(*(*uint8)(unsafe.Add(a, uint32(k)+1616)))
	aR = *(*float64)(unsafe.Add(a, uint32(k)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = af
	Fn9120(m, b+544, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = j
	v = int64(*(*uint8)(unsafe.Add(a, uint32(c)+160)))
	aS = *(*float64)(unsafe.Add(a, uint32(c)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	ag = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	ai = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = v
	ak = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ak
	Fn9876(m, b+416, b+304, b+288, b+272, b+256)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	aT = *(*float64)(unsafe.Add(a, uint32(b)+416))
	al = *(*int64)(unsafe.Add(a, uint32(b)+424))
	l = 2
	Fn9120(m, l0, l)
	a = m.M
	F = *(*float64)(unsafe.Add(a, uint32(l0)))
	h = g + base.I32_trunc_sat_f64_u(F)
	L = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(L)
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(al)
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = aT
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4693357261102252032
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(l)
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[78])))
	if n != 0 {
		goto c
	}
	N = Fn10115(m, 601736)
	a = m.M
	w = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(N)
	am = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = w
	Fn9394(m, b+416, b+240, 2356584, b+224)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
d:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	o = g + P
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(o)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ap
	aU = *(*float64)(unsafe.Add(a, uint32(o)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aU
	aq = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	Fn9120(m, b+480, 2)
	a = m.M
	aV = *(*float64)(unsafe.Add(a, uint32(c)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aV
	x = int64(*(*uint8)(unsafe.Add(a, uint32(c)+176)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = x
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = i
	ar = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	at = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = x
	av = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = av
	Fn9876(m, b+416, b+208, b+192, b+176, b+160)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	aW = *(*float64)(unsafe.Add(a, uint32(b)+416))
	aw = *(*int64)(unsafe.Add(a, uint32(b)+424))
	aX = *(*float64)(unsafe.Add(a, uint32(c)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = aX
	y = int64(*(*uint8)(unsafe.Add(a, uint32(c)+176)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	ax = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ax
	Fn10157(m, b+416, b+144, 128032, 4570368)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	aY = *(*float64)(unsafe.Add(a, uint32(b)+416))
	ay = *(*int64)(unsafe.Add(a, uint32(b)+424))
	p = 5
	Fn9120(m, b+432, p)
	a = m.M
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+432))
	e = g + base.I32_trunc_sat_f64_u(aZ)
	S = 7
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(S)
	T = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(T)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(aq)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(aw)
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(ay)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = F
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4693360284759228416
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = aW
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = 0
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = aY
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[79])))
	if q != 0 {
		goto e
	}
	U = Fn10115(m, 601768)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(U)
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = z
	az = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aB
	Fn9394(m, b+416, b+128, 2356656, b+112)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
f:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	aC = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aF
	Fn6919(m, b+416, W, b+96, b+80)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(c)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = a0
	A = int64(*(*uint8)(unsafe.Add(a, uint32(c)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	aG = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	Fn10157(m, b+576, b+64, 111736, 4570440)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = B
	C = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	aH = *(*int64)(unsafe.Add(a, uint32(b)+584))
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+576))
	Fn3492(m, b+560, Z, b+48)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 37
	a2 = *(*float64)(unsafe.Add(a, uint32(c)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = a2
	D = int64(*(*uint8)(unsafe.Add(a, uint32(c)+176)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	aI = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aI
	Fn10157(m, b+512, b+32, 128032, 4570512)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+512))
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+520))
	r = 5
	Fn9120(m, b+416, r)
	a = m.M
	aK = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aL
	a4 = *(*float64)(unsafe.Add(a, uint32(l0)))
	f = g + base.I32_trunc_sat_f64_u(a4)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = a1
	s = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(s)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4686656218767294464
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = 4693384474015039488
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(aH)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(s)
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = a5
	aM = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(aM)
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(aJ)
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = a3
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(r)
	t = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[80])))
	if t != 0 {
		goto g
	}
	ac = Fn10115(m, 601824)
	a = m.M
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(ac)
	aN = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	Fn9394(m, b+416, b+16, 2356728, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
h:
	m.G0 = b + 2656
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(n)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(q)
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(t)
	goto h
}
func Fn6947(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var y, b, z, A, f, c, B, C, D, E, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, S, T, U, V int32
	var d, h, i, j, W, X, k, l, Y, Z, n, o, aa, ab, p, q int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int64
	var as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int64
	var r, s, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int64
	var t, u, aW, aX, v, w, aY, aZ int64
	var e, g, x float64
	_, _ = B, C
	y = m.G0
	b = y - 2736
	m.G0 = b
	if 33030144 <= uint32(b+688) {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(z-(b+688)) < 131073 {
		goto e
	}
	Fn8678(m, b+688)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d
	e = *(*float64)(unsafe.Add(a, uint32(l5)))
	h = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if h != 1 {
		goto g
	}
	if base.F64_eq(e, float64(155)) != 0 {
		goto b
	}
	if base.F64_eq(e, float64(195)) != 0 {
		goto b
	}
	if base.F64_eq(e, float64(211)) != 0 {
		goto b
	}
	if base.F64_ne(e, float64(212)) != 0 {
		goto d
	}
b:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if V == 0 {
		goto h
	}
	v = 2
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = v
	w = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aZ
	Fn10004(m, l0, b+16, b)
	a = m.M
a:
	m.G0 = b + 2736
	return
c:
	return
d:
	i = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = i
	j = 4640361281679785984
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = j
	W = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = i
	D = Fn10154(m, b+496, b+480)
	a = m.M
	if D != 0 {
		goto i
	}
	k = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = k
	l = 4640572387912318976
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = l
	Y = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = k
	E = Fn10154(m, b+384, b+368)
	a = m.M
	if E != 0 {
		goto f
	}
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = n
	o = 4641909394051694592
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = o
	aa = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = n
	F = Fn10154(m, b+352, b+336)
	a = m.M
	if F != 0 {
		goto f
	}
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = p
	q = 4639868700470542336
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = q
	ac = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = p
	G = Fn10154(m, b+208, b+192)
	a = m.M
	if G == 0 {
		goto j
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = af
	Fn10157(m, b+672, b+176, 172760, 3793128)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aj
	I = Fn10154(m, b+160, b+144)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 2
	g = base.F64_convert_i32_s(I)
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = g
	x = float64(0)
	if base.F64_gt(g, x)|base.F64_lt(g, x) != 0 {
		goto k
	}
	ak = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = al
	Fn10157(m, b+640, b+128, 172776, 3793200)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ap
	K = Fn10154(m, b+112, b+96)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_s(K)
k:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if L == 0 {
		goto l
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = at
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
g:
	f = base.I32_trunc_sat_f64_u(e)
	c = base.I32_wrap_i64(h)
	B = base.B2i32(c != 1)
	if c != 1 {
		goto m
	}
	if f == 155 {
		goto b
	}
m:
	if c != 1 {
		goto n
	}
	if f == 195 {
		goto b
	}
n:
	C = base.B2i32(c != 1)
	if c != 1 {
		goto o
	}
	if f == 211 {
		goto b
	}
o:
	if c != 1 {
		goto d
	}
	if f == 212 {
		goto b
	}
	goto d
j:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if U == 0 {
		goto p
	}
	t = 2
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = t
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aX
	Fn10004(m, l0, b+48, b+32)
	a = m.M
	goto a
l:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aV
	goto a
f:
	aG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aH
	Fn10157(m, b+672, b+320, 128816, 3793056)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = r
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = r
	aI = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aJ
	Fn9878(m, b+544, b+304, b+288)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aN
	S = Fn10154(m, b+272, b+256)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_s(S)
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if T == 0 {
		goto q
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aR
	Fn10004(m, l0, b+240, b+224)
	a = m.M
	goto a
i:
	au = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = av
	Fn10157(m, b+672, b+464, 163968, 3792984)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = az
	O = Fn10154(m, b+448, b+432)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_s(O)
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if P != 0 {
		aA = *(*int64)(unsafe.Add(a, uint32(b)+664))
		*(*int64)(unsafe.Add(a, uint32(b)+424)) = aA
		aB = *(*int64)(unsafe.Add(a, uint32(b)+656))
		*(*int64)(unsafe.Add(a, uint32(b)+416)) = aB
		aC = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b)+400)) = aC
		aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+408)) = aD
		Fn10004(m, l0, b+416, b+400)
		a = m.M
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aF
	goto a
q:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aT
	goto a
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto a
}
func Fn7868(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ab, b, ac, ad, ae, af, t, e, g, ag, h, p, ah, u, v, w int32
	var ai, aj, x, f, i, ak, j, q, al, y, z, A, am, an, d, ao int32
	var B, k, ap, l, r, aq, C, D, E, ar, F, as, G, n, at, o int32
	var s, au, H, I, J, av, aw, ax int32
	var c, K, ay, az, aA, aB, aC, aD, L, N, aE, aF, aG, aH, aI, aJ int64
	var aK, aL, O, P, Q, R, aM, aN, S, aO, aP, aQ, aR, aS, aT, aU int64
	var aV, aW, aX, T, aY, aZ, a0, a1, a2, U, V, a3, a4, a5, a6, a7 int64
	var a8, a9, ba, W int64
	var X, Y, bb, bc, bd, be, Z, aa, bf, bg, bh, bi, bj float64
	ab = m.G0
	b = ab - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ac-(b+416)) < 131073 {
		goto c
	}
	Fn8678(m, b+416)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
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
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ae != 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4607182418800017408
l:
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(K+-1) {
		goto m
	}
	X = *(*float64)(unsafe.Add(a, uint32(l3)))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) == 1 {
		goto d
	}
e:
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aH
	x = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	bd = *(*float64)(unsafe.Add(a, uint32(l2)))
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aI == 7 {
		goto n
	}
	i = x
o:
	if i == 0 {
		j = x
		goto p
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(f+i)+6)))
	j = ak
p:
	if j == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(f+j<<2&28)+uint32(_consts[81])))
	if int32(uint32(q)>>16) != j {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(f+i)+12))
	y = f + al
	z = q & 65535
	A = z << 3
	aJ = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aJ
	be = *(*float64)(unsafe.Add(a, uint32(y+A+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = be
q:
	O = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = P
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Q
	R = 4623507967449235456
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = O
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aM
	Fn9870(m, b+400, b+176, b+160, b+144)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	d = f
r:
	S = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if 1 < uint64(S+-1) {
		goto s
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+400))
	aa = float64(0)
	if base.F64_gt(Z, aa)|base.F64_lt(Z, aa) != 1 {
		goto b
	}
g:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	m.G0 = b + 2464
	return
a:
	return
d:
	t = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	bb = *(*float64)(unsafe.Add(a, uint32(l2)))
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aA == 7 {
		goto t
	}
	g = t
u:
	if g == 0 {
		h = t
		goto v
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(e+g)+6)))
	h = ag
v:
	if h == 0 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(e+h<<2&28)+uint32(_consts[82])))
	if int32(uint32(p)>>16) != h {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e+g)+12))
	u = e + ah
	v = p & 65535
	w = v << 3
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(u+v+w&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aB
	bc = *(*float64)(unsafe.Add(a, uint32(u+w+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = bc
w:
	L = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = L
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aF
	Fn9881(m, b+400, b+224, b+208)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	d = e
	goto r
m:
	if K == 0 {
		goto e
	}
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = az
	af = Fn10003(m, b+256)
	a = m.M
	if af == 0 {
		goto e
	}
	goto d
t:
	g = base.I32_trunc_sat_f64_u(bb)
	goto u
h:
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aD
	Fn9162(m, b+288, b+240, 268040, 3081912)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto w
n:
	i = base.I32_trunc_sat_f64_u(bd)
	goto o
f:
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aL
	Fn9162(m, b+288, b+192, 264544, 3081984)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto q
b:
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aR
	B = 0
	bf = *(*float64)(unsafe.Add(a, uint32(l2)))
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aS == 7 {
		goto x
	}
	k = B
y:
	if k == 0 {
		l = B
		goto z
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(d+k)+6)))
	l = ap
z:
	if l == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(d+l<<2&28)+uint32(_consts[83])))
	if int32(uint32(r)>>16) != l {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d+k)+12))
	C = d + aq
	D = r & 65535
	E = D << 3
	aT = int64(*(*uint8)(unsafe.Add(a, uint32(C+D+E&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aT
	bg = *(*float64)(unsafe.Add(a, uint32(C+E+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = bg
A:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aX
	F = d + l1
	bh = *(*float64)(unsafe.Add(a, uint32(F)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = bh
	T = int64(*(*uint8)(unsafe.Add(a, uint32(F)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	aY = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aY
	Fn10157(m, b+336, b+96, 236192, 3082128)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	G = 0
	bi = *(*float64)(unsafe.Add(a, uint32(l2)))
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aZ == 7 {
		goto B
	}
	n = G
C:
	if n == 0 {
		o = G
		goto D
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(d+n)+6)))
	o = at
D:
	if o == 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(d+o<<2&28)+uint32(_consts[84])))
	if int32(uint32(s)>>16) != o {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(d+n)+12))
	H = d + au
	I = s & 65535
	J = I << 3
	a0 = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a0
	bj = *(*float64)(unsafe.Add(a, uint32(H+J+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = bj
k:
	U = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	Fn10157(m, b+304, b+64, 245768, 3082272)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b))) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a5
	Fn9876(m, b+288, b+48, b+32, b+16, b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto g
s:
	if S == 0 {
		goto b
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aP
	ao = Fn10003(m, b+128)
	a = m.M
	if ao != 0 {
		goto g
	}
	goto b
x:
	k = base.I32_trunc_sat_f64_u(bf)
	goto y
i:
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aV
	Fn9162(m, b+288, b+112, 245448, 3082056)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto A
B:
	n = base.I32_trunc_sat_f64_u(bi)
	goto C
j:
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a2
	Fn9162(m, b+288, b+80, 245536, 3082200)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn8593(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var J, b, K, L, N, f, c, O, P, Q, R, S, g, T, h, o int32
	var U, p, q, r, V, W, X, Y int32
	var d, s, t, Z, aa, ab, ac, i, u, v, ad, ae, af, ag, w, x int64
	var e, y, ah, ai, j, aj, ak, al, am, an, ao, ap, aq, z, k, A int64
	var B, C, ar, as, at, au, av, aw, ax, ay, D, E, az, aA, aB, aC int64
	var F, G, l, aD, aE, aF, aG, aH, aI, H, n, I, aJ, aK, aL, aM int64
	var aN, aO int64
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 float64
	J = m.G0
	b = J - 2880
	m.G0 = b
	if 33030144 <= uint32(b+832) {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(K-(b+832)) < 131073 {
		goto b
	}
	Fn8678(m, b+832)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	N = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	c = f + l1
	aP = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d
	s = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = s
	aQ = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[85])))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = aQ
	t = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[86]))))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	Z = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = t
	Fn9876(m, b+816, b+544, b+528, b+512, b+496)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	aR = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = aR
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = i
	u = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = u
	aS = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[87])))
	v = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[88]))))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = aS
	ad = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = v
	ag = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ae
	Fn9876(m, b+768, b+480, b+464, b+448, b+432)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	w = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = w
	x = 6
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = x
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e
	y = 7
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = e
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ah
	aT = *(*float64)(unsafe.Add(a, uint32(c)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = aT
	aU = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[85])))
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[86]))))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ai
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e
	Fn9121(m, b+736, b+416, b+400, b+384)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	aj = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	an = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = al
	ap = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aq
	Fn9933(m, b+624, b+368, b+352, b+336, b+320, b+304)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	aV = *(*float64)(unsafe.Add(a, uint32(c)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = aV
	z = int64(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = z
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = k
	A = 2
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = A
	B = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = B
	C = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[88]))))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = C
	aW = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[87])))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = z
	ar = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = k
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = A
	Fn9933(m, b+624, b+288, b+272, b+256, b+240, b+224)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aX = *(*float64)(unsafe.Add(a, uint32(l2)))
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if av == 7 {
		goto e
	}
	g = 0
f:
	if g == 0 {
		h = N
		goto g
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(f+g)+6)))
	h = T
g:
	if h == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(f+h<<2&28)+uint32(_consts[89])))
	if int32(uint32(o)>>16) != h {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(f+g)+12))
	p = f + U
	q = o & 65535
	r = q << 3
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aw
	aY = *(*float64)(unsafe.Add(a, uint32(p+r+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = aY
d:
	D = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = D
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aC
	Fn9870(m, l0, b+192, b+176, b+160)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(c)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = aZ
	F = int64(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = F
	G = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[86]))))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = G
	a0 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[85])))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = a0
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	aD = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = G
	aG = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aI
	Fn9933(m, b+624, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(c)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = a1
	H = int64(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = H
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = n
	I = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[88]))))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = I
	a2 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[87])))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	aM = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b))) = aO
	Fn9933(m, b+624, b+64, b+48, b+32, b+16, b)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		m.G0 = b + 2880
		return
	}
a:
	return
e:
	g = base.I32_trunc_sat_f64_u(aX)
	goto f
c:
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ay
	Fn9162(m, b+624, b+208, 641488, 6184752)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn8742(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, F, aC, aD int64
	var aE, G, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, f int64
	var H, I, J, K, aS, aT, aU, L, aV, aW, aX int64
	var aY, b, h, N, n, e, aZ, c, l, i, a0, a1, O, P, Q, a2 int32
	var j, a3, a4, R, S, s, t, g, T, U, V, u, W, v, X, Y int32
	var a5, a6, Z, aa, a7, ab, ac, a8, a9, ba, ad, bb, bc, w, bd, be int32
	var bf, x, bg, bh, ae, bi, bj, bk, o, y, z, A, af, ag, bl, bm int32
	var B, bn, bo, bp, bq, br, bs, ah, ai, p, C, bt, bu, bv, aj, bw int32
	var ak, bx, by, bz int32
	var bA, bB, bC, k, q, al, am, an, D, r, bD, E, ao, ap float64
	d = 0
	aY = m.G0
	b = aY - 416
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	bA = *(*float64)(unsafe.Add(a, uint32(l2)))
	N = base.I32_trunc_sat_f64_u(bA)
	n = h + N
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aZ != 72 {
		goto c
	}
	bB = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = base.I32_trunc_sat_f64_u(bB)
	l = h + c
	i = *(*int32)(unsafe.Add(a, uint32(l)))
	if i < 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(c)
	a0 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if a0 < i {
		goto c
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ar
	Fn9319(m, b+400, b+272)
	a = m.M
	bC = *(*float64)(unsafe.Add(a, uint32(b)+400))
	if base.F64_ne(bC, float64(0)) != 0 {
		goto k
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = at
	Fn9320(m, b+400, b+256)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+400))
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto g
	}
	Q = base.I32_trunc_sat_f64_s(k)
l:
	if i != 0 {
		goto m
	}
	t = 1
h:
	if t&Q == 0 {
		goto c
	}
k:
	g = i + e
	if e < 1 {
		goto b
	}
	T = Fn10111(m, c, g)
	a = m.M
	U = 2147483647
	if uint32(T) < uint32(U) {
		goto n
	}
	V = U
o:
	u = h + V
	W = 3
	v = e << (uint(W) % 32)
	X = i << (uint(W) % 32)
	if X == 0 {
		goto p
	}
	base.MemoryCopy(m, u+v, u, X)
p:
	Y = 0
	a5 = Fn10111(m, N, Y)
	a = m.M
	if v == Y {
		goto q
	}
	base.MemoryCopy(m, u, h+a5, v)
q:
	if c == 0 {
		goto b
	}
	a6 = 0
	Z = *(*int32)(unsafe.Add(a, _consts[90]))
	if Z == a6 {
		goto b
	}
	aa = int32(uint32(c) >> 4)
	if uint32(c) < uint32(Z) {
		goto r
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[91]))
	ab = int32(uint32(c) >> 5)
	ac = a7 + ab&134217472 + ab&224
	av = *(*int64)(unsafe.Add(a, uint32(ac)))
	aw = *(*int64)(unsafe.Add(a, uint32(ac)+16))
	if av&(int64(1)<<(uint(base.I64_extend_i32_u(aa))%64))&(aw^-1) == 0 {
		goto s
	}
r:
	a8 = *(*int32)(unsafe.Add(a, _consts[92]))
	a9 = 1
	*(*uint8)(unsafe.Add(a, uint32(a8+int32(uint32(c)>>9)))) = uint8(a9)
s:
	ba = *(*int32)(unsafe.Add(a, _consts[65]))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ba+aa))))
	if ad == 72 {
		goto b
	}
	if ad == 246 {
		goto b
	}
	bb = 72
	bc = *(*int32)(unsafe.Add(a, _consts[93]))
	w = int32(uint32(c) >> 13)
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(bc+w))))
	switch bd + -1 {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
b:
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	y = o + c
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(z) <= uint32(g) {
		B = o
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if uint32(A) <= uint32(g) {
		B = o
		goto i
	}
	if uint32(z) < uint32(A) {
		goto v
	}
	af = A
w:
	ag = (af - g) << 3
	if ag == 0 {
		goto x
	}
	bl = *(*int32)(unsafe.Add(a, uint32(y)+4))
	base.MemoryFill(m, o+bl+g<<3, int32(0), ag)
x:
	bm = *(*int32)(unsafe.Add(a, _consts[0]))
	B = bm
i:
	*(*int32)(unsafe.Add(a, uint32(B+c))) = g
	ap = base.F64_convert_i32_s(g)
y:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = ap
	m.G0 = b + 416
	return
z:
	Fn10017(m, 42, 47976)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn10017(m, 45, 48024)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ay
	Fn8723(m, b+368, b+240)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aA
	Fn9188(m, b+400, b+224)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+400))
	if e < 1 {
		goto B
	}
	al = base.F64_convert_i32_u(e)
	am = base.F64_add(q, al)
	if base.F64_gt(am, float64(9.007199254740991e+15)) != 0 {
		goto z
	}
	if base.F64_gt(am, float64(4.294967295e+09)) == 0 {
		goto C
	}
	aB = int64(*(*uint32)(unsafe.Add(a, uint32(b)+376)))
	if aB == 72 {
		goto A
	}
C:
	an = float64(0)
	if base.F64_gt(q, an) == 0 {
		goto D
	}
	D = q
E:
	r = base.F64_add(D, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = r
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = F
	aC = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = F
	aE = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aE
	Fn9189(m, b+400, b+208, b+192)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_add(base.F64_add(D, al), float64(-1))
	bD = *(*float64)(unsafe.Add(a, uint32(b)+400))
	if base.F64_eq(bD, float64(0)) != 0 {
		goto F
	}
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = r
	G = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = G
	aF = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = G
	aH = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aH
	Fn9193(m, b+304, b+144, b+128)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aN
	Fn9210(m, b+400, b+112, b+96, b+80)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
G:
	if base.F64_gt(r, float64(0)) != 0 {
		D = r
		goto E
	}
D:
	ah = 1
	if ah < e {
		goto H
	}
	ai = ah
I:
	p = 0
	C = h
	E = an
J:
	bt = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(bt) <= uint32(p) {
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(bu) <= uint32(p) {
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(n)+4))
	f = *(*int64)(unsafe.Add(a, uint32(C+bv)))
	if f == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(f) {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f
e:
	I = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = J
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = K
	aS = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = E
	aU = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aU
	Fn9210(m, b+400, b+64, b+48, b+32)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	ak = p + 1
	if ai != ak {
		p = ak
		C = C + 8
		E = base.F64_add(E, float64(1))
		goto J
	}
B:
	ao = base.F64_add(q, base.F64_convert_i32_s(e))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = ao
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = L
	aV = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	aX = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = aX
	Fn9236(m, b+400, b+16, b)
	a = m.M
	bx = m.ExcPending
	if bx == 0 {
		ap = ao
		goto y
	}
a:
	return
g:
	if base.F64_lt(k, float64(0)) != 0 {
		goto L
	}
	O = 2147483647
M:
	if base.F64_ne(k, k) != 0 {
		goto N
	}
	P = O
O:
	Q = P
	goto l
L:
	O = -2147483648
	goto M
N:
	P = 0
	goto O
m:
	a2 = *(*int32)(unsafe.Add(a, uint32(l)))
	j = 0
P:
	if uint32(a2) <= uint32(j) {
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(a3) <= uint32(j) {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	au = *(*int64)(unsafe.Add(a, uint32(h+a4+j<<3)))
	if au == 0 {
		goto f
	}
	R = 1
	S = j + R
	if S < j {
		goto Q
	}
	s = S
R:
	if s < i {
		j = s
		goto P
	}
	t = R
	goto h
f:
	t = 0
	goto h
Q:
	s = 2147483647
	goto R
n:
	V = T
	goto o
j:
	bk = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*uint8)(unsafe.Add(a, uint32(bk+int32(uint32(c)>>4)))) = uint8(bb)
	goto b
u:
	if c&8191 != 0 {
		goto b
	}
	goto j
t:
	be = 0
	bf = *(*int32)(unsafe.Add(a, _consts[94]))
	x = bf + w*12
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	if bg&8 == be {
		ae = w
		goto S
	}
	bh = *(*int32)(unsafe.Add(a, uint32(x)+8))
	ae = bh
S:
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	bj = base.I32_rem_u_s(c-ae<<13, bi)
	if bj == 0 {
		goto j
	}
	goto b
v:
	af = z
	goto w
F:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aR
	Fn8735(m, b+400, b+176, b+160)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto G
H:
	ai = e
	goto I
d:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = H
	goto e
K:
	if f&4398046511104 != 0 {
		aj = b + 400
		*(*int64)(unsafe.Add(a, uint32(aj)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aj))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto e
}
func Fn8862(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, t, af, ag, u, v, ah, ai, aj, ak, al, am, w, d, x, an int64
	var ao, y, e, z, ap, A, aq, B, ar, as, C, at, au, D, E, av int64
	var aw, ax, ay, az, aA, F, aB, aC, G, H, aD, aE, aF, aG, aH, aI int64
	var aJ, b, i, I, f, aK, aL, aM, aN, j, J, aO, aP, aQ, K, aR int32
	var aS, aT, aU, L, aV, aW, N, O, P, Q, R, k, S, g, h, l int32
	var n, o, T, U, aX, aY, p, aZ, a0, q, V, a1, a2, a3, r, W int32
	var a4, a5 int32
	var a6, X, Y, a7, a8, c, Z, aa, ab, ac, a9, ba, ad, ae, bb, bc float64
	s = 0
	aJ = m.G0
	b = aJ - 320
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	a6 = *(*float64)(unsafe.Add(a, uint32(l3)))
	I = base.I32_trunc_sat_f64_u(a6)
	f = i + I
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	switch aK {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(I)
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(F+-1) {
		goto n
	}
	ad = *(*float64)(unsafe.Add(a, uint32(l1)))
	ae = float64(0)
	if base.F64_gt(ad, ae)|base.F64_lt(ad, ae) == 1 {
		goto e
	}
a:
	m.G0 = b + 320
	return
f:
	Fn10017(m, 45, 6032)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aP != 0 {
		goto o
	}
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = w
c:
	an = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aR != 1 {
		goto m
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	if aS == 0 {
		goto p
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aT != 0 {
		goto q
	}
p:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = y
d:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
	A = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = *(*float64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = A
	aq = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aq
	Fn8863(m, b+304, b+256)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(B+-1) {
		goto r
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+304))
	aa = float64(0)
	N = base.F64_gt(Z, aa) | base.F64_lt(Z, aa) ^ 1
s:
	if base.F64_lt(c, float64(0))|base.F64_gt(c, float64(4.294967295e+09))|N == 1 {
		goto f
	}
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto g
	}
	Q = base.I32_trunc_sat_f64_s(c)
t:
	R = 0
	k = Fn10106(m, R, Q)
	a = m.M
	if base.F64_gt(c, float64(-1)) == R {
		goto h
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto h
	}
	g = base.I32_trunc_sat_f64_u(c)
u:
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	l = h + k
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(n) <= uint32(g) {
		p = h
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(o) <= uint32(g) {
		p = h
		goto i
	}
	if uint32(n) < uint32(o) {
		goto v
	}
	T = o
w:
	U = (T - g) << 3
	if U == 0 {
		goto x
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l)+4))
	base.MemoryFill(m, h+aX+g<<3, int32(0), U)
x:
	aY = *(*int32)(unsafe.Add(a, _consts[0]))
	p = aY
i:
	*(*int32)(unsafe.Add(a, uint32(p+k))) = g
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(k)
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(C+-1) {
		goto y
	}
	ab = *(*float64)(unsafe.Add(a, uint32(l1)))
	ac = float64(0)
	if base.F64_gt(ab, ac)|base.F64_lt(ab, ac) == 1 {
		goto j
	}
	goto a
k:
	aL = Fn10106(m, 0, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(aL)
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(t+-1) {
		goto z
	}
	X = *(*float64)(unsafe.Add(a, uint32(l1)))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) != 1 {
		goto a
	}
A:
	a7 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(a7) == 87744 {
		goto a
	}
	u = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = u
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = v
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	Fn9303(m, b+304, b+128, b+112, 132808088)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if j&-129 == 67 {
		goto a
	}
	if j < 6 {
		goto a
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+304))
	J = 0
	if base.B2i32(j != 7)|base.B2i32(base.I32_trunc_sat_f64_u(a8) != J) == J {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = am
	Fn9306(m, b+272, b+96, b+80)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	goto a
z:
	if t == 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ag
	aM = Fn10003(m, b+144)
	a = m.M
	if aM == 0 {
		goto a
	}
	goto A
b:
	return
o:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = *(*int64)(unsafe.Add(a, uint32(i+aQ)))
	if d == 0 {
		x = 0
		*(*int64)(unsafe.Add(a, uint32(b)+312)) = x
		*(*int64)(unsafe.Add(a, uint32(b)+304)) = x
		goto c
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
		goto c
	}
	if d&4398046511104 != 0 {
		K = b + 304
		*(*int64)(unsafe.Add(a, uint32(K)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(K))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto c
q:
	aU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = *(*int64)(unsafe.Add(a, uint32(i+aU)))
	if e == 0 {
		z = 0
		*(*int64)(unsafe.Add(a, uint32(b)+312)) = z
		*(*int64)(unsafe.Add(a, uint32(b)+304)) = z
		goto d
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
		goto d
	}
	if e&4398046511104 != 0 {
		L = b + 304
		*(*int64)(unsafe.Add(a, uint32(L)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(L))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto d
r:
	if B == 0 {
		goto f
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = as
	aW = Fn10003(m, b+240)
	a = m.M
	N = base.B2i32(aW == 0)
	goto s
g:
	if base.F64_lt(c, float64(0)) != 0 {
		goto B
	}
	O = 2147483647
C:
	if base.F64_ne(c, c) != 0 {
		goto D
	}
	P = O
E:
	Q = P
	goto t
B:
	O = -2147483648
	goto C
D:
	P = 0
	goto E
h:
	if base.F64_gt(c, float64(0)) != 0 {
		goto F
	}
	S = 0
G:
	g = S
	goto u
F:
	S = -1
	goto G
v:
	T = n
	goto w
j:
	a9 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(a9) == 87744 {
		goto a
	}
	D = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = D
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = E
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = E
	Fn9303(m, b+304, b+208, b+192, 132808088)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if q&-129 == 67 {
		goto a
	}
	if q < 6 {
		goto a
	}
	ba = *(*float64)(unsafe.Add(a, uint32(b)+304))
	V = 0
	if base.B2i32(q != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ba) != V) == V {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aA
	Fn9306(m, b+272, b+176, b+160)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	goto a
y:
	if C == 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = au
	aZ = Fn10003(m, b+224)
	a = m.M
	if aZ == 0 {
		goto a
	}
	goto j
e:
	bb = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bb) == 87744 {
		goto a
	}
	G = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = G
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = H
	aD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	Fn9303(m, b+304, b+48, b+32, 132808088)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if r&-129 == 67 {
		goto a
	}
	if r < 6 {
		goto a
	}
	bc = *(*float64)(unsafe.Add(a, uint32(b)+304))
	W = 0
	if base.B2i32(r != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bc) != W) == W {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b))) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aI
	Fn9306(m, b+272, b+16, b)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	goto a
n:
	if F == 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC
	a2 = Fn10003(m, b+64)
	a = m.M
	if a2 == 0 {
		goto a
	}
	goto e
	goto e
}
func Fn9106(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, R, aG, aH, S, d, aI, aJ, aK, D, e, T, aL, aM, aN, aO int64
	var g, aP, aQ, U, V, aR, aS, aT, aU, aV, W, aW, aX, aY, aZ, a0 int64
	var a1, a2, a3, a4, E, X, a5, a6, a7, a8, a9, ba, bb, bc, bd, be int64
	var bf, bg, bh, bi, bj, Y, bk, bl, bm, bn, bo int64
	var bp, b, bq, F, br, bs, h, bt, Z, t, G, aa, u, j, H, I int32
	var c, bu, bv, bw, bx, ab, ac, ad, by, ae, v, bz, w, x, af, k int32
	var ag, ah, l, ai, J, bA, aj, K, n, ak, al, am, bB, bC, bD, bE int32
	var bF, bG, bH, bI, an, bJ, bK, bL, ao, bM, ap, y, bN, z, A, aq int32
	var o, ar, as, p, at, L, bO, au, N, q, av, aw, O, bP, ax, ay int32
	var bQ, az, bR int32
	var bS, bT, P, aA, bU, i, bV, B, aB, aC, r, aD, bW, bX, f, bY float64
	var C, aE, Q, aF float64
	s = 0
	bp = m.G0
	b = bp - 512
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = s
	bq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bq != 0 {
		goto r
	}
	R = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(l3))) = R
r:
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aH
	F = Fn9097(m, b+336)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bs != 6 {
		goto s
	}
	S = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = S
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(F)
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	Fn9098(m, l0, b+320, b+304, b+288, b+272)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if F == 0 {
		goto k
	}
	Z = 0
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	G = t + 4
	bS = *(*float64)(unsafe.Add(a, uint32(l0)))
	aa = base.I32_trunc_sat_f64_u(bS)
	u = t + aa
	bT = *(*float64)(unsafe.Add(a, uint32(l1)))
	j = t + base.I32_trunc_sat_f64_u(bT)
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = Z
	c = Z
t:
	if 80 < h {
		goto u
	}
	if h == 67 {
		goto l
	}
	if base.B2i32(h == 72) == 0 {
		goto m
	}
	P = float64(0)
	D = 0
	bu = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(bu) <= uint32(c) {
		i = P
		g = D
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(bv) <= uint32(c) {
		i = P
		g = D
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e = *(*int64)(unsafe.Add(a, uint32(G+(I+bw)+-4)))
	if e == 0 {
		i = P
		g = D
		goto b
	}
	if 18444492273895866367 < uint64(e) {
		goto v
	}
	i = base.F64_reinterpret_i64(e)
	g = 1
b:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = i
	r = base.F64_convert_i32_u(c)
d:
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = r
	W = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = W
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = W
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aY
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a4
	Fn9933(m, b+496, b+176, b+160, b+144, b+128, b+112)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+504))
	X = E & 4294967295
	aD = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if 4294967293 < uint32(h+-89) {
		goto n
	}
	if X != 1 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = aD
w:
	if H == 72 {
		goto x
	}
	if H == 81 {
		goto y
	}
	if H != 0 {
		goto z
	}
	Fn10017(m, 42, 66000)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
s:
	Fn10017(m, 42, 53568)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.G0 = b + 512
	return
m:
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = V
	aC = base.F64_convert_i32_u(c)
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aC
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aS = *(*int64)(unsafe.Add(a, uint32(l1)))
	aT = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aR
	Fn9290(m, b+496, b+208, b+192)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aV
	r = aC
	goto d
A:
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	if ac != -1 {
		am = ac
		goto B
	}
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aQ
	ad = b + 256
	by = 0
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	bV = *(*float64)(unsafe.Add(a, uint32(ad)))
	v = ae + base.I32_trunc_sat_f64_u(bV)
	bz = *(*int32)(unsafe.Add(a, uint32(v)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+8))
	x = *(*int32)(unsafe.Add(a, uint32(ae+(bz-w)+-4)))
	if by <= x {
		goto C
	}
	n = -1
e:
	ak = 0
	if ak < n {
		goto D
	}
	al = ak
E:
	am = al
B:
	if uint32(c) < uint32(am) {
		goto F
	}
	aB = float64(0)
	U = 0
G:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = aB
	r = base.F64_convert_i32_u(c)
	goto d
v:
	if e&4398046511104 == 0 {
		goto H
	}
	ab = b + 496
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ab))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	aO = *(*int64)(unsafe.Add(a, uint32(b)+504))
	bU = *(*float64)(unsafe.Add(a, uint32(b)+496))
	i = bU
	g = aO
	goto b
l:
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = T
	aA = base.F64_convert_i32_u(c)
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aA
	aL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = T
	Fn9060(m, b+480, b+240, b+224)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	r = aA
	goto d
u:
	if h == 81 {
		goto A
	}
	if base.B2i32(h == 195) == 0 {
		goto m
	}
	goto l
H:
	i = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	g = int64(uint64(e)>>43) & 255
	goto b
C:
	af = *(*int32)(unsafe.Add(a, uint32(v)))
	if -1 < af {
		K = af
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if 83 <= k {
		goto I
	}
	l = 1
g:
	ai = -1
	J = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if ai < J {
		goto J
	}
	if x < w {
		K = ai
		goto f
	}
	B = base.F64_floor(base.F64_div(base.F64_convert_i32_s(x-w), base.F64_convert_i32_u(l)))
	if base.F64_gt(B, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(B, float64(2.147483648e+09)) == 0 {
		goto o
	}
	n = base.I32_trunc_sat_f64_s(B)
	goto e
f:
	n = K
	goto e
I:
	if !(85 <= uint32(k)) {
		l = 2
		goto g
	}
	if !(87 <= uint32(k)) {
		l = 4
		goto g
	}
	if k == 90 {
		goto K
	}
	ag = 8
L:
	if k == 89 {
		goto M
	}
	ah = ag
N:
	l = ah
	goto g
K:
	ag = 4
	goto L
M:
	ah = 2
	goto N
J:
	if x < J*l+w {
		goto O
	}
	aj = J
P:
	K = aj
	goto f
o:
	bA = Fn10005(m, B)
	a = m.M
	n = bA
	goto e
O:
	aj = -1
	goto P
D:
	al = n
	goto E
F:
	bB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(G+(c+bB)))))
	aB = base.F64_convert_i32_u(bC)
	U = 1
	goto G
n:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aD
	if X != 1 {
		goto Q
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a6
R:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ba
	goto w
Q:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a8
	Fn9062(m, b+368, b+96)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto R
c:
	az = c + 1
	if F != az {
		I = I + 8
		c = az
		goto t
	}
	goto k
z:
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = r
	bk = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	bl = *(*int64)(unsafe.Add(a, uint32(l0)))
	bm = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	bn = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b))) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bk
	Fn9292(m, b+496, b+32, b+16, b)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto c
y:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if bd != 1 {
		goto S
	}
	bW = *(*float64)(unsafe.Add(a, uint32(b)+480))
	f = bW
T:
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	if an != -1 {
		O = an
		goto p
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(bJ-bK+t)))
	if bL&2147483647 == 2147483646 {
		O = 0
		goto p
	}
	bi = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bj
	ao = b + 64
	bM = 0
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	bY = *(*float64)(unsafe.Add(a, uint32(ao)))
	y = ap + base.I32_trunc_sat_f64_u(bY)
	bN = *(*int32)(unsafe.Add(a, uint32(y)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	A = *(*int32)(unsafe.Add(a, uint32(ap+(bN-z)+-4)))
	if bM <= A {
		goto U
	}
	q = -1
h:
	av = 0
	if av < q {
		goto V
	}
	aw = av
W:
	O = aw
p:
	if uint32(O) <= uint32(c) {
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto X
	}
	ay = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
Y:
	*(*uint8)(unsafe.Add(a, uint32(G+(c+bP)))) = uint8(ay)
	goto c
x:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bc
	Fn10112(m, aa, c, b+48)
	a = m.M
	goto c
S:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if bH != 1 {
		goto Z
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bf
aa:
	bX = *(*float64)(unsafe.Add(a, uint32(b)+496))
	f = bX
	goto T
Z:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bh
	Fn9062(m, b+496, b+80)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto aa
U:
	aq = *(*int32)(unsafe.Add(a, uint32(y)))
	if -1 < aq {
		N = aq
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if 83 <= o {
		goto ab
	}
	p = 1
j:
	at = -1
	L = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if at < L {
		goto ac
	}
	if A < z {
		N = at
		goto i
	}
	C = base.F64_floor(base.F64_div(base.F64_convert_i32_s(A-z), base.F64_convert_i32_u(p)))
	if base.F64_gt(C, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(C, float64(2.147483648e+09)) == 0 {
		goto q
	}
	q = base.I32_trunc_sat_f64_s(C)
	goto h
i:
	q = N
	goto h
ab:
	if !(85 <= uint32(o)) {
		p = 2
		goto j
	}
	if !(87 <= uint32(o)) {
		p = 4
		goto j
	}
	if o == 90 {
		goto ad
	}
	ar = 8
ae:
	if o == 89 {
		goto af
	}
	as = ar
ag:
	p = as
	goto j
ad:
	ar = 4
	goto ae
af:
	as = 2
	goto ag
ac:
	if A < L*p+z {
		goto ah
	}
	au = L
ai:
	N = au
	goto i
q:
	bO = Fn10005(m, C)
	a = m.M
	q = bO
	goto h
ah:
	au = -1
	goto ai
V:
	aw = q
	goto W
X:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		ax = 0
		goto aj
	}
	aE = float64(4.294967296e+09)
	Q = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), aE)), f)
	if base.F64_lt(Q, float64(0)) != 0 {
		goto ak
	}
	aF = Q
al:
	ax = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aF))
aj:
	ay = ax
	goto Y
ak:
	aF = base.F64_add(Q, aE)
	goto al
}
