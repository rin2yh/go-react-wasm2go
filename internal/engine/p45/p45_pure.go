package p45

import (
	base "github.com/rin2yh/goreact/internal/engine/base"
	_ "github.com/rin2yh/goreact/internal/engine/p44"
	"math"
	"unsafe"
)

func Fn46(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var L, b, N, O, n, e, f, P, g, j, Q, o, p, q, R, S int32
	var T, U, V, W, X, Y, k, Z, r, h, aa, i, l, ab, s, t int32
	var u, ac, ad, v, ae, af, w, ag, x, ah, ai int32
	var d, aj, ak, al, am, y, z, an, ao, A, B, C, ap, aq, ar, as int64
	var at, D, E, F, au, av, aw, ax, ay, G, H, az, I, c, J, aA int64
	var aB, aC, aD, aE, aF, aG, aH, aI, K int64
	var aJ, aK, aL, aM, aN, aO, aP, aQ float64
	L = m.G0
	b = L - 4624
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(N-(b+480)) < 131073 {
		goto b
	}
	Fn937(m, b+480)
	a = m.M
	O = m.ExcPending
	if O != 0 {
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
	n = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	aJ = *(*float64)(unsafe.Add(a, uint32(l3)))
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aj == 7 {
		goto g
	}
	f = n
h:
	if f == 0 {
		g = n
		goto i
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(e+f)+6)))
	g = P
i:
	if g == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(e+g<<2&28)+uint32(_consts[2])))
	if int32(uint32(j)>>16) != g {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e+f)+12))
	o = e + Q
	p = j & 65535
	q = p << 3
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(o+p+q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = ak
	aK = *(*float64)(unsafe.Add(a, uint32(o+q+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = aK
j:
	y = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = y
	Fn834(m, b+464, b+240)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if T != 7 {
		goto k
	}
	aL = *(*float64)(unsafe.Add(a, uint32(b)+464))
	if base.I32_trunc_sat_f64_u(aL) == 0 {
		goto d
	}
k:
	an = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ao
	Fn838(m, b+2576, l1, b+224)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = B
	if 33030144 <= uint32(b+2576) {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(V-(b+2576)) < 131073 {
		goto e
	}
	Fn937(m, b+2576)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
e:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = C
	ap = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aq
	Fn2649(m, b+2544, b+208, 72472, 1200104)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	if ar != 1 {
		goto l
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	if base.F64_eq(aM, float64(9)) != 0 {
		k = b + 2528
		goto m
	}
l:
	as = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = at
	Fn2649(m, b+2560, b+192, 94616, 1200176)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	k = b + 2560
m:
	D = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = D
	E = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = D
	Fn2649(m, b+416, b+176, 95176, 1289744)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = F
	au = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = au
	if base.I32_wrap_i64(F) != 7 {
		goto n
	}
	aN = *(*float64)(unsafe.Add(a, uint32(b)+464))
	if base.I32_trunc_sat_f64_u(aN) == 0 {
		goto d
	}
n:
	r = 0
	aO = *(*float64)(unsafe.Add(a, uint32(l3)))
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if av == 7 {
		goto o
	}
	h = r
p:
	if h == 0 {
		i = r
		goto q
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(e+h)+6)))
	i = aa
q:
	if i == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(e+i<<2&28)+uint32(_consts[3])))
	if int32(uint32(l)>>16) != i {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e+h)+12))
	s = e + ab
	t = l & 65535
	u = t << 3
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = aw
	aP = *(*float64)(unsafe.Add(a, uint32(s+u+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = aP
r:
	G = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = G
	Fn2649(m, b+384, b+144, 87640, 1289888)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	v = e + l1
	az = int64(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[4]))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = az
	aQ = *(*float64)(unsafe.Add(a, uint32(v)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aQ
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[6]))
	w = Fn2518(m, ae, 6)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	x = w + ag
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(x))) = af + 133
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(w)
	I = 6
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = I
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	J = 2
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	aA = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	aB = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	aD = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn833(m, b+2576, b+128, l1, b+112, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
d:
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ai == 0 {
		goto s
	}
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aI
t:
	m.G0 = b + 4624
	return
a:
	return
g:
	f = base.I32_trunc_sat_f64_u(aJ)
	goto h
c:
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = am
	Fn1559(m, b+2576, b+256, 98344, 1289672)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto j
o:
	h = base.I32_trunc_sat_f64_u(aO)
	goto p
f:
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ay
	Fn1559(m, b+2576, b+160, 98344, 1289816)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto r
s:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	goto t
}
func Fn89(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ad, b, ae, af, ag, ah, ai, i, aj, ak, al, am, an, c, ao, ap int32
	var aq, j, ar, k, l, as, at, au, av, aw, n, ax, o, p, ay, az int32
	var aA, q, aB, r, s, aC, aD, aE, aF, aG, t, aH, u, v, aI, aJ int32
	var aK, aL, aM, w, aN, x, y, aO, aP, e, aQ, aR, aS, z, aT, A int32
	var B, aU, aV, aW, aX, C, aY, D, E, aZ, a0, a1, a2, a3, F, a4 int32
	var G, H, a5, a6, a7, a8, a9 int32
	var I, ba, bb, J, K, bc, L, N, bd, be, O, f, bf, bg, bh, bi int64
	var bj, P, h, Q, R, bk, bl, g, bm, bn, bo, bp, bq, br, S, T int64
	var U, V, W, bs, bt, X, bu, bv, Y, bw, bx, by, bz, bA, bB, Z int64
	var bC, bD, d, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, aa, bO, bP int64
	var ab, bQ, ac, bR, bS, bT, bU, bV float64
	ad = m.G0
	b = ad - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ae-(b+416)) < 131073 {
		goto g
	}
	Fn937(m, b+416)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
g:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = I
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bb
	Fn2649(m, b+384, b+272, 90344, 1137176)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+384))
	J = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	*(*float64)(unsafe.Add(a, uint32(l0))) = ab
	if J != 1 {
		goto k
	}
	if base.F64_eq(ab, float64(-1)) != 0 {
		goto l
	}
k:
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = K
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bc
	if base.I32_wrap_i64(K) == 0 {
		goto m
	}
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = L
	N = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = N
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bd
	Fn1565(m, b+384, b+256, 90344, b+240, 1137248, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	i = ai + l1
	bQ = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[7])))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = bQ
	O = int64(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[8]))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = O
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	bf = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bh
	Fn1716(m, b+336, b+224, b+208, b+192)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
l:
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bj
	Fn2649(m, b+336, b+176, 90320, 1137320)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+336))
	P = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	*(*float64)(unsafe.Add(a, uint32(l0))) = ac
	h = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if base.I32_wrap_i64(P) != 7 {
		goto n
	}
	if base.I32_trunc_sat_f64_u(ac) == 0 {
		goto o
	}
n:
	if h == 0 {
		goto p
	}
	Q = 7
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Q
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = R
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Q
	Fn1565(m, b+400, b+160, 90320, b+144, 1137392, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = g
	bm = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	Fn1727(m, b+336, b+128, b+112)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
o:
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	c = an + l1
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[9]))) = uint8(ao)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[10]))) = 0
	Fn92(m, b+336, l1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+2400)) = uint8(h)
	bR = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+2392)) = bR
	if uint32(base.I32_wrap_i64(h)) < 3 {
		goto b
	}
	aq = 0
	j = *(*int32)(unsafe.Add(a, _consts[11]))
	if j == aq {
		goto b
	}
	if uint32(l1) < uint32(j) {
		goto q
	}
	ar = *(*int32)(unsafe.Add(a, _consts[12]))
	k = int32(uint32(l1) >> 5)
	l = ar + k&134217472 + k&224
	bo = *(*int64)(unsafe.Add(a, uint32(l)))
	bp = *(*int64)(unsafe.Add(a, uint32(l)+16))
	if bo&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(bp^-1) == 0 {
		goto b
	}
q:
	as = *(*int32)(unsafe.Add(a, _consts[13]))
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(as+int32(uint32(l1)>>9)))) = uint8(at)
b:
	bq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = br
	Fn2649(m, b+336, b+96, 70904, 1138688)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = T
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = U
	V = 7
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = S
	Fn108(m, l0, l1, b+80, b+64)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bS = *(*float64)(unsafe.Add(a, uint32(l0)))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))) = bS
	W = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))) = uint8(W)
	if uint32(base.I32_wrap_i64(W)) < 3 {
		goto c
	}
	aw = 0
	n = *(*int32)(unsafe.Add(a, _consts[11]))
	if n == aw {
		goto c
	}
	if uint32(l1) < uint32(n) {
		goto r
	}
	ax = *(*int32)(unsafe.Add(a, _consts[12]))
	o = int32(uint32(l1) >> 5)
	p = ax + o&134217472 + o&224
	bs = *(*int64)(unsafe.Add(a, uint32(p)))
	bt = *(*int64)(unsafe.Add(a, uint32(p)+16))
	if bs&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(bt^-1) == 0 {
		goto c
	}
r:
	ay = *(*int32)(unsafe.Add(a, _consts[13]))
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(ay+int32(uint32(l1)>>9)))) = uint8(az)
c:
	bT = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(c)+2584)) = bT
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+2592)) = uint8(X)
	if uint32(base.I32_wrap_i64(X)) < 3 {
		goto d
	}
	aA = 0
	q = *(*int32)(unsafe.Add(a, _consts[11]))
	if q == aA {
		goto d
	}
	if uint32(l1) < uint32(q) {
		goto s
	}
	aB = *(*int32)(unsafe.Add(a, _consts[12]))
	r = int32(uint32(l1) >> 5)
	s = aB + r&134217472 + r&224
	bu = *(*int64)(unsafe.Add(a, uint32(s)))
	bv = *(*int64)(unsafe.Add(a, uint32(s)+16))
	if bu&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(bv^-1) == 0 {
		goto d
	}
s:
	aC = *(*int32)(unsafe.Add(a, _consts[13]))
	aD = 1
	*(*uint8)(unsafe.Add(a, uint32(aC+int32(uint32(l1)>>9)))) = uint8(aD)
d:
	aE = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[16]))) = uint8(aE)
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))) = Y
	aF = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))) = uint8(aF)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))) = Y
	aG = 0
	t = *(*int32)(unsafe.Add(a, _consts[11]))
	if t == aG {
		goto h
	}
	if uint32(l1) < uint32(t) {
		goto t
	}
	aH = *(*int32)(unsafe.Add(a, _consts[12]))
	u = int32(uint32(l1) >> 5)
	v = aH + u&134217472 + u&224
	bw = *(*int64)(unsafe.Add(a, uint32(v)))
	bx = *(*int64)(unsafe.Add(a, uint32(v)+16))
	if bw&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(bx^-1) == 0 {
		goto h
	}
t:
	aI = *(*int32)(unsafe.Add(a, _consts[13]))
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(aI+int32(uint32(l1)>>9)))) = uint8(aJ)
h:
	aK = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))) = uint8(aK)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))) = 0
	by = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bB
	Fn78(m, b+400, b+48, b+32)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bU = *(*float64)(unsafe.Add(a, uint32(b)+400))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[22]))) = bU
	Z = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))) = uint8(Z)
	if uint32(base.I32_wrap_i64(Z)) < 3 {
		goto e
	}
	aM = 0
	w = *(*int32)(unsafe.Add(a, _consts[11]))
	if w == aM {
		goto e
	}
	if uint32(l1) < uint32(w) {
		goto u
	}
	aN = *(*int32)(unsafe.Add(a, _consts[12]))
	x = int32(uint32(l1) >> 5)
	y = aN + x&134217472 + x&224
	bC = *(*int64)(unsafe.Add(a, uint32(y)))
	bD = *(*int64)(unsafe.Add(a, uint32(y)+16))
	if bC&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(bD^-1) == 0 {
		goto e
	}
u:
	aO = *(*int32)(unsafe.Add(a, _consts[13]))
	aP = 1
	*(*uint8)(unsafe.Add(a, uint32(aO+int32(uint32(l1)>>9)))) = uint8(aP)
e:
	e = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+3536)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(c)+3472)) = uint8(e)
	aQ = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))) = uint8(aQ)
	*(*uint8)(unsafe.Add(a, uint32(c)+3360)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[25]))) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(c)+2608)) = uint8(e)
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))) = d
	*(*int64)(unsafe.Add(a, uint32(c)+3352)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))) = d
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))) = d
	*(*int64)(unsafe.Add(a, uint32(c)+2600)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+3528)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+3464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(l1)
	aR = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+3392)) = uint8(aR)
	*(*int64)(unsafe.Add(a, uint32(c)+3384)) = d
	aS = 0
	z = *(*int32)(unsafe.Add(a, _consts[11]))
	if z == aS {
		goto i
	}
	if uint32(l1) < uint32(z) {
		goto v
	}
	aT = *(*int32)(unsafe.Add(a, _consts[12]))
	A = int32(uint32(l1) >> 5)
	B = aT + A&134217472 + A&224
	bE = *(*int64)(unsafe.Add(a, uint32(B)))
	bF = *(*int64)(unsafe.Add(a, uint32(B)+16))
	if bE&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(bF^-1) == 0 {
		goto i
	}
v:
	aU = *(*int32)(unsafe.Add(a, _consts[13]))
	aV = 1
	*(*uint8)(unsafe.Add(a, uint32(aU+int32(uint32(l1)>>9)))) = uint8(aV)
i:
	aW = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+2112)) = uint8(aW)
	*(*int64)(unsafe.Add(a, uint32(c)+2104)) = 0
	aX = 0
	C = *(*int32)(unsafe.Add(a, _consts[11]))
	if C == aX {
		goto j
	}
	if uint32(l1) < uint32(C) {
		goto w
	}
	aY = *(*int32)(unsafe.Add(a, _consts[12]))
	D = int32(uint32(l1) >> 5)
	E = aY + D&134217472 + D&224
	bG = *(*int64)(unsafe.Add(a, uint32(E)))
	bH = *(*int64)(unsafe.Add(a, uint32(E)+16))
	if bG&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(bH^-1) == 0 {
		goto j
	}
w:
	aZ = *(*int32)(unsafe.Add(a, _consts[13]))
	a0 = 1
	*(*uint8)(unsafe.Add(a, uint32(aZ+int32(uint32(l1)>>9)))) = uint8(a0)
j:
	a1 = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[30]))) = uint8(a1)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[31]))) = 0
	bI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bL
	Fn139(m, b+336, l1, b+16, b)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bN
	bV = *(*float64)(unsafe.Add(a, uint32(b)+400))
	*(*float64)(unsafe.Add(a, uint32(c)+2616)) = bV
	aa = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*uint8)(unsafe.Add(a, uint32(c)+2624)) = uint8(aa)
	if uint32(base.I32_wrap_i64(aa)) < 3 {
		goto f
	}
	a3 = 0
	F = *(*int32)(unsafe.Add(a, _consts[11]))
	if F == a3 {
		goto f
	}
	if uint32(l1) < uint32(F) {
		goto x
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[12]))
	G = int32(uint32(l1) >> 5)
	H = a4 + G&134217472 + G&224
	bO = *(*int64)(unsafe.Add(a, uint32(H)))
	bP = *(*int64)(unsafe.Add(a, uint32(H)+16))
	if bO&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(bP^-1) == 0 {
		goto f
	}
x:
	a5 = *(*int32)(unsafe.Add(a, _consts[13]))
	a6 = 1
	*(*uint8)(unsafe.Add(a, uint32(a5+int32(uint32(l1)>>9)))) = uint8(a6)
f:
	Fn452(m, b+336, l1)
	a = m.M
	a7 = m.ExcPending
	if a7 == 0 {
		m.G0 = b + 2464
		return
	}
a:
	return
p:
	Fn2538(m, 42, 67144)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn2538(m, 42, 67144)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn129(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var P, b, Q, R, S, T, n, g, U, V, c, o, k, W, X, Y int32
	var p, Z, aa, ab, ac, ad, ae, af, ag, ah, h, ai, aj, ak, al, l int32
	var d, am, an, ao, ap, aq, ar, q, as, at, au, r, f, s, t, av int64
	var aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int64
	var aM, aN, u, aO, aP, aQ, aR, aS, aT, v, aU, aV, i, w, aW, aX int64
	var aY, aZ, a0, x, a1, a2, j, y, a3, a4, a5, a6, a7, z, a8, a9 int64
	var A, ba int64
	var bb, bc, B, C, D, E, F, G, H, I, bd, J, K, L, be, N float64
	var O, e float64
	P = m.G0
	b = P - 2640
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Q-(b+592)) < 131073 {
		goto d
	}
	Fn937(m, b+592)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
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
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = an
	Fn2649(m, b+576, b+384, 87656, 1434104)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ar
	Fn2649(m, b+480, b+368, 110992, 1434176)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = q
	as = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = as
	n = base.I32_wrap_i64(q)
	if n != 33 {
		goto j
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = au
	g = b + 464
	U = 0
	V = m.G0
	c = V - 48
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	bb = *(*float64)(unsafe.Add(a, uint32(b+352)))
	k = o + base.I32_trunc_sat_f64_u(bb)
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if W == U {
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if X != 0 {
		goto l
	}
k:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = r
c:
	t = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = t
	av = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = av
	p = base.I32_wrap_i64(t)
	if p == 33 {
		goto m
	}
	if p != 6 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(g))) = 4665131079630323712
e:
	m.G0 = c + 48
	ay = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = az
	Z = Fn2630(m, b+336, 7648, 8)
	a = m.M
	C = base.F64_convert_i32_s(Z)
o:
	if base.F64_eq(C, float64(0)) != 0 {
		goto p
	}
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aB
	Fn2649(m, b+544, b+80, 110992, 1434248)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aL
	Fn2476(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
q:
	m.G0 = b + 2640
	return
a:
	return
j:
	if n == 6 {
		goto r
	}
	B = float64(0)
s:
	C = B
	goto o
l:
	Y = *(*int32)(unsafe.Add(a, uint32(k)+4))
	f = *(*int64)(unsafe.Add(a, uint32(o+Y)))
	if f == 0 {
		s = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = s
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = s
		goto c
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
		goto c
	}
	if f&4398046511104 != 0 {
		Fn2519(m, c+32, f)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto c
n:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(g))) = 4665148671816368128
	goto e
m:
	aw = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ax
	Fn1317(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 195
	bc = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bc))
	goto e
r:
	B = float64(1)
	goto s
p:
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aN
	Fn2649(m, b+560, b+320, 328, 1434320)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if 1 < uint64(u+-1) {
		goto t
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+560))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) == 1 {
		goto f
	}
	e = float64(1)
b:
	A = 2
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = e
	ba = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = A
	goto q
f:
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aR
	Fn2649(m, b+544, b+288, 328, 1434392)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aT
	Fn2649(m, b+528, b+272, 68992, 1434464)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if 1 < uint64(v+-1) {
		goto u
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+528))
	H = float64(0)
	if base.F64_gt(G, H)|base.F64_lt(G, H) == 1 {
		goto g
	}
	e = float64(1)
	goto b
t:
	F = float64(1)
	if u == 0 {
		e = F
		goto b
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aP
	ad = Fn2524(m, b+304)
	a = m.M
	if ad == 0 {
		e = F
		goto b
	}
	goto f
g:
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 37
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	h = ah + l1
	bd = *(*float64)(unsafe.Add(a, uint32(h)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bd
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = i
	w = int64(*(*uint8)(unsafe.Add(a, uint32(h)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = i
	aW = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a0
	Fn1723(m, b+448, b+240, b+224, b+208, b+192)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if 1 < uint64(x+-1) {
		goto v
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+448))
	K = float64(0)
	if base.F64_gt(J, K)|base.F64_lt(J, K) == 1 {
		goto h
	}
	e = float64(1)
	goto b
u:
	I = float64(1)
	if v == 0 {
		e = I
		goto b
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aV
	ag = Fn2524(m, b+256)
	a = m.M
	if ag == 0 {
		e = I
		goto b
	}
	goto g
h:
	be = *(*float64)(unsafe.Add(a, uint32(h)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = be
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = j
	y = int64(*(*uint8)(unsafe.Add(a, uint32(h)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a7
	Fn1723(m, b+416, b+160, b+144, b+128, b+112)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(z+-1) {
		goto w
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+416))
	O = float64(0)
	l = base.F64_gt(N, O) | base.F64_lt(N, O) ^ 1
i:
	e = base.F64_convert_i32_u(l)
	goto b
v:
	L = float64(1)
	if x == 0 {
		e = L
		goto b
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a2
	aj = Fn2524(m, b+176)
	a = m.M
	if aj == 0 {
		e = L
		goto b
	}
	goto h
w:
	if base.B2i32(z == 0) != 0 {
		l = 1
		goto i
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a9
	al = Fn2524(m, b+96)
	a = m.M
	l = base.B2i32(al == 0)
	goto i
}
func Fn130(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var S, b, T, U, V, W, n, g, X, Y, c, o, j, Z, aa, ab int32
	var p, ac, ad, ae, af, q, h, ag, ah, d, r, k, ai, aj, ak, s int32
	var al, am, an, ao, t, u, ap, aq, v, ar, as, at int32
	var i, au, av, aw, ax, ay, az, w, aA, aB, aC, x, e, y, z, aD int64
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int64
	var aU, aV, A, aW, aX, aY, B, f, C, D, aZ, a0, a1, a2, a3, a4 int64
	var a5, a6, a7, E, F, a8, a9, ba, bb, bc, bd, be, bf, l, bg, G int64
	var bh, bi, bj, bk, H, bl, bm, bn, bo, bp, I, J, bq, br, bs, bt int64
	var bu, bv, bw, bx, K int64
	var by, bz, L, N, bA, bB, O, P, Q, R, bC float64
	S = m.G0
	b = S - 2608
	m.G0 = b
	if 33030144 <= uint32(b+560) {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(T-(b+560)) < 131073 {
		goto f
	}
	Fn937(m, b+560)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
f:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = i
	au = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = av
	Fn2649(m, b+544, b+416, 97056, 1433240)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = az
	Fn2649(m, b+480, b+400, 110960, 1433312)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = w
	aA = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aA
	n = base.I32_wrap_i64(w)
	if n != 33 {
		goto i
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aC
	g = b + 464
	X = 0
	Y = m.G0
	c = Y - 48
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	by = *(*float64)(unsafe.Add(a, uint32(b+384)))
	j = o + base.I32_trunc_sat_f64_u(by)
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if Z == X {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aa != 0 {
		goto k
	}
j:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = x
c:
	z = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = z
	aD = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aD
	p = base.I32_wrap_i64(z)
	if p == 33 {
		goto l
	}
	if p != 6 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(g))) = 4665131079630323712
g:
	m.G0 = c + 48
	aG = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aH
	ac = Fn2630(m, b+368, 7648, 8)
	a = m.M
	N = base.F64_convert_i32_s(ac)
n:
	if base.F64_eq(N, float64(0)) != 0 {
		goto o
	}
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aL
	Fn2649(m, b+512, b+352, 110960, 1433384)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aN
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
	Fn1723(m, b+480, b+336, b+320, b+304, b+288)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
o:
	aU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aV
	Fn2649(m, b+480, b+272, 110920, 1433456)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = A
	aW = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aW
	q = base.I32_wrap_i64(A)
	if q != 33 {
		goto p
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aY
	h = b + 448
	ag = 0
	ah = m.G0
	d = ah - 48
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	bA = *(*float64)(unsafe.Add(a, uint32(b+256)))
	k = r + base.I32_trunc_sat_f64_u(bA)
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	if ai == ag {
		goto q
	}
	aj = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if aj != 0 {
		goto r
	}
q:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = B
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = B
d:
	D = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = D
	aZ = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aZ
	s = base.I32_wrap_i64(D)
	if s == 33 {
		goto s
	}
	if s != 6 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(h))) = 4665131079630323712
h:
	m.G0 = d + 48
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a3
	al = Fn2630(m, b+240, 7648, 8)
	a = m.M
	P = base.F64_convert_i32_s(al)
u:
	if base.F64_eq(P, float64(0)) != 0 {
		goto v
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a7
	Fn2649(m, b+480, b+224, 110920, 1433528)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = F
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bd
	Fn1723(m, b+480, b+208, b+192, b+176, b+160)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
v:
	be = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bf
	Fn2649(m, b+480, b+144, 97056, 1433600)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = l
	bg = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bg
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Q = *(*float64)(unsafe.Add(a, uint32(l2)))
	R = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if l != 1 {
		goto w
	}
	if G != 1 {
		goto b
	}
	if base.F64_ne(R, Q) != 0 {
		goto b
	}
e:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	m.G0 = b + 2608
	return
a:
	return
i:
	if n == 6 {
		goto x
	}
	L = float64(0)
y:
	N = L
	goto n
k:
	ab = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e = *(*int64)(unsafe.Add(a, uint32(o+ab)))
	if e == 0 {
		y = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = y
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = y
		goto c
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
		goto c
	}
	if e&4398046511104 != 0 {
		Fn2519(m, c+32, e)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto c
m:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(g))) = 4665148671816368128
	goto g
l:
	aE = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aF
	Fn1317(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 195
	bz = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bz))
	goto g
x:
	L = float64(1)
	goto y
p:
	if q == 6 {
		goto z
	}
	O = float64(0)
A:
	P = O
	goto u
r:
	ak = *(*int32)(unsafe.Add(a, uint32(k)+4))
	f = *(*int64)(unsafe.Add(a, uint32(r+ak)))
	if f == 0 {
		C = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = C
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = C
		goto d
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = f
		goto d
	}
	if f&4398046511104 != 0 {
		Fn2519(m, d+32, f)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto d
t:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(h))) = 4665148671816368128
	goto h
s:
	a0 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = a1
	Fn1317(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	bB = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bB))
	goto h
z:
	O = float64(1)
	goto A
b:
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	v = aq + l1
	bC = *(*float64)(unsafe.Add(a, uint32(v)+3304))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = bC
	H = int64(*(*uint8)(unsafe.Add(a, uint32(v)+3312)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = H
	bl = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bl
	Fn2649(m, b+480, b+96, 68672, 1433672)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bp
	Fn2649(m, b+496, b+80, 97056, 1433744)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	I = 7
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = I
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = J
	bq = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bv = *(*int64)(unsafe.Add(a, uint32(l3)))
	bw = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bu
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn2476(m, b+480, b+64, b+48, b+32, b+16, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto e
w:
	t = base.I32_wrap_i64(G)
	u = base.I32_wrap_i64(l)
	if u&-129 != 67 {
		goto B
	}
	if t&-129 == 67 {
		goto C
	}
B:
	if u != t {
		goto b
	}
	if base.I32_trunc_sat_f64_u(R) != base.I32_trunc_sat_f64_u(Q) {
		goto b
	}
	goto e
C:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bk
	ap = Fn2631(m, b+128, b+112)
	a = m.M
	if ap != 0 {
		goto e
	}
	goto b
	goto b
}
func Fn136(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ay, b, az, aA, i, f, aB, aC, I, aD, J, aE, K, L, u, l int32
	var aF, aG, aH, aI, n, aJ, aK, o, N, O, P, g, aL, Q, aM, aN int32
	var c, aO, j, v, R, w, aP, aQ, aR, x, y, z, aS, aT, S, T int32
	var aU, U, V, aV, W, X, A, p, aW, aX, aY, aZ, q, a0, a1, r int32
	var Y, Z, aa, h, a2, ab, a3, a4, d, a5, k, B, ac, C, a6, a7 int32
	var a8, D, E, F, a9, ba, ad, ae, bb, bc, bd, be, bf, bg, af, bh int32
	var bi, bj, bk, bl int32
	var e, ag, bm, G, ah, bn, bo, s, ai, bp, bq, aj, ak, br, al, bs int64
	var bt, bu, bv, am, bw, bx, by, bz, bA, an, ao, bB, ap, bC, bD, bE int64
	var bF, bG, bH, bI, aq, ar, as, bJ, bK, bL, bM, at, au, bN, bO, bP int64
	var bQ, bR, bS, bT, bU, bV, bW int64
	var bX, H, bY, bZ, t, b0, b1, b2, b3, av, b4, b5, aw, ax float64
	ay = m.G0
	b = ay - 2496
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(az-(b+400)) < 131073 {
		goto b
	}
	Fn937(m, b+400)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = e
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	f = i + l1
	bX = *(*float64)(unsafe.Add(a, uint32(f)+2376))
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = bX
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(f)+2384)))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ag
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bm
	Fn2649(m, b+2464, b+272, 70904, 1410560)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	H = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	G = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2472)))
	if G != 7 {
		s = G
		t = H
		goto c
	}
	if base.I32_trunc_sat_f64_u(H) != 0 {
		s = G
		t = H
		goto c
	}
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(f)+2400)))
	bY = *(*float64)(unsafe.Add(a, uint32(f)+2392))
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ah
	bn = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bn
	Fn2649(m, b+2448, b+256, 99216, 1410632)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bo = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2456)))
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	s = bo
	t = bZ
c:
	I = 7
	if base.I32_wrap_i64(s) != I {
		goto d
	}
	if base.I32_trunc_sat_f64_u(t) == 0 {
		U = I
		av = float64(0)
		goto e
	}
d:
	b0 = *(*float64)(unsafe.Add(a, uint32(f)+2408))
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = b0
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(f)+2416)))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ai
	bp = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bp
	Fn2649(m, b+368, b+240, 70640, 1423520)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+368))
	bq = *(*int64)(unsafe.Add(a, uint32(b)+376))
	J = b + 352
	aE = 2
	K = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(K<<1)+uint32(_consts[33]))))
	u = K * 12
	l = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[34])))
	aF = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[35])))
	if uint32(aF) <= uint32(l) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[34]))) = l + L
	aG = *(*int32)(unsafe.Add(a, _consts[36]))
	aH = 7
	*(*uint8)(unsafe.Add(a, uint32(aG+int32(uint32(l)>>4)))) = uint8(aH)
	n = l
g:
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(J))) = base.F64_convert_i32_u(n)
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	o = aK + n
	*(*uint16)(unsafe.Add(a, uint32(o)+2)) = uint16(aE)
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(aJ)
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = 65536
	N = n + 16
	O = 2147483647
	if uint32(N) < uint32(O) {
		goto h
	}
	P = O
i:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = P
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+352))
	g = i + base.I32_trunc_sat_f64_u(b2)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(bq)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(s)
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = t
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = b1
	aL = 2
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(aL)
	Q = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[37])))
	if Q != 0 {
		goto j
	}
	aM = 0
	aN = m.G0
	c = aN - 32
	m.G0 = c
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	j = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[38])))
	v = Fn2609(m, j, j)
	a = m.M
	R = j << 3
	if R == aM {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	aP = *(*int32)(unsafe.Add(a, uint32(w+v)+4))
	base.MemoryCopy(m, w+aP, w+110624, R)
k:
	if j < 1 {
		goto l
	}
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	x = 110624
	y = aQ
	z = aR
m:
	aj = *(*int64)(unsafe.Add(a, uint32(z+x)))
	if aj&-8796093022208 != -1618481116086272 {
		S = z
		goto n
	}
	aS = Fn2618(m, base.I32_wrap_i64(aj))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_convert_i32_u(aS)
	ak = 72
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ak
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ak
	br = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = br
	Fn2615(m, v, y, c)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, _consts[0]))
	S = aT
n:
	T = y + 1
	if j != T {
		x = x + 8
		y = T
		z = S
		goto m
	}
l:
	m.G0 = c + 32
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(v)
	al = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = al
	bs = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bu
	Fn1490(m, b+2464, b+224, 1072664, b+208)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
o:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bv
	am = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = am
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+384))
	U = base.I32_wrap_i64(am)
	av = b3
e:
	bw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bx
	b4 = *(*float64)(unsafe.Add(a, uint32(l4)))
	by = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	V = b + 2464
	aV = 2
	W = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(W<<1)+uint32(_consts[33]))))
	A = W * 12
	p = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[34])))
	aW = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[35])))
	if uint32(aW) <= uint32(p) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[34]))) = p + X
	aX = *(*int32)(unsafe.Add(a, _consts[36]))
	aY = 7
	*(*uint8)(unsafe.Add(a, uint32(aX+int32(uint32(p)>>4)))) = uint8(aY)
	q = p
q:
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(V))) = base.F64_convert_i32_u(q)
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	r = a1 + q
	*(*uint16)(unsafe.Add(a, uint32(r)+2)) = uint16(aV)
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(a0)
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = 65536
	Y = q + 16
	Z = 2147483647
	if uint32(Y) < uint32(Z) {
		goto r
	}
	aa = Z
s:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aa
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bA
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+368))
	h = i + base.I32_trunc_sat_f64_u(b5)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(by)
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(U)
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = av
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = b4
	a2 = 2
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(a2)
	ab = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[39])))
	if ab != 0 {
		goto t
	}
	a3 = 0
	a4 = m.G0
	d = a4 - 32
	m.G0 = d
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	k = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[40])))
	B = Fn2609(m, k, k)
	a = m.M
	ac = k << 3
	if ac == a3 {
		goto u
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	a6 = *(*int32)(unsafe.Add(a, uint32(C+B)+4))
	base.MemoryCopy(m, C+a6, C+110656, ac)
u:
	if k < 1 {
		goto v
	}
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[0]))
	D = 110656
	E = a7
	F = a8
w:
	an = *(*int64)(unsafe.Add(a, uint32(F+D)))
	if an&-8796093022208 != -1618481116086272 {
		ad = F
		goto x
	}
	a9 = Fn2618(m, base.I32_wrap_i64(an))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_convert_i32_u(a9)
	ao = 72
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ao
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ao
	bB = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = bB
	Fn2615(m, B, E, d)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = ba
x:
	ae = E + 1
	if k != ae {
		D = D + 8
		E = ae
		F = ad
		goto w
	}
v:
	m.G0 = d + 32
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(B)
	ap = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ap
	bC = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bE
	Fn1490(m, b+2464, b+192, 1072736, b+176)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
y:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if bc == 0 {
		goto z
	}
	bF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bI
	Fn1565(m, b+2464, b+160, 87736, b+144, 1423592, 1)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	aw = *(*float64)(unsafe.Add(a, uint32(l2)))
	aq = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if aq == 7 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = 4607182418800017408
B:
	ar = 7
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ar
	as = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = as
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ar
	Fn112(m, b+2464, l1, b+128, b+112)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
C:
	Fn120(m, b+2464, l1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bM
	Fn123(m, b+2464, l1, b+96)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if aq == 7 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = 4607182418800017408
E:
	at = 2
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = at
	au = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = au
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	bS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = au
	Fn109(m, b+2464, l1, b+80, b+64, b+48, b+32)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
F:
	bi = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bi == 0 {
		goto G
	}
	bT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bW
	Fn1565(m, b+384, b+16, 87824, b, 1424024, 1)
	a = m.M
	bj = m.ExcPending
	if bj == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
		*(*int64)(unsafe.Add(a, uint32(l0))) = 0
		m.G0 = b + 2496
		return
	}
a:
	return
f:
	aI = Fn2540(m, L, 7)
	a = m.M
	n = aI
	goto g
h:
	P = N
	goto i
j:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(Q)
	goto o
p:
	aZ = Fn2540(m, X, 7)
	a = m.M
	q = aZ
	goto q
r:
	aa = Y
	goto s
t:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(ab)
	goto y
G:
	Fn2538(m, 42, 67144)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn2538(m, 42, 67144)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	if base.I32_trunc_sat_f64_u(aw) == 0 {
		goto C
	}
	goto B
D:
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 2
	af = base.I32_trunc_sat_f64_u(aw)
	if af != 0 {
		goto H
	}
	ax = float64(0)
I:
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = ax
	if af == 0 {
		goto F
	}
	goto E
H:
	ax = float64(1)
	goto I
}
func Fn256(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var W, b, X, Y, Z, c, q, aa, ab, ac, f, ad, ae, af, ag, r int32
	var ah, s, ai, t, u, aj, ak, al, am, an, v, ao, w, x, ap, aq int32
	var ar, y, z, as, at, au, av, aw, ax int32
	var d, i, ay, az, A, g, B, aA, j, C, k, aB, aC, h, aD, aE int64
	var aF, aG, D, E, F, aH, aI, G, aJ, aK, aL, aM, aN, aO, aP, aQ int64
	var aR, aS, aT, aU, aV, H, l, I, J, aW, aX, K int64
	var L, aY, N, n, O, P, aZ, Q, o, R, S, a0, e, T, p, U float64
	var a1, V, a2 float64
	W = m.G0
	b = W - 2432
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(X-(b+368)) < 131073 {
		goto d
	}
	Fn937(m, b+368)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	c = Z + l1
	q = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))) = uint8(q)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[42]))) = d
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[43]))) = uint8(q)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[45]))))
	if aa != 1 {
		goto k
	}
	L = float64(0)
	aY = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[46])))
	if base.F64_eq(aY, L) != 0 {
		n = L
		goto l
	}
k:
	Fn257(m, b+352, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+352))
	i = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = N
	if 2 <= uint64(i+-1) {
		goto m
	}
	n = N
l:
	O = float64(0)
	if base.F64_gt(n, O)|base.F64_lt(n, O) == 1 {
		goto e
	}
	f = 0
c:
	aZ = *(*float64)(unsafe.Add(a, uint32(c)+2328))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = aZ
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = g
	B = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2336)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	aA = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aA
	Fn1727(m, b+320, b+176, b+160)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = 0
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2352)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = j
	Q = *(*float64)(unsafe.Add(a, uint32(c)+2344))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = Q
	C = 7
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = C
	if j != C {
		goto n
	}
	if base.I32_trunc_sat_f64_u(Q) == 0 {
		goto o
	}
n:
	k = j
f:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aC
	Fn2649(m, b+2416, b+144, 4208, 1141928)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	o = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = o
	aD = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aG
	Fn101(m, b+256, l1, b+128, b+112)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+256))
	D = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if D != 1 {
		goto g
	}
	if base.F64_ne(R, float64(0)) != 0 {
		goto g
	}
	if k == 0 {
		goto p
	}
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = E
	F = 7
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = F
	aH = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = F
	Fn1565(m, b+2416, b+96, 4208, b+80, 1261520, 1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+304))
	G = *(*int64)(unsafe.Add(a, uint32(b)+312))
	r = base.I32_wrap_i64(G)
	switch r {
	case 0:
		goto q
	default:
	case 7:
		goto r
	}
s:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	Fn1565(m, b+2416, b+64, 4208, b+48, 1261592, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
h:
	if base.I32_wrap_i64(h) != 7 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(o) != 0 {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[47]))) = uint8(G)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[48]))) = S
	if uint32(r) < 3 {
		goto b
	}
	an = 0
	v = *(*int32)(unsafe.Add(a, _consts[11]))
	if v == an {
		goto b
	}
	if uint32(l1) < uint32(v) {
		goto t
	}
	ao = *(*int32)(unsafe.Add(a, _consts[12]))
	w = int32(uint32(l1) >> 5)
	x = ao + w&134217472 + w&224
	aP = *(*int64)(unsafe.Add(a, uint32(x)))
	aQ = *(*int64)(unsafe.Add(a, uint32(x)+16))
	if aP&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(aQ^-1) == 0 {
		goto b
	}
t:
	ap = *(*int32)(unsafe.Add(a, _consts[13]))
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(ap+int32(uint32(l1)>>9)))) = uint8(aq)
b:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aV
	H = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = H
	l = H & 4294967295
	if l != 7 {
		k = l
		goto f
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if base.I32_trunc_sat_f64_u(a1) != 0 {
		k = l
		goto f
	}
o:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[49]))))
	if at != 1 {
		goto i
	}
	V = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[50])))
	if base.F64_eq(V, float64(0))|base.F64_eq(V, float64(5)) == 0 {
		goto i
	}
	I = 2
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = I
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = J
	aW = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aX
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn99(m, b+2416, l1, b+16, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
i:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[45]))))
	if av != 1 {
		goto u
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[46])))
	if base.F64_eq(a2, float64(0)) != 0 {
		goto v
	}
u:
	aw = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[45]))) = uint8(aw)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[46]))) = 0
v:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	m.G0 = b + 2432
	return
a:
	return
e:
	A = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[45]))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = A
	P = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[46])))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = P
	f = base.B2i32(A != 1) | base.F64_ne(P, float64(0))
	goto c
m:
	if i == 0 {
		f = 0
		goto c
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = az
	ac = Fn2524(m, b+192)
	a = m.M
	if ac != 0 {
		goto e
	}
	f = 0
	goto c
p:
	Fn2538(m, 42, 67144)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aS
	if f != 0 {
		goto w
	}
	if D == 1 {
		e = R
		goto x
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aU
	Fn1035(m, b+2416, b+32)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	e = a0
x:
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto y
	}
	z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
z:
	if z&3 == 0 {
		goto b
	}
w:
	as = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[43]))) = uint8(as)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))) = 4607182418800017408
	goto b
q:
	Fn2538(m, 42, 67144)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if base.I32_trunc_sat_f64_u(S) != 0 {
		goto s
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+2352)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(c)+2344)) = o
	if uint32(base.I32_wrap_i64(h)) < 3 {
		goto h
	}
	ah = 0
	s = *(*int32)(unsafe.Add(a, _consts[11]))
	if s == ah {
		goto j
	}
	if uint32(l1) < uint32(s) {
		goto A
	}
	ai = *(*int32)(unsafe.Add(a, _consts[12]))
	t = int32(uint32(l1) >> 5)
	u = ai + t&134217472 + t&224
	aJ = *(*int64)(unsafe.Add(a, uint32(u)))
	aK = *(*int64)(unsafe.Add(a, uint32(u)+16))
	if aJ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(aK^-1) == 0 {
		goto j
	}
A:
	aj = *(*int32)(unsafe.Add(a, _consts[13]))
	ak = 1
	*(*uint8)(unsafe.Add(a, uint32(aj+int32(uint32(l1)>>9)))) = uint8(ak)
j:
	goto h
y:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		y = 0
		goto B
	}
	T = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), T)), e)
	if base.F64_lt(p, float64(0)) != 0 {
		goto C
	}
	U = p
D:
	y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(U))
B:
	z = y
	goto z
C:
	U = base.F64_add(p, T)
	goto D
}
func Fn293(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aa, b, ab, ac, f, n, o, i, g, ad, ae, af, ag, c, ah, p int32
	var ai, q, aj, d, ak, r, al, s, t, am, an, ao, u, ap, aq, ar int32
	var v, as, at, w, j, au, av, x, aw, y, ax, ay, az, k, z, aA int32
	var A, aB, aC, B, C, aD, aE, aF, aG, aH, aI int32
	var e, D, aJ, aK, E, aL, aM, aN, F, aO, aP, G, H, I, aQ, aR int64
	var aS, J, aT, aU, aV, aW, aX, aY, aZ, a0, l, K, L, a1, a2, a3 int64
	var a4, h, a5, a6, N, O, P, a7, a8, a9, Q, R, ba, bb, bc, bd int64
	var be, bf, S int64
	var bg, bh, T, U, bi, V, bj, bk, W, bl, bm, X, Y, Z, bn float64
	aa = m.G0
	b = aa - 4608
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ab-(b+448)) < 131073 {
		goto f
	}
	Fn937(m, b+448)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
f:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	n = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[33]))))
	i = n * 12
	g = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[34])))
	ad = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[35])))
	if uint32(ad) <= uint32(g) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[34]))) = g + o
	ae = *(*int32)(unsafe.Add(a, _consts[36]))
	af = 37
	*(*uint8)(unsafe.Add(a, uint32(ae+int32(uint32(g)>>4)))) = uint8(af)
	c = g
k:
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ah+c))) = l1
	p = 0
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	q = ai + c + p
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+16)) = uint8(p)
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aj+c)+4)) = 1
	d = f + c
	bg = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = bg
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(D)
	if uint32(base.I32_wrap_i64(D)) < 3 {
		goto d
	}
	ak = 0
	r = *(*int32)(unsafe.Add(a, _consts[11]))
	if r == ak {
		goto d
	}
	if uint32(c) < uint32(r) {
		goto l
	}
	al = *(*int32)(unsafe.Add(a, _consts[12]))
	s = int32(uint32(c) >> 5)
	t = al + s&134217472 + s&224
	aJ = *(*int64)(unsafe.Add(a, uint32(t)))
	aK = *(*int64)(unsafe.Add(a, uint32(t)+16))
	if aJ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aK^-1) == 0 {
		goto d
	}
l:
	am = *(*int32)(unsafe.Add(a, _consts[13]))
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(am+int32(uint32(c)>>9)))) = uint8(an)
d:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	u = f + ao
	bh = *(*float64)(unsafe.Add(a, uint32(u)+uint32(_consts[52])))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = bh
	E = int64(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[53]))))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = E
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	aN = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aL
	Fn1717(m, b+352, b+304, b+288)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if 1 < uint64(F+-1) {
		goto m
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+352))
	U = float64(0)
	if base.F64_gt(T, U)|base.F64_lt(T, U) != 1 {
		goto e
	}
b:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
	m.G0 = b + 4608
	return
a:
	return
j:
	ag = Fn2540(m, o, 37)
	a = m.M
	c = ag
	goto k
g:
	Fn2538(m, 42, 69496)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	G = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = G
	H = 2
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = H
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	v = f + ar
	bi = *(*float64)(unsafe.Add(a, uint32(v)+uint32(_consts[52])))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = bi
	I = int64(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[53]))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = I
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = H
	Fn1719(m, b+2560, b+256, b+240, b+224)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	w = f + at
	V = *(*float64)(unsafe.Add(a, uint32(w)+824))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = V
	j = int32(*(*uint8)(unsafe.Add(a, uint32(w)+832)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = base.I64_extend_i32_u(j)
	if j == 0 {
		goto g
	}
	if j != 7 {
		goto n
	}
	if base.I32_trunc_sat_f64_u(V) == 0 {
		goto g
	}
n:
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[6]))
	x = Fn2518(m, au, 6)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, _consts[0]))
	y = x + aw
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(y))) = av + 688
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(x)
	J = 6
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = J
	aT = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aV
	Fn1734(m, b+2560, b+208, b+192)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aX
	Fn2649(m, b+2560, b+176, 72472, 1314512)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	if aY != 1 {
		goto o
	}
	bj = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	if base.F64_eq(bj, float64(9)) != 0 {
		k = l2
		goto p
	}
o:
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a0
	Fn2649(m, b+400, b+160, 94616, 1314584)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	k = b + 400
p:
	l = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = l
	K = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = l
	if base.I32_wrap_i64(l) != 7 {
		goto h
	}
	bk = *(*float64)(unsafe.Add(a, uint32(b)+384))
	z = base.I32_trunc_sat_f64_u(bk)
	if z != 0 {
		goto h
	}
	if z != 0 {
		goto q
	}
	W = float64(1)
r:
	h = 2
	X = W
s:
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = h
	if 1 < uint64(h+-1) {
		goto t
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+416))
	Z = float64(0)
	if base.F64_gt(Y, Z)|base.F64_lt(Y, Z) != 1 {
		goto c
	}
	goto b
m:
	if F == 0 {
		goto e
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aP
	aq = Fn2524(m, b+272)
	a = m.M
	if aq != 0 {
		goto b
	}
	goto e
h:
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	A = f + aA
	L = int64(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[53]))))
	bl = *(*float64)(unsafe.Add(a, uint32(A)+uint32(_consts[52])))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = L
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a3
	Fn1717(m, b+2560, b+144, b+128)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	bm = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	h = a4
	X = bm
	goto s
q:
	W = float64(0)
	goto r
c:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(B)
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 37
	C = f + B
	bn = *(*float64)(unsafe.Add(a, uint32(C)+uint32(_consts[52])))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = bn
	N = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = N
	O = 2
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = O
	P = int64(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[53]))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = P
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a9
	Fn1719(m, b+2560, b+96, b+80, b+64)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = 4680922815384256512
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = 0
	if 33030144 <= uint32(b+2560) {
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aF-(b+2560)) < 131073 {
		goto i
	}
	Fn937(m, b+2560)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
i:
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = Q
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = R
	ba = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	be = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b))) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bf
	Fn291(m, b+2528, aE, b+48, b+32, b+16, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
t:
	if h == 0 {
		goto c
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a6
	aC = Fn2524(m, b+112)
	a = m.M
	if aC != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ah, b, ai, aj, o, ak, p, al, am, v, e, w, an, ao, x, ap int32
	var aq, ar, as, y, at, au, d, z, q, av, aw, ax, ay, az, aA, A int32
	var aB, aC, aD, B, C, r, i, aE, aF, aG, aH, h, D, aI, j, E int32
	var aJ, F, aK, s, G, H, aL, aM, I, aN, aO, aP, aQ, aR, aS int32
	var c, aT, aU, aV, aW, aX, aY, aZ, J, a0, a1, a2, t, K, k, L int64
	var N, a3, a4, O, P, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, Q int64
	var R, g, S, bf, bg, bh, bi, T, bj, U, V, bk, bl, bm, bn, bo int64
	var bp, W, X, Y, Z, aa, l, ab, bq, br, u, bs, bt, ac, ad, ae int64
	var af, bu, bv, n, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH int64
	var bI, bJ, bK, bL, f, ag float64
	_, _, _ = al, at, ay
	ah = m.G0
	b = ah - 2704
	m.G0 = b
	if 33030144 <= uint32(b+656) {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ai-(b+656)) < 131073 {
		goto e
	}
	Fn937(m, b+656)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
e:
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
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c
	o = base.I32_wrap_i64(aT)
	if uint32(o+-80) < 12 {
		k = c
		goto c
	}
	if o == 72 {
		k = 0
		goto c
	}
	if o == 195 {
		k = 0
		goto c
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aV
	Fn1546(m, b+640, b+368)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aX
	p = b + 352
	al = 0
	am = m.G0
	v = 48
	e = am - v
	m.G0 = e
	bI = *(*float64)(unsafe.Add(a, uint32(p)))
	aY = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aY
	aZ = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aZ
	w = base.I32_trunc_sat_f64_u(bI)
	Fn2615(m, w, 4, e+16)
	a = m.M
	an = *(*int32)(unsafe.Add(a, _consts[56]))
	ao = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_s(an - ao)
	J = 1
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = J
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = J
	a0 = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = a0
	Fn2615(m, w, 5, e)
	a = m.M
	a1 = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, _consts[54])) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, _consts[55])) = a2
	m.G0 = e + v
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+640))
	x = base.I32_trunc_sat_f64_u(bJ)
	t = *(*int64)(unsafe.Add(a, uint32(b)+648))
	K = t & 4294967295
	if K != 0 {
		goto f
	}
	if x != 0 {
		goto f
	}
	k = t
c:
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = L
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = N
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = L
	Fn1717(m, b+608, b+304, b+288)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	O = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = O
	P = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = P
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a7
	Fn1717(m, b+592, b+272, b+256)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	y = 0
	Q = k
j:
	if Q != 0 {
		goto k
	}
	if y == 0 {
		goto l
	}
k:
	at = 0
	au = m.G0
	d = au - 16
	m.G0 = d
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	bK = *(*float64)(unsafe.Add(a, _consts[55]))
	q = z + base.I32_trunc_sat_f64_u(bK)
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(av) < 5 {
		goto m
	}
	aw = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if 4 < uint32(aw) {
		goto n
	}
m:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(d))) = R
b:
	ay = 0
	bf = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, _consts[54])) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, _consts[55])) = bg
	m.G0 = d + 16
	bh = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bi
	Fn1017(m, b+448, b+240)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
l:
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	A = aA + l1
	bL = *(*float64)(unsafe.Add(a, uint32(A)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bL
	T = int64(*(*uint8)(unsafe.Add(a, uint32(A)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = T
	bj = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bj
	Fn2649(m, b+544, b+224, 71584, 1317968)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	U = 7
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = U
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = U
	bk = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bn
	Fn1716(m, b+576, b+208, b+192, b+176)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = 2
	B = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[33]))))
	r = B * 12
	i = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[34])))
	aE = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[35])))
	if uint32(aE) <= uint32(i) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[34]))) = i + C
	aF = *(*int32)(unsafe.Add(a, _consts[36]))
	aG = 72
	*(*uint8)(unsafe.Add(a, uint32(aF+int32(uint32(i)>>4)))) = uint8(aG)
	h = i
p:
	D = 0
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	j = aI + h
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = h + 16
	*(*int32)(unsafe.Add(a, uint32(j))) = D
	bo = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bp
	E = b + 160
	f = *(*float64)(unsafe.Add(a, uint32(E)))
	W = *(*int64)(unsafe.Add(a, uint32(E)+8))
	X = W + -1
	if 3 < uint64(X) {
		goto d
	}
	switch base.I32_wrap_i64(X) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto q
	}
	Y = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(Y) {
		goto r
	}
	Z = Y
s:
	l = Z
g:
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
	I = aM + h
	*(*int32)(unsafe.Add(a, uint32(I))) = 1
	if l == 0 {
		goto t
	}
	ab = l
u:
	*(*int64)(unsafe.Add(a, uint32(I+aL)+16)) = ab
	bq = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = br
	Fn2649(m, b+448, b+144, 70904, 1318040)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = u
	ag = *(*float64)(unsafe.Add(a, uint32(b)+448))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = ag
	if u == 0 {
		goto v
	}
	if u != 7 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(ag) != 0 {
		goto h
	}
v:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bt
	ac = 4678165789977608192
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ac
	ad = 6
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ad
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ae
	af = 7
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = af
	bu = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bv
	Fn1412(m, b+528, b+128, b+112, b+96)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = n
	bw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	by = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bz
	Fn1716(m, b+512, b+80, b+64, b+48)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if aQ == 0 {
		goto w
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bD
	Fn1565(m, b+496, b+32, 70904, b+16, 1318112, 1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bF
h:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b))) = bH
	Fn2615(m, h, 1, b)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(h)
	m.G0 = b + 2704
	return
a:
	return
f:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ba
	Fn1122(m, b+608, b+336)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = be
	Fn1122(m, b+592, b+320)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	y = base.B2i32(K == 0) | base.B2i32(x != 0)
	Q = t
	goto j
n:
	ax = *(*int32)(unsafe.Add(a, uint32(q)+4))
	g = *(*int64)(unsafe.Add(a, uint32(z+ax)+32))
	if g == 0 {
		S = 0
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = S
		*(*int64)(unsafe.Add(a, uint32(d))) = S
		goto b
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(d))) = g
		goto b
	}
	if g&4398046511104 != 0 {
		Fn2519(m, d, g)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto b
o:
	aH = Fn2540(m, C, 72)
	a = m.M
	h = aH
	goto p
d:
	l = W<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
q:
	if base.F64_ge(f, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto d
	}
x:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto i
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto i
	}
	H = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
y:
	l = base.I64_extend_i32_u(H) | -2212217395085312
	goto g
r:
	Z = 9221120237041090560
	goto s
i:
	aJ = 0
	F = Fn2518(m, aJ, 4)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	s = F + aK
	aa = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(s))) = base.F64_lt(f, float64(0))
	if uint64(aa) < 4294967296 {
		goto z
	}
	G = 2
A:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = G
	H = F
	goto y
z:
	G = 1
	goto A
t:
	ab = -2243003720663040
	goto u
w:
	Fn2538(m, 42, 67144)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var W, b, X, Y, Z, aa, p, q, j, e, ab, ac, ad, ae, c, af int32
	var f, r, s, ag, t, ah, u, v, ai, g, aj, w, ak, x, y, al int32
	var am, an, ao, ap, z, aq, A, ar, B, C, as, at, au, D, E, av int32
	var F, aw, G, ax, H, ay, az, aA, aB, I, aC, aD, aE, aF, aG, aH int32
	var k, l, n, aI, aJ, aK, aL int32
	var d, J, o, aM, aN, aO, aP, aQ, aR, aS, h, aT, aU, i, aV, aW int64
	var aX, aY, aZ, a0, a1, a2, K, L, a3, a4, a5, a6, a7, a8, a9, ba int64
	var bb, bc, bd, N, O, P, be, bf, bg, bh, bi, bj, bk, bl, Q, bm int64
	var bn, bo, R, S, bp, bq, br, bs, bt, bu, bv, bw, T, U, bx, by int64
	var bz, bA, V, bB, bC, bD float64
	W = m.G0
	b = W - 2576
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(X-(b+528)) < 131073 {
		goto e
	}
	Fn937(m, b+528)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	p = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[33]))))
	j = p * 12
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[34])))
	ab = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[35])))
	if uint32(ab) <= uint32(e) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[34]))) = e + q
	ac = *(*int32)(unsafe.Add(a, _consts[36]))
	ad = 37
	*(*uint8)(unsafe.Add(a, uint32(ac+int32(uint32(e)>>4)))) = uint8(ad)
	c = e
j:
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(af+c))) = Z
	f = c + 32
	r = 0
k:
	s = 0
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	t = ag + f
	*(*uint8)(unsafe.Add(a, uint32(t+-16))) = uint8(s)
	J = 0
	*(*int64)(unsafe.Add(a, uint32(t+-24))) = J
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	u = ah + f
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(s)
	*(*int64)(unsafe.Add(a, uint32(u+-8))) = J
	v = r + 2
	if 2 != v {
		f = f + 32
		r = v
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ai+c)+4)) = 2
	g = aa + c
	bz = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = bz
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(o)
	if uint32(base.I32_wrap_i64(o)) < 3 {
		goto b
	}
	aj = 0
	w = *(*int32)(unsafe.Add(a, _consts[11]))
	if w == aj {
		goto b
	}
	if uint32(c) < uint32(w) {
		goto l
	}
	ak = *(*int32)(unsafe.Add(a, _consts[12]))
	x = int32(uint32(c) >> 5)
	y = ak + x&134217472 + x&224
	aM = *(*int64)(unsafe.Add(a, uint32(y)))
	aN = *(*int64)(unsafe.Add(a, uint32(y)+16))
	if aM&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aN^-1) == 0 {
		goto b
	}
l:
	al = *(*int32)(unsafe.Add(a, _consts[13]))
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(al+int32(uint32(c)>>9)))) = uint8(am)
b:
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aP
	Fn2649(m, b+512, b+368, 71040, 1087856)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if aQ != 1 {
		goto c
	}
	bA = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.F64_ne(bA, float64(-1)) != 0 {
		goto c
	}
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aS
	Fn2649(m, b+496, b+352, 71056, 1087928)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = h
	aT = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aU
	Fn1727(m, b+480, b+336, b+320)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+480))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = V
	i = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(i)
	z = base.I32_wrap_i64(i)
	if uint32(z) < 3 {
		goto m
	}
	aq = 0
	A = *(*int32)(unsafe.Add(a, _consts[11]))
	if A == aq {
		goto d
	}
	if uint32(c) < uint32(A) {
		goto n
	}
	ar = *(*int32)(unsafe.Add(a, _consts[12]))
	B = int32(uint32(c) >> 5)
	C = ar + B&134217472 + B&224
	aV = *(*int64)(unsafe.Add(a, uint32(C)))
	aW = *(*int64)(unsafe.Add(a, uint32(C)+16))
	if aV&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aW^-1) == 0 {
		goto d
	}
n:
	as = *(*int32)(unsafe.Add(a, _consts[13]))
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(as+int32(uint32(c)>>9)))) = uint8(at)
d:
	if i != 7 {
		goto o
	}
	if base.I32_trunc_sat_f64_u(V) == 0 {
		goto f
	}
o:
	au = 0
	D = *(*int32)(unsafe.Add(a, _consts[6]))
	E = Fn2518(m, au, 6)
	a = m.M
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	F = E + av
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(F))) = D + 59
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(E)
	aw = 0
	G = Fn2518(m, aw, 6)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	H = G + ax
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(H))) = D + 60
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(G)
	if z != 32 {
		goto p
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a2
	Fn1455(m, b+400, b+224, b+208, b+192)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
q:
	bb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bc
	Fn2649(m, b+400, b+176, 71040, 1089008)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bd
	N = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 2
	bB = *(*float64)(unsafe.Add(a, uint32(b)+496))
	I = base.B2i32(N == 1) & base.F64_eq(bB, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(I)
	if I != 1 {
		goto c
	}
	if o&4294967295 == 0 {
		goto r
	}
	O = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = O
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = P
	be = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = be
	Fn1565(m, b+400, b+160, 71040, b+144, 1089080, 1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bj
	Fn1565(m, b+448, b+128, 71056, b+112, 1089152, 1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
c:
	bk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bl
	Fn2649(m, b+400, b+96, 71040, 1089224)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = Q
	bm = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bm
	if Q != 1 {
		goto g
	}
	bC = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.F64_ne(bC, float64(1)) != 0 {
		goto g
	}
	bn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bo
	Fn2649(m, b+400, b+80, 71056, 1089296)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = R
	Fn2649(m, b+464, b+64, 30584, 1089368)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aH == 0 {
		goto s
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bs
	k = b + 48
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if l < 6 {
		goto h
	}
	if l&2147483519 == 67 {
		goto h
	}
	bD = *(*float64)(unsafe.Add(a, uint32(k)))
	if base.B2i32(l != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bD) != 0) != 0 {
		n = k
		goto t
	}
h:
	n = b + 32
t:
	bt = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bu
u:
	m.G0 = b + 2576
	return
a:
	return
i:
	ae = Fn2540(m, q, 37)
	a = m.M
	c = ae
	goto j
r:
	Fn2538(m, 42, 67144)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn2538(m, 42, 69496)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if i == 0 {
		goto f
	}
	goto d
p:
	K = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = K
	Fn2649(m, b+432, b+304, 31320, 1468304)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ba
	Fn1723(m, b+400, b+288, b+272, b+256, b+240)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto q
s:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0))) = by
	goto u
g:
	bv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bw
	Fn2649(m, b+400, b+16, 71056, 1089440)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = U
	*(*int64)(unsafe.Add(a, uint32(b))) = U
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	Fn2536(m, b)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn428(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var B, a, f, C, D, e, c, g, E, F, G, H, h, I, J, K int32
	var L, N, O, P, Q, R, S, T, U, V, i, W, X, Y, Z, j int32
	var aa, ab int32
	var d, k, ac, ad, ae, l, af, ag, n, ah, ai, aj, ak, al, o, am int64
	var an, ao, p, ap, aq, ar, as, q, at, au, av, aw, ax, ay, az, r int64
	var aA, aB, aC, s, aD, aE, aF, t, aG, aH, u, aI, aJ, v int64
	var w, aK, x, aL, aM, aN, aO, y, aP, aQ, z, aR, A float64
	B = m.G0
	a = B - 4496
	m.G0 = a
	f = 33030144
	if uint32(f) <= uint32(a+368) {
		goto c
	}
	C = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(C-(a+368)) < 131073 {
		goto c
	}
	Fn937(m, a+368)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = d
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	c = e + l1
	w = *(*float64)(unsafe.Add(b, uint32(c)+56))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c)+64)))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = base.I64_extend_i32_u(g) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2416)) = w
	if uint32(f) <= uint32(a+2448) {
		goto d
	}
	E = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(E-(a+2448)) < 131073 {
		goto d
	}
	Fn937(m, a+2448)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
d:
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = k
	if g&255 != 72 {
		goto k
	}
	G = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(w))))
	h = 0
	x = base.F64_convert_i32_u(G)
l:
	if h != 0 {
		goto e
	}
	if base.F64_ne(x, float64(0)) != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = 7
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = 0
m:
	ah = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	aL = *(*float64)(unsafe.Add(b, uint32(l2)))
n:
	J = *(*int32)(unsafe.Add(b, uint32(a)+360))
	if J != 7 {
		goto o
	}
	aM = *(*float64)(unsafe.Add(b, uint32(a)+352))
	if base.I32_trunc_sat_f64_u(aM) == 0 {
		goto b
	}
o:
	ak = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = al
	Fn2649(m, a+2448, a+208, 67256, 1075976)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(b, uint32(a)+2456))
	if L != 7 {
		goto f
	}
	aN = *(*float64)(unsafe.Add(b, uint32(a)+2448))
	if base.I32_trunc_sat_f64_u(aN) != 0 {
		goto f
	}
	aO = *(*float64)(unsafe.Add(b, uint32(c)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+336)) = aO
	o = int64(*(*uint8)(unsafe.Add(b, uint32(c)+64)))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = o
	am = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = am
	Fn426(m, a+2448, a, a+48)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
p:
	z = *(*float64)(unsafe.Add(b, uint32(c)+56))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(c)+64)))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = base.I64_extend_i32_u(i) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2416)) = z
	if 33030144 <= uint32(a+2448) {
		goto g
	}
	W = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(W-(a+2448)) < 131073 {
		goto g
	}
	Fn937(m, a+2448)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
g:
	s = 0
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = s
	if i&255 != 72 {
		goto q
	}
	Y = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(z))))
	j = 0
	A = base.F64_convert_i32_u(Y)
r:
	if j != 0 {
		goto h
	}
	if base.F64_ne(A, float64(0)) != 0 {
		goto h
	}
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = 7
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = 0
i:
	aI = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = aJ
	goto n
a:
	return
k:
	ac = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = ad
	Fn1724(m, a+2432, a+256)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	aK = *(*float64)(unsafe.Add(b, uint32(a)+2432))
	h = base.B2i32(ae != 1)
	x = aK
	goto l
e:
	l = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = l
	af = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = ag
	n = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = l
	Fn1717(m, a+272, a+240, a+224)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto m
b:
	v = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(b, uint32(l0))) = v
	m.G0 = a + 4496
	return
s:
	Fn2538(m, 42, 67144)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	goto s
f:
	an = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = ao
	Fn2649(m, a+2448, a+192, 67296, 1076336)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	y = *(*float64)(unsafe.Add(b, uint32(a)+2448))
	p = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = p
	*(*float64)(unsafe.Add(b, uint32(a)+2448)) = y
	if p != 1 {
		goto j
	}
	if aj != 1 {
		goto j
	}
	if base.F64_le(y, aL) == 0 {
		goto b
	}
u:
	aP = *(*float64)(unsafe.Add(b, uint32(c)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+320)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+336)) = base.F64_convert_i32_u(l1)
	q = int64(*(*uint8)(unsafe.Add(b, uint32(c)+64)))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = q
	at = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = at
	Fn426(m, a+2448, a, a+144)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = av
	S = *(*int32)(unsafe.Add(b, uint32(a)+360))
	Fn2649(m, a+304, a+128, 67312, 1076408)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto t
	}
	aw = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = az
	Fn1565(m, a+2448, a+112, 67272, a+96, 1076480, 1)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aQ = *(*float64)(unsafe.Add(b, uint32(c)+72))
	*(*float64)(unsafe.Add(b, uint32(a)+288)) = aQ
	r = int64(*(*uint8)(unsafe.Add(b, uint32(c)+80)))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = r
	aA = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aC
	Fn424(m, a+2448, a, a+80, a+64)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto p
j:
	ap = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = as
	P = Fn2643(m, a+176, a+160)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if 0 < P {
		goto b
	}
	goto u
q:
	aD = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aE
	Fn1724(m, a+2432, a+32)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	aR = *(*float64)(unsafe.Add(b, uint32(a)+2432))
	j = base.B2i32(aF != 1)
	A = aR
	goto r
h:
	t = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = t
	aG = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aH
	u = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = u
	*(*int64)(unsafe.Add(b, uint32(a))) = u
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = t
	Fn1717(m, a+272, a+16, a)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn429(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var G, b, H, I, f, c, J, K, g, L, j, N, O, P, Q, k int32
	var R, S, T, h, U, V, W, l, X, Y, Z, aa, n, ab, ac, ad int32
	var o, ae, p, af, ag int32
	var d, ah, ai, aj, ak, q, al, am, an, r, ao, ap, s, aq, ar, e int64
	var t, as, u, at, au, av, v, aw, ax, w, ay, x, az, aA, aB, aC int64
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, y int64
	var i, z, A, aM, B, aN, aO, C, D, aP, E, aQ, F, aR, aS, aT float64
	var aU float64
	G = m.G0
	b = G - 4480
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(H-(b+336)) < 131073 {
		goto d
	}
	Fn937(m, b+336)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	c = f + l2
	J = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(J)
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = d
	ah = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ai
	Fn428(m, b+2432, l2, b+224)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	i = *(*float64)(unsafe.Add(a, uint32(c)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = base.I64_extend_i32_u(g) & 255
	if 1 < uint32((g+-1)&255) {
		goto j
	}
	z = float64(0)
	if base.F64_gt(i, z)|base.F64_lt(i, z) != 1 {
		goto c
	}
b:
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ag == 0 {
		goto k
	}
	aK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aL
l:
	m.G0 = b + 4480
	return
a:
	return
c:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	A = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = base.I64_extend_i32_u(j) & 255
	if 33030144 <= uint32(b+2432) {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(N-(b+2432)) < 131073 {
		goto e
	}
	Fn937(m, b+2432)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
e:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = q
	if j&255 != 72 {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(A))))
	k = 0
	B = base.F64_convert_i32_u(P)
n:
	if k != 0 {
		goto f
	}
	if base.F64_ne(B, float64(0)) != 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = 0
o:
	E = *(*float64)(unsafe.Add(a, uint32(c)+56))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = base.I64_extend_i32_u(l) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = E
	if 33030144 <= uint32(b+2432) {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(X-(b+2432)) < 131073 {
		goto g
	}
	Fn937(m, b+2432)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
g:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = u
	if l&255 != 72 {
		goto p
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(E))))
	n = 0
	F = base.F64_convert_i32_u(Z)
q:
	if n != 0 {
		goto h
	}
	if base.F64_ne(F, float64(0)) != 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 0
r:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = ay
	x = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = x
	if base.I32_wrap_i64(x) != 7 {
		goto s
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	if base.I32_trunc_sat_f64_u(aR) == 0 {
		goto b
	}
s:
	az = int64(*(*uint8)(unsafe.Add(a, uint32(c)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = az
	aS = *(*float64)(unsafe.Add(a, uint32(c)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = aS
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aB
	Fn2649(m, b+304, b+96, 67296, 1077272)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if aC == 1 {
		o = b + 304
		goto t
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aE
	Fn1035(m, b+2432, b+80)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	o = b + 2432
t:
	aT = *(*float64)(unsafe.Add(a, uint32(o)))
	aF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if aF == 1 {
		p = l5
		goto u
	}
	aG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aH
	Fn1035(m, b+2416, b+64)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	p = b + 2416
u:
	aU = *(*float64)(unsafe.Add(a, uint32(p)))
	aI = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aJ
	Fn430(m, b+2432, l2, b+48, base.F64_sub(aT, aU))
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
j:
	if g&255 == 0 {
		goto c
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ak
	L = Fn2524(m, b+208)
	a = m.M
	if L != 0 {
		goto b
	}
	goto c
m:
	al = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = am
	Fn1724(m, b+2416, b+192)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	aM = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	k = base.B2i32(an != 1)
	B = aM
	goto n
f:
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = r
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ap
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = r
	Fn1717(m, b+272, b+176, b+160)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if S != 7 {
		goto v
	}
	aN = *(*float64)(unsafe.Add(a, uint32(b)+272))
	if base.I32_trunc_sat_f64_u(aN) == 0 {
		goto o
	}
v:
	T = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 4607182418800017408
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	aO = *(*float64)(unsafe.Add(a, uint32(c)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = base.I64_extend_i32_u(h) & 255
	if 1 < uint32((h+-1)&255) {
		goto w
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+320))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto b
	}
i:
	V = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(V)
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = 4607182418800017408
	aP = *(*float64)(unsafe.Add(a, uint32(c)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = aP
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	t = int64(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	as = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = as
	Fn1727(m, b+320, b+16, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
w:
	if h&255 == 0 {
		goto i
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ar
	U = Fn2524(m, b+32)
	a = m.M
	if U != 0 {
		goto b
	}
	goto i
p:
	at = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = au
	Fn1724(m, b+2416, b+144)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	n = base.B2i32(av != 1)
	F = aQ
	goto q
h:
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = v
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ax
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	Fn1717(m, b+240, b+128, b+112)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto r
k:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto l
}
func Fn447(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var W, b, X, Y, r, d, i, Z, j, n, aa, s, t, u, ab, ac int32
	var ad, ae, af, ag, ah, v, g, ai, aj, c, w, o, ak, al, am, x int32
	var an, ao, y, ap, z, p, A, e, aq, k, q, ar, B, C, D, E int32
	var as, F, at, G, H, au, av, aw, ax, ay, az int32
	var h, aA, aB, aC, aD, l, aE, aF, aG, aH, aI, I, aJ, aK, aL, aM int64
	var aN, aO, aP, aQ, aR, aS, aT, aU, J, f, K, L, aV, aW, aX, aY int64
	var aZ, N, O, a0, a1, P, a2, a3, a4, a5, a6, a7, a8, a9, ba, Q int64
	var bb, bc, R, S, T, U, bd, be, V, bf float64
	W = m.G0
	b = W - 2384
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(X-(b+304)) < 131073 {
		goto e
	}
	Fn937(m, b+304)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
e:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = h
	r = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	bb = *(*float64)(unsafe.Add(a, uint32(l3)))
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aA == 7 {
		goto o
	}
	i = r
p:
	if i == 0 {
		j = r
		goto q
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(d+i)+6)))
	j = Z
q:
	if j == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(d+j<<2&28)+uint32(_consts[59])))
	if int32(uint32(n)>>16) != j {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d+i)+12))
	s = d + aa
	t = n & 65535
	u = t << 3
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = aB
	bc = *(*float64)(unsafe.Add(a, uint32(s+u+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = bc
r:
	l = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aE
	if 1 < uint64(l+-1) {
		goto s
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+288))
	S = float64(0)
	if base.F64_gt(R, S)|base.F64_lt(R, S) == 1 {
		goto g
	}
c:
	ax = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ax == 0 {
		goto t
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ba
u:
	m.G0 = b + 2384
	return
a:
	return
o:
	i = base.I32_trunc_sat_f64_u(bb)
	goto p
f:
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aD
	Fn1559(m, b+2368, b+208, 82136, 1104848)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto r
v:
	Fn2538(m, 42, 67144)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn2538(m, 42, 67144)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aI
	Fn2649(m, b+272, b+176, 82296, 1104920)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if 1 < uint64(I+-1) {
		goto x
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+272))
	U = float64(0)
	if base.F64_gt(T, U)|base.F64_lt(T, U) == 1 {
		goto h
	}
i:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	Fn2649(m, b+256, b+96, 82320, 1105064)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+264))
	switch v {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto B
	case 5:
		goto C
	case 6:
		goto D
	case 33:
		goto E
	case 67:
		goto j
	default:
	}
	if v == 195 {
		goto j
	}
B:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4665148671816368128
b:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aZ
	an = Fn2630(m, b+64, 82280, 7)
	a = m.M
	if an != 0 {
		goto k
	}
	if base.I32_wrap_i64(l) == 0 {
		goto w
	}
	N = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = N
	O = 2
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = O
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	Fn1565(m, b+2368, b+48, 82320, b+32, 1105136, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
k:
	P = 37
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(l1)
	y = *(*int32)(unsafe.Add(a, uint32(d+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(y)
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ap == 0 {
		goto v
	}
	z = d + y
	V = *(*float64)(unsafe.Add(a, uint32(z)+1096))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1104)))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = base.I64_extend_i32_u(p) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = V
	A = 0
	bf = *(*float64)(unsafe.Add(a, uint32(l3)))
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if a2 == 7 {
		goto F
	}
	e = A
G:
	if e == 0 {
		k = A
		goto H
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	k = aq
H:
	if k == 0 {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(d+k<<2&28)+uint32(_consts[60])))
	if int32(uint32(q)>>16) != k {
		goto l
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	B = d + ar
	C = q & 65535
	D = 3
	E = C << (uint(D) % 32)
	*(*float64)(unsafe.Add(a, uint32(B+E+q&65528)+8)) = V
	*(*uint8)(unsafe.Add(a, uint32(B+C+E&524224))) = uint8(p)
	if uint32(p&255) < uint32(D) {
		goto c
	}
	as = 0
	F = *(*int32)(unsafe.Add(a, _consts[11]))
	if F == as {
		goto m
	}
	if uint32(e) < uint32(F) {
		goto I
	}
	at = *(*int32)(unsafe.Add(a, _consts[12]))
	G = int32(uint32(e) >> 5)
	H = at + G&134217472 + G&224
	a3 = *(*int64)(unsafe.Add(a, uint32(H)))
	a4 = *(*int64)(unsafe.Add(a, uint32(H)+16))
	if a3&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(e)>>4)))%64))&(a4^-1) == 0 {
		goto m
	}
I:
	au = *(*int32)(unsafe.Add(a, _consts[13]))
	av = 1
	*(*uint8)(unsafe.Add(a, uint32(au+int32(uint32(e)>>9)))) = uint8(av)
m:
	goto c
s:
	if l == 0 {
		goto c
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aG
	ac = Fn2524(m, b+192)
	a = m.M
	if ac == 0 {
		goto c
	}
	goto g
h:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aM
	Fn2649(m, b+256, b+144, 82296, 1104992)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aQ
	Fn1727(m, b+2368, b+128, b+112)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto k
x:
	if I == 0 {
		goto i
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aK
	ae = Fn2524(m, b+160)
	a = m.M
	if ae == 0 {
		goto i
	}
	goto h
j:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4642648265865560064
	goto b
E:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aU
	g = b + 240
	ai = 0
	aj = m.G0
	c = aj - 48
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	bd = *(*float64)(unsafe.Add(a, uint32(b+80)))
	o = w + base.I32_trunc_sat_f64_u(bd)
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if ak == ai {
		goto J
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if al != 0 {
		goto K
	}
J:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = J
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = J
d:
	L = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = L
	aV = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aV
	x = base.I32_wrap_i64(L)
	if x == 33 {
		goto L
	}
	if x != 6 {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(g))) = 4665131079630323712
n:
	m.G0 = c + 48
	goto b
C:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4679489052221636608
	goto b
D:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4665131079630323712
	goto b
y:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4657900691166068736
	goto b
A:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4679487952710008832
	goto b
z:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4658340495817179136
	goto b
K:
	am = *(*int32)(unsafe.Add(a, uint32(o)+4))
	f = *(*int64)(unsafe.Add(a, uint32(w+am)))
	if f == 0 {
		K = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = K
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = K
		goto d
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
		goto d
	}
	if f&4398046511104 != 0 {
		Fn2519(m, c+32, f)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto d
M:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(g))) = 4665148671816368128
	goto n
L:
	aW = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aX
	Fn1317(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 195
	be = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(be))
	goto n
F:
	e = base.I32_trunc_sat_f64_u(bf)
	goto G
l:
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b))) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a8
	Fn1565(m, b+2368, b+16, 82232, b, 1105208, 1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto c
t:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	goto u
}
func Fn455(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, b, F, G, h, d, H, I, J, K, L, N, j, l, f, n int32
	var k, O, P, Q, o, R, S, T, U, V, W, X, Y int32
	var c, p, q, Z, aa, r, s, ab, ac, ad, ae, af, t, ag, ah, u int64
	var ai, aj, ak, al, am, g, an, ao, ap, aq, ar, as, at, au, av, aw int64
	var ax, ay, az, aA, aB, aC, v, w, aD, x, aE, aF, aG, y, z, i int64
	var A, aH, aI, aJ, B int64
	var aK, aL, aM, e, C, aN, D, aO float64
	E = m.G0
	b = E - 2512
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(F-(b+448)) < 131073 {
		goto e
	}
	Fn937(m, b+448)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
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
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	d = h + l1
	aK = *(*float64)(unsafe.Add(a, uint32(d)+24))
	p = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = aK
	if p == c {
		goto i
	}
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = q
	Z = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aa
	r = 4679523686837911552
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	Fn1565(m, b+416, b+256, 69648, b+240, 1466864, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	s = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 37
	aL = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = aL
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	aM = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ab
	if s == 0 {
		goto j
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = af
	Fn1565(m, b+2496, b+224, 4392, b+208, 1466936, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	e = float64(0)
k:
	t = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = t
	C = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = C
	if t != 72 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 1
	J = *(*int32)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(C))))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(J)
m:
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = e
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = u
	ai = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if ai != u {
		goto n
	}
	aN = *(*float64)(unsafe.Add(a, uint32(b)+400))
	if base.F64_lt(e, aN) != 0 {
		goto f
	}
o:
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Y == 0 {
		goto p
	}
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aJ
q:
	m.G0 = b + 2512
	return
a:
	return
i:
	Fn2538(m, 42, 67144)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn2538(m, 42, 67144)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ah
	Fn1724(m, b+400, b+192)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto m
f:
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = e
	D = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = D
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = base.I64_extend_i32_u(j)
	if j != 72 {
		goto r
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto g
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto g
	}
	f = base.I32_trunc_sat_f64_u(e)
s:
	if 2147483646 < uint32(f) {
		goto h
	}
	if base.F64_ne(e, base.F64_convert_i32_u(f)) != 0 {
		goto h
	}
	n = base.I32_trunc_sat_f64_u(D)
	k = h + n
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(O) <= uint32(f) {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(P) <= uint32(f) {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)+4))
	g = *(*int64)(unsafe.Add(a, uint32(h+Q+f<<3)))
	if g == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(g) {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = g
c:
	w = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = w
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aD
	if base.I32_wrap_i64(w) != 0 {
		goto u
	}
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(n)
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	aE = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aE
	Fn1617(m, b+336, b+48, f)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
u:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aG
d:
	y = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = z
	aO = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = aO
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = i
	A = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	aH = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = aH
	Fn1716(m, b+2496, b+32, b+16, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	e = base.F64_add(e, float64(1))
	goto k
n:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = am
	L = Fn2643(m, b+176, b+160)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != -1 {
		goto o
	}
	goto f
b:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = v
	goto c
r:
	if j&127 != 67 {
		goto v
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = au
	Fn1120(m, b+2496, b+112, b+96)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aw
	goto d
g:
	if base.F64_gt(e, float64(0)) != 0 {
		goto w
	}
	l = 0
x:
	f = l
	goto s
w:
	l = -1
	goto x
h:
	an = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aq
	Fn1717(m, b+352, b+80, b+64)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto d
t:
	if g&4398046511104 != 0 {
		o = b + 2496
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto c
v:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aA
	Fn1717(m, b+2496, b+144, b+128)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aC
	goto d
p:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	goto q
}
func Fn467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var o, ap, b, I, p, q, r, J, aq, ar, s, as, k, e, at, c int32
	var K, L, au, t, av, f, w, x, y, aw, N, ax, O, P, ay, az int32
	var aA, Q, R, aB, aC, S, z, A, l, T, aD, aE, U, aF, V, aG int32
	var W, X, g, d, h, Y, aH, aI, aJ, aK, Z, aL, aa, aM, ab, ac int32
	var aN, aO, aP, aQ, aR, B, C, D, aS, ad, ae, E, af, ag, aT, F int32
	var aU, aV, aW, aX int32
	var u, n, aY, aZ, a0, a1, G, a2, i, a3, a4 float64
	var ah, j, H, ai, a5, a6, aj, a7, a8, a9, ba, bb, ak, bc, bd, v int64
	var be, bf, bg, bh, al, am, bi, bj, bk, bl, an, bm, bn, bo, bp, bq int64
	var br, bs, bt, bu, ao, bv, bw int64
	_, _, _, _ = as, aC, aD, aJ
	o = 0
	ap = m.G0
	b = ap - 2288
	m.G0 = b
	I = -1
	p = o
	q = o
	u = float64(0)
	r = o
	J = o
m:
	if I == 1 {
		g = p
		d = q
		i = u
		h = r
		Y = J
		goto h
	}
	if 33030144 <= uint32(b+208) {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aq-(b+208)) < 131073 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2268)) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+2267)) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2284)) = r
	Fn937(m, b+208)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto c
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ah
	n = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if j != 1 {
		goto n
	}
	if base.F64_eq(n, float64(1)) != 0 {
		goto a
	}
	if base.F64_eq(n, float64(2)) != 0 {
		goto a
	}
	if base.F64_eq(n, float64(3)) != 0 {
		goto a
	}
	if base.F64_ne(n, float64(4)) != 0 {
		goto d
	}
a:
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	f = av + l1
	G = *(*float64)(unsafe.Add(a, uint32(f)+280))
	a2 = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(f)+280)) = a2
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f)+288)))
	ak = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+288)) = uint8(ak)
	x = f + 288
	y = f + 280
	if uint32(base.I32_wrap_i64(ak)) < 3 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2268)) = x
	*(*uint8)(unsafe.Add(a, uint32(b)+2267)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+2284)) = y
	aw = 0
	N = *(*int32)(unsafe.Add(a, _consts[11]))
	if N == aw {
		goto e
	}
	if uint32(l1) < uint32(N) {
		goto o
	}
	ax = *(*int32)(unsafe.Add(a, _consts[12]))
	O = int32(uint32(l1) >> 5)
	P = ax + O&134217472 + O&224
	bc = *(*int64)(unsafe.Add(a, uint32(P)))
	bd = *(*int64)(unsafe.Add(a, uint32(P)+16))
	if bc&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(bd^-1) == 0 {
		goto e
	}
o:
	ay = *(*int32)(unsafe.Add(a, _consts[13]))
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(ay+int32(uint32(l1)>>9)))) = uint8(az)
e:
	aA = 0
	Q = *(*int32)(unsafe.Add(a, _consts[56]))
	R = Q + 1
	*(*int32)(unsafe.Add(a, _consts[56])) = R
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aA
	aB = *(*int32)(unsafe.Add(a, _consts[61]))
	if Q < aB {
		V = R
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2268)) = x
	*(*uint8)(unsafe.Add(a, uint32(b)+2267)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+2284)) = y
	aC = 0
	S = *(*int32)(unsafe.Add(a, _consts[56]))
	z = *(*int32)(unsafe.Add(a, _consts[61]))
	if S <= z {
		T = z
		goto p
	}
	A = z
q:
	if A != 0 {
		goto r
	}
	l = 8
s:
	if l < S {
		A = l
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[61])) = l
	T = l
p:
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[62]))
	U = Fn933(m, aE, T*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[62])) = U
	if U != 0 {
		goto t
	}
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 2288
	return
u:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bw
	goto b
v:
	if an == 0 {
		goto w
	}
	bt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bu
	goto b
c:
	aS = int32(m.ExcTag)
	bs = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aS == 0 {
		goto x
	}
	m.ExcPending = 1
y:
	return
h:
	if Y != 0 {
		goto z
	}
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+2267)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(b)+2268)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2284)) = h
	be = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	Fn1727(m, b+152, b+64, b+48)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto c
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 2
	aI = *(*int32)(unsafe.Add(a, _consts[56]))
	Z = aI
A:
	*(*float64)(unsafe.Add(a, uint32(h))) = i
	*(*int32)(unsafe.Add(a, _consts[56])) = Z + -1
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(d)
	if uint32(d&255) < 3 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2268)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+2267)) = uint8(d)
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2284)) = h
	aL = 0
	aa = *(*int32)(unsafe.Add(a, _consts[11]))
	if aa == aL {
		goto f
	}
	if uint32(l1) < uint32(aa) {
		goto B
	}
	aM = *(*int32)(unsafe.Add(a, _consts[12]))
	ab = int32(uint32(l1) >> 5)
	ac = aM + ab&134217472 + ab&224
	bi = *(*int64)(unsafe.Add(a, uint32(ac)))
	bj = *(*int64)(unsafe.Add(a, uint32(ac)+16))
	if bi&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(bj^-1) == 0 {
		goto f
	}
B:
	aN = *(*int32)(unsafe.Add(a, _consts[13]))
	aO = 1
	*(*uint8)(unsafe.Add(a, uint32(aN+int32(uint32(l1)>>9)))) = uint8(aO)
f:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if aP != 1 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2268)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+2267)) = uint8(d)
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2284)) = h
	bk = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b))) = bl
	Fn2536(m, b)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = H
	ai = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ai
	*(*uint8)(unsafe.Add(a, uint32(b)+2267)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+2268)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2284)) = r
	a5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = H
	k = b + 96
	e = b + 80
	at = m.G0
	c = at - 32
	m.G0 = c
	aj = *(*int64)(unsafe.Add(a, uint32(k)+8))
	if aj != H {
		goto D
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	aY = *(*float64)(unsafe.Add(a, uint32(k)))
	aZ = *(*float64)(unsafe.Add(a, uint32(e)))
	t = base.B2i32(a7 == 1) & base.F64_eq(aY, aZ)
g:
	m.G0 = c + 32
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l4))) = 4613937818241073152
	goto a
n:
	s = base.I32_trunc_sat_f64_u(n)
	as = base.B2i32(base.I32_wrap_i64(j) != 1)
	if base.I32_wrap_i64(j) != 1 {
		goto E
	}
	if s == 1 {
		goto a
	}
E:
	if base.I32_wrap_i64(j) != 1 {
		goto F
	}
	if s == 2 {
		goto a
	}
F:
	if base.I32_wrap_i64(j) != 1 {
		goto G
	}
	if s == 3 {
		goto a
	}
G:
	if base.I32_wrap_i64(j) != 1 {
		goto d
	}
	if s == 4 {
		goto a
	}
	goto d
D:
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	L = base.I32_wrap_i64(aj)
	if L&-129 != 67 {
		goto H
	}
	if K&-129 == 67 {
		a8 = *(*int64)(unsafe.Add(a, uint32(k)+8))
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = a8
		a9 = *(*int64)(unsafe.Add(a, uint32(k)))
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = a9
		ba = *(*int64)(unsafe.Add(a, uint32(e)))
		*(*int64)(unsafe.Add(a, uint32(c))) = ba
		bb = *(*int64)(unsafe.Add(a, uint32(e)+8))
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = bb
		au = Fn2631(m, c+16, c)
		a = m.M
		t = au
		goto g
	}
H:
	if L != K {
		t = 0
		goto g
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(k)))
	a1 = *(*float64)(unsafe.Add(a, uint32(e)))
	t = base.B2i32(base.I32_trunc_sat_f64_u(a0) == base.I32_trunc_sat_f64_u(a1))
	goto g
j:
	aG = *(*int32)(unsafe.Add(a, _consts[62]))
	W = aG + V*164 + -164
	X = b + 116
	if X == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	g = x
	d = w
	i = G
	h = y
	Y = 0
	goto h
t:
	aF = *(*int32)(unsafe.Add(a, _consts[56]))
	V = aF
	goto j
r:
	l = A << 1
	goto s
I:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[56]))
	al = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = al
	am = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 1
	Z = aK
	goto A
C:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+204))
	an = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if aR != 2 {
		goto v
	}
	if an == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2268)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+2267)) = uint8(d)
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2284)) = h
	bm = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bp
	B = b + 32
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if C < 6 {
		goto k
	}
	if C&2147483519 == 67 {
		goto k
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(B)))
	if base.B2i32(C != 7)|base.B2i32(base.I32_trunc_sat_f64_u(a3) != 0) != 0 {
		D = B
		goto J
	}
k:
	D = b + 16
J:
	bq = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = br
	goto b
x:
	ad = int32(bs)
	m.G0 = b
	ae = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	E = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = b + 116
	ag = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if ag == 0 {
		goto l
	}
	if af == 0 {
		goto l
	}
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if aT == af {
		goto K
	}
	F = 0
L:
	if F != 0 {
		aU = *(*int32)(unsafe.Add(a, uint32(b)+2284))
		a4 = *(*float64)(unsafe.Add(a, uint32(b)+2272))
		aV = *(*int32)(unsafe.Add(a, uint32(b)+2268))
		aW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2267)))
		I = F
		p = aV
		q = aW
		u = a4
		r = aU
		J = ae
		goto m
	}
	Fn21(m, E, ae)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	F = ag
	goto L
w:
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ao
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
	goto b
}
func Fn533(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var S, b, T, U, V, W, X, o, i, Y, Z, aa, p, q, r, ab int32
	var ac, ad, ae, af, ag, ah, ai, s, t, u, aj, g, ak, al, v, w int32
	var x, am, h int32
	var c, an, ao, ap, aq, ar, as, y, z, at, au, av, aw, ax, A, ay int64
	var az, aA, aB, aC, B, aD, aE, C, aF, aG, aH, aI, aJ, D, E, aK int64
	var aL, aM, aN, aO, F, aP, aQ, aR, aS, aT, G, H, aU, aV, aW, aX int64
	var aY, I, aZ, a0, a1, a2, a3 int64
	var j, J, d, K, k, L, N, a4, a5, a6, e, O, l, P, f, Q float64
	var n, R float64
	S = m.G0
	b = S - 2576
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(T-(b+512)) < 131073 {
		goto c
	}
	Fn937(m, b+512)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	V = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if V == 0 {
		goto h
	}
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aq
	Fn1565(m, b+2560, b+336, 30944, b+320, 1129112, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	o = X + l1
	i = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	j = *(*float64)(unsafe.Add(a, uint32(o)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = base.I64_extend_i32_u(i) & 255
	if 1 < uint32((i+-1)&255) {
		goto i
	}
	J = float64(0)
	if base.F64_gt(j, J)|base.F64_lt(j, J) != 1 {
		goto b
	}
j:
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aC
	Fn2649(m, b+2560, b+288, 87624, 1129256)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	B = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = B
	*(*float64)(unsafe.Add(a, uint32(l4))) = N
	if base.I32_wrap_i64(B) != 7 {
		goto k
	}
	if base.I32_trunc_sat_f64_u(N) == 0 {
		goto l
	}
k:
	aD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aE
	Fn2649(m, b+2560, b+272, 30944, 1129328)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	C = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = C
	*(*float64)(unsafe.Add(a, uint32(l4))) = a4
	if C != 1 {
		goto d
	}
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aF != 1 {
		goto d
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(l4)))
	a6 = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_lt(a5, a6) != 0 {
		goto e
	}
	g = l4
f:
	aS = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aT
	h = b + 496
g:
	a2 = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a3
	m.G0 = b + 2576
	return
a:
	return
h:
	Fn2538(m, 42, 67144)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = y
	z = 4674761701978013696
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = z
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	Fn1173(m, b+480, b+64, b+48, -1554927784)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if av == 1 {
		p = b + 480
		goto m
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ax
	Fn1035(m, b+2560, b+32)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	p = b + 2560
m:
	d = *(*float64)(unsafe.Add(a, uint32(p)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto n
	}
	r = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
o:
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_s(r | 1048576)
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b))) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	Fn1565(m, b+496, b+16, 32952, b, 1129184, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	h = l3
	goto g
i:
	if i&255 == 0 {
		goto b
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = as
	Y = Fn2524(m, b+304)
	a = m.M
	if Y != 0 {
		goto j
	}
	goto b
n:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		q = 0
		goto p
	}
	K = float64(4.294967296e+09)
	k = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), K)), d)
	if base.F64_lt(k, float64(0)) != 0 {
		goto q
	}
	L = k
r:
	q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(L))
p:
	r = q
	goto o
q:
	L = base.F64_add(k, K)
	goto r
l:
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = G
	H = 4674761701978013696
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = H
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = G
	Fn1173(m, b+464, b+144, b+128, -1554927784)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if aW == 1 {
		v = b + 464
		goto s
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aY
	Fn1035(m, b+352, b+112)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	v = b + 352
s:
	f = *(*float64)(unsafe.Add(a, uint32(v)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto t
	}
	x = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
u:
	I = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_s(x | 134217730)
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = I
	Fn1565(m, b+2560, b+96, 32952, b+80, 1129472, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	h = l3
	goto g
e:
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = D
	E = 4674761701978013696
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = E
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	Fn1173(m, b+464, b+224, b+208, -1554927784)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if aM == 1 {
		s = b + 464
		goto v
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aO
	Fn1035(m, b+2560, b+192)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	s = b + 2560
v:
	e = *(*float64)(unsafe.Add(a, uint32(s)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto w
	}
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
x:
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_s(u | 2)
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = F
	Fn1565(m, b+480, b+176, 32952, b+160, 1129400, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	g = l3
	goto f
d:
	aG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aJ
	af = Fn2643(m, b+256, b+240)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != -1 {
		g = l4
		goto f
	}
	goto e
w:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		t = 0
		goto y
	}
	O = float64(4.294967296e+09)
	l = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), O)), e)
	if base.F64_lt(l, float64(0)) != 0 {
		goto z
	}
	P = l
A:
	t = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(P))
y:
	u = t
	goto x
z:
	P = base.F64_add(l, O)
	goto A
t:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		w = 0
		goto B
	}
	Q = float64(4.294967296e+09)
	n = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), Q)), f)
	if base.F64_lt(n, float64(0)) != 0 {
		goto C
	}
	R = n
D:
	w = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(R))
B:
	x = w
	goto u
C:
	R = base.F64_add(n, Q)
	goto D
}
func Fn615(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var Q, b, R, S, T, i, U, V, r, s, t, o, j, W, X, Y int32
	var f, k, u, Z, v, aa, p, w, x, ab, ac, y, ad, ae, af, ag int32
	var ah, z, ai, aj, ak, al, am, an, ao, ap int32
	var g, aq, ar, A, l, B, C, D, E, F, G, H, n, I, e, J int64
	var K, L, as, c, at, au, av, aw, ax, ay, az, aA, aB, aC, q, N int64
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS int64
	var aT, aU, aV, aW, aX, aY, aZ, a0, O int64
	var h, d, a1, P, a2 float64
	_ = U
	Q = m.G0
	b = Q - 2624
	m.G0 = b
	if 33030144 <= uint32(b+576) {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(R-(b+576)) < 131073 {
		goto f
	}
	Fn937(m, b+576)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
f:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
	aq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ar
	Fn2649(m, b+544, b+320, 87584, 1217312)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+544))
	A = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if A == 1 {
		goto j
	}
	i = base.I32_trunc_sat_f64_u(h)
	l = A & 4294967295
	if l != 1 {
		goto k
	}
	if base.B2i32(i == 31)|base.B2i32(i == 13) != 0 {
		goto b
	}
k:
	U = base.B2i32(l != 1)
	if l != 1 {
		goto l
	}
	if i == 19 {
		goto g
	}
l:
	if l != 1 {
		goto c
	}
	if i != 22 {
		goto c
	}
m:
	aL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aM
	Fn2649(m, b+528, b+80, 87656, 1217672)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aO
	Fn2649(m, b+496, b+64, 98208, 1217744)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aQ
d:
	am = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if am != 7 {
		goto n
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if base.I32_trunc_sat_f64_u(a2) == 0 {
		goto o
	}
n:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aU
	Fn1735(m, b+480, b+48, b+32)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
o:
	aV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b))) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aY
	Fn416(m, b+480, l1, b+16, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ap == 0 {
		goto p
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a0
q:
	m.G0 = b + 2624
	return
a:
	return
g:
	aH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aI
	Fn2649(m, b+528, b+256, 87656, 1217600)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aK
	goto d
b:
	ax = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ay
	Fn2649(m, b+528, b+304, 87656, 1217384)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aC
	Fn2649(m, b+480, b+288, 87736, 1217456)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = q
	N = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = N
	if base.I32_wrap_i64(q) == 7 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = 4607182418800017408
s:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aE
	Fn2649(m, b+496, b+272, 96328, 1217528)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aG
	goto d
c:
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	r = 72
	s = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[33]))))
	o = s * 12
	j = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[34])))
	W = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[35])))
	if uint32(W) <= uint32(j) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[34]))) = j + t
	X = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*uint8)(unsafe.Add(a, uint32(X+int32(uint32(j)>>4)))) = uint8(r)
	f = j
u:
	k = V + f
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	B = 4644231562609557504
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = B
	C = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = B
	u = b + 240
	d = *(*float64)(unsafe.Add(a, uint32(u)))
	D = *(*int64)(unsafe.Add(a, uint32(u)+8))
	E = D + -1
	if 3 < uint64(E) {
		goto e
	}
	switch base.I32_wrap_i64(E) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto v
	}
	F = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(F) {
		goto w
	}
	G = F
x:
	n = G
h:
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	y = ac + f
	*(*int32)(unsafe.Add(a, uint32(y))) = 1
	if n == 0 {
		goto y
	}
	I = n
z:
	*(*int64)(unsafe.Add(a, uint32(y+ab)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	J = 4644231562609557504
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(f)
	L = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = L
	as = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = as
	Fn831(m, b+528, b+224, b+208, b+192, b+176)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	at = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = au
	Fn1018(m, b+384, b+160, b+144, b+128, b+112)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aw
	Fn2536(m, b+96)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if base.F64_eq(h, float64(31)) != 0 {
		goto b
	}
	if base.F64_eq(h, float64(13)) != 0 {
		goto b
	}
	if base.F64_eq(h, float64(19)) != 0 {
		goto g
	}
	if base.F64_eq(h, float64(22)) != 0 {
		goto m
	}
	goto c
t:
	Y = Fn2540(m, t, r)
	a = m.M
	f = Y
	goto u
e:
	n = D<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
v:
	if base.F64_ge(d, float64(0)) == 0 {
		goto A
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto e
	}
A:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto i
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto i
	}
	x = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
B:
	n = base.I64_extend_i32_u(x) | -2212217395085312
	goto h
w:
	G = 9221120237041090560
	goto x
i:
	Z = 0
	v = Fn2518(m, Z, 4)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	p = v + aa
	H = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(p))) = base.F64_lt(d, float64(0))
	if uint64(H) < 4294967296 {
		goto C
	}
	w = 2
D:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = w
	x = v
	goto B
C:
	w = 1
	goto D
y:
	I = -2243003720663040
	goto z
r:
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 2
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+512))
	z = base.I32_trunc_sat_f64_u(a1)
	if z != 0 {
		goto E
	}
	P = float64(0)
F:
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = P
	if z == 0 {
		goto d
	}
	goto s
E:
	P = float64(1)
	goto F
p:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	goto q
}
func Fn627(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ay, b, az, aA, aB, aC, aD, r, B, C, s, j, aE, aF, aG, aH int32
	var g, aI, D, k, E, aJ, h, t, aK, c, F, aL, G, u, aM, aN int32
	var aO, aP, aQ, aR, aS, aT, l, H, I, J, aU, aV, K, aW, L, N int32
	var aX, aY, aZ, O, a0, P, Q, v, n, a1, a2, a3, a4, o, a5, a6 int32
	var p, R, S, T, q, a7, a8, U, a9, ba, d, bb, i, w, V, x int32
	var bc, bd, be, y, z, A, bf, bg, W, X, bh, bi, bj, bk int32
	var f, Y, bl, bm, bn, bo, Z, bp, bq, br, bs, bt, aa, e, ab, ac int64
	var ad, ae, bu, bv, bw, bx, af, by, bz, bA, bB, bC, ag, ah, bD, bE int64
	var bF, bG, bH, bI, bJ, bK, ai, aj, bL, bM, bN, bO, bP, bQ, bR, bS int64
	var bT, bU, bV, bW, bX, bY, ak, al, bZ, am, b0, b1, b2, an, ao, b3 int64
	var b4, b5, b6, b7, b8 int64
	var ap, aq, ar, b9, ca, as, at, cb, au, av, aw, ax, cc float64
	ay = m.G0
	b = ay - 2608
	m.G0 = b
	if 33030144 <= uint32(b+560) {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(az-(b+560)) < 131073 {
		goto g
	}
	Fn937(m, b+560)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
g:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = f
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(Y+-1) {
		goto m
	}
	ap = *(*float64)(unsafe.Add(a, uint32(l2)))
	aq = float64(0)
	if base.F64_gt(ap, aq)|base.F64_lt(ap, aq) == 1 {
		goto h
	}
i:
	Fn2538(m, 42, 106752)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bo
	Fn1300(m, b+544, b+352)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = 0
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	B = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[33]))))
	s = B * 12
	j = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[34])))
	aE = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[35])))
	if uint32(aE) <= uint32(j) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[34]))) = j + C
	aF = *(*int32)(unsafe.Add(a, _consts[36]))
	aG = 72
	*(*uint8)(unsafe.Add(a, uint32(aF+int32(uint32(j)>>4)))) = uint8(aG)
	g = j
o:
	aI = 0
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	k = D + g
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 4
	E = g + 16
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(k))) = aD
	base.MemoryFill(m, D+E, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(r+g))) = 0
	ar = base.F64_convert_i32_u(g)
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = ar
	Z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Z
	bp = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = br
	Fn1119(m, b+480, b+336, b+320)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bt
	h = b + 464
	t = b + 304
	aK = m.G0
	c = aK - 48
	m.G0 = c
	F = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if F == 6 {
		goto p
	}
	if F != 33 {
		goto q
	}
	aL = 0
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	b9 = *(*float64)(unsafe.Add(a, uint32(t)))
	u = G + base.I32_trunc_sat_f64_u(b9)
	aM = *(*int32)(unsafe.Add(a, uint32(u)))
	if aM == aL {
		goto r
	}
	aN = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if aN != 0 {
		goto s
	}
r:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aa
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aa
f:
	ac = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ad
	*(*int64)(unsafe.Add(a, uint32(c))) = ad
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ac
	Fn1255(m, h, c)
	a = m.M
j:
	m.G0 = c + 48
	ae = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if 1 < uint64(ae+-1) {
		goto t
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+464))
	at = float64(0)
	if base.F64_gt(as, at)|base.F64_lt(as, at) == 1 {
		goto k
	}
l:
	Fn2538(m, 42, 106464)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if Y == 0 {
		goto i
	}
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bm
	aB = Fn2524(m, b+368)
	a = m.M
	if aB == 0 {
		goto i
	}
	goto h
n:
	aH = Fn2540(m, C, 72)
	a = m.M
	g = aH
	goto o
p:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	ca = *(*float64)(unsafe.Add(a, uint32(t)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+base.I32_trunc_sat_f64_u(ca))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+uint32(_consts[66]))))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(int32(uint32(aR)>>4) & 1)
	goto j
q:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	goto j
s:
	aO = *(*int32)(unsafe.Add(a, uint32(u)+4))
	e = *(*int64)(unsafe.Add(a, uint32(G+aO)))
	if e == 0 {
		ab = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = ab
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = ab
		goto f
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
		goto f
	}
	if e&4398046511104 != 0 {
		Fn2519(m, c+32, e)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto f
k:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bx
	af = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = af
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = ar
	by = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)))
	bC = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = af
	Fn2483(m, b+528, b+272, b+256, b+240, b+224)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if l < 6 {
		goto b
	}
	if l&2147483519 == 67 {
		goto b
	}
	cb = *(*float64)(unsafe.Add(a, uint32(b)+528))
	H = 0
	if base.B2i32(l != 7)|base.B2i32(base.I32_trunc_sat_f64_u(cb) != H) == H {
		goto b
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	au = *(*float64)(unsafe.Add(a, uint32(l3)))
	av = *(*float64)(unsafe.Add(a, uint32(b)+528))
	ah = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if ah != 1 {
		goto u
	}
	if ag != 1 {
		goto c
	}
	if base.F64_ne(av, au) != 0 {
		goto c
	}
b:
	O = b + 480
	a0 = 2
	P = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(P<<1)+uint32(_consts[33]))))
	v = P * 12
	n = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[34])))
	a1 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[35])))
	if uint32(a1) <= uint32(n) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[34]))) = n + Q
	a2 = *(*int32)(unsafe.Add(a, _consts[36]))
	a3 = 7
	*(*uint8)(unsafe.Add(a, uint32(a2+int32(uint32(n)>>4)))) = uint8(a3)
	o = n
w:
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(O))) = base.F64_convert_i32_u(o)
	a5 = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[0]))
	p = a6 + o
	*(*uint16)(unsafe.Add(a, uint32(p)+2)) = uint16(a0)
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(a5)
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = 65536
	R = o + 16
	S = 2147483647
	if uint32(R) < uint32(S) {
		goto x
	}
	T = S
y:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = T
	bX = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bY
	cc = *(*float64)(unsafe.Add(a, uint32(b)+544))
	q = r + base.I32_trunc_sat_f64_u(cc)
	a7 = 7
	*(*uint8)(unsafe.Add(a, uint32(q)+16)) = uint8(a7)
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = 0
	a8 = 1
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(a8)
	U = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[67])))
	if U != 0 {
		goto z
	}
	a9 = 0
	ba = m.G0
	d = ba - 32
	m.G0 = d
	bb = *(*int32)(unsafe.Add(a, _consts[0]))
	i = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[68])))
	w = Fn2609(m, i, i)
	a = m.M
	V = i << 3
	if V == a9 {
		goto A
	}
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	bc = *(*int32)(unsafe.Add(a, uint32(x+w)+4))
	base.MemoryCopy(m, x+bc, x+106824, V)
A:
	if i < 1 {
		goto B
	}
	bd = 0
	be = *(*int32)(unsafe.Add(a, _consts[0]))
	y = 106824
	z = bd
	A = be
C:
	ak = *(*int64)(unsafe.Add(a, uint32(A+y)))
	if ak&-8796093022208 != -1618481116086272 {
		W = A
		goto D
	}
	bf = Fn2618(m, base.I32_wrap_i64(ak))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_convert_i32_u(bf)
	al = 72
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = al
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = al
	bZ = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = bZ
	Fn2615(m, w, z, d)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, _consts[0]))
	W = bg
D:
	X = z + 1
	if i != X {
		y = y + 8
		z = X
		A = W
		goto C
	}
B:
	m.G0 = d + 32
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(w)
	am = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = am
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b2
	Fn1490(m, b+480, b+64, 1069424, b+48)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
E:
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = an
	ao = 4681406050744664064
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ao
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = an
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b))) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b6
	Fn1299(m, b+480, b+32, b+16, b)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b8
	m.G0 = b + 2608
	return
t:
	if ae == 0 {
		goto l
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bv
	aS = Fn2524(m, b+288)
	a = m.M
	if aS == 0 {
		goto l
	}
	goto k
c:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bI
	Fn2649(m, b+512, b+176, 328, 1317176)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	K = l + -6
	if 27 < uint32(K) {
		goto d
	}
	if int32(1)<<(uint(K)%32)&134217731 == 0 {
		goto d
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bK
	Fn1285(m, b+432, b+160)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+432))
	ai = *(*int64)(unsafe.Add(a, uint32(b)+520))
	ax = *(*float64)(unsafe.Add(a, uint32(b)+512))
	aj = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if aj != 1 {
		goto F
	}
	if ai != 1 {
		goto e
	}
	if base.F64_eq(aw, ax) != 0 {
		goto d
	}
e:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l3))) = bW
	goto b
u:
	I = base.I32_wrap_i64(ag)
	J = base.I32_wrap_i64(ah)
	if J&-129 != 67 {
		goto G
	}
	if I&-129 == 67 {
		goto H
	}
G:
	if J != I {
		goto c
	}
	if base.I32_trunc_sat_f64_u(av) != base.I32_trunc_sat_f64_u(au) {
		goto c
	}
	goto b
H:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bG
	aU = Fn2631(m, b+208, b+192)
	a = m.M
	if aU != 0 {
		goto b
	}
	goto c
d:
	bP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bQ
	Fn1285(m, b+416, b+112)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bU
	Fn1167(m, b+480, b+96, b+80)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto e
F:
	L = base.I32_wrap_i64(ai)
	N = base.I32_wrap_i64(aj)
	if N&-129 != 67 {
		goto I
	}
	if L&-129 == 67 {
		goto J
	}
I:
	if N != L {
		goto e
	}
	if base.I32_trunc_sat_f64_u(aw) == base.I32_trunc_sat_f64_u(ax) {
		goto d
	}
	goto e
J:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bO
	aX = Fn2631(m, b+144, b+128)
	a = m.M
	if aX == 0 {
		goto e
	}
	goto d
v:
	a4 = Fn2540(m, Q, 7)
	a = m.M
	o = a4
	goto w
x:
	T = R
	goto y
z:
	*(*uint16)(unsafe.Add(a, uint32(q)+6)) = uint16(U)
	goto E
}
func Fn650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var H, b, I, J, i, e, K, L, N, O, P, Q, j, l, g, n int32
	var k, R, S, T, o, U, V, W, X, Y, Z, aa, ab int32
	var c, p, q, ac, ad, r, s, ae, af, ag, ah, t, ai, aj, u, v int64
	var ak, al, am, an, h, ao, ap, aq, ar, as, at, au, av, aw, ax, ay int64
	var az, aA, aB, aC, aD, w, x, aE, y, aF, aG, aH, z, A, f, aI int64
	var aJ, B int64
	var aK, aL, d, C, D, E, F, G float64
	H = m.G0
	b = H - 2496
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(I-(b+416)) < 131073 {
		goto e
	}
	Fn937(m, b+416)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	e = i + l1
	p = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = p
	aK = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aK
	if p == c {
		goto i
	}
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = q
	ac = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ad
	r = 4679524786349539328
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	Fn1565(m, b+384, b+256, 69648, b+240, 1467008, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	s = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	aL = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aL
	if s == 0 {
		goto j
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ah
	Fn1565(m, b+2480, b+224, 69696, b+208, 1467080, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l4))) = 0
	d = float64(0)
k:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 1
	t = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	C = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = t
	if t != 72 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(i+base.I32_trunc_sat_f64_u(C))))
	E = base.F64_convert_i32_u(N)
m:
	if base.F64_lt(d, E) != 0 {
		goto f
	}
n:
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ab == 0 {
		goto o
	}
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aJ
p:
	m.G0 = b + 2496
	return
a:
	return
i:
	Fn2538(m, 42, 67144)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn2538(m, 42, 67144)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	F = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = F
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = base.I64_extend_i32_u(j)
	if j != 72 {
		goto q
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto g
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto g
	}
	g = base.I32_trunc_sat_f64_u(d)
r:
	if 2147483646 < uint32(g) {
		goto h
	}
	if base.F64_ne(d, base.F64_convert_i32_u(g)) != 0 {
		goto h
	}
	n = base.I32_trunc_sat_f64_u(F)
	k = i + n
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(R) <= uint32(g) {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(S) <= uint32(g) {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)+4))
	h = *(*int64)(unsafe.Add(a, uint32(i+T+g<<3)))
	if h == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(h) {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = h
c:
	x = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = x
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aE
	if base.I32_wrap_i64(x) != 0 {
		goto t
	}
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(n)
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	aF = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aF
	Fn1617(m, b+336, b+48, g)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
t:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aH
d:
	z = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = A
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	Fn1716(m, b+2480, b+32, b+16, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	G = base.F64_add(d, float64(1))
	*(*float64)(unsafe.Add(a, uint32(l4))) = G
	d = G
	goto k
u:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = an
	P = Fn2643(m, b+176, b+160)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != -1 {
		goto n
	}
	goto f
l:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aj
	Fn1724(m, b+2480, b+192)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	u = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = D
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = v
	if u != v {
		goto u
	}
	E = D
	goto m
b:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = w
	goto c
q:
	if j&127 != 67 {
		goto v
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = av
	Fn1120(m, b+2480, b+112, b+96)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ax
	goto d
g:
	if base.F64_gt(d, float64(0)) != 0 {
		goto w
	}
	l = 0
x:
	g = l
	goto r
w:
	l = -1
	goto x
h:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	Fn1717(m, b+352, b+80, b+64)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto d
s:
	if h&4398046511104 != 0 {
		o = b + 2480
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto c
v:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aB
	Fn1717(m, b+2480, b+144, b+128)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aD
	goto d
o:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	goto p
}
func Fn735(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aJ, b, aK, aL, l, t, k, aM, aN, aO, z, aP, aQ, aR, aS, A int32
	var aT, aU, B, C, D, u, n, aV, aW, aX, h, o, E, aY, F, aZ int32
	var v, G, H, a0, a1, I, J, a2, K, a3, w, L, N, a4, O, P int32
	var a5, Q, a6, x, R, S, a7, T, a8, a9, ba, bb, U, bc int32
	var p, V, i, W, X, bd, Y, be, Z, bf, aa, j, ab, ac, bg, ad int64
	var bh, bi, bj, y, bk, bl, bm, ae, af, ag, ah, ai, aj, ak, al, q int64
	var am, bn, bo, an, ao, ap, aq, ar, r, as, at, au, av, aw, ax, ay int64
	var az, s, aA, g, aB, aC, aD, bp, aE, aF, c, bq, br, bs, bt, bu int64
	var bv, aG, bw int64
	var bx, by, aH, aI, d, e, f, bz float64
	aJ = m.G0
	b = aJ - 2592
	m.G0 = b
	if 33030144 <= uint32(b+544) {
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aK-(b+544)) < 131073 {
		goto h
	}
	Fn937(m, b+544)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
h:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = p
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	bx = *(*float64)(unsafe.Add(a, uint32(l5)))
	t = base.I32_trunc_sat_f64_u(bx)
	k = l + t
	aM = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(aM) < 2 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 1 < uint32(aN) {
		goto p
	}
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = V
c:
	X = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = X
	bd = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bd
	if base.I32_wrap_i64(X) != 0 {
		goto q
	}
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(t)
	Y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Y
	be = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = be
	Fn1617(m, b+496, b+272, 1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
q:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = Z
	bf = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bf
	if base.I32_wrap_i64(Z) != 0 {
		goto r
	}
	by = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.I32_trunc_sat_f64_u(by) == 0 {
		goto b
	}
r:
	aQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(aQ) < 2 {
		goto s
	}
	aR = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 1 < uint32(aR) {
		goto t
	}
s:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aa
d:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ac
	bg = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bg
	if base.I32_wrap_i64(ac) != 0 {
		goto u
	}
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(t)
	ad = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ad
	bh = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bh
	Fn1617(m, b+464, b+256, 1)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bj
u:
	y = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = y
	bk = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bk
	if 1 < uint64(y+-1) {
		goto v
	}
	aH = *(*float64)(unsafe.Add(a, uint32(b)+496))
	aI = float64(0)
	if base.F64_gt(aH, aI)|base.F64_lt(aH, aI) == 1 {
		goto i
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = 4681388458558619648
w:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 195
	B = 72
	C = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[33]))))
	u = C * 12
	n = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[34])))
	aV = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[35])))
	if uint32(aV) <= uint32(n) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[34]))) = n + D
	aW = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*uint8)(unsafe.Add(a, uint32(aW+int32(uint32(n)>>4)))) = uint8(B)
	h = n
y:
	o = l + h
	ae = 3
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = h + 16
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	af = 4646061149958176768
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = af
	ag = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = af
	E = b + 224
	d = *(*float64)(unsafe.Add(a, uint32(E)))
	ah = *(*int64)(unsafe.Add(a, uint32(E)+8))
	ai = ah + -1
	if uint64(ae) < uint64(ai) {
		goto e
	}
	switch base.I32_wrap_i64(ai) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto z
	}
	aj = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(aj) {
		goto A
	}
	ak = aj
B:
	q = ak
j:
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	I = a1 + h
	*(*int32)(unsafe.Add(a, uint32(I))) = 1
	if q == 0 {
		goto C
	}
	am = q
D:
	*(*int64)(unsafe.Add(a, uint32(I+a0)+16)) = am
	bn = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bo
	J = b + 208
	e = *(*float64)(unsafe.Add(a, uint32(J)))
	an = *(*int64)(unsafe.Add(a, uint32(J)+8))
	ao = an + -1
	if 3 < uint64(ao) {
		goto f
	}
	switch base.I32_wrap_i64(ao) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto E
	}
	ap = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(ap) {
		goto F
	}
	aq = ap
G:
	r = aq
k:
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	O = a4 + h
	*(*int32)(unsafe.Add(a, uint32(O))) = 2
	if r == 0 {
		goto H
	}
	as = r
I:
	*(*int64)(unsafe.Add(a, uint32(O+8)+16)) = as
	at = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = at
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = at
	P = b + 192
	f = *(*float64)(unsafe.Add(a, uint32(P)))
	av = *(*int64)(unsafe.Add(a, uint32(P)+8))
	aw = av + -1
	if 3 < uint64(aw) {
		goto g
	}
	switch base.I32_wrap_i64(aw) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto J
	}
	ax = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(ax) {
		goto K
	}
	ay = ax
L:
	s = ay
l:
	a7 = *(*int32)(unsafe.Add(a, _consts[0]))
	T = a7 + h
	*(*int32)(unsafe.Add(a, uint32(T))) = 3
	if s == 0 {
		goto M
	}
	aA = s
N:
	*(*int64)(unsafe.Add(a, uint32(T+16)+16)) = aA
	*(*int32)(unsafe.Add(a, uint32(o))) = 3
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = g
	aB = 4646061149958176768
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aB
	aC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aC
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(h)
	aD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aD
	bp = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bp
	Fn831(m, b+464, b+176, b+160, b+144, b+128)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aF
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	Fn1018(m, b+528, b+112, b+96, b+80, b+64)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bt
	Fn239(m, b+512, l1, b+48, b+32)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bv
	Fn736(m, b+464, l1, b+16)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 37
	U = l + l1
	bz = *(*float64)(unsafe.Add(a, uint32(U)+1944))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = bz
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(U)+1952)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aG
	bw = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = bw
	Fn2536(m, b)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
p:
	aO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	i = *(*int64)(unsafe.Add(a, uint32(l+aO)+8))
	if i == 0 {
		W = 0
		*(*int64)(unsafe.Add(a, uint32(b)+520)) = W
		*(*int64)(unsafe.Add(a, uint32(b)+512)) = W
		goto c
	}
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(b)+520)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+512)) = i
		goto c
	}
	if i&4398046511104 != 0 {
		z = b + 512
		*(*int64)(unsafe.Add(a, uint32(z)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto c
t:
	aS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	j = *(*int64)(unsafe.Add(a, uint32(l+aS)+8))
	if j == 0 {
		ab = 0
		*(*int64)(unsafe.Add(a, uint32(b)+472)) = ab
		*(*int64)(unsafe.Add(a, uint32(b)+464)) = ab
		goto d
	}
	if !(18444492273895866367 < uint64(j)) {
		*(*int64)(unsafe.Add(a, uint32(b)+472)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+464)) = j
		goto d
	}
	if j&4398046511104 != 0 {
		A = b + 464
		*(*int64)(unsafe.Add(a, uint32(A)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto d
i:
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = 4680633094070337536
	goto w
v:
	if y == 0 {
		goto b
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bm
	aU = Fn2524(m, b+240)
	a = m.M
	if aU == 0 {
		goto b
	}
	goto i
x:
	aX = Fn2540(m, D, B)
	a = m.M
	h = aX
	goto y
e:
	q = ah<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto j
z:
	if base.F64_ge(d, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto e
	}
O:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto m
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto m
	}
	H = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
P:
	q = base.I64_extend_i32_u(H) | -2212217395085312
	goto j
A:
	ak = 9221120237041090560
	goto B
m:
	aY = 0
	F = Fn2518(m, aY, 4)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	v = F + aZ
	al = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(v))) = base.F64_lt(d, float64(0))
	if uint64(al) < 4294967296 {
		goto Q
	}
	G = 2
R:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = G
	H = F
	goto P
Q:
	G = 1
	goto R
C:
	am = -2243003720663040
	goto D
f:
	r = an<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto k
E:
	if base.F64_ge(e, float64(0)) == 0 {
		goto S
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto f
	}
S:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto n
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto n
	}
	N = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
T:
	r = base.I64_extend_i32_u(N) | -2212217395085312
	goto k
F:
	aq = 9221120237041090560
	goto G
n:
	a2 = 0
	K = Fn2518(m, a2, 4)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, _consts[0]))
	w = K + a3
	ar = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(w))) = base.F64_lt(e, float64(0))
	if uint64(ar) < 4294967296 {
		goto U
	}
	L = 2
V:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = L
	N = K
	goto T
U:
	L = 1
	goto V
H:
	as = -2243003720663040
	goto I
g:
	s = av<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto l
J:
	if base.F64_ge(f, float64(0)) == 0 {
		goto W
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto g
	}
W:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto o
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto o
	}
	S = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
X:
	s = base.I64_extend_i32_u(S) | -2212217395085312
	goto l
K:
	ay = 9221120237041090560
	goto L
o:
	a5 = 0
	Q = Fn2518(m, a5, 4)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, _consts[0]))
	x = Q + a6
	az = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(x))) = base.F64_lt(f, float64(0))
	if uint64(az) < 4294967296 {
		goto Y
	}
	R = 2
Z:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = R
	S = Q
	goto X
Y:
	R = 1
	goto Z
M:
	aA = -2243003720663040
	goto N
}
func Fn756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var ar, b, as, at, au, A, av, B, C, r, j, aw, ax, ay, az, k int32
	var aA, aB, l, D, E, F, s, c, aC, G, aD, aE, H, aF, aG, f int32
	var aH, h, t, I, u, aI, aJ, aK, v, w, x, aL, aM, J, K, aN int32
	var aO, aP, aQ, L, N, O, y, n, aR, aS, aT, i, o, P, aU, Q int32
	var aV, z, R, S, aW, aX, T, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int32
	var a7 int32
	var a8, a9, ba, U, V, W, X, e, bb float64
	var bc, bd, p, Y, Z, be, aa, bf, bg, bh, bi, bj, ab, bk, bl, ac int64
	var bm, bn, ad, ae, af, ag, ah, ai, aj, q, ak, g, al, am, an, bo int64
	var d, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, ao int64
	var ap, bD, bE, bF, bG, bH, bI, aq int64
	ar = m.G0
	b = ar - 4704
	m.G0 = b
	if 33030144 <= uint32(b+576) {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(as-(b+576)) < 131073 {
		goto d
	}
	Fn937(m, b+576)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
d:
	Fn739(m, b+560, l1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(l7)))
	bc = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	A = b + 544
	av = 7
	B = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[33]))))
	r = B * 12
	j = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[34])))
	aw = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[35])))
	if uint32(aw) <= uint32(j) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[34]))) = j + C
	ax = *(*int32)(unsafe.Add(a, _consts[36]))
	ay = 7
	*(*uint8)(unsafe.Add(a, uint32(ax+int32(uint32(j)>>4)))) = uint8(ay)
	k = j
k:
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_convert_i32_u(k)
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	l = aB + k
	*(*uint16)(unsafe.Add(a, uint32(l)+2)) = uint16(av)
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(aA)
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = 65536
	D = k + 16
	E = 2147483647
	if uint32(D) < uint32(E) {
		goto l
	}
	F = E
m:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = F
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+544))
	c = s + base.I32_trunc_sat_f64_u(a9)
	aC = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aC)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4611686018427387904
	ba = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = ba
	bd = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(bd)
	G = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(G)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(bc)
	aD = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(aD)
	aE = 1799
	*(*uint16)(unsafe.Add(a, uint32(c)+21)) = uint16(aE)
	p = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = p
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = a8
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = p
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(G)
	H = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[70])))
	if H != 0 {
		goto n
	}
	aF = 0
	aG = m.G0
	f = aG - 32
	m.G0 = f
	aH = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[71])))
	t = Fn2609(m, h, h)
	a = m.M
	I = h << 3
	if I == aF {
		goto o
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	aI = *(*int32)(unsafe.Add(a, uint32(u+t)+4))
	base.MemoryCopy(m, u+aI, u+100064, I)
o:
	if h < 1 {
		goto p
	}
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	v = 100064
	w = aJ
	x = aK
q:
	Y = *(*int64)(unsafe.Add(a, uint32(x+v)))
	if Y&-8796093022208 != -1618481116086272 {
		J = x
		goto r
	}
	aL = Fn2618(m, base.I32_wrap_i64(Y))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = base.F64_convert_i32_u(aL)
	Z = 72
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = Z
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = Z
	be = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = be
	Fn2615(m, t, w, f)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
	J = aM
r:
	K = w + 1
	if h != K {
		v = v + 8
		w = K
		x = J
		goto q
	}
p:
	m.G0 = f + 32
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(t)
	aa = 72
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aa
	bf = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bh
	Fn1490(m, b+2656, b+352, 1064240, b+336)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
s:
	bi = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bj
	Fn745(m, b+2656, l1, b+320)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	if 1 < uint64(ab+-1) {
		goto t
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) == 1 {
		goto e
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = 4611686018427387904
	if 33030144 <= uint32(b+2656) {
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(a1-(b+2656)) < 131073 {
		goto g
	}
	Fn937(m, b+2656)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
g:
	bt = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bA
	Fn237(m, b+2640, l1, b+112, b+96, b+80, b+64)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bC
	Fn734(m, l5, l1, b+48)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if a5 != 7 {
		goto u
	}
	bb = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(bb) == 0 {
		goto b
	}
u:
	ao = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ao
	ap = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ap
	bD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bG
	*(*int64)(unsafe.Add(a, uint32(b))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ao
	Fn750(m, b+560, l1, b+32, b+16, b)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
b:
	a7 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a7 == 0 {
		goto v
	}
	bH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bI
w:
	m.G0 = b + 4704
	return
a:
	return
j:
	az = Fn2540(m, C, 7)
	a = m.M
	k = az
	goto k
l:
	F = D
	goto m
n:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(H)
	goto s
e:
	ac = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(ac+-1) {
		goto x
	}
	W = *(*float64)(unsafe.Add(a, uint32(l5)))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) != 1 {
		goto b
	}
y:
	L = 72
	N = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1)+uint32(_consts[33]))))
	y = N * 12
	n = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[34])))
	aR = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[35])))
	if uint32(aR) <= uint32(n) {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[34]))) = n + O
	aS = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*uint8)(unsafe.Add(a, uint32(aS+int32(uint32(n)>>4)))) = uint8(L)
	i = n
A:
	o = s + i
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = i + 16
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	ad = 4647134273306886144
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ad
	ae = 1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ad
	P = b + 272
	e = *(*float64)(unsafe.Add(a, uint32(P)))
	af = *(*int64)(unsafe.Add(a, uint32(P)+8))
	ag = af + -1
	if 3 < uint64(ag) {
		goto c
	}
	switch base.I32_wrap_i64(ag) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto B
	}
	ah = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(ah) {
		goto C
	}
	ai = ah
D:
	q = ai
h:
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	T = aX + i
	*(*int32)(unsafe.Add(a, uint32(T))) = 1
	if q == 0 {
		goto E
	}
	ak = q
F:
	*(*int64)(unsafe.Add(a, uint32(T+aW)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = g
	al = 4647134273306886144
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = g
	am = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = am
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(i)
	an = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = an
	bo = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bo
	Fn831(m, b+560, b+256, b+240, b+224, b+208)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	bp = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bq
	Fn1018(m, b+432, b+192, b+176, b+160, b+144)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bs
	Fn2536(m, b+128)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	if ab == 0 {
		goto f
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bl
	aP = Fn2524(m, b+304)
	a = m.M
	if aP == 0 {
		goto f
	}
	goto e
x:
	if ac == 0 {
		goto b
	}
	bm = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bn
	aQ = Fn2524(m, b+288)
	a = m.M
	if aQ == 0 {
		goto b
	}
	goto y
z:
	aT = Fn2540(m, O, L)
	a = m.M
	i = aT
	goto A
c:
	q = af<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto h
B:
	if base.F64_ge(e, float64(0)) == 0 {
		goto G
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto c
	}
G:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto i
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto i
	}
	S = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
H:
	q = base.I64_extend_i32_u(S) | -2212217395085312
	goto h
C:
	ai = 9221120237041090560
	goto D
i:
	aU = 0
	Q = Fn2518(m, aU, 4)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, _consts[0]))
	z = Q + aV
	aj = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(z))) = base.F64_lt(e, float64(0))
	if uint64(aj) < 4294967296 {
		goto I
	}
	R = 2
J:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = R
	S = Q
	goto H
I:
	R = 1
	goto J
E:
	ak = -2243003720663040
	goto F
v:
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
	*(*int64)(unsafe.Add(a, uint32(l0))) = aq
	goto w
}
func Fn767(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var N, b, r, O, P, Q, R, S, j, s, T, U, V, W, X, Y int32
	var Z, t, aa, u, v, k, e, ab, ac, ad, ae, f, af, ag, g, w int32
	var x, y, h, ah, z, ai, aj, c, ak, d, l, A, n, al, am, an int32
	var o, p, q, ao, ap, B, C, aq, ar, as, at, D, au, av, aw, ax int32
	var E, ay, az, aA, aB, aC, aD int32
	var i, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS int64
	var aT, aU, aV, aW, aX, aY, F, G, aZ, H, a0, a1, a2, a3, a4, a5 int64
	var a6, a7, a8, I, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk int64
	var bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, J int64
	var bw, bx, by, bz, bA, bB, K, bC, L float64
	_ = S
	N = m.G0
	b = N - 4496
	m.G0 = b
	r = 33030144
	if uint32(r) <= uint32(b+400) {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(O-(b+400)) < 131073 {
		goto b
	}
	Fn937(m, b+400)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = i
	aE = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if uint32(r) <= uint32(b+2448) {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Q-(b+2448)) < 131073 {
		goto c
	}
	Fn937(m, b+2448)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
c:
	if uint64(aE) < 3 {
		goto f
	}
	aF = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aG
	S = Fn2524(m, b+336)
	a = m.M
f:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	s = j + l1
	bw = *(*float64)(unsafe.Add(a, uint32(s)+3448))
	aH = int64(*(*uint8)(unsafe.Add(a, uint32(s)+3456)))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = aH
	*(*float64)(unsafe.Add(a, uint32(l6))) = bw
	aI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aJ
	Fn2649(m, b+384, b+320, 68784, 1305656)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if U != 7 {
		goto d
	}
	bx = *(*float64)(unsafe.Add(a, uint32(b)+384))
	if base.I32_trunc_sat_f64_u(bx) != 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if V == 0 {
		goto g
	}
	aK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aN
	Fn1565(m, b+368, b+272, 68784, b+256, 1305728, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
h:
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aT
	Fn741(m, l5, b+240)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aV
	by = *(*float64)(unsafe.Add(a, uint32(l4)))
	aW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	t = b + 2448
	aa = 2
	u = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[33]))))
	k = u * 12
	e = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[34])))
	ab = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[35])))
	if uint32(ab) <= uint32(e) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[34]))) = e + v
	ac = *(*int32)(unsafe.Add(a, _consts[36]))
	ad = 7
	*(*uint8)(unsafe.Add(a, uint32(ac+int32(uint32(e)>>4)))) = uint8(ad)
	f = e
j:
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(t))) = base.F64_convert_i32_u(f)
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	g = ag + f
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(aa)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(af)
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = 65536
	w = f + 16
	x = 2147483647
	if uint32(w) < uint32(x) {
		goto k
	}
	y = x
l:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = y
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aY
	bz = *(*float64)(unsafe.Add(a, uint32(b)+368))
	h = j + base.I32_trunc_sat_f64_u(bz)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(aW)
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = by
	ah = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(ah)
	z = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[72])))
	if z != 0 {
		goto m
	}
	ai = 0
	aj = m.G0
	c = aj - 32
	m.G0 = c
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	d = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[73])))
	l = Fn2609(m, d, d)
	a = m.M
	A = d << 3
	if A == ai {
		goto n
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	al = *(*int32)(unsafe.Add(a, uint32(n+l)+4))
	base.MemoryCopy(m, n+al, n+105104, A)
n:
	if d < 1 {
		goto o
	}
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	o = 105104
	p = am
	q = an
p:
	F = *(*int64)(unsafe.Add(a, uint32(q+o)))
	if F&-8796093022208 != -1618481116086272 {
		B = q
		goto q
	}
	ao = Fn2618(m, base.I32_wrap_i64(F))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_convert_i32_u(ao)
	G = 72
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = G
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = G
	aZ = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = aZ
	Fn2615(m, l, p, c)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	B = ap
q:
	C = p + 1
	if d != C {
		o = o + 8
		p = C
		q = B
		goto p
	}
o:
	m.G0 = c + 32
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(l)
	H = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = H
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a2
	Fn1490(m, b+2448, b+224, 1068056, b+208)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
r:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if ar == 0 {
		goto s
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a6
	Fn1565(m, b+2448, b+192, 91192, b+176, 1305872, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	if at != 0 {
		goto e
	}
	bA = *(*float64)(unsafe.Add(a, uint32(l7)))
	if base.I32_trunc_sat_f64_u(bA) != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = 0
t:
	I = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = I
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l7))) = a9
	if base.I32_wrap_i64(I) == 7 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = 4607182418800017408
v:
	au = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if au == 0 {
		goto w
	}
	ba = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bd
	Fn1565(m, b+2448, b+160, 67256, b+144, 1305944, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
x:
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bj
	Fn742(m, l4, l1, b+128, b+112, b+96)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if ax == 7 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = 4607182418800017408
z:
	bk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bp
	Fn750(m, b+2448, l1, b+80, b+64, b+48)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bv
	Fn743(m, b+2448, l1, b+32, b+16, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
A:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	m.G0 = b + 4496
	return
a:
	return
w:
	Fn2538(m, 42, 67144)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn2538(m, 42, 67144)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn2538(m, 42, 67144)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn2538(m, 42, 67144)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	X = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if X == 0 {
		goto B
	}
	aO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aR
	Fn1565(m, b+368, b+304, 105064, b+288, 1305800, 1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto h
i:
	ae = Fn2540(m, v, 7)
	a = m.M
	f = ae
	goto j
k:
	y = w
	goto l
m:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(z)
	goto r
e:
	a7 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a8
	goto t
u:
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 2
	bB = *(*float64)(unsafe.Add(a, uint32(l7)))
	D = base.I32_trunc_sat_f64_u(bB)
	if D != 0 {
		goto C
	}
	K = float64(0)
D:
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = K
	if D == 0 {
		goto x
	}
	goto v
C:
	K = float64(1)
	goto D
y:
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 2
	bC = *(*float64)(unsafe.Add(a, uint32(l4)))
	E = base.I32_trunc_sat_f64_u(bC)
	if E != 0 {
		goto E
	}
	L = float64(0)
F:
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = L
	if E == 0 {
		goto A
	}
	goto z
E:
	L = float64(1)
	goto F
}
func Fn782(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var J, b, K, L, N, O, P, Q, R, S, T, U, V, W, X, g int32
	var l, n, Y, Z, aa int32
	var c, o, ab, ac, ad, ae, h, af, ag, ah, ai, aj, p, q, ak, al int64
	var i, am, r, an, ao, ap, aq, s, ar, as, at, au, t, av, aw, ax int64
	var ay, az, d, u, aA, aB, aC, aD, aE, aF, v, w, aG, aH, aI, aJ int64
	var x, aK int64
	var y, z, A, B, j, C, D, E, F, G, H, k, aL, e, I, f float64
	J = m.G0
	b = J - 2432
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(K-(b+368)) < 131073 {
		goto h
	}
	Fn937(m, b+368)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
h:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(o+-1) {
		goto n
	}
	y = *(*float64)(unsafe.Add(a, uint32(l2)))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) != 1 {
		goto c
	}
o:
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ae
	Fn2649(m, b+336, b+256, 94048, 1164536)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = h
	af = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = af
	if 1 < uint64(h+-1) {
		goto p
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+336))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) != 1 {
		goto d
	}
q:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aj
	Fn2649(m, b+2416, b+224, 94072, 1164608)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	ak = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = al
	Fn1727(m, b+320, b+208, b+192)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = i
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = am
	if 1 < uint64(i+-1) {
		goto r
	}
	j = float64(0)
	C = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(C, j)|base.F64_lt(C, j) == 1 {
		goto i
	}
	d = 195
	e = j
e:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l2))) = e
	u = *(*int64)(unsafe.Add(a, uint32(b)+328))
	I = *(*float64)(unsafe.Add(a, uint32(b)+320))
	if d != 1 {
		goto s
	}
	if u != 1 {
		goto b
	}
	if base.F64_ne(e, I) != 0 {
		goto b
	}
	f = float64(0)
f:
	x = 2
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = f
	aK = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = x
j:
	m.G0 = b + 2432
	return
a:
	return
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto j
n:
	if o == 0 {
		goto c
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ac
	N = Fn2524(m, b+272)
	a = m.M
	if N != 0 {
		goto o
	}
	goto c
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto j
p:
	if h == 0 {
		goto d
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ah
	P = Fn2524(m, b+240)
	a = m.M
	if P != 0 {
		goto q
	}
	goto d
i:
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aq
	Fn780(m, b+2416, b+160)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	if 1 < uint64(s+-1) {
		goto t
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	F = float64(0)
	if base.F64_gt(E, F)|base.F64_lt(E, F) == 1 {
		goto k
	}
l:
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ay
	Fn2649(m, b+304, b+96, 4392, 1164896)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	g = b + 304
u:
	az = *(*int64)(unsafe.Add(a, uint32(g)+8))
	aL = *(*float64)(unsafe.Add(a, uint32(g)))
	d = az
	e = aL
	goto e
r:
	D = float64(0)
	r = 195
	if i == 0 {
		d = r
		e = D
		goto e
	}
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ao
	S = Fn2524(m, b+176)
	a = m.M
	if S == 0 {
		d = r
		e = D
		goto e
	}
	goto i
k:
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = au
	Fn2649(m, b+304, b+128, 93936, 1164824)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(t+-1) {
		goto v
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+304))
	H = float64(0)
	if base.F64_gt(G, H)|base.F64_lt(G, H) != 1 {
		goto g
	}
	k = float64(2608)
m:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 195
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = k
	g = b + 288
	goto u
t:
	if s == 0 {
		goto l
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = as
	U = Fn2524(m, b+144)
	a = m.M
	if U == 0 {
		goto l
	}
	goto k
g:
	k = float64(2616)
	goto m
v:
	if t == 0 {
		goto g
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aw
	W = Fn2524(m, b+112)
	a = m.M
	if W == 0 {
		goto g
	}
	k = float64(2608)
	goto m
b:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aF
	Fn2649(m, b+2416, b+48, 94120, 1164968)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	aG = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aJ
	Fn1716(m, b+2416, b+32, b+16, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	f = float64(1)
	goto f
s:
	l = base.I32_wrap_i64(u)
	n = base.I32_wrap_i64(d)
	if n&-129 != 67 {
		goto w
	}
	if l&-129 == 67 {
		goto x
	}
w:
	if n != l {
		goto b
	}
	if base.I32_trunc_sat_f64_u(e) != base.I32_trunc_sat_f64_u(I) {
		goto b
	}
	f = float64(0)
	goto f
x:
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aD
	Y = Fn2631(m, b+80, b+64)
	a = m.M
	if Y == 0 {
		goto b
	}
	f = float64(0)
	goto f
}
func Fn842(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ac, b, ad, ae, p, q, af, x, ag, y, z, ah, ai, aj, ak, al int32
	var am, an, A, B, C, r, i, ao, ap, aq, h, j, D, ar, E, as int32
	var s, F, G, at, au, H, av, aw, ax, ay, az, t, u, v int32
	var d, I, aA, aB, J, aC, aD, aE, K, aF, aG, aH, aI, k, aJ, aK int64
	var aL, aM, aN, aO, aP, aQ, l, aR, aS, aT, aU, aV, aW, L, N, O int64
	var P, Q, R, S, n, T, f, U, V, W, aX, c, aY, aZ, a0, a1 int64
	var a2, o, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf int64
	var X, bg, g, Y, w, Z, bh, aa, ab, e, bi float64
	ac = m.G0
	b = ac - 2832
	m.G0 = b
	if 33030144 <= uint32(b+784) {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ad-(b+784)) < 131073 {
		goto c
	}
	Fn937(m, b+784)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	q = p + l1
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	x = p + af
	X = *(*float64)(unsafe.Add(a, uint32(x)+2536))
	I = int64(*(*uint8)(unsafe.Add(a, uint32(x)+2544)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = X
	if I == 1 {
		g = X
		goto i
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aB
	Fn1035(m, b+672, b+448)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	bg = *(*float64)(unsafe.Add(a, uint32(b)+672))
	g = bg
i:
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto j
	}
	z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
k:
	if z&2 != 0 {
		goto l
	}
	bh = *(*float64)(unsafe.Add(a, uint32(q)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = bh
	J = int64(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = J
	aC = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aC
	Fn2649(m, b+752, b+272, 90616, 1279088)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+760))
	if ai != 6 {
		goto m
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aE
	Fn1541(m, b+512, b+176)
	a = m.M
	K = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if 1 < uint64(K+-1) {
		goto n
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+512))
	ab = float64(0)
	if base.F64_gt(aa, ab)|base.F64_lt(aa, ab) == 1 {
		goto d
	}
e:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a2
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = o
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	a4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a5
	Fn1599(m, b+720, b+64, b+48, b+32)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
o:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = a7
p:
	az = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if az == 0 {
		goto q
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bb
	t = b + 16
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if u < 6 {
		goto f
	}
	if u&2147483519 == 67 {
		goto f
	}
	bi = *(*float64)(unsafe.Add(a, uint32(t)))
	if base.B2i32(u != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bi) != 0) != 0 {
		v = t
		goto r
	}
f:
	v = b
r:
	bc = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bd
s:
	m.G0 = b + 2832
	return
a:
	return
j:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		y = 0
		goto t
	}
	Y = float64(4.294967296e+09)
	w = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), Y)), g)
	if base.F64_lt(w, float64(0)) != 0 {
		goto u
	}
	Z = w
v:
	y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Z))
t:
	z = y
	goto k
u:
	Z = base.F64_add(w, Y)
	goto v
l:
	A = 72
	B = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[33]))))
	r = B * 12
	i = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[34])))
	ao = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[35])))
	if uint32(ao) <= uint32(i) {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[34]))) = i + C
	ap = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*uint8)(unsafe.Add(a, uint32(ap+int32(uint32(i)>>4)))) = uint8(A)
	h = i
x:
	j = p + h
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = h + 16
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	L = 4646448178051153920
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = L
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = L
	D = b + 432
	e = *(*float64)(unsafe.Add(a, uint32(D)))
	O = *(*int64)(unsafe.Add(a, uint32(D)+8))
	P = O + -1
	if 3 < uint64(P) {
		goto b
	}
	switch base.I32_wrap_i64(P) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto y
	}
	Q = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(Q) {
		goto z
	}
	R = Q
A:
	n = R
g:
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	H = au + h
	*(*int32)(unsafe.Add(a, uint32(H))) = 1
	if n == 0 {
		goto B
	}
	T = n
C:
	*(*int64)(unsafe.Add(a, uint32(H+at)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = f
	U = 4646448178051153920
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = f
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(h)
	W = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = W
	aX = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aX
	Fn831(m, b+736, b+416, b+400, b+384, b+368)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	aY = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aZ
	Fn1018(m, b+576, b+352, b+336, b+320, b+304)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a1
	Fn2536(m, b+288)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aQ
	Fn2649(m, b+688, b+256, 7544, 1477520)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	aR = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aW
	Fn1723(m, b+736, b+240, b+224, b+208, b+192)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto p
d:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	Fn2649(m, b+704, b+144, 7544, 1279160)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aO
	Fn1723(m, b+720, b+128, b+112, b+96, b+80)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto o
n:
	if K == 0 {
		goto e
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aG
	aj = Fn2524(m, b+160)
	a = m.M
	if aj == 0 {
		goto e
	}
	goto d
w:
	aq = Fn2540(m, C, A)
	a = m.M
	h = aq
	goto x
b:
	n = O<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto g
y:
	if base.F64_ge(e, float64(0)) == 0 {
		goto D
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
D:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto h
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto h
	}
	G = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
E:
	n = base.I64_extend_i32_u(G) | -2212217395085312
	goto g
z:
	R = 9221120237041090560
	goto A
h:
	ar = 0
	E = Fn2518(m, ar, 4)
	a = m.M
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	s = E + as
	S = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(s))) = base.F64_lt(e, float64(0))
	if uint64(S) < 4294967296 {
		goto F
	}
	F = 2
G:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = F
	G = E
	goto E
F:
	F = 1
	goto G
B:
	T = -2243003720663040
	goto C
q:
	be = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bf
	goto s
}
func Fn843(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ac, b, ad, ae, p, q, af, x, ag, y, z, ah, ai, aj, ak, al int32
	var am, an, A, B, C, r, i, ao, ap, aq, h, j, D, ar, E, as int32
	var s, F, G, at, au, H, av, aw, ax, ay, az, t, u, v int32
	var d, I, aA, aB, J, aC, aD, aE, K, aF, aG, aH, aI, k, aJ, aK int64
	var aL, aM, aN, aO, aP, aQ, l, aR, aS, aT, aU, aV, aW, L, N, O int64
	var P, Q, R, S, n, T, f, U, V, W, aX, c, aY, aZ, a0, a1 int64
	var a2, o, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf int64
	var X, bg, g, Y, w, Z, bh, aa, ab, e, bi float64
	ac = m.G0
	b = ac - 2832
	m.G0 = b
	if 33030144 <= uint32(b+784) {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ad-(b+784)) < 131073 {
		goto c
	}
	Fn937(m, b+784)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	q = p + l1
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	x = p + af
	X = *(*float64)(unsafe.Add(a, uint32(x)+2536))
	I = int64(*(*uint8)(unsafe.Add(a, uint32(x)+2544)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = X
	if I == 1 {
		g = X
		goto i
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aB
	Fn1035(m, b+672, b+448)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	bg = *(*float64)(unsafe.Add(a, uint32(b)+672))
	g = bg
i:
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto j
	}
	z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
k:
	if z&2 != 0 {
		goto l
	}
	bh = *(*float64)(unsafe.Add(a, uint32(q)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = bh
	J = int64(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = J
	aC = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aC
	Fn2649(m, b+752, b+272, 90616, 1271456)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+760))
	if ai != 6 {
		goto m
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aE
	Fn1541(m, b+512, b+176)
	a = m.M
	K = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if 1 < uint64(K+-1) {
		goto n
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+512))
	ab = float64(0)
	if base.F64_gt(aa, ab)|base.F64_lt(aa, ab) == 1 {
		goto d
	}
e:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a2
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = o
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	a4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a5
	Fn1599(m, b+720, b+64, b+48, b+32)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
o:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = a7
p:
	az = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if az == 0 {
		goto q
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bb
	t = b + 16
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if u < 6 {
		goto f
	}
	if u&2147483519 == 67 {
		goto f
	}
	bi = *(*float64)(unsafe.Add(a, uint32(t)))
	if base.B2i32(u != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bi) != 0) != 0 {
		v = t
		goto r
	}
f:
	v = b
r:
	bc = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bd
s:
	m.G0 = b + 2832
	return
a:
	return
j:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		y = 0
		goto t
	}
	Y = float64(4.294967296e+09)
	w = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), Y)), g)
	if base.F64_lt(w, float64(0)) != 0 {
		goto u
	}
	Z = w
v:
	y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Z))
t:
	z = y
	goto k
u:
	Z = base.F64_add(w, Y)
	goto v
l:
	A = 72
	B = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[33]))))
	r = B * 12
	i = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[34])))
	ao = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[35])))
	if uint32(ao) <= uint32(i) {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[34]))) = i + C
	ap = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*uint8)(unsafe.Add(a, uint32(ap+int32(uint32(i)>>4)))) = uint8(A)
	h = i
x:
	j = p + h
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = h + 16
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	L = 4646448178051153920
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = L
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = L
	D = b + 432
	e = *(*float64)(unsafe.Add(a, uint32(D)))
	O = *(*int64)(unsafe.Add(a, uint32(D)+8))
	P = O + -1
	if 3 < uint64(P) {
		goto b
	}
	switch base.I32_wrap_i64(P) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto y
	}
	Q = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(Q) {
		goto z
	}
	R = Q
A:
	n = R
g:
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	H = au + h
	*(*int32)(unsafe.Add(a, uint32(H))) = 1
	if n == 0 {
		goto B
	}
	T = n
C:
	*(*int64)(unsafe.Add(a, uint32(H+at)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = f
	U = 4646448178051153920
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = f
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(h)
	W = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = W
	aX = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aX
	Fn831(m, b+736, b+416, b+400, b+384, b+368)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	aY = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aZ
	Fn1018(m, b+576, b+352, b+336, b+320, b+304)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a1
	Fn2536(m, b+288)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aQ
	Fn2649(m, b+688, b+256, 7544, 1477088)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	aR = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aW
	Fn1723(m, b+736, b+240, b+224, b+208, b+192)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto p
d:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	Fn2649(m, b+704, b+144, 7544, 1271528)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aO
	Fn1723(m, b+720, b+128, b+112, b+96, b+80)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto o
n:
	if K == 0 {
		goto e
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aG
	aj = Fn2524(m, b+160)
	a = m.M
	if aj == 0 {
		goto e
	}
	goto d
w:
	aq = Fn2540(m, C, A)
	a = m.M
	h = aq
	goto x
b:
	n = O<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto g
y:
	if base.F64_ge(e, float64(0)) == 0 {
		goto D
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
D:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto h
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto h
	}
	G = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
E:
	n = base.I64_extend_i32_u(G) | -2212217395085312
	goto g
z:
	R = 9221120237041090560
	goto A
h:
	ar = 0
	E = Fn2518(m, ar, 4)
	a = m.M
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	s = E + as
	S = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(s))) = base.F64_lt(e, float64(0))
	if uint64(S) < 4294967296 {
		goto F
	}
	F = 2
G:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = F
	G = E
	goto E
F:
	F = 1
	goto G
B:
	T = -2243003720663040
	goto C
q:
	be = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bf
	goto s
}
func Fn858(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var U, b, V, W, t, d, u, v, r, k, X, Y, Z, aa, i, ab int32
	var w, l, x, j, y, n, ac, o, s, ad, z, A, B, ae, af, p int32
	var ag, ah, ai, aj, C, ak, al, D, e, am, an, ao, E, ap, aq, ar int32
	var as, at int32
	var h, au, av, aw, ax, F, G, ay, c, H, I, az, aA, aB, aC, aD int64
	var aE, aF, aG, aH, f, aI, aJ, aK, aL, J, K, aM, L, aN, aO, aP int64
	var aQ, q, aR, aS, aT, aU, aV, N, aW, aX, aY, aZ, O int64
	var P, a0, a1, a2, Q, g, a3, R, S, T float64
	U = m.G0
	b = U - 2608
	m.G0 = b
	if 33030144 <= uint32(b+560) {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(V-(b+560)) < 131073 {
		goto f
	}
	Fn937(m, b+560)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
f:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = h
	t = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	u = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[33]))))
	r = u * 12
	k = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[34])))
	X = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[35])))
	if uint32(X) <= uint32(k) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[34]))) = k + v
	Y = *(*int32)(unsafe.Add(a, _consts[36]))
	Z = 72
	*(*uint8)(unsafe.Add(a, uint32(Y+int32(uint32(k)>>4)))) = uint8(Z)
	i = k
j:
	ab = 0
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	l = w + i
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 4
	x = i + 16
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(l))) = t
	base.MemoryFill(m, w+x, int32(0), int32(32))
	j = d + i
	y = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 72
	P = base.F64_convert_i32_u(i)
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = P
	a0 = *(*float64)(unsafe.Add(a, uint32(l3)))
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if au == 7 {
		goto k
	}
	n = y
l:
	if n == 0 {
		o = t
		goto m
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(d+n)+6)))
	o = ac
m:
	if o == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(d+o<<2&28)+uint32(_consts[74])))
	if int32(uint32(s)>>16) != o {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d+n)+12))
	z = d + ad
	A = s & 65535
	B = A << 3
	av = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = av
	a1 = *(*float64)(unsafe.Add(a, uint32(z+B+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = a1
n:
	F = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = F
	Fn2649(m, b+512, b+272, 87640, 1289384)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(l1)
	p = d + l1
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[75]))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ay
	a2 = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[76])))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = a2
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[6]))
	ai = Fn2518(m, ag, 6)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	C = ai + aj
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(C))) = ah + 133
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	H = 2
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = H
	I = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	az = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	aD = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	Fn833(m, b+352, b+256, l1, b+240, b+224, b+208, b+192, b+176, b+160, b+144, b+128)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	Q = base.F64_add(base.F64_convert_i32_u(al), float64(-1))
	if base.F64_ge(Q, float64(0)) == 0 {
		goto b
	}
	g = Q
o:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 1
	aH = int64(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[77]))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aH
	a3 = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[78])))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = a3
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = g
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto p
	}
	e = base.I32_trunc_sat_f64_u(g)
q:
	if 2147483646 < uint32(e) {
		goto h
	}
	if base.F64_ne(g, base.F64_convert_i32_u(e)) != 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(am) <= uint32(e) {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(an) <= uint32(e) {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(j)+4))
	f = *(*int64)(unsafe.Add(a, uint32(d+ao+e<<3)))
	if f == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(f) {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
d:
	K = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = K
	aM = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aM
	if base.I32_wrap_i64(K) != 0 {
		goto s
	}
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = P
	L = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = L
	aN = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aN
	Fn1617(m, b+464, b+80, e)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
s:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aP
t:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aQ
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = q
	aR = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	aS = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aV
	Fn1723(m, b+320, b+64, b+48, b+32, b+16)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(N+-1) {
		goto u
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+320))
	S = float64(0)
	if base.F64_gt(R, S)|base.F64_lt(R, S) != 1 {
		goto e
	}
b:
	at = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if at == 0 {
		goto v
	}
	aY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aZ
w:
	m.G0 = b + 2608
	return
a:
	return
i:
	aa = Fn2540(m, v, 72)
	a = m.M
	i = aa
	goto j
k:
	n = base.I32_trunc_sat_f64_u(a0)
	goto l
g:
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ax
	Fn1559(m, b+480, b+288, 98344, 1289312)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto n
p:
	if base.F64_gt(g, float64(0)) != 0 {
		goto x
	}
	D = 0
y:
	e = D
	goto q
x:
	D = -1
	goto y
c:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = J
	goto d
h:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aL
	Fn1155(m, b+480, b+112, b+96)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto t
r:
	if f&4398046511104 != 0 {
		E = b + 352
		*(*int64)(unsafe.Add(a, uint32(E)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(E))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto d
e:
	T = base.F64_add(g, float64(-1))
	if base.F64_ge(T, float64(0)) != 0 {
		g = T
		goto o
	}
	goto b
u:
	if N == 0 {
		goto e
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = aX
	as = Fn2524(m, b)
	a = m.M
	if as != 0 {
		goto b
	}
	goto e
v:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	goto w
}
func Fn877(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, b, F, G, H, I, j, f, J, K, c, k, i, L, N, O int32
	var l, h, P, d, Q, R, S, n, T, U, V, o, W, X, Y, p int32
	var Z, aa, ab, q, ac, ad, ae, af, ag int32
	var g, r, ah, ai, aj, ak, al, am, an, ao, ap, aq, s, e, t, u int64
	var ar, as, at, v, au, av, w, x, aw, ax, y, z, ay, az, A, B int64
	var aA, aB, C, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO int64
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, D int64
	var aY, aZ, a0, a1 float64
	E = m.G0
	b = E - 2528
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(F-(b+480)) < 131073 {
		goto f
	}
	Fn937(m, b+480)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
f:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = g
	r = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if r != 7 {
		goto g
	}
	aY = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(aY) != 0 {
		goto g
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ai
	Fn2649(m, b+448, b+48, 93152, 1154096)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ao
	Fn1716(m, b+416, b+32, b+16, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
h:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	m.G0 = b + 2528
	return
b:
	return
g:
	j = base.I32_wrap_i64(r)
	switch j {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto n
	case 5:
		goto o
	case 6:
		goto p
	case 33:
		goto q
	case 67:
		goto i
	default:
	}
	if j == 195 {
		goto i
	}
n:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = 4665148671816368128
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if h|128 != 195 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+464))
	d = P + base.I32_trunc_sat_f64_u(a1)
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	switch Q + -6 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	default:
	}
a:
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aP
	Fn2649(m, b+448, b+128, 86000, 1154240)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aX
	Fn1723(m, b+416, b+112, b+96, b+80, b+64)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	goto h
i:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = 4642648265865560064
	goto c
q:
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aq
	f = b + 464
	J = 0
	K = m.G0
	c = K - 48
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	aZ = *(*float64)(unsafe.Add(a, uint32(b+336)))
	i = k + base.I32_trunc_sat_f64_u(aZ)
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if L == J {
		goto v
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if N != 0 {
		goto w
	}
v:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = s
d:
	u = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = u
	ar = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ar
	l = base.I32_wrap_i64(u)
	if l == 33 {
		goto x
	}
	if l != 6 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(f))) = 4665131079630323712
j:
	m.G0 = c + 48
	goto c
o:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = 4679489052221636608
	goto c
p:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = 4665131079630323712
	goto c
k:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = 4657900691166068736
	goto c
m:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = 4679487952710008832
	goto c
l:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = 4658340495817179136
	goto c
w:
	O = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e = *(*int64)(unsafe.Add(a, uint32(k+O)))
	if e == 0 {
		t = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = t
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = t
		goto d
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
		goto d
	}
	if e&4398046511104 != 0 {
		Fn2519(m, c+32, e)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto d
y:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(f))) = 4665148671816368128
	goto j
x:
	as = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = as
	at = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = at
	Fn1317(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	a0 = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(a0))
	goto j
e:
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aF
	Fn2649(m, b+432, b+192, 93152, 1154168)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aL
	Fn1716(m, b+416, b+176, b+160, b+144)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	goto h
s:
	if h != 195 {
		goto z
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	q = aa
A:
	if q != 98 {
		goto a
	}
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = B
	aA = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aB
	C = 4679487952710008832
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = B
	ac = Fn2631(m, b+320, b+304)
	a = m.M
	if ac == 0 {
		goto a
	}
	goto e
r:
	if h != 195 {
		goto B
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	p = X
C:
	if p != 115 {
		goto a
	}
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = z
	ay = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = az
	A = 4679489052221636608
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = z
	Z = Fn2631(m, b+288, b+272)
	a = m.M
	if Z != 0 {
		goto e
	}
	goto a
t:
	if h != 195 {
		goto D
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	o = U
E:
	if o != 102 {
		goto a
	}
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = x
	aw = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ax
	y = 4665131079630323712
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = x
	W = Fn2631(m, b+256, b+240)
	a = m.M
	if W == 0 {
		goto a
	}
	goto e
u:
	if h != 195 {
		goto F
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	n = R
G:
	if n != 117 {
		goto a
	}
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = v
	au = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = av
	w = 4657900691166068736
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = v
	T = Fn2631(m, b+224, b+208)
	a = m.M
	if T == 0 {
		goto a
	}
	goto e
F:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	n = S
	goto G
D:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	o = V
	goto E
B:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	p = Y
	goto C
z:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	q = ab
	goto A
}
func Fn878(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var E, b, F, G, H, I, j, f, J, K, c, k, i, L, N, O int32
	var l, h, P, d, Q, R, S, n, T, U, V, o, W, X, Y, p int32
	var Z, aa, ab, q, ac, ad, ae, af, ag int32
	var g, r, ah, ai, aj, ak, al, am, an, ao, ap, aq, s, e, t, u int64
	var ar, as, at, v, au, av, w, x, aw, ax, y, z, ay, az, A, B int64
	var aA, aB, C, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO int64
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, D int64
	var a0, a1, a2, a3 float64
	E = m.G0
	b = E - 2544
	m.G0 = b
	if 33030144 <= uint32(b+496) {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(F-(b+496)) < 131073 {
		goto f
	}
	Fn937(m, b+496)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
f:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = g
	r = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	if r != 7 {
		goto g
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(a0) != 0 {
		goto g
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ai
	Fn2649(m, b+464, b+48, 93152, 1183184)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ao
	Fn1716(m, b+432, b+32, b+16, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
h:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	m.G0 = b + 2544
	return
b:
	return
g:
	j = base.I32_wrap_i64(r)
	switch j {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto n
	case 5:
		goto o
	case 6:
		goto p
	case 33:
		goto q
	case 67:
		goto i
	default:
	}
	if j == 195 {
		goto i
	}
n:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = 4665148671816368128
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if h|128 != 195 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	d = P + base.I32_trunc_sat_f64_u(a3)
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	switch Q + -6 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	default:
	}
a:
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aP
	Fn2649(m, b+464, b+144, 96480, 1183328)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aZ
	Fn2476(m, b+432, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	goto h
i:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = 4642648265865560064
	goto c
q:
	ap = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aq
	f = b + 480
	J = 0
	K = m.G0
	c = K - 48
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	a1 = *(*float64)(unsafe.Add(a, uint32(b+352)))
	i = k + base.I32_trunc_sat_f64_u(a1)
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if L == J {
		goto v
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if N != 0 {
		goto w
	}
v:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = s
d:
	u = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = u
	ar = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ar
	l = base.I32_wrap_i64(u)
	if l == 33 {
		goto x
	}
	if l != 6 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(f))) = 4665131079630323712
j:
	m.G0 = c + 48
	goto c
o:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = 4679489052221636608
	goto c
p:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = 4665131079630323712
	goto c
k:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = 4657900691166068736
	goto c
m:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = 4679487952710008832
	goto c
l:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = 4658340495817179136
	goto c
w:
	O = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e = *(*int64)(unsafe.Add(a, uint32(k+O)))
	if e == 0 {
		t = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = t
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = t
		goto d
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
		goto d
	}
	if e&4398046511104 != 0 {
		Fn2519(m, c+32, e)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto d
y:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(f))) = 4665148671816368128
	goto j
x:
	as = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = as
	at = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = at
	Fn1317(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	a2 = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(a2))
	goto j
e:
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aF
	Fn2649(m, b+448, b+208, 93152, 1183256)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aL
	Fn1716(m, b+432, b+192, b+176, b+160)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	goto h
s:
	if h != 195 {
		goto z
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	q = aa
A:
	if q != 98 {
		goto a
	}
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = B
	aA = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aB
	C = 4679487952710008832
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = B
	ac = Fn2631(m, b+336, b+320)
	a = m.M
	if ac == 0 {
		goto a
	}
	goto e
r:
	if h != 195 {
		goto B
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	p = X
C:
	if p != 115 {
		goto a
	}
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = z
	ay = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = az
	A = 4679489052221636608
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = z
	Z = Fn2631(m, b+304, b+288)
	a = m.M
	if Z != 0 {
		goto e
	}
	goto a
t:
	if h != 195 {
		goto D
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	o = U
E:
	if o != 102 {
		goto a
	}
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = x
	aw = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ax
	y = 4665131079630323712
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = x
	W = Fn2631(m, b+272, b+256)
	a = m.M
	if W == 0 {
		goto a
	}
	goto e
u:
	if h != 195 {
		goto F
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	n = R
G:
	if n != 117 {
		goto a
	}
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = v
	au = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = av
	w = 4657900691166068736
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = v
	T = Fn2631(m, b+240, b+224)
	a = m.M
	if T == 0 {
		goto a
	}
	goto e
F:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	n = S
	goto G
D:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	o = V
	goto E
B:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	p = Y
	goto C
z:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	q = ab
	goto A
}
func Fn1017(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, f, ac, o, ad, ae, C, D, s, g, p, af, t, q, ag, ah int64
	var E, h, ai, d, F, G, aj, H, I, ak, al, J, u, am, an, ao int64
	var ap, v, w, e, aq, i, K, L, ar, N int64
	var as, b, j, O, c, at, au, av, P, aw, ax, ay, az, Q, aA, aB int32
	var aC, aD, aE, R, S, T, aF, U, aG, aH, aI, aJ, aK, V, aL, aM int32
	var W, aN, aO int32
	var aP, aQ, x, y, X, z, r, aR, Y, A, aS, k, Z, aa, B, aT float64
	var ab, l float64
	_ = aA
	n = 0
	as = m.G0
	b = as - 304
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = n
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	aP = *(*float64)(unsafe.Add(a, uint32(l1)))
	O = base.I32_trunc_sat_f64_u(aP)
	c = j + O
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(at) < 3 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(au) < 3 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = *(*int64)(unsafe.Add(a, uint32(j+av)+16))
	if f == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(f) {
		goto i
	}
	y = base.F64_reinterpret_i64(f)
j:
	X = float64(0)
	if base.F64_gt(y, X)|base.F64_lt(y, X) != 1 {
		goto b
	}
a:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	m.G0 = b + 304
	return
f:
	Fn2538(m, 42, 4616)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn2538(m, 42, 4504)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	C = 2
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = C
	D = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	Fn2615(m, O, 2, b+160)
	a = m.M
	z = float64(0)
	s = 0
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if ax == 0 {
		p = s
		r = z
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ay == 0 {
		p = s
		r = z
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = *(*int64)(unsafe.Add(a, uint32(j+az)))
	if g == 0 {
		p = s
		r = z
		goto g
	}
	if 18444492273895866367 < uint64(g) {
		goto l
	}
	p = 1
	r = base.F64_reinterpret_i64(g)
g:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = r
m:
	A = float64(0)
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 4 <= uint32(aC) {
		goto n
	}
	d = 0
	k = A
d:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	G = 1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = F
	aj = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aj
	S = Fn2644(m, b+112, b+96)
	a = m.M
	if S != 2 {
		U = S
		goto o
	}
	if base.I32_wrap_i64(d) == 2 {
		goto h
	}
	if d&4294967167 != 67 {
		goto h
	}
	T = base.I32_trunc_sat_f64_u(k)
	if T == 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(j+T)))
	U = base.B2i32(aF == 0)
o:
	if U != 0 {
		goto a
	}
h:
	H = 4661656622886551552
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = H
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = I
	ak = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = I
	Fn1173(m, b+288, b+80, b+64, 1607383141)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto c
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = J
	Z = *(*float64)(unsafe.Add(a, uint32(b)+288))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = Z
	u = J & 4294967295
	if base.B2i32(u != 7)&base.B2i32(u != 0) != 0 {
		goto p
	}
	if base.I32_trunc_sat_f64_u(Z) == 0 {
		goto a
	}
p:
	if u != 6 {
		goto k
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ap
	Fn1727(m, b+288, b+48, b+32)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto c
	}
	v = int64(*(*uint32)(unsafe.Add(a, uint32(b)+296)))
	aa = *(*float64)(unsafe.Add(a, uint32(b)+288))
	B = float64(0)
	w = 0
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(aI) < 4 {
		i = w
		l = B
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(aJ) < 4 {
		i = w
		l = B
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = *(*int64)(unsafe.Add(a, uint32(j+aK)+24))
	if e == 0 {
		i = w
		l = B
		goto e
	}
	if 18444492273895866367 < uint64(e) {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	i = 1
	l = base.F64_reinterpret_i64(e)
e:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	K = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = K
	ar = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	aL = Fn2644(m, b+16, b)
	a = m.M
	switch aL {
	case 0, 2:
		goto r
	default:
	}
	if v != 32 {
		goto a
	}
	aM = 1
	*(*uint8)(unsafe.Add(a, uint32(j+base.I32_trunc_sat_f64_u(aa))+34)) = uint8(aM)
	goto a
s:
	if o == 0 {
		goto b
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ae
	aw = Fn2524(m, b+176)
	a = m.M
	if aw != 0 {
		goto a
	}
	goto b
i:
	if f&4398046511104 == 0 {
		goto t
	}
	P = b + 288
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(P))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	ac = *(*int64)(unsafe.Add(a, uint32(b)+296))
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+288))
	x = aQ
	o = ac
u:
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = o
	if 1 < uint64(o+-1) {
		goto s
	}
	y = x
	goto j
t:
	x = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	o = int64(uint64(f)>>43) & 255
	goto u
l:
	if g&4398046511104 == 0 {
		goto v
	}
	Q = b + 288
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(Q))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
	af = *(*int64)(unsafe.Add(a, uint32(b)+296))
	aR = *(*float64)(unsafe.Add(a, uint32(b)+288))
	t = af
	Y = aR
w:
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	if t&4294967294 != 38 {
		goto m
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = q
	ag = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	aA = Fn2479(m, b+144, b+128, 2)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto c
	}
	goto a
v:
	t = int64(uint64(g)>>43) & 255
	Y = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto w
c:
	return
n:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if !(4 <= uint32(aD)) {
		d = 0
		k = A
		goto d
	}
	E = 0
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int64)(unsafe.Add(a, uint32(j+aE)+24))
	if h == E {
		d = E
		k = A
		goto d
	}
	if !(18444492273895866367 < uint64(h)) {
		d = 1
		k = base.F64_reinterpret_i64(h)
		goto d
	}
	if h&4398046511104 != 0 {
		R = b + 288
		*(*int64)(unsafe.Add(a, uint32(R)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(R))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		ai = *(*int64)(unsafe.Add(a, uint32(b)+296))
		aS = *(*float64)(unsafe.Add(a, uint32(b)+288))
		d = ai
		k = aS
		goto d
	}
	d = int64(uint64(h)>>43) & 255
	k = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto d
q:
	if e&4398046511104 != 0 {
		V = b + 288
		*(*int64)(unsafe.Add(a, uint32(V)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(V))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		aq = *(*int64)(unsafe.Add(a, uint32(b)+296))
		aT = *(*float64)(unsafe.Add(a, uint32(b)+288))
		i = aq
		l = aT
		goto e
	}
	ab = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ab
	i = int64(uint64(e)>>43) & 255
	l = ab
	goto e
r:
	W = base.I32_wrap_i64(v)
	if W&-129 == 67 {
		goto f
	}
	if W < 6 {
		goto f
	}
	if base.B2i32(v == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aa) == 0) != 0 {
		goto f
	}
	goto a
	goto a
}
func Fn1050(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aw, b, C, ax, v, k, D, ay, d, h, E, F, G, w, l, az int32
	var aA, aB, aC, e, aD, H, n, I, J, aE, K, aF, aG, aH, L, x int32
	var N, aI, aJ, y, O, aK, aL, P, Q, R, S, aM, T, U, i, aN int32
	var aO, aP, aQ, aR, aS, V, W, o, aT, j, X, Y, Z, aU, aa, aV int32
	var aW, ab, ac, aX, aY, ad, ae, af, ag, ah, ai, aj, aZ, a0 int32
	var z, ak, A, al, am, a1, a2, a3, f, p, an, a4, ao, ap, q, g float64
	var a5, a6, r, aq, ar, s, a7, c float64
	var B, as, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, at, t int64
	var bk, bl, bm, au, u, bn, bo, bp, av, bq, br, bs, bt, bu, bv, bw int64
	var bx, by, bz, bA, bB, bC int64
	aw = m.G0
	b = aw - 352
	m.G0 = b
	z = *(*float64)(unsafe.Add(a, uint32(l1)))
	B = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if B != 9 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(C+base.I32_trunc_sat_f64_u(z))+4)))
	d = C
	A = base.F64_convert_i32_u(ax & 1)
j:
	al = float64(0)
	if base.F64_gt(A, al)|base.F64_lt(A, al) != 1 {
		L = d
		goto f
	}
	h = d + base.I32_trunc_sat_f64_u(z)
	E = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = E
	F = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[33]))))
	w = F * 12
	l = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[34])))
	az = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[35])))
	if uint32(az) <= uint32(l) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[34]))) = l + G
	aA = *(*int32)(unsafe.Add(a, _consts[36]))
	aB = 72
	*(*uint8)(unsafe.Add(a, uint32(aA+int32(uint32(l)>>4)))) = uint8(aB)
	e = l
l:
	aD = 0
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	n = H + e
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 4
	I = e + 16
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(n))) = E
	base.MemoryFill(m, H+I, int32(0), int32(32))
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	am = *(*float64)(unsafe.Add(a, uint32(l2)))
	J = base.I32_trunc_sat_f64_u(am)
	aE = *(*int32)(unsafe.Add(a, uint32(d+J)))
c:
	a3 = *(*float64)(unsafe.Add(a, uint32(l1)))
	y = d + base.I32_trunc_sat_f64_u(a3)
	O = int32(*(*uint16)(unsafe.Add(a, uint32(y)+4)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(y)+20)))
	if aK == 0 {
		goto m
	}
	bc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bf
	Fn1227(m, b+336, b+272, b+256, 2, O)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
n:
	f = *(*float64)(unsafe.Add(a, uint32(b)+336))
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto g
	}
	i = base.I32_trunc_sat_f64_s(f)
o:
	if i == -1 {
		goto p
	}
	aN = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(J)
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 0
	p = base.F64_convert_i32_s(i)
	an = base.F64_convert_i32_s(aN)
	if as&4294967295 != 195 {
		goto q
	}
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = an
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = p
	at = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = at
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = t
	bk = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	bl = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bm
	Fn1596(m, b+288, b+160, b+144, b+128)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
r:
	av = *(*int64)(unsafe.Add(a, uint32(b)+296))
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+288))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = av
	bq = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bq
	Fn2623(m, b+336, e, b+112)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, _consts[79]))
	if i != aQ {
		goto c
	}
	if i < aE {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
p:
	aR = *(*int32)(unsafe.Add(a, uint32(d+e)))
	if aR != 0 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
d:
	m.G0 = b + 352
	return
b:
	Fn2538(m, 42, 37480)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	af = 0
	if N&33 == af {
		aj = af
		goto v
	}
	ag = *(*int32)(unsafe.Add(a, uint32(x)+8))
	ah = 0
	if ah < ag {
		goto w
	}
	ai = ah
x:
	aj = ai
v:
	bz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bC
	Fn1048(m, l0, b+16, b, 0, aj)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto d
f:
	a2 = *(*float64)(unsafe.Add(a, uint32(l1)))
	x = L + base.I32_trunc_sat_f64_u(a2)
	N = int32(*(*uint16)(unsafe.Add(a, uint32(x)+4)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(x)+20)))
	if aI == 0 {
		goto u
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bb
	Fn1227(m, l0, b+48, b+32, 0, N)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto d
y:
	if k&-129 == 67 {
		goto b
	}
	if k < 6 {
		goto b
	}
	K = 0
	if base.B2i32(B != 7)|base.B2i32(v != K) == K {
		goto b
	}
	Fn1446(m, b+336, 9)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if k != aG {
		goto b
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+336))
	if v != base.I32_trunc_sat_f64_u(a1) {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, _consts[0]))
	L = aH
	goto f
i:
	v = base.I32_trunc_sat_f64_u(z)
	k = base.I32_wrap_i64(B)
	if k != 9 {
		goto y
	}
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(D+v)+4)))
	if ay&1 != 0 {
		goto z
	}
	ak = float64(0)
A:
	d = D
	A = ak
	goto j
z:
	ak = float64(1)
	goto A
k:
	aC = Fn2540(m, G, 72)
	a = m.M
	e = aC
	goto l
a:
	return
t:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(e)
	goto d
m:
	if O&33 != 0 {
		goto B
	}
	S = 0
C:
	bg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bj
	Fn1048(m, b+336, b+240, b+224, 2, S)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto n
B:
	P = *(*int32)(unsafe.Add(a, uint32(y)+8))
	Q = 0
	if Q < P {
		goto D
	}
	R = Q
E:
	S = R
	goto C
D:
	R = P
	goto E
g:
	if base.F64_lt(f, float64(0)) != 0 {
		goto F
	}
	T = 2147483647
G:
	if base.F64_ne(f, f) != 0 {
		goto H
	}
	U = T
I:
	i = U
	goto o
F:
	T = -2147483648
	goto G
H:
	U = 0
	goto I
s:
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = as
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 2
	V = aS & 144
	if V != 0 {
		goto J
	}
	ao = float64(0)
K:
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = ao
	if V != 0 {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 1
	ap = base.F64_add(p, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ap
	c = ap
M:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto N
	}
	if base.F64_lt(c, float64(2.147483648e+09)) != 0 {
		goto O
	}
N:
	if base.F64_lt(c, float64(0)) != 0 {
		goto P
	}
	ad = 2147483647
Q:
	if base.F64_ne(c, c) != 0 {
		goto R
	}
	ae = ad
S:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ae
	goto c
q:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = an
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = p
	au = 67
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = au
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = u
	bn = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = u
	bo = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bp
	Fn1145(m, b+288, b+208, b+192, b+176)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto r
J:
	ao = float64(1)
	goto K
L:
	br = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bw
	W = b + 288
	o = b + 96
	aT = m.G0
	j = aT - 16
	m.G0 = j
	q = *(*float64)(unsafe.Add(a, uint32(b+80)))
	g = base.F64_add(q, float64(1))
	a5 = *(*float64)(unsafe.Add(a, uint32(b+64)))
	if base.F64_eq(a5, float64(0)) != 0 {
		s = g
		goto e
	}
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	a6 = *(*float64)(unsafe.Add(a, uint32(o)))
	Y = base.I32_trunc_sat_f64_u(a6)
	Z = *(*int32)(unsafe.Add(a, uint32(X+Y)))
	if Z != -1 {
		aa = Z
		goto T
	}
	bx = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(j))) = by
	aU = Fn1101(m, j)
	a = m.M
	aa = aU
T:
	if base.F64_ge(g, base.F64_convert_i32_s(aa)) != 0 {
		s = g
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if aV != 67 {
		s = g
		goto e
	}
	r = base.F64_add(base.F64_add(q, q), base.F64_convert_i32_u(Y))
	if base.F64_gt(r, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(r, float64(2.147483648e+09)) == 0 {
		goto h
	}
	ab = base.I32_trunc_sat_f64_s(r)
U:
	ac = X + ab
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(ac)+6)))
	if uint32((aX+8192)&65535) < 64512 {
		goto V
	}
	aq = base.F64_add(q, float64(2))
W:
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(ac)+4)))
	if aY&64512 != 55296 {
		goto X
	}
	ar = aq
Y:
	s = ar
e:
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(W))) = s
	m.G0 = j + 16
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+288))
	c = a7
	goto M
h:
	aW = Fn2527(m, r)
	a = m.M
	ab = aW
	goto U
V:
	aq = g
	goto W
X:
	ar = g
	goto Y
O:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = base.I32_trunc_sat_f64_s(c)
	goto c
P:
	ad = -2147483648
	goto Q
R:
	ae = 0
	goto S
w:
	ai = ag
	goto x
}
func Fn1087(m *base.Module, l0 int32) {
	m.Wasi_snapshot_preview1.Proc_exit(m, l0)
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1177(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, c, J, i, p, d, q, K, L, r, s, N, O, k, t, P int64
	var Q, R, S, T, U, V, W, X, Y, Z, l, aa, ab, ac, ad, ae int64
	var af, u, v, ag, ah, w, ai, aj, x, ak, al, am, an, y, ao int64
	var ap, b, j, f, aq, ar, as, z, at, au, av, A, aw, ax, ay, az int32
	var aA, aB, aC, aD, aE, aF, aG, g, B, aH, aI, aJ, C, aK, aL int32
	var aM, aN, n, D, o, E, aO, aP, F, G, H, aQ, h, I float64
	e = 0
	ap = m.G0
	b = ap - 400
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	aM = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = j + base.I32_trunc_sat_f64_u(aM)
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(aq) < 2 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(ar) < 2 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = *(*int64)(unsafe.Add(a, uint32(j+as)+8))
	if c == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(c) {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
n:
	au = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if au != 0 {
		goto o
	}
p:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = p
c:
	K = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = L
	r = 4675426906512818176
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	N = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = s
	Fn1305(m, b+384, b+240, b+224)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+384))
	k = *(*int64)(unsafe.Add(a, uint32(b)+392))
	t = k & 4294967295
	if t != 0 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(D) != 0 {
		goto g
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	Fn1169(m, l0, b+16, b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
h:
	m.G0 = b + 400
	return
d:
	Fn2538(m, 42, 46624)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = af
	Fn1175(m, b+288, b+128, b+112)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if aD != 0 {
		goto q
	}
	aO = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if base.I32_trunc_sat_f64_u(aO) == 0 {
		goto e
	}
q:
	u = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = u
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = v
	ag = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	Fn1173(m, b+384, b+96, b+80, 378559351)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if aF != 2 {
		goto j
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+384))
	if base.I32_trunc_sat_f64_u(aP) != 0 {
		goto j
	}
	Fn2538(m, 42, 46552)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn2538(m, 42, 46480)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn2538(m, 42, 7248)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	av = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = *(*int64)(unsafe.Add(a, uint32(j+av)))
	if d != 0 {
		goto s
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = q
	goto c
m:
	if c&4398046511104 == 0 {
		goto t
	}
	z = b + 384
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
	J = *(*int64)(unsafe.Add(a, uint32(b)+392))
	aN = *(*float64)(unsafe.Add(a, uint32(b)+384))
	i = J
	n = aN
u:
	if i == 0 {
		goto b
	}
	if i != 7 {
		goto v
	}
	if base.I32_trunc_sat_f64_u(n) == 0 {
		goto b
	}
v:
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = n
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if at == 0 {
		goto p
	}
	goto n
t:
	i = int64(uint64(c)>>43) & 255
	n = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto u
s:
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
		goto c
	}
	if d&4398046511104 != 0 {
		A = b + 384
		*(*int64)(unsafe.Add(a, uint32(A)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto c
a:
	return
g:
	if t != 6 {
		goto r
	}
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	T = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Z
	Fn1723(m, b+384, b+208, b+192, b+176, b+160)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+384))
	l = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = o
	if 1 < uint64(l+-1) {
		goto w
	}
	E = float64(0)
	if base.F64_gt(o, E)|base.F64_lt(o, E) == 1 {
		goto i
	}
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto h
w:
	if l == 0 {
		goto k
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ab
	az = Fn2524(m, b+144)
	a = m.M
	if az != 0 {
		goto i
	}
	goto k
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto h
j:
	w = *(*int64)(unsafe.Add(a, uint32(b)+328))
	g = base.I32_wrap_i64(w)
	if g&-129 == 67 {
		goto d
	}
	if g < 6 {
		goto d
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+320))
	B = base.I32_trunc_sat_f64_u(F)
	if base.B2i32(g == 7)&base.B2i32(B == 0) != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = F
	if g == 7 {
		C = B
		goto l
	}
	if g != 33 {
		goto x
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	Fn1279(m, b+384, b+64)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if 1 < uint64(x+-1) {
		goto y
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+384))
	H = float64(0)
	h = base.F64_convert_i32_u(base.F64_gt(G, H) | base.F64_lt(G, H) ^ 1)
f:
	I = float64(0)
	if base.F64_gt(h, I)|base.F64_lt(h, I) == 1 {
		goto d
	}
	goto e
l:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(j+C)+4)))
	h = base.F64_convert_i32_u(aK & 1)
	goto f
x:
	am = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = an
	Fn1163(m, b+368, b+32)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = y
	ao = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ao
	if base.I32_wrap_i64(y) != 7 {
		goto e
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+352))
	C = base.I32_trunc_sat_f64_u(aQ)
	goto l
y:
	if base.B2i32(x == 0) != 0 {
		h = base.F64_convert_i32_u(int32(1))
		goto f
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = al
	aI = Fn2524(m, b+48)
	a = m.M
	h = base.F64_convert_i32_u(base.B2i32(aI == 0))
	goto f
}
func Fn1197(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aU, b, W, aV, X, r, B, aW, C, aX, aY, D, aZ, Y, a0, Z int32
	var aa, E, F, G, p, H, I, J, ab, K, e, ac, ad, a1, a2, ae int32
	var af, L, a3, a4, a5, ag, N, a6, a7, O, a8, ah, ai, s, P, j int32
	var a9, ba, bb, bc, bd, be, aj, Q, ak, R, k, bf, bg, al, am, an int32
	var ao, ap, aq, ar, as, bh, at, au, av, aw, t, u, bi, v, w, ax int32
	var x, S, l, bj, bk, bl, bm, bn, bo, ay, T, az, U, aA, aB, aC int32
	var bp, aD, d, aE, aF, bq, aG, aH, aI, aJ, aK int32
	var br, bs, y, bt, aL, aM, bu, bv, aN, bw, bx, by, V, bz, bA, n int64
	var aO, aP, bB, z, h, aQ, aR, bC int64
	var i, c, aS, aT, q, f, A, o, g float64
	_, _, _ = aZ, a4, bi
	aU = m.G0
	b = aU - 192
	m.G0 = b
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bs
	W = Fn1568(m, b+144)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto g
	}
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	X = 195
	bt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	r = base.B2i32(base.I32_wrap_i64(y) == X) & base.B2i32(base.I32_wrap_i64(bt) == X)
	i = *(*float64)(unsafe.Add(a, uint32(l2)))
	B = base.I32_trunc_sat_f64_u(i)
	aW = *(*int32)(unsafe.Add(a, _consts[80]))
	c = *(*float64)(unsafe.Add(a, uint32(l1)))
	C = base.I32_trunc_sat_f64_u(c)
	if aW != C {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, _consts[81]))
	if aX != B {
		goto b
	}
	aY = 0
	D = *(*int32)(unsafe.Add(a, _consts[82]))
	if D == aY {
		goto b
	}
	aZ = 0
	Y = *(*int32)(unsafe.Add(a, _consts[83]))
	aL = *(*int64)(unsafe.Add(a, _consts[84]))
	aS = *(*float64)(unsafe.Add(a, _consts[85]))
	if r != 0 {
		t = D
		u = Y
		z = aL
		A = aS
		goto c
	}
	v = D
	w = Y
	h = aL
	o = aS
d:
	ax = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(ax<<1)+uint32(_consts[33]))))
	S = ax * 12
	l = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[34])))
	bj = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[35])))
	if uint32(bj) <= uint32(l) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[34]))) = l + x
	bk = *(*int32)(unsafe.Add(a, _consts[36]))
	bl = -2
	*(*uint8)(unsafe.Add(a, uint32(bk+int32(uint32(l)>>4)))) = uint8(bl)
	if x == 0 {
		ay = l
		goto h
	}
	bm = 0
	bn = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, bn+l, bm, x)
	T = l
u:
	az = 2147483647
	if uint32(T) < uint32(az) {
		goto v
	}
	U = az
w:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto i
	}
	aC = base.I32_trunc_sat_f64_s(c)
x:
	bp = 0
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	d = aD + U
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bp
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(w)
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(W)
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = aQ
	aR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aQ
	bC = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bC
	aE = Fn2644(m, b+16, b)
	a = m.M
	if aE != 2 {
		aG = aE
		goto j
	}
	if base.I32_wrap_i64(h) == 2 {
		goto e
	}
	if h&4294967167 != 67 {
		goto e
	}
	aF = base.I32_trunc_sat_f64_u(o)
	if aF != 0 {
		goto y
	}
	g = float64(0)
k:
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto l
	}
	aJ = base.I32_trunc_sat_f64_s(g)
z:
	aK = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+23)) = uint8(aK)
	*(*uint8)(unsafe.Add(a, uint32(d)+22)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(aK)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aJ
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 9
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(U)
	m.G0 = b + 192
	return
g:
	return
c:
	bi = 0
	*(*int32)(unsafe.Add(a, _consts[81])) = B
	*(*int32)(unsafe.Add(a, _consts[80])) = C
	*(*int32)(unsafe.Add(a, _consts[82])) = t
	*(*int64)(unsafe.Add(a, _consts[84])) = z
	*(*float64)(unsafe.Add(a, _consts[85])) = A
	*(*int32)(unsafe.Add(a, _consts[83])) = u
	v = t
	w = u
	h = z
	o = A
	goto d
b:
	if r == 0 {
		goto a
	}
	a0 = 0
	Z = *(*int32)(unsafe.Add(a, _consts[86]))
	if Z == a0 {
		goto a
	}
	aa = 0
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	G = aa
	H = Z
	J = aa
	F = G
	p = H
	I = J
A:
	ab = F + 1
	if ab < F {
		goto B
	}
	K = ab
C:
	if K != 512 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(E+p))) = 0
D:
	e = E + p
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ad != C {
		goto E
	}
	if ac == B {
		goto F
	}
E:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_s(ad)
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	aM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aM
	bu = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bv
	a1 = Fn2631(m, b+128, b+112)
	a = m.M
	if a1 == 0 {
		goto m
	}
	aN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aN
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_s(ac)
	bw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aN
	a2 = Fn2631(m, b+96, b+80)
	a = m.M
	if a2 == 0 {
		goto m
	}
F:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+16))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(e)+20)))
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if I == 0 {
		goto G
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(E+I))) = a3
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, uint32(e))) = a5
	*(*int32)(unsafe.Add(a, _consts[86])) = p
G:
	if L == 0 {
		goto a
	}
	if ae != 0 {
		goto H
	}
	V = 1
I:
	aT = base.F64_convert_i32_s(ae)
	if r != 0 {
		t = L
		u = af
		z = V
		A = aT
		goto c
	}
	v = L
	w = af
	h = V
	o = aT
	goto d
a:
	bz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bA
	N = Fn1045(m, b+64, W)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto g
	}
	a7 = 0
	O = *(*int32)(unsafe.Add(a, _consts[87]))
	n = *(*int64)(unsafe.Add(a, _consts[88]))
	q = *(*float64)(unsafe.Add(a, _consts[89]))
	if r == a7 {
		v = N
		w = O
		h = n
		o = q
		goto d
	}
	a8 = 0
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(ai<<1)+uint32(_consts[33]))))
	P = ai * 12
	j = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[34])))
	a9 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[35])))
	if uint32(a9) <= uint32(j) {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[34]))) = j + s
	ba = *(*int32)(unsafe.Add(a, _consts[36]))
	bb = -2
	*(*uint8)(unsafe.Add(a, uint32(ba+int32(uint32(j)>>4)))) = uint8(bb)
	if s == 0 {
		aj = j
		goto n
	}
	bc = 0
	bd = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, bd+j, bc, s)
	Q = j
K:
	ak = 2147483647
	if uint32(Q) < uint32(ak) {
		goto L
	}
	R = ak
M:
	k = ah + R
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, uint32(k))) = bg
	if base.F64_gt(c, float64(-2.147483649e+09)) == bf {
		goto o
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto o
	}
	an = base.I32_trunc_sat_f64_s(c)
N:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = an
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto p
	}
	aq = base.I32_trunc_sat_f64_s(i)
O:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aq
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aO
	aP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aO
	bB = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bB
	ar = Fn2644(m, b+48, b+32)
	a = m.M
	if ar != 2 {
		at = ar
		goto q
	}
	if base.I32_wrap_i64(n) == 2 {
		goto f
	}
	if n&4294967167 != 67 {
		goto f
	}
	as = base.I32_trunc_sat_f64_u(q)
	if as != 0 {
		goto P
	}
	f = float64(0)
r:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto s
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto s
	}
	aw = base.I32_trunc_sat_f64_s(f)
Q:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aw
	*(*uint16)(unsafe.Add(a, uint32(k)+20)) = uint16(O)
	*(*int32)(unsafe.Add(a, _consts[86])) = R
	t = N
	u = O
	z = n
	A = q
	goto c
B:
	K = 2147483647
	goto C
m:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if ag != 0 {
		G = K
		H = ag
		J = p
		F = G
		p = H
		I = J
		goto A
	}
	goto a
H:
	V = 72
	goto I
n:
	Q = aj
	goto K
J:
	be = Fn2540(m, s, a8)
	a = m.M
	aj = be
	goto n
L:
	R = Q
	goto M
o:
	if base.F64_lt(c, float64(0)) != 0 {
		goto R
	}
	al = 2147483647
S:
	if base.F64_ne(c, c) != 0 {
		goto T
	}
	am = al
U:
	an = am
	goto N
R:
	al = -2147483648
	goto S
T:
	am = 0
	goto U
p:
	if base.F64_lt(i, float64(0)) != 0 {
		goto V
	}
	ao = 2147483647
W:
	if base.F64_ne(i, i) != 0 {
		goto X
	}
	ap = ao
Y:
	aq = ap
	goto O
V:
	ao = -2147483648
	goto W
X:
	ap = 0
	goto Y
f:
	f = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(q))
	goto r
q:
	if at != 0 {
		f = float64(0)
		goto r
	}
	goto f
P:
	bh = *(*int32)(unsafe.Add(a, uint32(ah+as)))
	at = base.B2i32(bh == 0)
	goto q
s:
	if base.F64_lt(f, float64(0)) != 0 {
		goto Z
	}
	au = 2147483647
aa:
	if base.F64_ne(f, f) != 0 {
		goto ab
	}
	av = au
ac:
	aw = av
	goto Q
Z:
	au = -2147483648
	goto aa
ab:
	av = 0
	goto ac
h:
	T = ay
	goto u
t:
	bo = Fn2540(m, x, 0)
	a = m.M
	ay = bo
	goto h
v:
	U = T
	goto w
i:
	if base.F64_lt(c, float64(0)) != 0 {
		goto ad
	}
	aA = 2147483647
ae:
	if base.F64_ne(c, c) != 0 {
		goto af
	}
	aB = aA
ag:
	aC = aB
	goto x
ad:
	aA = -2147483648
	goto ae
af:
	aB = 0
	goto ag
e:
	g = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(o))
	goto k
j:
	if aG != 0 {
		g = float64(0)
		goto k
	}
	goto e
y:
	bq = *(*int32)(unsafe.Add(a, uint32(aD+aF)))
	aG = base.B2i32(bq == 0)
	goto j
l:
	if base.F64_lt(g, float64(0)) != 0 {
		goto ah
	}
	aH = 2147483647
ai:
	if base.F64_ne(g, g) != 0 {
		goto aj
	}
	aI = aH
ak:
	aJ = aI
	goto z
ah:
	aH = -2147483648
	goto ai
aj:
	aI = 0
	goto ak
}
func Fn1234(m *base.Module, l0 int32) {
	a := m.M
	var ag, ah, b, k, r, ai, B, aj, ak, C, al, s, D, h, E, t int32
	var c, am, F, f, u, an, ao, d, v, w, ap, aq, x, y, ar, as int32
	var G, at, H, I, e, i, J, K, z, l, au, av, aw, n, o, ax int32
	var ay, az, A, L, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var N, aJ, aK, O, P, aL, aM, aN, aO, aP, aQ, aR, Q, R, aS, aT int64
	var S, p, aU, aV, aW, T, q, aX, aY, aZ, U, V, W, X, Y, Z int64
	var aa, ab, ac, ad int64
	var a0, a1, a2, g, a3, a4, j, a5, ae, af float64
	_, _, _, _, _ = ag, ai, ak, am, ay
	ag = 0
	ah = m.G0
	b = ah - 464
	m.G0 = b
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = N
	k = *(*int32)(unsafe.Add(a, _consts[90]))
	r = *(*int32)(unsafe.Add(a, _consts[91]))
	if r <= k {
		goto d
	}
	a0 = *(*float64)(unsafe.Add(a, _consts[92]))
	if base.F64_eq(a0, float64(0)) != 0 {
		goto f
	}
	ai = 0
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	a1 = *(*float64)(unsafe.Add(a, _consts[93]))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(B+base.I32_trunc_sat_f64_u(a1)+k<<1)+4)))
	s = B
	D = aj
g:
	if D != 60 {
		goto d
	}
	h = k + 1
	*(*int32)(unsafe.Add(a, _consts[90])) = h
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = 0
	if r <= h {
		goto h
	}
	E = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	t = r
	c = h
	g = float64(0)
i:
	am = 0
	a3 = *(*float64)(unsafe.Add(a, _consts[93]))
	F = base.I32_trunc_sat_f64_u(a3)
	f = s + F
	a4 = *(*float64)(unsafe.Add(a, _consts[92]))
	u = base.F64_eq(a4, float64(0))
	if u != 0 {
		goto j
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(f+c<<1)+4)))
	d = an
k:
	if d == 62 {
		goto l
	}
	if d&64512 != 55296 {
		goto m
	}
	v = 1
	w = c + v
	if t <= w {
		e = d
		j = g
		i = v
		goto b
	}
	if u != 0 {
		goto n
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(f+w<<1)+4)))
	x = ap
o:
	if x&64512 != 56320 {
		e = d
		j = g
		i = v
		goto b
	}
	e = d<<10 + x + -56613888
	j = g
	i = 2
b:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aK
	Fn1627(m, b+448, e, b+192)
	a = m.M
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+448))
	if base.F64_eq(a5, float64(0)) != 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = 0
	J = 72
	K = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1)+uint32(_consts[33]))))
	z = E * 12
	l = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[34])))
	au = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[35])))
	if uint32(au) <= uint32(l) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[34]))) = l + K
	av = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*uint8)(unsafe.Add(a, uint32(av+int32(uint32(l)>>4)))) = uint8(J)
	n = l
r:
	o = s + n
	if e != 0 {
		goto s
	}
	O = -2243003720663040
t:
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = O
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = n + 16
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(n)
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = P
	aL = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aL
	Fn1135(m, b+368, b+176)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aP
	Fn1201(m, b+448, b+160, b+144)
	a = m.M
	ay = 0
	az = *(*int32)(unsafe.Add(a, _consts[90]))
	A = az + i
	*(*int32)(unsafe.Add(a, _consts[90])) = A
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aR
	L = *(*int32)(unsafe.Add(a, _consts[91]))
	if A < L {
		t = L
		c = A
		g = j
		goto i
	}
h:
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Q
	R = 4673647896699076608
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	Fn1208(m, b, b+128)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ac
	ad = 4673676484001398784
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ad
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	Fn1208(m, b, b)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aa
	ab = 4673658891815354368
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aa
	Fn1208(m, b, b+112)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Y
	Z = 4673658891815354368
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Y
	Fn1208(m, b, b+208)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = W
	X = 4673658891815354368
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = W
	Fn1208(m, b, b+224)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = U
	V = 4673639100606054400
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = U
	Fn1208(m, b, b+240)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ak = 0
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	a2 = *(*float64)(unsafe.Add(a, _consts[93]))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(C+base.I32_trunc_sat_f64_u(a2)+k)+4)))
	s = C
	D = al
	goto g
l:
	*(*int32)(unsafe.Add(a, _consts[90])) = c + 1
	if h == c {
		goto u
	}
	if base.F64_eq(g, float64(0)) != 0 {
		goto w
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aT
c:
	m.G0 = b + 464
	return
j:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(f+c)+4)))
	d = ao
	goto k
m:
	if d == 92 {
		goto x
	}
	e = d
	j = g
	i = 1
	goto b
n:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(f+w)+4)))
	x = aq
	goto o
x:
	y = c + 1
	if t <= y {
		goto e
	}
	if u != 0 {
		goto y
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(f+y<<1)+4)))
	G = ar
z:
	if G != 117 {
		goto e
	}
	at = 0
	*(*int32)(unsafe.Add(a, _consts[90])) = c + 2
	H = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, _consts[94])) = H | 16
	I = Fn1631(m, 117)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[94])) = H
	if I <= -1 {
		goto v
	}
	e = I
	j = float64(1)
	i = at
	goto b
y:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(f+y)+4)))
	G = as
	goto z
q:
	aw = Fn2540(m, K, J)
	a = m.M
	n = aw
	goto r
s:
	O = base.I64_reinterpret_f64(base.F64_convert_i32_u(e))
	goto t
a:
	return
w:
	aB = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(F)
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 0
	ae = base.F64_convert_i32_s(c)
	af = base.F64_convert_i32_s(h)
	if aB != 195 {
		goto A
	}
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = af
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = ae
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = S
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = p
	aU = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	aV = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aW
	Fn1596(m, l0, b+48, b+32, b+16)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto c
A:
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = af
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = ae
	T = 67
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = T
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = q
	aX = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	aY = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aZ
	Fn1145(m, l0, b+96, b+80, b+64)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1288(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, c, D, h, k, p, d, q, E, F, r, s, G, H, l, t int64
	var I, J, K, L, N, O, P, u, Q, R, S, T int64
	var U, b, n, f, V, W, X, v, Y, Z, aa, w, ab, ac, ad, ae int32
	var i, af, x, y, z, ag, ah, ai int32
	var aj, ak, j, o, A, B, C, g float64
	e = 0
	U = m.G0
	b = U - 224
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = n + base.I32_trunc_sat_f64_u(aj)
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(V) < 2 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(W) < 2 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = *(*int64)(unsafe.Add(a, uint32(n+X)+8))
	if c == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(c) {
		goto h
	}
	o = base.F64_reinterpret_i64(c)
	k = 1
d:
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = o
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if Y == 0 {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if Z != 0 {
		goto j
	}
i:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = p
c:
	E = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = F
	r = 4675445598210490368
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = s
	G = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	Fn1305(m, b+208, b+112, b+96)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+208))
	l = *(*int64)(unsafe.Add(a, uint32(b)+216))
	t = l & 4294967295
	if t != 0 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(A) != 0 {
		goto e
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	Fn1306(m, l0, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
k:
	m.G0 = b + 224
	return
l:
	Fn2538(m, 42, 56856)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn2538(m, 42, 56784)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn2538(m, 42, 7248)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if c&4398046511104 == 0 {
		goto n
	}
	v = b + 208
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(v))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
	D = *(*int64)(unsafe.Add(a, uint32(b)+216))
	ak = *(*float64)(unsafe.Add(a, uint32(b)+208))
	j = ak
	h = D
o:
	if h == 0 {
		goto b
	}
	if h != 7 {
		o = j
		k = h
		goto d
	}
	if base.I32_trunc_sat_f64_u(j) == 0 {
		goto b
	}
	o = j
	k = h
	goto d
n:
	j = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	h = int64(uint64(c)>>43) & 255
	goto o
j:
	aa = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = *(*int64)(unsafe.Add(a, uint32(n+aa)))
	if d == 0 {
		q = 0
		*(*int64)(unsafe.Add(a, uint32(b)+216)) = q
		*(*int64)(unsafe.Add(a, uint32(b)+208)) = q
		goto c
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(b)+216)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
		goto c
	}
	if d&4398046511104 != 0 {
		w = b + 208
		*(*int64)(unsafe.Add(a, uint32(w)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(w))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto c
a:
	return
e:
	if t != 6 {
		goto m
	}
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	K = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = P
	Fn1716(m, b+160, b+80, b+64, b+48)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if 1 < uint64(u+-1) {
		goto p
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+160))
	C = float64(0)
	i = base.F64_gt(B, C) | base.F64_lt(B, C)
f:
	S = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	Fn1275(m, b+208, b+16)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto g
	}
	z = base.I32_trunc_sat_f64_s(g)
q:
	if z&i != 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(i)
	goto k
p:
	if base.B2i32(u == 0) != 0 {
		i = 0
		goto f
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	ae = Fn2524(m, b+32)
	a = m.M
	i = ae
	goto f
g:
	if base.F64_lt(g, float64(0)) != 0 {
		goto r
	}
	x = 2147483647
s:
	if base.F64_ne(g, g) != 0 {
		goto t
	}
	y = x
u:
	z = y
	goto q
r:
	x = -2147483648
	goto s
t:
	y = 0
	goto u
}
func Fn1306(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, b, i, j, d, k, D, E, F, l, n, G, H, o, e, f int32
	var c, p, I, J, q, K, r, L, s, t, u, v, N, O, P, w int32
	var Q, R, S, T, U, x, y, g, z, A, V, h, W, X, Y, Z int32
	var aa int32
	var ab, ac, ad float64
	var ae, af, B, ag, ah, ai, aj, ak, al int64
	_, _, _, _, _ = F, H, I, X, Z
	C = m.G0
	b = C - 96
	m.G0 = b
	i = -1
	j = 0
h:
	if i == 1 {
		u = j
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d&-129 == 67 {
		goto e
	}
	if d < 6 {
		goto e
	}
	ab = *(*float64)(unsafe.Add(a, uint32(l1)))
	k = 0
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ab) == k) == k {
		goto i
	}
e:
	Fn2538(m, 42, 37896)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
j:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 96
	return
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, _consts[56])) = aa + -1
	goto b
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, _consts[56])) = Y + -1
	goto b
a:
	U = int32(m.ExcTag)
	al = int64(m.ExcVals[0])
	m.ExcPending = 0
	if U == 0 {
		goto l
	}
	m.ExcPending = 1
m:
	return
d:
	if u != 0 {
		goto k
	}
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
	v = base.I32_wrap_i64(B)
	if v == 33 {
		goto n
	}
	if v == 7 {
		goto o
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	Fn1163(m, b+64, b+8)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if O != 7 {
		goto c
	}
o:
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = *(*float64)(unsafe.Add(a, uint32(b)+64))
	w = P + base.I32_trunc_sat_f64_u(ac)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	R = Q | 1
	*(*uint8)(unsafe.Add(a, uint32(w)+4)) = uint8(R)
	goto c
i:
	if d != 33 {
		goto p
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	Fn1288(m, l0, b+40)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
p:
	F = 0
	l = *(*int32)(unsafe.Add(a, _consts[56]))
	n = l + 1
	*(*int32)(unsafe.Add(a, _consts[56])) = n
	G = *(*int32)(unsafe.Add(a, _consts[61]))
	if l < G {
		r = n
		goto f
	}
	H = 0
	o = *(*int32)(unsafe.Add(a, _consts[56]))
	e = *(*int32)(unsafe.Add(a, _consts[61]))
	if o <= e {
		p = e
		goto q
	}
	f = e
r:
	if f != 0 {
		goto s
	}
	c = 8
t:
	if c < o {
		f = c
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[61])) = c
	p = c
q:
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[62]))
	q = Fn933(m, J, p*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[62])) = q
	if q != 0 {
		goto u
	}
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	L = *(*int32)(unsafe.Add(a, _consts[62]))
	s = L + r*164 + -164
	t = b + 60
	if t == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	u = 0
	goto d
u:
	K = *(*int32)(unsafe.Add(a, _consts[56]))
	r = K
	goto f
s:
	c = f << 1
	goto t
v:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	Fn1288(m, b+80, b+24)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+80))
	if base.F64_ne(ad, float64(0)) != 0 {
		goto c
	}
	Fn2538(m, 42, 56936)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto j
l:
	x = int32(al)
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(x+4)))
	g = *(*int32)(unsafe.Add(a, uint32(x)))
	z = b + 60
	A = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if A == 0 {
		goto g
	}
	if z == 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if V == z {
		goto w
	}
	h = 0
x:
	if h != 0 {
		goto y
	}
	Fn21(m, g, y)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	i = h
	j = y
	goto h
g:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	h = A
	goto x
}
func Fn1373(m *base.Module) int32 {
	b := m.M
	var W, a, h, X, i, j, k, f, d, Y, Z, aa, c, g, l, n int32
	var o, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, p int32
	var q, r, s, t, u, e, ao, v, w, x, y, ap, aq, z, A, B int64
	var C, ar, as, D, E, F, G, at, au, H, I, J, K, av, aw, L int64
	var N, O, P, ax, ay, Q, R, az, aA, aB, aC, S, T, aD, aE, aF int64
	var aG, U, V, aH, aI, aJ, aK int64
	_ = aj
	W = m.G0
	a = W - 752
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, _consts[96]))
	if h != 0 {
		p = h
		goto b
	}
	X = *(*int32)(unsafe.Add(b, _consts[0]))
	i = int32(*(*uint8)(unsafe.Add(b, _consts[97])))
	j = 7
	k = int32(*(*uint16)(unsafe.Add(b, uint32(i<<1)+uint32(_consts[33]))))
	f = i * 12
	d = *(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[34])))
	Y = *(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[35])))
	if uint32(Y) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[34]))) = d + k
	Z = *(*int32)(unsafe.Add(b, _consts[36]))
	*(*uint8)(unsafe.Add(b, uint32(Z+int32(uint32(d)>>4)))) = uint8(j)
	c = d
d:
	g = X + c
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
	*(*int32)(unsafe.Add(b, _consts[96])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+736)) = base.F64_convert_i32_u(c)
	q = 4676224052442955776
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = q
	r = 4678895865698451456
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = r
	s = 7
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = s
	t = 195
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = t
	u = 6
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = u
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = u
	ao = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = e
	Fn1553(m, a+672, a+432, a+416, a+400, a+384, 3)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	v = 4675418110419795968
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = v
	w = 195
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = w
	x = 4678894766186823680
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = x
	y = 6
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = y
	ap = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aq
	Fn1346(m, a+672, a+368, a+352, a+336, 10)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	z = 4674876051187302400
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = z
	A = 195
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = A
	B = 4678891467651940352
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = B
	C = 6
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = C
	ar = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = as
	Fn1346(m, a+672, a+320, a+304, a+288, 10)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	D = 4676225151954583552
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = D
	E = 195
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = E
	F = 4678892567163568128
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = F
	G = 6
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = G
	at = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = au
	Fn1346(m, a+672, a+272, a+256, a+240, 10)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	H = 4676156982233661440
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = H
	I = 195
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = I
	J = 4678893666675195904
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = J
	K = 6
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = K
	av = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aw
	Fn1346(m, a+672, a+224, a+208, a+192, 10)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	L = 4657548847445180416
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = L
	N = 195
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = N
	O = 4678896965210079232
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = O
	P = 6
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = P
	ax = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = ay
	Fn1346(m, a+672, a+176, a+160, a+144, 10)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Q = 4678890368140312576
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = Q
	R = 6
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = R
	az = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aA
	aB = *(*int64)(unsafe.Add(b, _consts[98]))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aB
	aC = *(*int64)(unsafe.Add(b, _consts[99]))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aC
	Fn1346(m, a+672, a+128, a+112, a+96, 10)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = 4625196817309499392
	ai = *(*int32)(unsafe.Add(b, _consts[100]))
	if ai != 0 {
		goto g
	}
	aj = Fn1372(m)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
g:
	S = 6
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = S
	T = 4678158093396213760
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = T
	aD = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = S
	Fn1346(m, a+672, a+80, a+64, a+48, 10)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	U = 4674652850326863872
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = U
	V = 195
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = V
	*(*int64)(unsafe.Add(b, uint32(a))) = U
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = V
	aH = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aI
	aJ = *(*int64)(unsafe.Add(b, _consts[101]))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aJ
	aK = *(*int64)(unsafe.Add(b, _consts[102]))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aK
	Fn1346(m, a+672, a+32, a+16, a, 2)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(b, _consts[96]))
	p = an
b:
	m.G0 = a + 752
	return p
c:
	aa = Fn2540(m, k, j)
	b = m.M
	c = aa
	goto d
e:
	o = l
	goto f
a:
	return 0
}
func Fn1413(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, E, ay, az, F, G, aA, H, I, aB, aC, aD, aE, aF, aG, J int64
	var aH, aI, aJ, h, aK, aL, i, K, L, aM, aN, aO, N, j, O, aP int64
	var aQ, aR, aS, P, aT, aU, Q, R, aV, aW, S, aX, aY, T, U, aZ int64
	var a0, a1, a2, a3, a4 int64
	var a5, b, a6, V, W, t, o, a7, a8, a9, ba, k, bb, X, p, Y int32
	var Z, q, u, l, bc, bd, be, bf, bg, bh, aa, d, ab, ac, ad, ae int32
	var n, r, bi, af, ag, bj, ah, ai, bk, bl, bm, aj, bn, bo, v, bp int32
	var bq, br, w, bs, bt, ak, bu, bv, bw, al, bx, x, by, bz, am, e int32
	var an, bA, bB, y, z, A, f, ao, bC, bD, ap, bE, bF, bG, bH, aq int32
	var bI, bJ, bK, c, ar, B, bL, bM, bN, bO, bP, s, bQ, bR, bS, bT int32
	var C, as, bU int32
	var D, at, bV, bW, bX, bY, au, av, bZ, aw, ax, b0, b1 float64
	_, _, _ = by, bJ, bO
	g = 0
	a5 = m.G0
	b = a5 - 320
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a6 == 0 {
		goto o
	}
	V = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(V<<1)+uint32(_consts[33]))))
	t = V * 12
	o = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[34])))
	a7 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[35])))
	if uint32(a7) <= uint32(o) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[34]))) = o + W
	a8 = *(*int32)(unsafe.Add(a, _consts[36]))
	a9 = 72
	*(*uint8)(unsafe.Add(a, uint32(a8+int32(uint32(o)>>4)))) = uint8(a9)
	k = o
q:
	bb = 0
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	p = X + k
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bb
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 4
	Y = k + 16
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	base.MemoryFill(m, X+Y, int32(0), int32(32))
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(Z<<1)+uint32(_consts[33]))))
	u = Z * 12
	l = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[34])))
	bc = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[35])))
	if uint32(bc) <= uint32(l) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[34]))) = l + q
	bd = *(*int32)(unsafe.Add(a, _consts[36]))
	be = -2
	*(*uint8)(unsafe.Add(a, uint32(bd+int32(uint32(l)>>4)))) = uint8(be)
	if q == 0 {
		aa = l
		goto m
	}
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, bg+l, bf, q)
	d = l
s:
	if -1 < k {
		ad = k
		goto t
	}
	D = base.F64_convert_i32_u(k)
	if base.F64_lt(D, float64(0)) != 0 {
		goto u
	}
	ab = 2147483647
v:
	if base.F64_ne(D, D) != 0 {
		goto w
	}
	ac = ab
x:
	ad = ac
t:
	ae = 0
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	r = n + d
	E = 0
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(r))) = ad
	*(*int64)(unsafe.Add(a, uint32(r)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 30
	at = base.F64_convert_i32_u(d)
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = at
	if d == ae {
		goto a
	}
	bi = 0
	af = *(*int32)(unsafe.Add(a, _consts[11]))
	if af == bi {
		goto a
	}
	ag = int32(uint32(d) >> 4)
	if uint32(d) < uint32(af) {
		goto y
	}
	bj = *(*int32)(unsafe.Add(a, _consts[12]))
	ah = int32(uint32(d) >> 5)
	ai = bj + ah&134217472 + ah&224
	ay = *(*int64)(unsafe.Add(a, uint32(ai)))
	az = *(*int64)(unsafe.Add(a, uint32(ai)+16))
	if ay&(int64(1)<<(uint(base.I64_extend_i32_u(ag))%64))&(az^-1) == 0 {
		goto z
	}
y:
	bk = *(*int32)(unsafe.Add(a, _consts[13]))
	bl = 1
	*(*uint8)(unsafe.Add(a, uint32(bk+int32(uint32(d)>>9)))) = uint8(bl)
z:
	bm = *(*int32)(unsafe.Add(a, _consts[36]))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(bm+ag))))
	if aj == 30 {
		goto a
	}
	if aj == 246 {
		goto a
	}
	bn = 30
	bo = *(*int32)(unsafe.Add(a, _consts[103]))
	v = int32(uint32(d) >> 13)
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(bo+v))))
	switch bp + -1 {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
a:
	F = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if F == 0 {
		goto d
	}
	if F != 7 {
		goto C
	}
	bV = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(bV) == 0 {
		goto d
	}
C:
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	aA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aA
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = H
	al = 0
	I = G & 4294967295
	if I == 72 {
		y = al
		goto D
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aC
	Fn1546(m, b+240, b+176)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto b
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aE
	x = b + 160
	by = 0
	bz = m.G0
	am = 48
	e = bz - am
	m.G0 = e
	bW = *(*float64)(unsafe.Add(a, uint32(x)))
	aF = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aF
	aG = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aG
	an = base.I32_trunc_sat_f64_u(bW)
	Fn2615(m, an, 4, e+16)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, _consts[56]))
	bB = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_s(bA - bB)
	J = 1
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = J
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = J
	aH = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = aH
	Fn2615(m, an, 5, e)
	a = m.M
	aI = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, _consts[54])) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, _consts[55])) = aJ
	m.G0 = e + am
	bX = *(*float64)(unsafe.Add(a, uint32(b)+240))
	y = base.I32_trunc_sat_f64_u(bX)
D:
	z = n + y
	bY = *(*float64)(unsafe.Add(a, uint32(l0)))
	A = n + base.I32_trunc_sat_f64_u(bY)
	f = al
E:
	if I != 72 {
		goto F
	}
	ao = *(*int32)(unsafe.Add(a, uint32(A)))
	if ao <= f {
		goto f
	}
	if uint32(ao) <= uint32(f) {
		goto g
	}
	bC = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if uint32(bC) <= uint32(f) {
		goto g
	}
	bD = *(*int32)(unsafe.Add(a, uint32(A)+4))
	h = *(*int64)(unsafe.Add(a, uint32(n+bD+f<<3)))
	if h == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(h) {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = h
h:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aU
	s = f + 1
i:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = R
	aV = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Q
	Fn1414(m, b+304, b+96, b+80)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	f = s
	goto E
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 30
	*(*float64)(unsafe.Add(a, uint32(l0))) = at
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(S+-1) {
		goto H
	}
	aw = *(*float64)(unsafe.Add(a, uint32(l1)))
	ax = float64(0)
	if base.F64_gt(aw, ax)|base.F64_lt(aw, ax) == 1 {
		goto j
	}
c:
	m.G0 = b + 320
	return
o:
	Fn2538(m, 42, 38688)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ba = Fn2540(m, W, 72)
	a = m.M
	k = ba
	goto q
m:
	d = aa
	goto s
r:
	bh = Fn2540(m, q, 0)
	a = m.M
	aa = bh
	goto m
u:
	ab = -2147483648
	goto v
w:
	ac = 0
	goto x
n:
	bw = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*uint8)(unsafe.Add(a, uint32(bw+int32(uint32(d)>>4)))) = uint8(bn)
	goto a
B:
	if d&8191 != 0 {
		goto a
	}
	goto n
A:
	bq = 0
	br = *(*int32)(unsafe.Add(a, _consts[104]))
	w = br + v*12
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	if bs&8 == bq {
		ak = v
		goto I
	}
	bt = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ak = bt
I:
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	bv = base.I32_rem_u_s(d-ak<<13, bu)
	if bv == 0 {
		goto n
	}
	goto a
b:
	return
g:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = P
	goto h
f:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if aO != 0 {
		goto J
	}
	if y == 0 {
		goto d
	}
J:
	bJ = 0
	bK = m.G0
	c = bK - 16
	m.G0 = c
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	bZ = *(*float64)(unsafe.Add(a, _consts[55]))
	B = ar + base.I32_trunc_sat_f64_u(bZ)
	bL = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(bL) < 5 {
		goto K
	}
	bM = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if 4 < uint32(bM) {
		goto L
	}
K:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(c))) = N
e:
	bO = 0
	aP = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, _consts[54])) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, _consts[55])) = aQ
	m.G0 = c + 16
	aR = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aS
	Fn1017(m, b+304, b+112)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto b
	}
	goto d
F:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aL
	Fn1122(m, b+208, b+144)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(bF) < 3 {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if uint32(bG) <= 2 {
		goto k
	}
	bH = *(*int32)(unsafe.Add(a, uint32(z)+4))
	i = *(*int64)(unsafe.Add(a, uint32(n+bH)+16))
	if i == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(i) {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
l:
	L = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(L+-1) {
		goto N
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+192))
	av = float64(0)
	if base.F64_gt(au, av)|base.F64_lt(au, av) != 1 {
		s = f
		goto i
	}
	goto f
G:
	if h&4398046511104 != 0 {
		ap = b + 304
		*(*int64)(unsafe.Add(a, uint32(ap)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ap))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto h
k:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = K
	goto l
M:
	if i&4398046511104 != 0 {
		aq = b + 192
		*(*int64)(unsafe.Add(a, uint32(aq)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aq))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto l
N:
	if L == 0 {
		s = f
		goto i
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aN
	bI = Fn2524(m, b+128)
	a = m.M
	if bI == 0 {
		s = f
		goto i
	}
	goto f
L:
	bN = *(*int32)(unsafe.Add(a, uint32(B)+4))
	j = *(*int64)(unsafe.Add(a, uint32(ar+bN)+32))
	if j == 0 {
		O = 0
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = O
		*(*int64)(unsafe.Add(a, uint32(c))) = O
		goto e
	}
	if !(18444492273895866367 < uint64(j)) {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(c))) = j
		goto e
	}
	if j&4398046511104 != 0 {
		Fn2519(m, c, j)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto e
j:
	b0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(b0) == 57728 {
		goto c
	}
	T = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = U
	Fn1173(m, b+304, b+48, b+32, 132808088)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if C&-129 == 67 {
		goto c
	}
	if C < 6 {
		goto c
	}
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+304))
	as = 0
	if base.B2i32(C != 7)|base.B2i32(base.I32_trunc_sat_f64_u(b1) != as) == as {
		goto c
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b))) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a4
	Fn1182(m, b+272, b+16, b)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto b
	}
	goto c
H:
	if S == 0 {
		goto c
	}
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aY
	bS = Fn2524(m, b+64)
	a = m.M
	if bS == 0 {
		goto c
	}
	goto j
	goto j
}
func Fn1547(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var Q, b, d, j, k, l, R, S, n, T, o, p, i, e, U, V int32
	var W, X, f, Y, Z, g, q, r, s, aa, ab, ac, ad, ae, af, t int32
	var h, ag, ah, ai, aj, ak, al int32
	var am, u, v, an, ao, ap, c float64
	var w, x, aq, ar, as, at, y, au, av, aw, ax, z, A, B, ay, az int64
	var aA, C, D, E, F, aB, aC, G, H, I, J, aD, aE, K, L, N int64
	var O, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int64
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, P int64
	Q = m.G0
	b = Q - 608
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d&-129 == 67 {
		goto d
	}
	if d < 6 {
		goto d
	}
	am = *(*float64)(unsafe.Add(a, uint32(l1)))
	j = base.I32_trunc_sat_f64_u(am)
	if base.B2i32(d == 7)&base.B2i32(j == 0) != 0 {
		goto d
	}
	u = *(*float64)(unsafe.Add(a, uint32(l1)))
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	v = *(*float64)(unsafe.Add(a, uint32(l2)))
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if x != 1 {
		goto i
	}
	if w != 1 {
		goto c
	}
	if base.F64_eq(u, v) != 0 {
		goto e
	}
c:
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if y == 0 {
		goto f
	}
	if y != 7 {
		goto j
	}
	an = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(an) == 0 {
		goto f
	}
j:
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ax
	Fn1187(m, b+592, b+416, b+400)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.F64_ne(ao, float64(0)) != 0 {
		goto k
	}
	n = b + 576
	T = 2
	o = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(o<<1)+uint32(_consts[33]))))
	i = o * 12
	e = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[34])))
	U = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[35])))
	if uint32(U) <= uint32(e) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[34]))) = e + p
	V = *(*int32)(unsafe.Add(a, _consts[36]))
	W = 7
	*(*uint8)(unsafe.Add(a, uint32(V+int32(uint32(e)>>4)))) = uint8(W)
	f = e
m:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_convert_i32_u(f)
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	g = Z + f
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(T)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(Y)
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = 65536
	q = f + 16
	r = 2147483647
	if uint32(q) < uint32(r) {
		goto n
	}
	s = r
o:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = s
	ap = *(*float64)(unsafe.Add(a, uint32(b)+576))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ap))
	z = 7
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = z
	A = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = A
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = B
	ay = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aA
	Fn1176(m, b+576, b+224, b+208, b+192, 344506837)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	C = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = C
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = D
	E = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = E
	F = 2
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = F
	aB = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aC
	Fn1176(m, b+576, b+176, b+160, b+144, 1217607948)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	G = 4663591763351437312
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = G
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = H
	I = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = I
	J = 2
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	aD = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aE
	Fn1176(m, b+576, b+128, b+112, b+96, -2091850227)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	K = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = K
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = L
	N = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = N
	O = 2
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = O
	aF = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aG
	Fn1176(m, b+576, b+80, b+64, b+48, 378559351)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b))) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aM
	Fn1174(m, b+576, b+32, b+16, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
b:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	m.G0 = b + 608
	return
e:
	Fn2538(m, 42, 43840)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn2538(m, 42, 43880)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn2538(m, 42, 43808)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	k = base.I32_wrap_i64(w)
	l = base.I32_wrap_i64(x)
	if l&-129 != 67 {
		goto p
	}
	if k&-129 == 67 {
		goto q
	}
p:
	if l != k {
		goto c
	}
	if base.I32_trunc_sat_f64_u(u) != base.I32_trunc_sat_f64_u(v) {
		goto c
	}
	goto e
q:
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = at
	R = Fn2631(m, b+448, b+432)
	a = m.M
	if R != 0 {
		goto e
	}
	goto c
a:
	return
k:
	af = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if af != 1 {
		goto r
	}
	if d != 72 {
		goto s
	}
	c = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_gt(c, float64(-1)) == 0 {
		goto g
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto g
	}
	h = base.I32_trunc_sat_f64_u(c)
t:
	if 2147483646 < uint32(h) {
		goto h
	}
	if base.F64_ne(c, base.F64_convert_i32_u(h)) != 0 {
		goto h
	}
	aN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aO
	Fn2615(m, j, h, b+240)
	a = m.M
	goto b
l:
	X = Fn2540(m, p, 7)
	a = m.M
	f = X
	goto m
n:
	s = q
	goto o
r:
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a6
	Fn1160(m, b+592, b+384, b+368, b+352)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
s:
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a0
	Fn1160(m, b+592, b+336, b+320, b+304)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
g:
	if base.F64_gt(c, float64(0)) != 0 {
		goto u
	}
	t = 0
v:
	h = t
	goto t
u:
	t = -1
	goto v
h:
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aU
	Fn1160(m, b+592, b+288, b+272, b+256)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int64 {
	a := m.M
	var dy, l, P, dz, dA, bh, bi, Q, dB, dC, R, bj, n, S, T, bk int32
	var bl, o, U, V, dD, dE, bm, bn, W, dF, dG, X, bo, p, Y, Z int32
	var bp, bq, q, g, aa, dH, dI, br, bs, ab, dJ, dK, ac, bt, r, ad int32
	var ae, bu, bv, F, af, dL, dM, bw, bx, ag, dN, dO, ah, by, s, ai int32
	var aj, bz, bA, ak, bB, dP, bC, dQ, dR, dS, al, dT, dU, dV, dW, dX int32
	var am, an, ao, bD, bE, ap, dY, dZ, bF, bG, aq, d0, d1, ar, bH, t int32
	var as, at, bI, bJ, bK, au, av, aw, ax, d2, d3, bL, bM, ay, d4, d5 int32
	var az, bN, u, aA, aB, bO, bP, G, aC, b, h, bQ, bR, bS, bT, bU int32
	var aD, d6, d7, bV, bW, aE, d8, d9, aF, bX, v, aG, aH, bY, bZ, H int32
	var b0, b1, w, ea, b2, aI, eb, ec, b3, b4, aJ, ed, ee, aK, b5, x int32
	var aL, aM, b6, b7, I, b8, b9, ca, aN, ef, eg, cb, cc, aO, eh, ei int32
	var aP, cd, y, aQ, aR, ce, cf, J, aS, z, ej, cg, ch, aT, ek, el int32
	var ci, cj, aU, em, en, aV, ck, A, aW, aX, cl, cm, B, cn, c, d int32
	var eo, aY, ep, eq, co, cp, aZ, er, es, a0, cq, C, a1, a2, cr, cs int32
	var ct, et, eu, cu, D, ev int32
	var ew, a3, cv, cw, cx, cy, ex, a4, cz, cA, cB, cC, ey, a5, cD, cE int64
	var cF, cG, ez, a6, cH, cI, cJ, cK, a7, eA, cL, cM, eB, eC, a8, cN int64
	var cO, cP, cQ, a9, cR, cS, eD, ba, cT, cU, cV, cW, E, cX, cY, eE int64
	var bb, cZ, c0, c1, c2, K, c3, c4, c5, eF, bc, c6, c7, c8, c9, L int64
	var eG, bd, da, db, dc, dd, de, N, be, df, dg, eH, bf, dh, di, dj int64
	var dk, i, dl, j, dm, dn, O, do, dp, dq, dr, ds, eI, e, eJ, bg int64
	var dt, du, dv, dw, k, eK, dx, f int64
	_, _ = ea, ej
	dy = m.G0
	l = dy - 16
	m.G0 = l
	if 36 < uint32(l1) {
		goto e
	}
	if l1 == 1 {
		goto e
	}
f:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if P == dz {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = P + 1
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	o = dA
y:
	if uint32(o+-9) < 5 {
		goto f
	}
	switch o + -32 {
	case 0:
		goto f
	default:
	case 11, 13:
		goto z
	}
	q = o
	g = 0
g:
	if base.B2i32(l1 != 0)&base.B2i32(l1 != 16) != 0 {
		goto h
	}
	if q != 48 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if aa == dH {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aa + 1
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	F = dI
B:
	if F&-33 != 88 {
		goto C
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if af == dL {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = af + 1
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	ak = dM
E:
	bB = 16
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[105]))))
	if uint32(dP) < uint32(bB) {
		b = bB
		h = ak
		goto d
	}
	a7 = 0
	eA = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if eA < a7 {
		goto F
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bC + -1
	if l2 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bC + -2
	f = a7
b:
	m.G0 = l + 16
	return f
c:
	eK = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if eK < 0 {
		goto G
	}
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ev + -1
G:
	if uint64(k) < uint64(l3) {
		goto j
	}
	if base.I32_wrap_i64(l3)&1 != 0 {
		goto k
	}
	if D != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[106])) = 68
	f = l3 + -1
	goto b
a:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[105]))))
	if uint32(c) <= uint32(eo) {
		D = g
		k = e
		goto c
	}
H:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if aY == ep {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aY + 1
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	ct = eq
J:
	et = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+uint32(_consts[105]))))
	if uint32(et) < uint32(c) {
		goto H
	}
	eu = 0
	*(*int32)(unsafe.Add(a, _consts[106])) = 68
	if l3&1 == 0 {
		goto K
	}
	cu = eu
L:
	D = cu
	k = l3
	goto c
d:
	if b&(b+-1) == 0 {
		goto M
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[105]))))
	if uint32(bQ) < uint32(b) {
		goto N
	}
	c = b
	d = h
	e = 0
	goto a
e:
	*(*int32)(unsafe.Add(a, _consts[106])) = 28
	f = 0
	goto b
z:
	if o == 45 {
		goto O
	}
	U = 0
P:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if V == dD {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = V + 1
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	q = dE
	g = U
	goto g
x:
	ew = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a3 = ew + base.I64_extend_i32_s(bh-bi)
	cv = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if cv == 0 {
		goto R
	}
	if cv <= a3 {
		R = bh
		bj = bi
		goto S
	}
R:
	Q = Fn1690(m, l0)
	a = m.M
	if -1 < Q {
		goto T
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	R = dB
	bj = dC
S:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = R
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = a3 + base.I64_extend_i32_s(bj-R)
	bl = -1
U:
	o = bl
	goto y
T:
	cw = a3 + 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cx = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if cx == 0 {
		T = S
		goto l
	}
	cy = cx - cw
	if base.I64_extend_i32_s(S-n) <= cy {
		T = S
		goto l
	}
	T = n + base.I32_wrap_i64(cy)
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = T
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = cw + base.I64_extend_i32_s(bk-n)
	if uint32(bk) < uint32(n) {
		goto V
	}
	*(*uint8)(unsafe.Add(a, uint32(n+-1))) = uint8(Q)
V:
	bl = Q
	goto U
O:
	U = -1
	goto P
Q:
	ex = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a4 = ex + base.I64_extend_i32_s(bm-bn)
	cz = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if cz == 0 {
		goto W
	}
	if cz <= a4 {
		X = bm
		bo = bn
		goto X
	}
W:
	W = Fn1690(m, l0)
	a = m.M
	if -1 < W {
		goto Y
	}
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	X = dF
	bo = dG
X:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = X
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = a4 + base.I64_extend_i32_s(bo-X)
	bq = -1
Z:
	q = bq
	g = U
	goto g
Y:
	cA = a4 + 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cB = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if cB == 0 {
		Z = Y
		goto m
	}
	cC = cB - cA
	if base.I64_extend_i32_s(Y-p) <= cC {
		Z = Y
		goto m
	}
	Z = p + base.I32_wrap_i64(cC)
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = Z
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = cA + base.I64_extend_i32_s(bp-p)
	if uint32(bp) < uint32(p) {
		goto aa
	}
	*(*uint8)(unsafe.Add(a, uint32(p+-1))) = uint8(W)
aa:
	bq = W
	goto Z
n:
	if am != 10 {
		b = am
		h = an
		goto d
	}
	ao = an + -48
	if 9 < uint32(ao) {
		aw = ao
		a9 = 0
		goto ab
	}
	bD = ao
	bE = 0
ac:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if ap == dY {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ap + 1
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	bK = dZ
ae:
	au = bE*10 + bD
	av = bK + -48
	if 9 < uint32(av) {
		goto af
	}
	if uint32(au) < 429496729 {
		bD = av
		bE = au
		goto ac
	}
af:
	aw = av
	a9 = base.I64_extend_i32_u(au)
ab:
	if 9 < uint32(aw) {
		D = g
		k = a9
		goto c
	}
	cR = a9 * 10
	cS = base.I64_extend_i32_u(aw)
ag:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if ax == d2 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ax + 1
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	G = d3
ai:
	E = cR + cS
	aC = G + -48
	if 9 < uint32(aC) {
		goto aj
	}
	if uint64(E) < 1844674407370955162 {
		goto ak
	}
aj:
	if 9 < uint32(aC) {
		D = g
		k = E
		goto c
	}
	c = 10
	d = G
	e = E
	goto a
h:
	if l1 != 0 {
		goto al
	}
	al = 10
am:
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[105]))))
	if uint32(dT) < uint32(al) {
		am = al
		an = q
		goto n
	}
	cM = 0
	eB = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if eB < cM {
		goto an
	}
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dU + -1
an:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = 0
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = base.I64_extend_i32_s(dV - dW)
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = dX
	*(*int32)(unsafe.Add(a, _consts[106])) = 28
	f = cM
	goto b
A:
	ey = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a5 = ey + base.I64_extend_i32_s(br-bs)
	cD = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if cD == 0 {
		goto ao
	}
	if cD <= a5 {
		ac = br
		bt = bs
		goto ap
	}
ao:
	ab = Fn1690(m, l0)
	a = m.M
	if -1 < ab {
		goto aq
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ac = dJ
	bt = dK
ap:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = ac
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = a5 + base.I64_extend_i32_s(bt-ac)
	bv = -1
ar:
	F = bv
	goto B
aq:
	cE = a5 + 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cF = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if cF == 0 {
		ae = ad
		goto o
	}
	cG = cF - cE
	if base.I64_extend_i32_s(ad-r) <= cG {
		ae = ad
		goto o
	}
	ae = r + base.I32_wrap_i64(cG)
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = ae
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = cE + base.I64_extend_i32_s(bu-r)
	if uint32(bu) < uint32(r) {
		goto as
	}
	*(*uint8)(unsafe.Add(a, uint32(r+-1))) = uint8(ab)
as:
	bv = ab
	goto ar
C:
	if l1 != 0 {
		am = l1
		an = F
		goto n
	}
	b = 8
	h = F
	goto d
D:
	ez = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a6 = ez + base.I64_extend_i32_s(bw-bx)
	cH = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if cH == 0 {
		goto at
	}
	if cH <= a6 {
		ah = bw
		by = bx
		goto au
	}
at:
	ag = Fn1690(m, l0)
	a = m.M
	if -1 < ag {
		goto av
	}
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ah = dN
	by = dO
au:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = ah
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = a6 + base.I64_extend_i32_s(by-ah)
	bA = -1
aw:
	ak = bA
	goto E
av:
	cI = a6 + 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cJ = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if cJ == 0 {
		aj = ai
		goto p
	}
	cK = cJ - cI
	if base.I64_extend_i32_s(ai-s) <= cK {
		aj = ai
		goto p
	}
	aj = s + base.I32_wrap_i64(cK)
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aj
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = cI + base.I64_extend_i32_s(bz-s)
	if uint32(bz) < uint32(s) {
		goto ax
	}
	*(*uint8)(unsafe.Add(a, uint32(s+-1))) = uint8(ag)
ax:
	bA = ag
	goto aw
i:
	cL = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = cL
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = base.I64_extend_i32_s(dQ - dR)
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = dS
	f = cL
	goto b
F:
	if l2 != 0 {
		f = a7
		goto b
	}
	goto i
al:
	al = l1
	goto am
ad:
	eC = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a8 = eC + base.I64_extend_i32_s(bF-bG)
	cN = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if cN == 0 {
		goto ay
	}
	if cN <= a8 {
		ar = bF
		bH = bG
		goto az
	}
ay:
	aq = Fn1690(m, l0)
	a = m.M
	if -1 < aq {
		goto aA
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ar = d0
	bH = d1
az:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = ar
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = a8 + base.I64_extend_i32_s(bH-ar)
	bJ = -1
aB:
	bK = bJ
	goto ae
aA:
	cO = a8 + 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cP = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if cP == 0 {
		at = as
		goto q
	}
	cQ = cP - cO
	if base.I64_extend_i32_s(as-t) <= cQ {
		at = as
		goto q
	}
	at = t + base.I32_wrap_i64(cQ)
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = at
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = cO + base.I64_extend_i32_s(bI-t)
	if uint32(bI) < uint32(t) {
		goto aC
	}
	*(*uint8)(unsafe.Add(a, uint32(t+-1))) = uint8(aq)
aC:
	bJ = aq
	goto aB
aD:
	c = 10
	d = G
	e = E
	goto a
ah:
	eD = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ba = eD + base.I64_extend_i32_s(bL-bM)
	cT = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if cT == 0 {
		goto aE
	}
	if cT <= ba {
		az = bL
		bN = bM
		goto aF
	}
aE:
	ay = Fn1690(m, l0)
	a = m.M
	if -1 < ay {
		goto aG
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	az = d4
	bN = d5
aF:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = az
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = ba + base.I64_extend_i32_s(bN-az)
	bP = -1
aH:
	G = bP
	goto ai
aG:
	cU = ba + 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cV = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if cV == 0 {
		aB = aA
		goto r
	}
	cW = cV - cU
	if base.I64_extend_i32_s(aA-u) <= cW {
		aB = aA
		goto r
	}
	aB = u + base.I32_wrap_i64(cW)
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aB
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = cU + base.I64_extend_i32_s(bO-u)
	if uint32(bO) < uint32(u) {
		goto aI
	}
	*(*uint8)(unsafe.Add(a, uint32(u+-1))) = uint8(ay)
aI:
	bP = ay
	goto aH
ak:
	cX = E * 10
	cY = base.I64_extend_i32_u(aC)
	if uint64(cX) <= uint64(cY^-1) {
		cR = cX
		cS = cY
		goto ag
	}
	goto aD
N:
	b9 = 0
	ca = bQ
aJ:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if aN == ef {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aN + 1
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	J = eg
aL:
	aS = ca + b9*b
	z = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[105]))))
	ej = base.B2i32(uint32(b) <= uint32(z))
	if uint32(b) <= uint32(z) {
		goto aM
	}
	if uint32(aS) < 119304647 {
		b9 = aS
		ca = z
		goto aJ
	}
aM:
	de = base.I64_extend_i32_u(aS)
	if uint32(b) <= uint32(z) {
		c = b
		d = J
		e = de
		goto a
	}
	N = base.I64_extend_i32_u(b)
	cg = J
	be = de
	ch = z
aN:
	df = be * N
	dg = base.I64_extend_i32_u(ch) & 255
	if uint64(dg^-1) < uint64(df) {
		c = b
		d = cg
		e = be
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if aT == ek {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aT + 1
	el = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	B = el
aP:
	i = df + dg
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[105]))))
	if uint32(b) <= uint32(cn) {
		c = b
		d = B
		e = i
		goto a
	}
	dl = 0
	j = 32
	dm = int64(uint64(i) >> (uint(j) % 64))
	dn = int64(uint64(N) >> (uint(j) % 64))
	O = 4294967295
	do = i & O
	dp = N & O
	dq = do * dp
	dr = int64(uint64(dq)>>(uint(j)%64)) + do*dn
	ds = dr&O + dm*dp
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = dl*N + dl*i + dm*dn + int64(uint64(dr)>>(uint(j)%64)) + int64(uint64(ds)>>(uint(j)%64))
	*(*int64)(unsafe.Add(a, uint32(l))) = ds<<(uint(j)%64) | dq&O
	eI = *(*int64)(unsafe.Add(a, uint32(l)+8))
	if eI == 0 {
		cg = B
		be = i
		ch = cn
		goto aN
	}
	c = b
	d = B
	e = i
	goto a
M:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[105]))))
	if !(uint32(bR) < uint32(b)) {
		c = b
		d = h
		e = 0
		goto a
	}
	bS = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(b*23)>>5)&7)+uint32(_consts[107]))))
	bT = bR
	bU = 0
aQ:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if aD == d6 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aD + 1
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	H = d7
aS:
	b0 = bU << (uint(bS) % 32)
	b1 = int32(int64(bT) | int64(b0))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[105]))))
	ea = base.B2i32(uint32(b) <= uint32(w))
	if uint32(b) <= uint32(w) {
		goto aT
	}
	if uint32(b0) < 134217728 {
		bT = w
		bU = b1
		goto aQ
	}
aT:
	K = base.I64_extend_i32_u(b1)
	if uint32(b) <= uint32(w) {
		c = b
		d = H
		e = K
		goto a
	}
	c3 = base.I64_extend_i32_u(bS)
	c4 = int64(base.Ui64(int64(-1)) >> (uint(c3) % 64))
	if uint64(c4) < uint64(K) {
		c = b
		d = H
		e = K
		goto a
	}
	b2 = w
	c5 = K
aU:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if aI == eb {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aI + 1
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	I = ec
aW:
	L = c5<<(uint(c3)%64) | base.I64_extend_i32_u(b2)&255
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[105]))))
	if uint32(b) <= uint32(b8) {
		c = b
		d = I
		e = L
		goto a
	}
	if uint64(L) <= uint64(c4) {
		b2 = b8
		c5 = L
		goto aU
	}
	c = b
	d = I
	e = L
	goto a
aR:
	eE = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bb = eE + base.I64_extend_i32_s(bV-bW)
	cZ = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if cZ == 0 {
		goto aX
	}
	if cZ <= bb {
		aF = bV
		bX = bW
		goto aY
	}
aX:
	aE = Fn1690(m, l0)
	a = m.M
	if -1 < aE {
		goto aZ
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aF = d8
	bX = d9
aY:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aF
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = bb + base.I64_extend_i32_s(bX-aF)
	bZ = -1
a0:
	H = bZ
	goto aS
aZ:
	c0 = bb + 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c1 = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if c1 == 0 {
		aH = aG
		goto s
	}
	c2 = c1 - c0
	if base.I64_extend_i32_s(aG-v) <= c2 {
		aH = aG
		goto s
	}
	aH = v + base.I32_wrap_i64(c2)
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aH
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = c0 + base.I64_extend_i32_s(bY-v)
	if uint32(bY) < uint32(v) {
		goto a1
	}
	*(*uint8)(unsafe.Add(a, uint32(v+-1))) = uint8(aE)
a1:
	bZ = aE
	goto a0
aV:
	eF = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bc = eF + base.I64_extend_i32_s(b3-b4)
	c6 = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if c6 == 0 {
		goto a2
	}
	if c6 <= bc {
		aK = b3
		b5 = b4
		goto a3
	}
a2:
	aJ = Fn1690(m, l0)
	a = m.M
	if -1 < aJ {
		goto a4
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aK = ed
	b5 = ee
a3:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aK
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = bc + base.I64_extend_i32_s(b5-aK)
	b7 = -1
a5:
	I = b7
	goto aW
a4:
	c7 = bc + 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c8 = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if c8 == 0 {
		aM = aL
		goto t
	}
	c9 = c8 - c7
	if base.I64_extend_i32_s(aL-x) <= c9 {
		aM = aL
		goto t
	}
	aM = x + base.I32_wrap_i64(c9)
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aM
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = c7 + base.I64_extend_i32_s(b6-x)
	if uint32(b6) < uint32(x) {
		goto a6
	}
	*(*uint8)(unsafe.Add(a, uint32(x+-1))) = uint8(aJ)
a6:
	b7 = aJ
	goto a5
aK:
	eG = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bd = eG + base.I64_extend_i32_s(cb-cc)
	da = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if da == 0 {
		goto a7
	}
	if da <= bd {
		aP = cb
		cd = cc
		goto a8
	}
a7:
	aO = Fn1690(m, l0)
	a = m.M
	if -1 < aO {
		goto a9
	}
	eh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aP = eh
	cd = ei
a8:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aP
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = bd + base.I64_extend_i32_s(cd-aP)
	cf = -1
ba:
	J = cf
	goto aL
a9:
	db = bd + 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dc = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if dc == 0 {
		aR = aQ
		goto u
	}
	dd = dc - db
	if base.I64_extend_i32_s(aQ-y) <= dd {
		aR = aQ
		goto u
	}
	aR = y + base.I32_wrap_i64(dd)
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aR
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = db + base.I64_extend_i32_s(ce-y)
	if uint32(ce) < uint32(y) {
		goto bb
	}
	*(*uint8)(unsafe.Add(a, uint32(y+-1))) = uint8(aO)
bb:
	cf = aO
	goto ba
aO:
	eH = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bf = eH + base.I64_extend_i32_s(ci-cj)
	dh = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if dh == 0 {
		goto bc
	}
	if dh <= bf {
		aV = ci
		ck = cj
		goto bd
	}
bc:
	aU = Fn1690(m, l0)
	a = m.M
	if -1 < aU {
		goto be
	}
	em = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	en = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aV = em
	ck = en
bd:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aV
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = bf + base.I64_extend_i32_s(ck-aV)
	cm = -1
bf:
	B = cm
	goto aP
be:
	di = bf + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dj = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if dj == 0 {
		aX = aW
		goto v
	}
	dk = dj - di
	if base.I64_extend_i32_s(aW-A) <= dk {
		aX = aW
		goto v
	}
	aX = A + base.I32_wrap_i64(dk)
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aX
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = di + base.I64_extend_i32_s(cl-A)
	if uint32(cl) < uint32(A) {
		goto bg
	}
	*(*uint8)(unsafe.Add(a, uint32(A+-1))) = uint8(aU)
bg:
	cm = aU
	goto bf
I:
	eJ = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	co = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bg = eJ + base.I64_extend_i32_s(co-cp)
	dt = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if dt == 0 {
		goto bh
	}
	if dt <= bg {
		a0 = co
		cq = cp
		goto bi
	}
bh:
	aZ = Fn1690(m, l0)
	a = m.M
	if -1 < aZ {
		goto bj
	}
	er = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	es = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a0 = er
	cq = es
bi:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = a0
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = bg + base.I64_extend_i32_s(cq-a0)
	cs = -1
bk:
	ct = cs
	goto J
bj:
	du = bg + 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dv = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if dv == 0 {
		a2 = a1
		goto w
	}
	dw = dv - du
	if base.I64_extend_i32_s(a1-C) <= dw {
		a2 = a1
		goto w
	}
	a2 = C + base.I32_wrap_i64(dw)
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = a2
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = du + base.I64_extend_i32_s(cr-C)
	if uint32(cr) < uint32(C) {
		goto bl
	}
	*(*uint8)(unsafe.Add(a, uint32(C+-1))) = uint8(aZ)
bl:
	cs = aZ
	goto bk
K:
	cu = g
	goto L
j:
	dx = base.I64_extend_i32_s(D)
	f = k ^ dx - dx
	goto b
k:
	if uint64(k) <= uint64(l3) {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[106])) = 68
	f = l3
	goto b
}
func Fn2599(m *base.Module) {
	a := m.M
	var aX, b, V, B, C, aY, e, D, W, q, n, r, E, F, o, G int32
	var H, X, Y, i, c, s, aZ, a0, f, g, I, Z, aa, J, p, t int32
	var a1, a2, ab, K, h, L, ac, ad, ae, a3, a4, a5, N, d, af, ag int32
	var O, ah, u, ai, aj, ak, al, am, an, a6, a7, ao, ap, aq, ar, as int32
	var at, a8, a9, au, ba, av, P, aw, bb, ax, ay, Q, R, S, az, aA int32
	var v, aB, aC, aD, aE, w, aF, aG, bc, bd, be, bf, aH, aI, aJ, aK int32
	var bg, x, aL int32
	var bh, bi, y, bj, aM, bk, z, bl, aN, j, bm, bn, k, bo, aO, aP int64
	var bp, aQ, bq, l, br, aR, aS, bs, aT, bt int64
	var A, aU, bu, T, aV, U, aW float64
	_, _, _ = a3, bb, bc
	aX = m.G0
	b = aX - 64
	m.G0 = b
	V = *(*int32)(unsafe.Add(a, _consts[108]))
	if V < 1 {
		goto k
	}
	B = V
	C = 0
l:
	aY = *(*int32)(unsafe.Add(a, _consts[109]))
	e = *(*int32)(unsafe.Add(a, uint32(aY+C<<2)))
	if e < 1 {
		x = B
		goto f
	}
	D = *(*int32)(unsafe.Add(a, _consts[12]))
	W = int32(uint32(e) >> 5)
	bh = *(*int64)(unsafe.Add(a, uint32(D+W&67108608+W&224)))
	if int64(uint64(bh)>>(uint(base.I64_extend_i32_u(int32(uint32(e)>>4)))%64))&1 == 0 {
		x = B
		goto f
	}
	q = 0
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	r = n + e
	E = *(*int32)(unsafe.Add(a, uint32(r)+12))
	F = *(*int32)(unsafe.Add(a, uint32(r)+8))
	o = *(*int32)(unsafe.Add(a, uint32(r)+4))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if G == q {
		f = q
		g = q
		goto b
	}
	H = n + G
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	Y = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if uint32(X) < uint32(Y) {
		goto m
	}
	i = Y
n:
	c = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if c == G+16 {
		f = i
		g = c
		goto b
	}
	if c < 1 {
		f = i
		g = c
		goto b
	}
	s = D + int32(uint32(c)>>5)&67108832
	bi = *(*int64)(unsafe.Add(a, uint32(s)))
	y = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(c)>>4))) % 64)
	if bi&y == 0 {
		f = i
		g = c
		goto b
	}
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[110]))
	if a0 == aZ {
		goto o
	}
	bj = *(*int64)(unsafe.Add(a, uint32(s)+16))
	if bj&y == 0 {
		f = i
		g = c
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[111])) = 1
o:
	aM = *(*int64)(unsafe.Add(a, uint32(s)+8))
	if aM&y != 0 {
		f = i
		g = c
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = aM | y
	f = i
	g = c
b:
	if o == 0 {
		K = q
		h = f
		goto p
	}
	I = n + o
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	aa = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if uint32(Z) < uint32(aa) {
		goto q
	}
	J = aa
r:
	p = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if p == o+16 {
		goto d
	}
	if p < 1 {
		goto d
	}
	t = D + int32(uint32(p)>>5)&67108832
	bk = *(*int64)(unsafe.Add(a, uint32(t)))
	z = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(p)>>4))) % 64)
	if bk&z == 0 {
		goto d
	}
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[110]))
	if a2 == a1 {
		goto s
	}
	bl = *(*int64)(unsafe.Add(a, uint32(t)+16))
	if bl&z == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[111])) = 1
s:
	aN = *(*int64)(unsafe.Add(a, uint32(t)+8))
	if aN&z != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = aN | z
d:
	if uint32(f) < uint32(J) {
		goto t
	}
	ab = J
u:
	K = p
	h = ab
p:
	L = 0
	ac = *(*int32)(unsafe.Add(a, _consts[110]))
	ad = base.B2i32(F != L) & base.B2i32(E != L) & base.B2i32(ac == L)
	if ad != 1 {
		N = ac
		d = n
		goto v
	}
	ae = E << 2
	if ae == 0 {
		goto w
	}
	base.MemoryFill(m, n+F, int32(0), ae)
w:
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	a5 = *(*int32)(unsafe.Add(a, _consts[110]))
	N = a5
	d = a4
v:
	if N != 0 {
		goto x
	}
	O = 0
y:
	if uint32(h) <= uint32(O) {
		av = N
		goto z
	}
	ah = d + e
	u = O
A:
	ai = u << 3
	aj = d + g + ai
	j = *(*int64)(unsafe.Add(a, uint32(aj)))
	if j == -1 {
		goto e
	}
	if 18444492273895866367 < uint64(j) {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
g:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = bn
	A = *(*float64)(unsafe.Add(a, uint32(b)))
	al = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if al != 4 {
		aU = A
		goto C
	}
	if base.F64_lt(A, float64(2.251799813685248e+15)) != 0 {
		goto h
	}
	aU = base.F64_add(A, float64(-2.251799813685248e+15))
C:
	am = 1
	an = base.I32_trunc_sat_f64_s(aU)
	if an < am {
		goto h
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[11]))
	if uint32(an) < uint32(a6) {
		ao = am
		goto D
	}
h:
	a7 = Fn2577(m, A, al)
	a = m.M
	ao = a7
D:
	if ao == 0 {
		goto E
	}
	if ad == 0 {
		goto e
	}
	bu = *(*float64)(unsafe.Add(a, uint32(b)+48))
	ap = base.I32_trunc_sat_f64_u(bu)
	aq = (int32(uint32(ap)>>3) ^ int32(uint32(ap)>>19)) * 2146121005
	ar = int32(uint32(aq)>>15) ^ aq
F:
	as = ar & (E + -1)
	at = d + F + as<<2
	a8 = *(*int32)(unsafe.Add(a, uint32(at)))
	if a8 != 0 {
		ar = as + 1
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = u + 1
e:
	au = u + 1
	if au != h {
		u = au
		goto A
	}
	ba = *(*int32)(unsafe.Add(a, _consts[110]))
	av = ba
z:
	if av == 0 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(d+e)+20))
	if uint32(h) <= uint32(P) {
		goto i
	}
	aw = P << 3
	bb = 0
	ax = *(*int32)(unsafe.Add(a, _consts[12]))
	ay = *(*int32)(unsafe.Add(a, _consts[11]))
	Q = d + (g + aw)
	R = d + (K + aw)
	S = P
G:
	k = *(*int64)(unsafe.Add(a, uint32(Q)))
	if k == -1 {
		goto a
	}
	if 18444492273895866367 < uint64(k) {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
c:
	if o == 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(R)))
	if 18444492273895866367 < uint64(l) {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
a:
	aH = 8
	aI = S + 1
	if h != aI {
		Q = Q + aH
		R = R + aH
		S = aI
		goto G
	}
i:
	aJ = d
	aK = h
J:
	*(*int32)(unsafe.Add(a, uint32(aJ+e)+20)) = aK
	bg = *(*int32)(unsafe.Add(a, _consts[108]))
	x = bg
f:
	aL = C + 1
	if aL < x {
		B = x
		C = aL
		goto l
	}
k:
	m.G0 = b + 64
	return
m:
	i = X
	goto n
q:
	J = Z
	goto r
t:
	ab = f
	goto u
x:
	af = *(*int32)(unsafe.Add(a, uint32(d+e)+20))
	if uint32(af) < uint32(h) {
		goto K
	}
	ag = h
L:
	O = ag
	goto y
K:
	ag = af
	goto L
B:
	if j&4398046511104 != 0 {
		ak = b + 48
		*(*int64)(unsafe.Add(a, uint32(ak)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ak))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto g
E:
	*(*int64)(unsafe.Add(a, uint32(aj))) = -1
	if o == 0 {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(d+K+ai))) = -2251799813685248
M:
	a9 = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = a9 + 1
	goto e
j:
	bc = 0
	bd = *(*int32)(unsafe.Add(a, _consts[13]))
	be = 1
	*(*uint8)(unsafe.Add(a, uint32(bd+int32(uint32(e)>>9)))) = uint8(be)
	bf = *(*int32)(unsafe.Add(a, _consts[0]))
	aJ = bf
	aK = S
	goto J
H:
	if k&4398046511104 == 0 {
		goto N
	}
	az = b + 32
	*(*int64)(unsafe.Add(a, uint32(az)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(az))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
	bo = *(*int64)(unsafe.Add(a, uint32(b)+40))
	aP = bo
O:
	aA = base.I32_wrap_i64(aP)
	if uint32(aA) < 3 {
		goto c
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if aA != 4 {
		aV = T
		goto P
	}
	if base.F64_lt(T, float64(2.251799813685248e+15)) != 0 {
		goto c
	}
	aV = base.F64_add(T, float64(-2.251799813685248e+15))
P:
	v = base.I32_trunc_sat_f64_s(aV)
	if uint32(v) < uint32(ay) {
		goto c
	}
	if v < 1 {
		goto c
	}
	aB = int32(uint32(v) >> 5)
	aC = ax + aB&67108608 + aB&224
	bp = *(*int64)(unsafe.Add(a, uint32(aC)))
	aQ = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(v)>>4))) % 64)
	if bp&aQ == 0 {
		goto c
	}
	bq = *(*int64)(unsafe.Add(a, uint32(aC)+16))
	if bq&aQ != 0 {
		goto j
	}
	goto c
N:
	aO = int64(uint64(k)>>43) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aO
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	aP = aO
	goto O
I:
	if l&4398046511104 == 0 {
		goto Q
	}
	aD = b + 16
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aD))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
	br = *(*int64)(unsafe.Add(a, uint32(b)+24))
	aS = br
R:
	aE = base.I32_wrap_i64(aS)
	if uint32(aE) < 3 {
		goto a
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+16))
	if aE != 4 {
		aW = U
		goto S
	}
	if base.F64_lt(U, float64(2.251799813685248e+15)) != 0 {
		goto a
	}
	aW = base.F64_add(U, float64(-2.251799813685248e+15))
S:
	w = base.I32_trunc_sat_f64_s(aW)
	if uint32(w) < uint32(ay) {
		goto a
	}
	if w < 1 {
		goto a
	}
	aF = int32(uint32(w) >> 5)
	aG = ax + aF&67108608 + aF&224
	bs = *(*int64)(unsafe.Add(a, uint32(aG)))
	aT = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(w)>>4))) % 64)
	if bs&aT == 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(aG)+16))
	if bt&aT == 0 {
		goto a
	}
	goto j
Q:
	aR = int64(uint64(l)>>43) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aR
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	aS = aR
	goto R
}
func Fn2633(m *base.Module, l0 float64, l1 int32, l2 int32) int32 {
	a := m.M
	var ay, eE, b, o, az, bs, f, bt, bu, bv, bw, c, bx, by, bz, bA int32
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, u, aA, aB, bN int32
	var bO, bP, bQ, d, bR, bS, bT, bU, bV, bW, bX, bY, p, q, r, S int32
	var P, aC, bZ, b0, aD, b1, aE, b2, aF, b3, aG, T, aH, aI, aJ, v int32
	var aK, aL, aM, b4, b5, b6, aN, b7, b8, b9, w, U, V, W, ca, cb int32
	var cc, cd, aO, ce, cf, cg, ch, ci, cj, ck, X int32
	var aP, cl, Y, Q, e, h, cm, x, cn, co, Z, cp, cq, cr, cs, ct int64
	var i, cu, y, cv, cw, aa, cx, cy, cz, cA, cB, cC, eF, aQ, eG, ab int64
	var cD, aR, aS, cE, s, z, cF, cG, ac, cH, cI, cJ, cK, cL, cM, A int64
	var cN, cO, ad, cP, cQ, cR, cS, cT, cU, eH, aT, eI, ae, cV, aU, aV int64
	var cW, t, B, cX, cY, af, cZ, c0, c1, c2, c3, c4, C, c5, c6, ag int64
	var c7, c8, c9, da, db, dc, eJ, aW, eK, ah, dd, aX, aY, ai, aj, ak int64
	var eL, de, df, dg, eM, eN, dh, di, dj, eO, eP, dk, dl, dm, eQ, j int64
	var dn, D, do, dp, al, dq, dr, ds, dt, du, k, dv, E, dw, dx, am int64
	var dy, dz, dA, dB, dC, dD, eR, aZ, eS, an, dE, a0, a1, dF, F, G int64
	var dG, dH, ao, dI, dJ, dK, dL, dM, dN, H, dO, dP, ap, dQ, dR, dS int64
	var dT, dU, dV, eT, a2, eU, aq, dW, a3, a4, dX, I, J, dY, dZ, ar int64
	var d0, d1, d2, d3, d4, d5, K, d6, d7, as, d8, d9, ea, eb, ec, ed int64
	var eV, a5, eW, at, ee, a6, a7, a8, a9, ba, ef, l, g, n, L, R int64
	var bb, eg, eh, ei, ej, bc, bd, be, ek, bf, N, bg, bh, au, el, em int64
	var av, bi, en, bj, aw, eo, bk, ep, eq, ax, O, er, es, et, eu, bl int64
	var ev, bm, ew, ex, ey, bn, ez, bo, bp, bq, eA, eB, br, eC, eD int64
	ay = 0
	eE = m.G0
	b = eE - 288
	m.G0 = b
	aP = base.I64_reinterpret_f64(l0)
	o = base.I32_wrap_i64(int64(uint64(aP)>>52)) & 2047
	if 2045 < uint32(o+-1) {
		X = ay
		goto b
	}
	cl = aP & 4503599627370495
	az = base.B2i32(cl != 0) | base.B2i32(uint32(o) < 2)
	Y = aP & 1
	bs = o + -1077
	Q = cl << 2
	e = Q | 18014398509481984
	if uint32(o) < 1077 {
		goto k
	}
	f = int32(uint32(bs*78913)>>18) - base.B2i32(1080 < uint32(o))
	if 31 < uint32(f) {
		X = ay
		goto b
	}
	bt = b + 128
	bu = f << 4
	h = *(*int64)(unsafe.Add(a, uint32(bu)+uint32(_consts[114])))
	cm = 0
	x = 32
	cn = int64(uint64(e) >> (uint(x) % 64))
	co = int64(uint64(h) >> (uint(x) % 64))
	Z = 4294967295
	cp = e & Z
	cq = h & Z
	cr = cp * cq
	cs = int64(uint64(cr)>>(uint(x)%64)) + cp*co
	ct = cs&Z + cn*cq
	*(*int64)(unsafe.Add(a, uint32(bt)+8)) = cm*h + cm*e + cn*co + int64(uint64(cs)>>(uint(x)%64)) + int64(uint64(ct)>>(uint(x)%64))
	*(*int64)(unsafe.Add(a, uint32(bt))) = ct<<(uint(x)%64) | cr&Z
	bv = b + 112
	i = *(*int64)(unsafe.Add(a, uint32(bu)+uint32(_consts[115])))
	cu = 0
	y = 32
	cv = int64(uint64(e) >> (uint(y) % 64))
	cw = int64(uint64(i) >> (uint(y) % 64))
	aa = 4294967295
	cx = e & aa
	cy = i & aa
	cz = cx * cy
	cA = int64(uint64(cz)>>(uint(y)%64)) + cx*cw
	cB = cA&aa + cv*cy
	*(*int64)(unsafe.Add(a, uint32(bv)+8)) = cu*i + cu*e + cv*cw + int64(uint64(cA)>>(uint(y)%64)) + int64(uint64(cB)>>(uint(y)%64))
	*(*int64)(unsafe.Add(a, uint32(bv))) = cB<<(uint(y)%64) | cz&aa
	bw = b + 96
	cC = *(*int64)(unsafe.Add(a, uint32(b)+136))
	eF = *(*int64)(unsafe.Add(a, uint32(b)+112))
	aQ = cC + eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+120))
	ab = eG + base.I64_extend_i32_u(base.B2i32(uint64(aQ) < uint64(cC)))
	c = f - o + int32(uint32(f*1217359)>>19) + 1138
	if c <= 63 {
		goto l
	}
	aR = int64(uint64(ab) >> (uint(base.I64_extend_i32_u(c)) % 64))
	aS = 0
d:
	*(*int64)(unsafe.Add(a, uint32(bw))) = aR
	*(*int64)(unsafe.Add(a, uint32(bw)+8)) = aS
	bx = b + 80
	cE = 0
	s = Q | 18014398509481986
	z = 32
	cF = int64(uint64(s) >> (uint(z) % 64))
	cG = int64(uint64(h) >> (uint(z) % 64))
	ac = 4294967295
	cH = s & ac
	cI = h & ac
	cJ = cH * cI
	cK = int64(uint64(cJ)>>(uint(z)%64)) + cH*cG
	cL = cK&ac + cF*cI
	*(*int64)(unsafe.Add(a, uint32(bx)+8)) = cE*h + cE*s + cF*cG + int64(uint64(cK)>>(uint(z)%64)) + int64(uint64(cL)>>(uint(z)%64))
	*(*int64)(unsafe.Add(a, uint32(bx))) = cL<<(uint(z)%64) | cJ&ac
	by = b + 64
	cM = 0
	A = 32
	cN = int64(uint64(s) >> (uint(A) % 64))
	cO = int64(uint64(i) >> (uint(A) % 64))
	ad = 4294967295
	cP = s & ad
	cQ = i & ad
	cR = cP * cQ
	cS = int64(uint64(cR)>>(uint(A)%64)) + cP*cO
	cT = cS&ad + cN*cQ
	*(*int64)(unsafe.Add(a, uint32(by)+8)) = cM*i + cM*s + cN*cO + int64(uint64(cS)>>(uint(A)%64)) + int64(uint64(cT)>>(uint(A)%64))
	*(*int64)(unsafe.Add(a, uint32(by))) = cT<<(uint(A)%64) | cR&ad
	bz = b + 48
	cU = *(*int64)(unsafe.Add(a, uint32(b)+88))
	eH = *(*int64)(unsafe.Add(a, uint32(b)+64))
	aT = cU + eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+72))
	ae = eI + base.I64_extend_i32_u(base.B2i32(uint64(aT) < uint64(cU)))
	if c <= 63 {
		goto m
	}
	aU = int64(uint64(ae) >> (uint(base.I64_extend_i32_u(c)) % 64))
	aV = 0
e:
	*(*int64)(unsafe.Add(a, uint32(bz))) = aU
	*(*int64)(unsafe.Add(a, uint32(bz)+8)) = aV
	bA = b + 32
	cW = 0
	t = Q - base.I64_extend_i32_u(az) + 18014398509481983
	B = 32
	cX = int64(uint64(t) >> (uint(B) % 64))
	cY = int64(uint64(h) >> (uint(B) % 64))
	af = 4294967295
	cZ = t & af
	c0 = h & af
	c1 = cZ * c0
	c2 = int64(uint64(c1)>>(uint(B)%64)) + cZ*cY
	c3 = c2&af + cX*c0
	*(*int64)(unsafe.Add(a, uint32(bA)+8)) = cW*h + cW*t + cX*cY + int64(uint64(c2)>>(uint(B)%64)) + int64(uint64(c3)>>(uint(B)%64))
	*(*int64)(unsafe.Add(a, uint32(bA))) = c3<<(uint(B)%64) | c1&af
	bB = b + 16
	c4 = 0
	C = 32
	c5 = int64(uint64(t) >> (uint(C) % 64))
	c6 = int64(uint64(i) >> (uint(C) % 64))
	ag = 4294967295
	c7 = t & ag
	c8 = i & ag
	c9 = c7 * c8
	da = int64(uint64(c9)>>(uint(C)%64)) + c7*c6
	db = da&ag + c5*c8
	*(*int64)(unsafe.Add(a, uint32(bB)+8)) = c4*i + c4*t + c5*c6 + int64(uint64(da)>>(uint(C)%64)) + int64(uint64(db)>>(uint(C)%64))
	*(*int64)(unsafe.Add(a, uint32(bB))) = db<<(uint(C)%64) | c9&ag
	dc = *(*int64)(unsafe.Add(a, uint32(b)+40))
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	aW = dc + eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ah = eK + base.I64_extend_i32_u(base.B2i32(uint64(aW) < uint64(dc)))
	if c <= 63 {
		goto n
	}
	aX = int64(uint64(ah) >> (uint(base.I64_extend_i32_u(c)) % 64))
	aY = 0
f:
	*(*int64)(unsafe.Add(a, uint32(b))) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aY
	ai = *(*int64)(unsafe.Add(a, uint32(b)+48))
	aj = *(*int64)(unsafe.Add(a, uint32(b)+96))
	ak = *(*int64)(unsafe.Add(a, uint32(b)))
	if uint32(f) <= 21 {
		goto o
	}
	l = ak
	g = aj
	p = 0
	q = 0
	r = f
	n = ai
a:
	if p != 0 {
		L = l
		R = g
		S = p
		P = q
		aC = r
		bb = n
		goto g
	}
	if q == 0 {
		goto p
	}
	L = l
	R = g
	S = p
	P = q
	aC = r
	bb = n
g:
	eg = 10
	eh = base.I64_div_u_s(bb, eg)
	ei = base.I64_div_u_s(L, eg)
	if uint64(eh) <= uint64(ei) {
		goto q
	}
	bZ = 0
	aD = bZ
	bc = L
	aE = bZ
	be = R
	aF = S
	aG = P
	bf = eh
	bg = ei
	b0 = aD
	ej = bc
	b1 = aE
	bd = be
	b2 = aF
	b3 = aG
	ek = bf
	N = bg
r:
	if b0 != 0 {
		goto s
	}
	T = b3
t:
	if base.I32_wrap_i64(ej+N*4294967286) != 0 {
		goto u
	}
	aH = b2
v:
	aI = b1 + 1
	bh = 10
	au = base.I64_div_u_s(bd, bh)
	aJ = base.I32_wrap_i64(bd + au*4294967286)
	el = base.I64_div_u_s(ek, bh)
	em = base.I64_div_u_s(N, bh)
	if uint64(em) < uint64(el) {
		aD = aJ
		bc = N
		aE = aI
		be = au
		aF = aH
		aG = T
		bf = el
		bg = em
		b0 = aD
		ej = bc
		b1 = aE
		bd = be
		b2 = aF
		b3 = aG
		ek = bf
		N = bg
		goto r
	}
	if aH == 0 {
		goto w
	}
	av = N
	aK = aI
	bi = au
	aL = T
	aM = aJ
x:
	en = base.I64_div_u_s(av, int64(10))
	if base.I32_wrap_i64(en*4294967286+av) == 0 {
		goto y
	}
	w = aM
	ax = av
	U = aK
	O = bi
	V = aL
	W = 1
c:
	if O&1 == 0 {
		goto z
	}
	ca = 5
A:
	if w == 5 {
		goto B
	}
	cb = w
C:
	if V != 0 {
		goto D
	}
	cc = w
E:
	ci = (base.I32_wrap_i64(Y)|(W^-1))&base.B2i32(O == ax) | base.B2i32(4 < uint32(cc))
	cj = U
	eD = O
	ck = aC
F:
	*(*int32)(unsafe.Add(a, uint32(l2))) = cj + ck
	*(*int64)(unsafe.Add(a, uint32(l1))) = eD + base.I64_extend_i32_u(ci)&1
	X = 1
b:
	m.G0 = b + 288
	return X
p:
	er = 100
	es = base.I64_div_u_s(n, er)
	et = base.I64_div_u_s(l, er)
	if uint64(et) < uint64(es) {
		goto G
	}
	cd = 0
	bl = g
	aO = 0
	ev = n
	bm = l
H:
	ew = 10
	ex = base.I64_div_u_s(ev, ew)
	ey = base.I64_div_u_s(bm, ew)
	if uint64(ex) <= uint64(ey) {
		cg = cd
		br = bl
		ch = aO
		eC = bm
		goto I
	}
	bn = bl
	ce = aO
	ez = ex
	bo = ey
J:
	cf = ce + 1
	bp = 10
	bq = base.I64_div_u_s(bn, bp)
	eA = base.I64_div_u_s(ez, bp)
	eB = base.I64_div_u_s(bo, bp)
	if uint64(eB) < uint64(eA) {
		bn = bq
		ce = cf
		ez = eA
		bo = eB
		goto J
	}
	cg = base.B2i32(4 < uint64(bq*-10+bn))
	br = bq
	ch = cf
	eC = bo
I:
	ci = base.B2i32(br == eC) | cg
	cj = ch
	eD = br
	ck = r
	goto F
k:
	bM = 1077 - o
	u = int32(uint32(bM*732923)>>20) - base.B2i32(o != 1076)
	aA = bM - u
	if 63 < aA {
		X = ay
		goto b
	}
	aB = u + bs
	bN = b + 272
	bO = aA << 4
	j = *(*int64)(unsafe.Add(a, uint32(bO)+uint32(_consts[112])))
	dn = 0
	D = 32
	do = int64(uint64(e) >> (uint(D) % 64))
	dp = int64(uint64(j) >> (uint(D) % 64))
	al = 4294967295
	dq = e & al
	dr = j & al
	ds = dq * dr
	dt = int64(uint64(ds)>>(uint(D)%64)) + dq*dp
	du = dt&al + do*dr
	*(*int64)(unsafe.Add(a, uint32(bN)+8)) = dn*j + dn*e + do*dp + int64(uint64(dt)>>(uint(D)%64)) + int64(uint64(du)>>(uint(D)%64))
	*(*int64)(unsafe.Add(a, uint32(bN))) = du<<(uint(D)%64) | ds&al
	bP = b + 256
	k = *(*int64)(unsafe.Add(a, uint32(bO)+uint32(_consts[113])))
	dv = 0
	E = 32
	dw = int64(uint64(e) >> (uint(E) % 64))
	dx = int64(uint64(k) >> (uint(E) % 64))
	am = 4294967295
	dy = e & am
	dz = k & am
	dA = dy * dz
	dB = int64(uint64(dA)>>(uint(E)%64)) + dy*dx
	dC = dB&am + dw*dz
	*(*int64)(unsafe.Add(a, uint32(bP)+8)) = dv*k + dv*e + dw*dx + int64(uint64(dB)>>(uint(E)%64)) + int64(uint64(dC)>>(uint(E)%64))
	*(*int64)(unsafe.Add(a, uint32(bP))) = dC<<(uint(E)%64) | dA&am
	bQ = b + 240
	dD = *(*int64)(unsafe.Add(a, uint32(b)+280))
	eR = *(*int64)(unsafe.Add(a, uint32(b)+256))
	aZ = dD + eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+264))
	an = eS + base.I64_extend_i32_u(base.B2i32(uint64(aZ) < uint64(dD)))
	d = u - aA*1217359>>19 + 60
	if d <= 63 {
		goto K
	}
	a0 = int64(uint64(an) >> (uint(base.I64_extend_i32_u(d)) % 64))
	a1 = 0
h:
	*(*int64)(unsafe.Add(a, uint32(bQ))) = a0
	*(*int64)(unsafe.Add(a, uint32(bQ)+8)) = a1
	bR = b + 224
	dF = 0
	F = Q | 18014398509481986
	G = 32
	dG = int64(uint64(F) >> (uint(G) % 64))
	dH = int64(uint64(j) >> (uint(G) % 64))
	ao = 4294967295
	dI = F & ao
	dJ = j & ao
	dK = dI * dJ
	dL = int64(uint64(dK)>>(uint(G)%64)) + dI*dH
	dM = dL&ao + dG*dJ
	*(*int64)(unsafe.Add(a, uint32(bR)+8)) = dF*j + dF*F + dG*dH + int64(uint64(dL)>>(uint(G)%64)) + int64(uint64(dM)>>(uint(G)%64))
	*(*int64)(unsafe.Add(a, uint32(bR))) = dM<<(uint(G)%64) | dK&ao
	bS = b + 208
	dN = 0
	H = 32
	dO = int64(uint64(F) >> (uint(H) % 64))
	dP = int64(uint64(k) >> (uint(H) % 64))
	ap = 4294967295
	dQ = F & ap
	dR = k & ap
	dS = dQ * dR
	dT = int64(uint64(dS)>>(uint(H)%64)) + dQ*dP
	dU = dT&ap + dO*dR
	*(*int64)(unsafe.Add(a, uint32(bS)+8)) = dN*k + dN*F + dO*dP + int64(uint64(dT)>>(uint(H)%64)) + int64(uint64(dU)>>(uint(H)%64))
	*(*int64)(unsafe.Add(a, uint32(bS))) = dU<<(uint(H)%64) | dS&ap
	bT = b + 192
	dV = *(*int64)(unsafe.Add(a, uint32(b)+232))
	eT = *(*int64)(unsafe.Add(a, uint32(b)+208))
	a2 = dV + eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+216))
	aq = eU + base.I64_extend_i32_u(base.B2i32(uint64(a2) < uint64(dV)))
	if d <= 63 {
		goto L
	}
	a3 = int64(uint64(aq) >> (uint(base.I64_extend_i32_u(d)) % 64))
	a4 = 0
i:
	*(*int64)(unsafe.Add(a, uint32(bT))) = a3
	*(*int64)(unsafe.Add(a, uint32(bT)+8)) = a4
	bU = b + 176
	dX = 0
	I = Q - base.I64_extend_i32_u(az) + 18014398509481983
	J = 32
	dY = int64(uint64(I) >> (uint(J) % 64))
	dZ = int64(uint64(j) >> (uint(J) % 64))
	ar = 4294967295
	d0 = I & ar
	d1 = j & ar
	d2 = d0 * d1
	d3 = int64(uint64(d2)>>(uint(J)%64)) + d0*dZ
	d4 = d3&ar + dY*d1
	*(*int64)(unsafe.Add(a, uint32(bU)+8)) = dX*j + dX*I + dY*dZ + int64(uint64(d3)>>(uint(J)%64)) + int64(uint64(d4)>>(uint(J)%64))
	*(*int64)(unsafe.Add(a, uint32(bU))) = d4<<(uint(J)%64) | d2&ar
	bV = b + 160
	d5 = 0
	K = 32
	d6 = int64(uint64(I) >> (uint(K) % 64))
	d7 = int64(uint64(k) >> (uint(K) % 64))
	as = 4294967295
	d8 = I & as
	d9 = k & as
	ea = d8 * d9
	eb = int64(uint64(ea)>>(uint(K)%64)) + d8*d7
	ec = eb&as + d6*d9
	*(*int64)(unsafe.Add(a, uint32(bV)+8)) = d5*k + d5*I + d6*d7 + int64(uint64(eb)>>(uint(K)%64)) + int64(uint64(ec)>>(uint(K)%64))
	*(*int64)(unsafe.Add(a, uint32(bV))) = ec<<(uint(K)%64) | ea&as
	bW = b + 144
	ed = *(*int64)(unsafe.Add(a, uint32(b)+184))
	eV = *(*int64)(unsafe.Add(a, uint32(b)+160))
	a5 = ed + eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+168))
	at = eW + base.I64_extend_i32_u(base.B2i32(uint64(a5) < uint64(ed)))
	if d <= 63 {
		goto M
	}
	a6 = int64(uint64(at) >> (uint(base.I64_extend_i32_u(d)) % 64))
	a7 = 0
j:
	*(*int64)(unsafe.Add(a, uint32(bW))) = a6
	*(*int64)(unsafe.Add(a, uint32(bW)+8)) = a7
	bX = 1
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	ba = *(*int64)(unsafe.Add(a, uint32(b)+240))
	if uint32(bX) < uint32(u) {
		goto N
	}
	L = a8
	R = ba
	S = base.B2i32(Y == 0) & az
	P = bX
	aC = aB
	bb = a9 - Y
	goto g
l:
	if c == 0 {
		aR = aQ
		aS = ab
		goto d
	}
	cD = base.I64_extend_i32_u(c)
	aR = ab<<(uint(base.I64_extend_i32_u(0-c))%64) | int64(uint64(aQ)>>(uint(cD)%64))
	aS = int64(uint64(ab) >> (uint(cD) % 64))
	goto d
m:
	if c == 0 {
		aU = aT
		aV = ae
		goto e
	}
	cV = base.I64_extend_i32_u(c)
	aU = ae<<(uint(base.I64_extend_i32_u(0-c))%64) | int64(uint64(aT)>>(uint(cV)%64))
	aV = int64(uint64(ae) >> (uint(cV) % 64))
	goto e
n:
	if c == 0 {
		aX = aW
		aY = ah
		goto f
	}
	dd = base.I64_extend_i32_u(c)
	aX = ah<<(uint(base.I64_extend_i32_u(0-c))%64) | int64(uint64(aW)>>(uint(dd)%64))
	aY = int64(uint64(ah) >> (uint(dd) % 64))
	goto f
o:
	eL = base.I64_rem_u_s(e, int64(5))
	if eL != 0 {
		goto O
	}
	bC = 0
	de = e
P:
	bD = bC + 1
	df = 5
	dg = base.I64_div_u_s(de, df)
	eM = base.I64_rem_u_s(dg, df)
	if eM == 0 {
		bC = bD
		de = dg
		goto P
	}
	l = ak
	g = aj
	p = 0
	q = base.B2i32(uint32(f) <= uint32(bD))
	r = f
	n = ai
	goto a
O:
	if base.I32_wrap_i64(Y) != 0 {
		goto Q
	}
	bE = 0
	eN = base.I64_rem_u_s(t, int64(5))
	if eN != 0 {
		bH = bE
		goto R
	}
	bF = 0
	dh = t
S:
	bG = bF + 1
	di = 5
	dj = base.I64_div_u_s(dh, di)
	eO = base.I64_rem_u_s(dj, di)
	if eO == 0 {
		bF = bG
		dh = dj
		goto S
	}
	bH = bG
R:
	l = ak
	g = aj
	p = base.B2i32(uint32(f) <= uint32(bH))
	q = bE
	r = f
	n = ai
	goto a
Q:
	bI = 0
	eP = base.I64_rem_u_s(s, int64(5))
	if eP != 0 {
		bL = bI
		goto T
	}
	bJ = 0
	dk = s
U:
	bK = bJ + 1
	dl = 5
	dm = base.I64_div_u_s(dk, dl)
	eQ = base.I64_rem_u_s(dm, dl)
	if eQ == 0 {
		bJ = bK
		dk = dm
		goto U
	}
	bL = bK
T:
	l = ak
	g = aj
	p = 0
	q = bI
	r = f
	n = ai - base.I64_extend_i32_u(base.B2i32(uint32(f) <= uint32(bL)))
	goto a
K:
	if d == 0 {
		a0 = aZ
		a1 = an
		goto h
	}
	dE = base.I64_extend_i32_u(d)
	a0 = an<<(uint(base.I64_extend_i32_u(0-d))%64) | int64(uint64(aZ)>>(uint(dE)%64))
	a1 = int64(uint64(an) >> (uint(dE) % 64))
	goto h
L:
	if d == 0 {
		a3 = a2
		a4 = aq
		goto i
	}
	dW = base.I64_extend_i32_u(d)
	a3 = aq<<(uint(base.I64_extend_i32_u(0-d))%64) | int64(uint64(a2)>>(uint(dW)%64))
	a4 = int64(uint64(aq) >> (uint(dW) % 64))
	goto i
M:
	if d == 0 {
		a6 = a5
		a7 = at
		goto j
	}
	ee = base.I64_extend_i32_u(d)
	a6 = at<<(uint(base.I64_extend_i32_u(0-d))%64) | int64(uint64(a5)>>(uint(ee)%64))
	a7 = int64(uint64(at) >> (uint(ee) % 64))
	goto j
N:
	bY = 0
	if !(uint32(u) <= 62) {
		l = a8
		g = ba
		p = bY
		q = 0
		r = aB
		n = a9
		goto a
	}
	ef = -1
	l = a8
	g = ba
	p = bY
	q = base.B2i32(e&(ef<<(uint(base.I64_extend_i32_u(u))%64)^ef) == 0)
	r = aB
	n = a9
	goto a
q:
	v = 0
	if S == v {
		w = v
		ax = L
		U = v
		O = R
		V = P
		W = v
		goto c
	}
	av = L
	aK = v
	bi = R
	aL = P
	aM = v
	goto x
s:
	T = 0
	goto t
u:
	aH = 0
	goto v
w:
	w = aJ
	ax = N
	U = aI
	O = au
	V = T
	W = 0
	goto c
y:
	b4 = aM
	b5 = aK
	bj = bi
	b6 = aL
	aw = en
V:
	if b4 != 0 {
		goto W
	}
	aN = b6
X:
	b7 = 1
	b8 = b5 + b7
	eo = 10
	bk = base.I64_div_u_s(bj, eo)
	ep = 4294967286
	b9 = base.I32_wrap_i64(bj + bk*ep)
	eq = base.I64_div_u_s(aw, eo)
	if base.I32_wrap_i64(aw+eq*ep) == 0 {
		b4 = b9
		b5 = b8
		bj = bk
		b6 = aN
		aw = eq
		goto V
	}
	w = b9
	ax = aw
	U = b8
	O = bk
	V = aN
	W = b7
	goto c
W:
	aN = 0
	goto X
z:
	ca = 4
	goto A
B:
	cb = ca
	goto C
D:
	cc = cb
	goto E
G:
	eu = base.I64_div_u_s(g, int64(100))
	cd = base.B2i32(49 < uint64(eu*-100+g))
	bl = eu
	aO = 2
	ev = es
	bm = et
	goto H
}
func Fn2641(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bW, b, P, Q, g, aC, h, aD, e, c, n, aE, aF, bX, i, o int32
	var bY, bZ, b0, R, b1, aG, S, x, b2, b3, aH, b4, b5, b6, b7, aI int32
	var aJ, T, y, b8, b9, ca, aK, cb, j, p, cc, cd, ce, U, cf, aL int32
	var V, z, cg, ch, aM, ci, cj, ck, cl, q, cm, aN, aO, aP, aQ, aR int32
	var aS, aT, aU, cn, k, r, co, cp, cq, W, cr, aV, X, A, cs, ct int32
	var aW, cu, cv, cw, cx, aX, aY, Y, B, cy, cz, cA, aZ, cB, l, s int32
	var cC, cD, cE, Z, cF, a0, aa, C, cG, cH, a1, cI, cJ, cK, cL, d int32
	var f, a2, a3, a4, a5, ab, ac, D, E, F, cM, a6, cN, a7, cO, cP int32
	var ad, ae, a8, af, ag, a9, cQ, ba, bb, bc, cR, bd, ah, ai, G, aj int32
	var H, cS, be, cT, bf, cU, cV, ak, al, bg, bh, am, an, bi, cW, bj int32
	var bk, cX, t int32
	var u, v, cY, cZ, ao, c0, c1, bl, c2, c3, bm, ap, c4, c5, bn, bo int64
	var aq, bp, ar, bq, br, I, bs, bt, bu, c6, c7, c8, bv, as, c9, da int64
	var bw, bx, at, by, au, bz, bA, J, bB, bC, bD, db, dc, dd, bE, av int64
	var de, df, bF, bG, aw, bH, ax, bI, bJ, K, bK, bL, bM, dg, dh, di int64
	var bN, ay, dj, dk, bO, bP, az, bQ, aA, bR, bS, L, bT, bU, bV, dl int64
	var aB, w int64
	var dm, dn, do, dp, dq, dr, ds, N, dt, du, dv, O, dw, dx float64
	_, _, _, _, _, _, _, _, _, _, _, _ = bZ, b4, b7, cd, ci, cl, cp, cu, cx, cD, cI, cL
	bW = m.G0
	b = bW - 80
	m.G0 = b
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if v != 1 {
		goto i
	}
	if u != 1 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	dm = *(*float64)(unsafe.Add(a, uint32(l1)))
	dn = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(dm, dn)
j:
	m.G0 = b + 80
	return
i:
	if v == 1 {
		goto d
	}
	P = base.I32_wrap_i64(v)
	if P&-129 == 67 {
		goto a
	}
	switch P + -6 {
	case 0:
		goto a
	case 1:
		goto u
	default:
	}
	if P != 72 {
		goto d
	}
a:
	cY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cZ
	Fn2639(m, b+56, b+16)
	a = m.M
	dw = *(*float64)(unsafe.Add(a, uint32(b)+56))
	g = base.I32_trunc_sat_f64_u(dw)
	ao = *(*int64)(unsafe.Add(a, uint32(b)+64))
	if uint32(base.I32_wrap_i64(ao)) < 3 {
		goto v
	}
	aC = g
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aC
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c1
	Fn2639(m, b+32, b)
	a = m.M
	bl = *(*int64)(unsafe.Add(a, uint32(b)+40))
	dx = *(*float64)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	h = base.I32_trunc_sat_f64_u(dx)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	e = *(*int32)(unsafe.Add(a, uint32(aD+h)))
	c = *(*int32)(unsafe.Add(a, uint32(aD+g)))
	n = e + c
	if ao != 195 {
		goto k
	}
	if bl != 195 {
		goto k
	}
	aE = n + 4
	if uint32(aE) < 8193 {
		goto x
	}
	aF = 195
	bX = m.G0
	i = bX - 32
	m.G0 = i
	o = aE
l:
	bY = *(*int32)(unsafe.Add(a, _consts[11]))
	if bY != 0 {
		goto y
	}
	Fn2542(m)
	a = m.M
	goto l
d:
	if u == 1 {
		goto m
	}
	Q = base.I32_wrap_i64(u)
	if Q&-129 == 67 {
		goto a
	}
	switch Q + -6 {
	case 0:
		goto a
	case 1:
		goto z
	default:
	}
	if Q == 72 {
		goto a
	}
m:
	if v != 1 {
		goto A
	}
	dq = *(*float64)(unsafe.Add(a, uint32(l1)))
	N = dq
e:
	if u != 1 {
		goto B
	}
	dt = *(*float64)(unsafe.Add(a, uint32(l2)))
	O = dt
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(N, O)
	goto j
u:
	do = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(do) != 0 {
		goto a
	}
	goto d
z:
	dp = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(dp) == 0 {
		goto m
	}
	goto a
A:
	switch base.I32_wrap_i64(v) + -2 {
	case 0:
		goto C
	default:
	case 5:
		goto D
	}
E:
	N = math.Float64frombits(uint64(0x7ff8000000000000))
	goto e
D:
	ds = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(ds) != 0 {
		goto E
	}
	N = float64(0)
	goto e
C:
	dr = *(*float64)(unsafe.Add(a, uint32(l1)))
	N = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(dr))
	goto e
B:
	switch base.I32_wrap_i64(u) + -2 {
	case 0:
		goto F
	default:
	case 5:
		goto G
	}
H:
	O = math.Float64frombits(uint64(0x7ff8000000000000))
	goto f
G:
	dv = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(dv) != 0 {
		goto H
	}
	O = float64(0)
	goto f
F:
	du = *(*float64)(unsafe.Add(a, uint32(l2)))
	O = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(du))
	goto f
v:
	aC = 0
	goto w
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(t)
	goto j
k:
	aS = n << 1
	aT = aS + 4
	if uint32(aT) < 8193 {
		goto I
	}
	aU = 67
	cn = m.G0
	k = cn - 32
	m.G0 = k
	r = aT
n:
	co = *(*int32)(unsafe.Add(a, _consts[11]))
	if co != 0 {
		goto J
	}
	Fn2542(m)
	a = m.M
	goto n
g:
	cm = 0
	aN = *(*int32)(unsafe.Add(a, _consts[0]))
	aO = aN + q
	*(*int32)(unsafe.Add(a, uint32(aO))) = n
	if c == cm {
		goto K
	}
	aP = 4
	base.MemoryCopy(m, aO+aP, aN+g+aP, c)
K:
	if e == 0 {
		goto L
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	aR = 4
	base.MemoryCopy(m, aQ+q+c+aR, aQ+h+aR, e)
L:
	w = 195
	t = q
	goto b
x:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+11)>>3))+uint32(_consts[116]))))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(aI<<1)+uint32(_consts[33]))))
	T = aI * 12
	y = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[34])))
	b8 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[35])))
	if uint32(b8) <= uint32(y) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[34]))) = y + aJ
	b9 = *(*int32)(unsafe.Add(a, _consts[36]))
	ca = 195
	*(*uint8)(unsafe.Add(a, uint32(b9+int32(uint32(y)>>4)))) = uint8(ca)
	q = y
	goto g
N:
	q = aH
	goto g
O:
	b4 = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, uint32(i+16))) = b5
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	c6 = *(*int64)(unsafe.Add(a, _consts[118]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = int64(uint64(c6) >> 20)
	b6 = *(*int32)(unsafe.Add(a, _consts[119]))
	b7 = Fn2512(m, b6, 33561962, i)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.G0 = i + 32
	goto N
P:
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[34]))) = x + aG
	b3 = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*uint8)(unsafe.Add(a, uint32(b3+int32(uint32(x)>>4)))) = uint8(aF)
	aH = x
	goto o
y:
	bZ = 0
	c2 = *(*int64)(unsafe.Add(a, _consts[120]))
	c3 = *(*int64)(unsafe.Add(a, _consts[121]))
	bm = c2 + c3
	ap = int64(*(*uint32)(unsafe.Add(a, _consts[122])))
	c4 = *(*int64)(unsafe.Add(a, _consts[123]))
	if c4 < 51 {
		ar = ap
		goto Q
	}
	c5 = *(*int64)(unsafe.Add(a, _consts[124]))
	bn = c5 << 1
	bo = 134217728
	if bn < bo {
		goto R
	}
	aq = bo
S:
	if ap < aq {
		goto T
	}
	bp = ap
U:
	ar = bp
Q:
	bq = 134217728
	br = int64(*(*uint32)(unsafe.Add(a, _consts[117])))
	if uint64(br) < uint64(bq) {
		goto V
	}
	I = 0
W:
	bs = 1048576
	if uint64(bs) < uint64(I) {
		goto X
	}
	bt = bs
Y:
	if uint64(I) < uint64(ar) {
		goto Z
	}
	bu = ar
aa:
	if bm < bu {
		goto ab
	}
	*(*int64)(unsafe.Add(a, _consts[120])) = 0
	Fn2561(m, bm)
	a = m.M
ab:
	if uint32(o) < 8193 {
		goto ac
	}
	b0 = Fn2562(m, o, aF)
	a = m.M
	aH = b0
	goto o
R:
	aq = bn
	goto S
T:
	bp = aq
	goto U
V:
	I = int64(uint64(bq-br) >> 2)
	goto W
X:
	bt = I
	goto Y
Z:
	bu = bt
	goto aa
ac:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[116]))))
	b1 = Fn2560(m, R)
	a = m.M
	if b1 == 0 {
		goto O
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[33]))))
	S = R * 12
	x = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[34])))
	b2 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[35])))
	if uint32(b2) <= uint32(x) {
		o = aG
		goto l
	}
	goto P
M:
	aK = 195
	cb = m.G0
	j = cb - 32
	m.G0 = j
	p = aJ
p:
	cc = *(*int32)(unsafe.Add(a, _consts[11]))
	if cc != 0 {
		goto ad
	}
	Fn2542(m)
	a = m.M
	goto p
ae:
	q = aM
	goto g
af:
	ci = 0
	cj = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, uint32(j+16))) = cj
	*(*int32)(unsafe.Add(a, uint32(j))) = p
	db = *(*int64)(unsafe.Add(a, _consts[118]))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = int64(uint64(db) >> 20)
	ck = *(*int32)(unsafe.Add(a, _consts[119]))
	cl = Fn2512(m, ck, 33561962, j)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.G0 = j + 32
	goto ae
ag:
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[34]))) = z + aL
	ch = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*uint8)(unsafe.Add(a, uint32(ch+int32(uint32(z)>>4)))) = uint8(aK)
	aM = z
	goto q
ad:
	cd = 0
	c7 = *(*int64)(unsafe.Add(a, _consts[120]))
	c8 = *(*int64)(unsafe.Add(a, _consts[121]))
	bv = c7 + c8
	as = int64(*(*uint32)(unsafe.Add(a, _consts[122])))
	c9 = *(*int64)(unsafe.Add(a, _consts[123]))
	if c9 < 51 {
		au = as
		goto ah
	}
	da = *(*int64)(unsafe.Add(a, _consts[124]))
	bw = da << 1
	bx = 134217728
	if bw < bx {
		goto ai
	}
	at = bx
aj:
	if as < at {
		goto ak
	}
	by = as
al:
	au = by
ah:
	bz = 134217728
	bA = int64(*(*uint32)(unsafe.Add(a, _consts[117])))
	if uint64(bA) < uint64(bz) {
		goto am
	}
	J = 0
an:
	bB = 1048576
	if uint64(bB) < uint64(J) {
		goto ao
	}
	bC = bB
ap:
	if uint64(J) < uint64(au) {
		goto aq
	}
	bD = au
ar:
	if bv < bD {
		goto as
	}
	*(*int64)(unsafe.Add(a, _consts[120])) = 0
	Fn2561(m, bv)
	a = m.M
as:
	if uint32(p) < 8193 {
		goto at
	}
	ce = Fn2562(m, p, aK)
	a = m.M
	aM = ce
	goto q
ai:
	at = bw
	goto aj
ak:
	by = at
	goto al
am:
	J = int64(uint64(bz-bA) >> 2)
	goto an
ao:
	bC = J
	goto ap
aq:
	bD = bC
	goto ar
at:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p+7)>>3))+uint32(_consts[116]))))
	cf = Fn2560(m, U)
	a = m.M
	if cf == 0 {
		goto af
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1)+uint32(_consts[33]))))
	V = U * 12
	z = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[34])))
	cg = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[35])))
	if uint32(cg) <= uint32(z) {
		p = aL
		goto p
	}
	goto ag
h:
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	a2 = f + d
	*(*int32)(unsafe.Add(a, uint32(a2))) = n
	a3 = a2 + 4
	if ao != 195 {
		goto au
	}
	if c == 0 {
		goto c
	}
	a4 = c & 3
	if uint32(c) < 4 {
		ae = 0
		goto av
	}
	a5 = 0
	ab = d
	ac = g
aw:
	D = f + ab
	E = 4
	F = f + ac
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(F+E))))
	*(*uint16)(unsafe.Add(a, uint32(D+E))) = uint16(cM)
	a6 = 6
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(F+5))))
	*(*uint16)(unsafe.Add(a, uint32(D+a6))) = uint16(cN)
	a7 = 8
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(F+a6))))
	*(*uint16)(unsafe.Add(a, uint32(D+a7))) = uint16(cO)
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(F+7))))
	*(*uint16)(unsafe.Add(a, uint32(D+10))) = uint16(cP)
	ad = a5 + E
	if c&-4 != ad {
		a5 = ad
		ab = ab + a7
		ac = ac + E
		goto aw
	}
	if a4 == 0 {
		goto c
	}
	ae = ad
av:
	a8 = 4
	af = ae + g + f + a8
	ag = d + ae<<1 + f + a8
	a9 = a4
ax:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	*(*uint16)(unsafe.Add(a, uint32(ag))) = uint16(cQ)
	ba = a9 + -1
	if ba != 0 {
		af = af + 1
		ag = ag + 2
		a9 = ba
		goto ax
	}
c:
	if bl != 195 {
		goto ay
	}
	aB = 67
	if e == 0 {
		w = aB
		t = d
		goto b
	}
	bc = e & 3
	cR = 0
	bd = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(e) < 4 {
		al = cR
		goto az
	}
	ah = 0
	ai = f + c<<1
aA:
	G = ai + d
	aj = 4
	H = bd + h + ah
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(H+aj))))
	*(*uint16)(unsafe.Add(a, uint32(G+aj))) = uint16(cS)
	be = 6
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(H+5))))
	*(*uint16)(unsafe.Add(a, uint32(G+be))) = uint16(cT)
	bf = 8
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(H+be))))
	*(*uint16)(unsafe.Add(a, uint32(G+bf))) = uint16(cU)
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(H+7))))
	*(*uint16)(unsafe.Add(a, uint32(G+10))) = uint16(cV)
	ak = ah + aj
	if e&-4 != ak {
		ah = ak
		ai = ai + bf
		goto aA
	}
	if bc == 0 {
		w = aB
		t = d
		goto b
	}
	al = ak
az:
	bg = 1
	bh = 4
	am = d + al<<(uint(bg)%32) + c<<(uint(bg)%32) + f + bh
	an = al + h + bd + bh
	bi = bc
aB:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	*(*uint16)(unsafe.Add(a, uint32(am))) = uint16(cW)
	bj = bi + -1
	if bj != 0 {
		am = am + 2
		an = an + 1
		bi = bj
		goto aB
	}
	w = aB
	t = d
	goto b
I:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aS+11)>>3))+uint32(_consts[116]))))
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(aX<<1)+uint32(_consts[33]))))
	Y = aX * 12
	B = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[34])))
	cy = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[35])))
	if uint32(cy) <= uint32(B) {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[34]))) = B + aY
	cz = *(*int32)(unsafe.Add(a, _consts[36]))
	cA = 67
	*(*uint8)(unsafe.Add(a, uint32(cz+int32(uint32(B)>>4)))) = uint8(cA)
	d = B
	goto h
aD:
	d = aW
	goto h
aE:
	cu = 0
	cv = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, uint32(k+16))) = cv
	*(*int32)(unsafe.Add(a, uint32(k))) = r
	dg = *(*int64)(unsafe.Add(a, _consts[118]))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = int64(uint64(dg) >> 20)
	cw = *(*int32)(unsafe.Add(a, _consts[119]))
	cx = Fn2512(m, cw, 33561962, k)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.G0 = k + 32
	goto aD
aF:
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[34]))) = A + aV
	ct = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*uint8)(unsafe.Add(a, uint32(ct+int32(uint32(A)>>4)))) = uint8(aU)
	aW = A
	goto r
J:
	cp = 0
	dc = *(*int64)(unsafe.Add(a, _consts[120]))
	dd = *(*int64)(unsafe.Add(a, _consts[121]))
	bE = dc + dd
	av = int64(*(*uint32)(unsafe.Add(a, _consts[122])))
	de = *(*int64)(unsafe.Add(a, _consts[123]))
	if de < 51 {
		ax = av
		goto aG
	}
	df = *(*int64)(unsafe.Add(a, _consts[124]))
	bF = df << 1
	bG = 134217728
	if bF < bG {
		goto aH
	}
	aw = bG
aI:
	if av < aw {
		goto aJ
	}
	bH = av
aK:
	ax = bH
aG:
	bI = 134217728
	bJ = int64(*(*uint32)(unsafe.Add(a, _consts[117])))
	if uint64(bJ) < uint64(bI) {
		goto aL
	}
	K = 0
aM:
	bK = 1048576
	if uint64(bK) < uint64(K) {
		goto aN
	}
	bL = bK
aO:
	if uint64(K) < uint64(ax) {
		goto aP
	}
	bM = ax
aQ:
	if bE < bM {
		goto aR
	}
	*(*int64)(unsafe.Add(a, _consts[120])) = 0
	Fn2561(m, bE)
	a = m.M
aR:
	if uint32(r) < 8193 {
		goto aS
	}
	cq = Fn2562(m, r, aU)
	a = m.M
	aW = cq
	goto r
aH:
	aw = bF
	goto aI
aJ:
	bH = aw
	goto aK
aL:
	K = int64(uint64(bI-bJ) >> 2)
	goto aM
aN:
	bL = K
	goto aO
aP:
	bM = bL
	goto aQ
aS:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r+7)>>3))+uint32(_consts[116]))))
	cr = Fn2560(m, W)
	a = m.M
	if cr == 0 {
		goto aE
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(W<<1)+uint32(_consts[33]))))
	X = W * 12
	A = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[34])))
	cs = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[35])))
	if uint32(cs) <= uint32(A) {
		r = aV
		goto n
	}
	goto aF
aC:
	aZ = 67
	cB = m.G0
	l = cB - 32
	m.G0 = l
	s = aY
s:
	cC = *(*int32)(unsafe.Add(a, _consts[11]))
	if cC != 0 {
		goto aT
	}
	Fn2542(m)
	a = m.M
	goto s
aU:
	d = a1
	goto h
aV:
	cI = 0
	cJ = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, uint32(l+16))) = cJ
	*(*int32)(unsafe.Add(a, uint32(l))) = s
	dl = *(*int64)(unsafe.Add(a, _consts[118]))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = int64(uint64(dl) >> 20)
	cK = *(*int32)(unsafe.Add(a, _consts[119]))
	cL = Fn2512(m, cK, 33561962, l)
	a = m.M
	Fn1337(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.G0 = l + 32
	goto aU
aW:
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[34]))) = C + a0
	cH = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*uint8)(unsafe.Add(a, uint32(cH+int32(uint32(C)>>4)))) = uint8(aZ)
	a1 = C
	goto t
aT:
	cD = 0
	dh = *(*int64)(unsafe.Add(a, _consts[120]))
	di = *(*int64)(unsafe.Add(a, _consts[121]))
	bN = dh + di
	ay = int64(*(*uint32)(unsafe.Add(a, _consts[122])))
	dj = *(*int64)(unsafe.Add(a, _consts[123]))
	if dj < 51 {
		aA = ay
		goto aX
	}
	dk = *(*int64)(unsafe.Add(a, _consts[124]))
	bO = dk << 1
	bP = 134217728
	if bO < bP {
		goto aY
	}
	az = bP
aZ:
	if ay < az {
		goto a0
	}
	bQ = ay
a1:
	aA = bQ
aX:
	bR = 134217728
	bS = int64(*(*uint32)(unsafe.Add(a, _consts[117])))
	if uint64(bS) < uint64(bR) {
		goto a2
	}
	L = 0
a3:
	bT = 1048576
	if uint64(bT) < uint64(L) {
		goto a4
	}
	bU = bT
a5:
	if uint64(L) < uint64(aA) {
		goto a6
	}
	bV = aA
a7:
	if bN < bV {
		goto a8
	}
	*(*int64)(unsafe.Add(a, _consts[120])) = 0
	Fn2561(m, bN)
	a = m.M
a8:
	if uint32(s) < 8193 {
		goto a9
	}
	cE = Fn2562(m, s, aZ)
	a = m.M
	a1 = cE
	goto t
aY:
	az = bO
	goto aZ
a0:
	bQ = az
	goto a1
a2:
	L = int64(uint64(bR-bS) >> 2)
	goto a3
a4:
	bU = L
	goto a5
a6:
	bV = bU
	goto a7
a9:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s+7)>>3))+uint32(_consts[116]))))
	cF = Fn2560(m, Z)
	a = m.M
	if cF == 0 {
		goto aV
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(Z<<1)+uint32(_consts[33]))))
	aa = Z * 12
	C = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[34])))
	cG = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[35])))
	if uint32(cG) <= uint32(C) {
		s = a0
		goto s
	}
	goto aW
au:
	bb = c << 1
	if bb == 0 {
		goto c
	}
	base.MemoryCopy(m, a3, f+g+4, bb)
	goto c
ay:
	bk = e << 1
	if bk == 0 {
		goto ba
	}
	cX = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, a3+c<<1, cX+h+4, bk)
ba:
	w = 67
	t = d
	goto b
}
