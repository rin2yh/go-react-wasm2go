package p247

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p246"
	"math"
	"unsafe"
)

func Fn407(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var I, b, J, K, L, N, O, P, Q, R, n, d, f, S, g, j int32
	var T, o, p, q, U, V, r, W, X, Y, Z, aa, ab, ac, s, e int32
	var h, ad, i, k, ae, t, u, v, af, ag, w, ah, ai, aj, ak, x int32
	var al, am, an, ao int32
	var c, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD int64
	var aE, aF, aG, aH, aI, y, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS int64
	var aT, aU, aV, z, A, aW, aX, l, aY, aZ, a0, a1, a2, a3, a4, a5 int64
	var a6, a7, a8, B, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, C int64
	var bk, bl, bm, D, E, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx int64
	var by, bz, bA, F int64
	var bB, bC, bD, G, H, bE, bF, bG, bH float64
	I = m.G0
	b = I - 2816
	m.G0 = b
	if 33030144 <= uint32(b+768) {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(J-(b+768)) < 131073 {
		goto c
	}
	Fn8678(m, b+768)
	a = m.M
	K = m.ExcPending
	if K != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aq
	Fn10157(m, b+752, b+528, 97528, 2969520)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = as
	N = Fn10129(m, b+512, 136568, 8)
	a = m.M
	if N == 0 {
		goto d
	}
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = au
	Fn10157(m, b+736, b+496, 139696, 2969592)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aw
	P = Fn10129(m, b+480, 3120, 3)
	a = m.M
	if P != 0 {
		goto j
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ay
	Fn10157(m, b+720, b+464, 139696, 2969664)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aA
	R = Fn10129(m, b+448, 3128, 3)
	a = m.M
	if R == 0 {
		goto d
	}
j:
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aC
	n = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	bB = *(*float64)(unsafe.Add(a, uint32(l2)))
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aD == 7 {
		goto k
	}
	f = n
l:
	if f == 0 {
		g = n
		goto m
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(d+f)+6)))
	g = S
m:
	if g == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(d+g<<2&28)+uint32(_consts[2])))
	if int32(uint32(j)>>16) != g {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(d+f)+12))
	o = d + T
	p = j & 65535
	q = p << 3
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(o+p+q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aE
	bC = *(*float64)(unsafe.Add(a, uint32(o+q+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bC
n:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aI
	V = *(*int32)(unsafe.Add(a, uint32(d+l1)))
	r = d + V
	bD = *(*float64)(unsafe.Add(a, uint32(r)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = bD
	y = int64(*(*uint8)(unsafe.Add(a, uint32(r)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = y
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aJ
	Fn10157(m, b+640, b+416, 236784, 2969808)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aL
	Fn10157(m, b+608, b+400, 130592, 2969880)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aO
	Fn9876(m, b+576, b+384, b+368, b+352, b+336)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
f:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	m.G0 = b + 2816
	return
a:
	return
d:
	aU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aV
	Fn10157(m, b+576, b+320, 97528, 2969952)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = z
	aa = Fn10129(m, b+304, 136568, 8)
	a = m.M
	if aa == 0 {
		goto b
	}
	aW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aX
	Fn10157(m, b+576, b+288, 139872, 2970024)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = l
	aY = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aY
	if 1 < uint64(l+-1) {
		goto o
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+720))
	H = float64(0)
	if base.F64_gt(G, H)|base.F64_lt(G, H) == 1 {
		goto g
	}
b:
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 37
	ak = *(*int32)(unsafe.Add(a, _consts[1]))
	x = ak + l1
	bH = *(*float64)(unsafe.Add(a, uint32(x)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bH
	C = int64(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = C
	bk = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bk
	Fn10157(m, b+688, b+144, 376, 2970312)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bm
	Fn8763(m, b+560, b+128)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = D
	E = 4687672167511359488
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	bn = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bq
	Fn9218(m, b+672, b+112, b+96, b+80)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bA
	Fn9933(m, b+576, b+64, b+48, b+32, b+16, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto f
k:
	f = base.I32_trunc_sat_f64_u(bB)
	goto l
e:
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aG
	Fn9162(m, b+576, b+432, 245448, 2969736)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto n
g:
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a2
	s = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	bE = *(*float64)(unsafe.Add(a, uint32(l2)))
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a3 == 7 {
		goto p
	}
	h = s
q:
	if h == 0 {
		i = s
		goto r
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(e+h)+6)))
	i = ad
r:
	if i == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(e+i<<2&28)+uint32(_consts[3])))
	if int32(uint32(k)>>16) != i {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e+h)+12))
	t = e + ae
	u = k & 65535
	v = u << 3
	a4 = int64(*(*uint8)(unsafe.Add(a, uint32(t+u+v&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a4
	bF = *(*float64)(unsafe.Add(a, uint32(t+v+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bF
i:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a8
	ag = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	w = e + ag
	B = int64(*(*uint8)(unsafe.Add(a, uint32(w)+144)))
	bG = *(*float64)(unsafe.Add(a, uint32(w)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = B
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a9
	Fn10157(m, b+624, b+240, 236808, 2970168)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bb
	Fn10157(m, b+592, b+224, 130592, 2970240)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	bg = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = be
	Fn9876(m, b+576, b+208, b+192, b+176, b+160)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto f
o:
	if l == 0 {
		goto b
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a0
	ac = Fn10003(m, b+272)
	a = m.M
	if ac == 0 {
		goto b
	}
	goto g
p:
	h = base.I32_trunc_sat_f64_u(bE)
	goto q
h:
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a6
	Fn9162(m, b+576, b+256, 245448, 2970096)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn425(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var G, b, H, I, J, K, L, N, O, P, Q, d, e, R, k, S int32
	var T, U, V, W, X, Y, f, Z, l, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, g, h, n, o, aj, ak, al, am int32
	var c, p, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, i, j int64
	var az, aA, aB, aC, aD, q, aE, aF, aG, aH, aI, aJ, aK, aL, aM, r int64
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, s, aW, aX, aY, aZ, a0, a1 int64
	var a2, a3, a4, t, a5, a6, u, v, w, x, a7, a8, a9, ba, bb, bc int64
	var y, bd, be, bf, bg, bh, z, A, bi, bj, bk, bl, B int64
	var bm, bn, bo, C, D, bp, bq, E, F, br float64
	G = m.G0
	b = G - 2864
	m.G0 = b
	if 33030144 <= uint32(b+816) {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(H-(b+816)) < 131073 {
		goto e
	}
	Fn8678(m, b+816)
	a = m.M
	I = m.ExcPending
	if I != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
	p = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if p == c {
		goto f
	}
	if p != 7 {
		goto g
	}
	bm = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(bm) == 0 {
		goto f
	}
g:
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ao
	Fn10157(m, b+784, b+512, 458448, 4136640)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = as
	Fn10157(m, b+768, b+496, 214592, 4136712)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = au
	Fn10157(m, b+752, b+480, 368, 4136784)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aw
	N = Fn10129(m, b+464, 111704, 4)
	a = m.M
	if N == 0 {
		goto b
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ay
	Fn10157(m, b+608, b+448, 428544, 4136856)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = i
	j = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = i
	Fn10157(m, b+736, b+432, 105288, 4136928)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aC
	Fn10157(m, b+704, b+416, 214592, 4137000)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	bn = *(*float64)(unsafe.Add(a, uint32(b)+704))
	aD = *(*int64)(unsafe.Add(a, uint32(b)+712))
	Fn9120(m, b+688, 2)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	bo = *(*float64)(unsafe.Add(a, uint32(b)+688))
	e = d + base.I32_trunc_sat_f64_u(bo)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(aD)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = bn
	R = 1
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(R)
	k = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[4])))
	if k != 0 {
		goto h
	}
	S = Fn10115(m, 461144)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(S)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	aE = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aG
	Fn9394(m, b+608, b+400, 2273064, b+384)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
i:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aM
	Fn9870(m, b+576, b+368, b+352, b+336)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if 1 < uint64(r+-1) {
		goto j
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+576))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) != 1 {
		goto c
	}
d:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+808))
	if ae != 72 {
		goto k
	}
	br = *(*float64)(unsafe.Add(a, uint32(b)+800))
	af = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(br))+12))
	if af == 0 {
		goto l
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = u
	Fn10157(m, b+720, b+96, 111680, 4137288)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ba
	Fn9870(m, b+608, b+80, b+64, b+48)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
b:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	m.G0 = b + 2864
	return
a:
	return
f:
	Fn10017(m, 42, 96968)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(k)
	goto i
c:
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aQ
	Fn10157(m, b+672, b+304, 428544, 4137072)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aS
	Fn10157(m, b+656, b+288, 105344, 4137144)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aU
	Fn10157(m, b+640, b+272, 214592, 4137216)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	bp = *(*float64)(unsafe.Add(a, uint32(b)+640))
	aV = *(*int64)(unsafe.Add(a, uint32(b)+648))
	Fn9120(m, b+624, 2)
	a = m.M
	bq = *(*float64)(unsafe.Add(a, uint32(b)+624))
	f = d + base.I32_trunc_sat_f64_u(bq)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(aV)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = bp
	Z = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(Z)
	l = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[5])))
	if l != 0 {
		goto m
	}
	aa = Fn10115(m, 461168)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(aa)
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = s
	aW = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aY
	Fn9394(m, b+608, b+256, 2273136, b+240)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
n:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a4
	Fn9870(m, b+544, b+224, b+208, b+192)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if 1 < uint64(t+-1) {
		goto o
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+544))
	F = float64(0)
	if base.F64_gt(E, F)|base.F64_lt(E, F) == 1 {
		goto d
	}
	goto b
j:
	if r == 0 {
		goto c
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aO
	V = Fn10003(m, b+320)
	a = m.M
	if V != 0 {
		goto d
	}
	goto c
m:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(l)
	goto n
o:
	if t == 0 {
		goto b
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a6
	ad = Fn10003(m, b+176)
	a = m.M
	if ad == 0 {
		goto b
	}
	goto d
k:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bh
	Fn10157(m, b+608, b+160, 111680, 6234072)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = z
	bi = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bl
	Fn9870(m, b+608, b+144, b+128, b+112)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
l:
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	g = Fn10049(m, ai, 72)
	a = m.M
	h = d + g
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	n = 16
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g + n
	o = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = o
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bc
	Fn10109(m, g, o, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(g)
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	bd = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b))) = bf
	Fn9301(m, b+608, b+n, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn573(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var al, b, am, an, c, x, ao, ap, aq, ar, as, y, f, at, g, l int32
	var au, z, A, B, av, aw, ax, C, h, ay, i, n, az, D, E, F int32
	var aA, aB, aC, G, aD, o, p, H, I, J, j, aE, k, q, aF, K int32
	var L, N, aG, aH int32
	var aI, O, P, aJ, aK, Q, R, aL, aM, e, S, T, r, s, U, V float64
	var W, aN, aO float64
	var X, aP, aQ, aR, Y, Z, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int64
	var aa, a2, a3, a4, a5, a6, a7, a8, a9, t, u, ab, ac, ba, bb, ad int64
	var bc, bd, be, bf, bg, bh, ae, af, bi, bj, d, ag, bk, bl, ah, bm int64
	var ai, bn, bo, bp, bq, br, bs, v, w, aj, ak, bt, bu, bv, bw int64
	_ = aD
	al = m.G0
	b = al - 2592
	m.G0 = b
	if 33030144 <= uint32(b+544) {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(am-(b+544)) < 131073 {
		goto d
	}
	Fn8678(m, b+544)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(l1)
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	x = c + l1
	aI = *(*float64)(unsafe.Add(a, uint32(x)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = aI
	X = int64(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = X
	aP = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aP
	Fn10157(m, b+496, b+352, 376, 3567696)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aR
	Fn8763(m, b+464, b+336)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Y
	Z = 4688566070464741376
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Y
	aS = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aV
	Fn9218(m, b+480, b+320, b+304, b+288)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a1
	Fn9870(m, b+432, b+272, b+256, b+240)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if 1 < uint64(aa+-1) {
		goto s
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+432))
	P = float64(0)
	if base.F64_gt(O, P)|base.F64_lt(O, P) == 1 {
		goto e
	}
f:
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a5
	y = 0
	aJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a6 == 7 {
		goto t
	}
	f = y
u:
	if f == 0 {
		g = y
		goto v
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = at
v:
	if g == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[7])))
	if int32(uint32(l)>>16) != g {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	z = c + au
	A = l & 65535
	B = A << 3
	a7 = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a7
	aK = *(*float64)(unsafe.Add(a, uint32(z+B+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aK
w:
	t = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = t
	ab = 4638813169307877376
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ab
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = t
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ba
	Fn9870(m, b+400, b+192, b+176, b+160)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if 1 < uint64(ad+-1) {
		goto x
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+400))
	R = float64(0)
	if base.F64_gt(Q, R)|base.F64_lt(Q, R) == 1 {
		goto h
	}
i:
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(ai+-1) {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 2
	s = float64(0)
	U = *(*float64)(unsafe.Add(a, uint32(l3)))
	H = base.F64_gt(U, s) | base.F64_lt(U, s)
	if H != 0 {
		goto z
	}
	V = float64(1)
A:
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = V
	if H == 0 {
		goto b
	}
j:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bw
k:
	m.G0 = b + 2592
	return
a:
	return
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto k
s:
	if aa == 0 {
		goto f
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a3
	as = Fn10003(m, b+224)
	a = m.M
	if as == 0 {
		goto f
	}
	goto e
t:
	f = base.I32_trunc_sat_f64_u(aJ)
	goto u
g:
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a9
	Fn9162(m, b+416, b+208, 267832, 3567768)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto w
h:
	C = 0
	aL = *(*float64)(unsafe.Add(a, uint32(l2)))
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if be == 7 {
		goto B
	}
	h = C
C:
	if h == 0 {
		i = C
		goto D
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = ay
D:
	if i == 0 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[8])))
	if int32(uint32(n)>>16) != i {
		goto l
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	D = c + az
	E = n & 65535
	F = E << 3
	bf = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bf
	aM = *(*float64)(unsafe.Add(a, uint32(D+F+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aM
E:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ae
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bj
	Fn9881(m, b+416, b+112, b+96)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(a, uint32(b)+424))
	e = *(*float64)(unsafe.Add(a, uint32(b)+416))
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(ag+-1) {
		goto F
	}
	S = *(*float64)(unsafe.Add(a, uint32(l3)))
	T = float64(0)
	if base.F64_gt(S, T)|base.F64_lt(S, T) == 1 {
		goto m
	}
n:
	if d != 1 {
		goto G
	}
	p = base.F64_eq(e, float64(61))
o:
	r = base.F64_convert_i32_u(p ^ 1)
p:
	ah = 2
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = r
	bm = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ah
	goto k
x:
	if ad == 0 {
		goto i
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bd
	ax = Fn10003(m, b+144)
	a = m.M
	if ax == 0 {
		goto i
	}
	goto h
B:
	h = base.I32_trunc_sat_f64_u(aL)
	goto C
l:
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bh
	Fn9162(m, b+416, b+128, 264792, 3567840)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto E
m:
	if d != 1 {
		goto H
	}
	if base.F64_ne(e, float64(123)) != 0 {
		goto I
	}
J:
	r = float64(1)
	goto p
F:
	if ag == 0 {
		goto n
	}
	bk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bl
	aC = Fn10003(m, b+80)
	a = m.M
	if aC == 0 {
		goto n
	}
	goto m
c:
	r = base.F64_convert_i32_u(o)
	goto p
I:
	o = base.F64_eq(e, float64(42))
	goto c
H:
	G = base.I32_trunc_sat_f64_u(e)
	aD = base.B2i32(base.I32_wrap_i64(d) != 1)
	if base.I32_wrap_i64(d) != 1 {
		goto K
	}
	if G == 123 {
		goto J
	}
K:
	if base.I32_wrap_i64(d) != 1 {
		o = 0
		goto c
	}
	o = base.B2i32(G == 42)
	goto c
G:
	if base.I32_wrap_i64(d) != 1 {
		p = 0
		goto o
	}
	p = base.B2i32(base.I32_trunc_sat_f64_u(e) == 61)
	goto o
b:
	J = 0
	aN = *(*float64)(unsafe.Add(a, uint32(l2)))
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bp == 7 {
		goto L
	}
	j = J
M:
	if j == 0 {
		k = J
		goto N
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = aE
N:
	if k == 0 {
		goto q
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[9])))
	if int32(uint32(q)>>16) != k {
		goto q
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	K = c + aF
	L = q & 65535
	N = L << 3
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bq
	aO = *(*float64)(unsafe.Add(a, uint32(K+N+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aO
r:
	v = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = v
	aj = 4635822497680326656
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aj
	ak = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	bt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bt
	Fn9870(m, b+528, b+32, b+16, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto j
y:
	if ai != 0 {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = 4607182418800017408
	goto b
z:
	V = s
	goto A
O:
	bn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bo
	I = Fn10003(m, b+64)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 2
	if I != 0 {
		goto P
	}
	W = float64(1)
Q:
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = W
	if I != 0 {
		goto j
	}
	goto b
P:
	W = float64(0)
	goto Q
L:
	j = base.I32_trunc_sat_f64_u(aN)
	goto M
q:
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bs
	Fn9162(m, b+416, b+48, 267832, 3567912)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto r
	goto r
}
func Fn943(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ak, b, al, am, c, x, an, ao, ap, aq, ar, y, d, as, e, l int32
	var at, z, A, B, au, av, aw, ax, C, f, ay, g, n, az, D, E int32
	var F, aA, aB, o, p, G, H, I, h, aC, i, q, aD, J, K, L int32
	var aE, aF int32
	var aG, N, O, aH, aI, P, Q, R, S, aJ, aK, j, r, T, s, U float64
	var V, W, aL, aM float64
	var X, aN, aO, aP, Y, Z, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int64
	var aa, a0, a1, a2, a3, a4, a5, a6, a7, t, u, ab, ac, a8, a9, ad int64
	var ba, bb, ae, bc, bd, be, bf, bg, bh, af, ag, bi, bj, k, bk, bl int64
	var ah, bm, bn, bo, bp, bq, br, v, w, ai, aj, bs, bt, bu, bv int64
	ak = m.G0
	b = ak - 2592
	m.G0 = b
	if 33030144 <= uint32(b+544) {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(al-(b+544)) < 131073 {
		goto e
	}
	Fn8678(m, b+544)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(l1)
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	x = c + l1
	aG = *(*float64)(unsafe.Add(a, uint32(x)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = aG
	X = int64(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = X
	aN = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aN
	Fn10157(m, b+496, b+352, 376, 3210576)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aP
	Fn8763(m, b+464, b+336)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Y
	Z = 4688566070464741376
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Y
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aT
	Fn9218(m, b+480, b+320, b+304, b+288)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aZ
	Fn9870(m, b+432, b+272, b+256, b+240)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if 1 < uint64(aa+-1) {
		goto q
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+432))
	O = float64(0)
	if base.F64_gt(N, O)|base.F64_lt(N, O) == 1 {
		goto f
	}
g:
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a3
	y = 0
	aH = *(*float64)(unsafe.Add(a, uint32(l2)))
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a4 == 7 {
		goto r
	}
	d = y
s:
	if d == 0 {
		e = y
		goto t
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = as
t:
	if e == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[10])))
	if int32(uint32(l)>>16) != e {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	z = c + at
	A = l & 65535
	B = A << 3
	a5 = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a5
	aI = *(*float64)(unsafe.Add(a, uint32(z+B+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aI
u:
	t = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = t
	ab = 4638813169307877376
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ab
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = t
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a8
	Fn9870(m, b+400, b+192, b+176, b+160)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if 1 < uint64(ad+-1) {
		goto v
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+400))
	Q = float64(0)
	if base.F64_gt(P, Q)|base.F64_lt(P, Q) == 1 {
		goto i
	}
j:
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(ah+-1) {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 2
	s = float64(0)
	U = *(*float64)(unsafe.Add(a, uint32(l3)))
	G = base.F64_gt(U, s) | base.F64_lt(U, s)
	if G != 0 {
		goto x
	}
	V = float64(1)
y:
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = V
	if G == 0 {
		goto b
	}
k:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bv
c:
	m.G0 = b + 2592
	return
a:
	return
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto c
q:
	if aa == 0 {
		goto g
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a1
	ar = Fn10003(m, b+224)
	a = m.M
	if ar == 0 {
		goto g
	}
	goto f
r:
	d = base.I32_trunc_sat_f64_u(aH)
	goto s
h:
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a7
	Fn9162(m, b+416, b+208, 267832, 3210648)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto u
i:
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(ae+-1) {
		goto z
	}
	R = *(*float64)(unsafe.Add(a, uint32(l3)))
	S = float64(0)
	if base.F64_gt(R, S)|base.F64_lt(R, S) != 1 {
		goto d
	}
A:
	C = 0
	aJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if be == 7 {
		goto B
	}
	f = C
C:
	if f == 0 {
		g = C
		goto D
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = ay
D:
	if g == 0 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[11])))
	if int32(uint32(n)>>16) != g {
		goto l
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	D = c + az
	E = n & 65535
	F = E << 3
	bf = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bf
	aK = *(*float64)(unsafe.Add(a, uint32(D+F+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aK
E:
	af = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = af
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bj
	Fn9881(m, b+416, b+96, b+80)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+416))
	k = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if k != 1 {
		goto F
	}
	o = base.F64_eq(j, float64(123))
m:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 2
	r = base.F64_convert_i32_u(o)
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = r
	T = float64(0)
	if base.F64_gt(r, T)|base.F64_lt(r, T) != 0 {
		goto G
	}
	if k != 1 {
		goto H
	}
	p = base.F64_eq(j, float64(42))
n:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(p)
G:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bl
	goto c
v:
	if ad == 0 {
		goto j
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bb
	aw = Fn10003(m, b+144)
	a = m.M
	if aw == 0 {
		goto j
	}
	goto i
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto c
z:
	if ae == 0 {
		goto d
	}
	bc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bd
	ax = Fn10003(m, b+128)
	a = m.M
	if ax != 0 {
		goto A
	}
	goto d
B:
	f = base.I32_trunc_sat_f64_u(aJ)
	goto C
l:
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bh
	Fn9162(m, b+416, b+112, 264792, 3210720)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto E
F:
	if base.I32_wrap_i64(k) != 1 {
		o = 0
		goto m
	}
	o = base.B2i32(base.I32_trunc_sat_f64_u(j) == 123)
	goto m
H:
	if base.I32_wrap_i64(k) != 1 {
		p = 0
		goto n
	}
	p = base.B2i32(base.I32_trunc_sat_f64_u(j) == 42)
	goto n
b:
	I = 0
	aL = *(*float64)(unsafe.Add(a, uint32(l2)))
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bo == 7 {
		goto I
	}
	h = I
J:
	if h == 0 {
		i = I
		goto K
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = aC
K:
	if i == 0 {
		goto o
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[12])))
	if int32(uint32(q)>>16) != i {
		goto o
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	J = c + aD
	K = q & 65535
	L = K << 3
	bp = int64(*(*uint8)(unsafe.Add(a, uint32(J+K+L&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bp
	aM = *(*float64)(unsafe.Add(a, uint32(J+L+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aM
p:
	v = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = v
	ai = 4635822497680326656
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ai
	aj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bs
	Fn9870(m, b+528, b+32, b+16, b)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto k
w:
	if ah != 0 {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = 4607182418800017408
	goto b
x:
	V = s
	goto y
L:
	bm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bn
	H = Fn10003(m, b+64)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 2
	if H != 0 {
		goto M
	}
	W = float64(1)
N:
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = W
	if H != 0 {
		goto k
	}
	goto b
M:
	W = float64(0)
	goto N
I:
	h = base.I32_trunc_sat_f64_u(aL)
	goto J
o:
	bq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = br
	Fn9162(m, b+416, b+48, 267832, 3210792)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto p
	goto p
}
func Fn1119(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, b, G, H, d, r, i, k, I, s, J, K, L, N, O, P int32
	var Q, R, c, t, u, S, e, l, g, T, h, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, v, j, w, ag, ah, ai, aj, ak, al int32
	var am int32
	var f, x, an, ao, ap, y, z, aq, ar, as, at, q, n, o, au, av int64
	var aw, ax, ay, az, aA, aB, aC, aD, A, p, aE, B, aF, aG, aH, aI int64
	var C, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, D, aS, aT, aU, aV, aW int64
	var aX, aY, E int64
	var aZ, a0, a1, a2, a3, a4 float64
	F = m.G0
	b = F - 2592
	m.G0 = b
	if 33030144 <= uint32(b+544) {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+544)) < 131073 {
		goto b
	}
	Fn8678(m, b+544)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = f
	d = Fn10114(m, l1, 19)
	a = m.M
	r = 2
	Fn9120(m, b+512, r)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+512))
	k = i + base.I32_trunc_sat_f64_u(aZ)
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4607182418800017408
	I = 1
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(I)
	s = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[13])))
	if s != 0 {
		goto c
	}
	J = Fn10115(m, 587720)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(J)
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = x
	an = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ap
	Fn9394(m, b+528, b+320, 2344272, b+304)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
d:
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = y
	z = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = z
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = y
	as = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = at
	Fn9304(m, b+528, b+288, b+272, b+256)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = q
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = q
	if base.I32_wrap_i64(n) == 0 {
		goto e
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = o
	au = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = o
	Fn9166(m, b+480, b+240, 585576, b+224, 4521192, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if O == 0 {
		goto f
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = az
	Fn9166(m, b+464, b+208, 97168, b+192, 4521264, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if Q == 0 {
		goto g
	}
	aA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aD
	Fn9166(m, b+368, b+176, 6328, b+160, 4521336, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 37
	c = i + d
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(t)
	u = i + t
	A = int64(*(*uint8)(unsafe.Add(a, uint32(u)+880)))
	a0 = *(*float64)(unsafe.Add(a, uint32(u)+872))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = A
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = p
	aE = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aE
	Fn9881(m, b+368, b+144, b+128)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+368))
	B = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = a1
	if uint32(base.I32_wrap_i64(B)) < 3 {
		goto h
	}
	Fn10056(m, d)
	a = m.M
h:
	e = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+288)) = uint8(e)
	*(*int64)(unsafe.Add(a, uint32(c)+280)) = 4693295894609526784
	Fn10056(m, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+176)) = uint8(e)
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = 4693296169487433728
	Fn10056(m, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(e)
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = 4693296444365340672
	Fn10056(m, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(e)
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = 4693296719243247616
	Fn10056(m, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+160)) = uint8(e)
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = 4693296994121154560
	Fn10056(m, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+304)) = uint8(e)
	*(*int64)(unsafe.Add(a, uint32(c)+296)) = 4693297268999061504
	Fn10056(m, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+240)) = uint8(e)
	*(*int64)(unsafe.Add(a, uint32(c)+232)) = 4693297543876968448
	Fn10056(m, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+208)) = uint8(e)
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = 4693297818754875392
	Fn10056(m, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+224)) = uint8(e)
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = 4693298093632782336
	Fn10056(m, d)
	a = m.M
	l = 0
	g = *(*int32)(unsafe.Add(a, _consts[14]))
	T = Fn10113(m, g+5101, l)
	a = m.M
	h = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_convert_i32_u(T)
	Fn10056(m, d)
	a = m.M
	U = Fn10113(m, g+5102, l)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_convert_i32_u(U)
	Fn10056(m, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(e)
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 4676634170280116224
	Fn10056(m, d)
	a = m.M
	V = 67
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(V)
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 4688666813217636352
	Fn10056(m, d)
	a = m.M
	W = Fn10113(m, g+5103, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+144)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(c)+136)) = base.F64_convert_i32_u(W)
	Fn10056(m, d)
	a = m.M
	X = Fn10113(m, g+5104, l)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = base.F64_convert_i32_u(X)
	Fn10056(m, d)
	a = m.M
	Y = Fn10113(m, g+5106, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+272)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(c)+264)) = base.F64_convert_i32_u(Y)
	Fn10056(m, d)
	a = m.M
	Z = Fn10113(m, g+5107, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+256)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(c)+248)) = base.F64_convert_i32_u(Z)
	Fn10056(m, d)
	a = m.M
	aa = Fn10113(m, g+5108, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+192)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(c)+184)) = base.F64_convert_i32_u(aa)
	Fn10056(m, d)
	a = m.M
	ab = Fn10113(m, g+5109, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(ab)
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ac == l {
		goto i
	}
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aI
	Fn9166(m, b+528, b+112, 585576, b+96, 4522704, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn10113(m, g+5110, d)
	a = m.M
	C = 6
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(ae)
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	Fn9166(m, b+368, b+80, 97168, b+64, 4522776, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aP
	v = 2
	Fn9120(m, b+496, v)
	a = m.M
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+496))
	j = i + base.I32_trunc_sat_f64_u(a2)
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+528))
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = a3
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(aQ)
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+512))
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = a4
	aR = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(aR)
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(v)
	w = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[15])))
	if w != 0 {
		goto j
	}
	ag = Fn10115(m, 588320)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(ag)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	aS = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aU
	Fn9394(m, b+368, b+48, 2344560, b+32)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
k:
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b))) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aY
	Fn9166(m, b+368, b+16, 6328, b, 4522848, 1)
	a = m.M
	ai = m.ExcPending
	if ai == 0 {
		E = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
		*(*int64)(unsafe.Add(a, uint32(l0))) = E
		m.G0 = b + 2592
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(s)
	goto d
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
g:
	Fn10017(m, 42, 96824)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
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
	Fn10017(m, 42, 96824)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(w)
	goto k
}
func Fn1508(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Y, b, Z, aa, k, i, d, g, ab, h, c, ac, ad, l, j, ae int32
	var n, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, o int32
	var e, at, au, p, av, aw, ax, ay, az, aA, aB, aC, aD int32
	var f, aE, aF, q, aG, aH, aI, r, s, aJ, aK, aL, aM, aN, aO, aP int64
	var aQ, t, aR, aS, aT, aU, aV, u, aW, aX, aY, aZ, a0, v, a1, a2 int64
	var a3, w, a4, a5, a6, a7, a8, x, y, a9, ba, bb, bc, bd, z, A int64
	var B, C, D, E, F, be, bf, G, H, I, J, K, L, N, bg, bh int64
	var O, P, Q, R, S, T, U, V int64
	var bi, bj, bk, bl, W, X, bm, bn, bo, bp float64
	Y = m.G0
	b = Y - 2752
	m.G0 = b
	if 33030144 <= uint32(b+704) {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(Z-(b+704)) < 131073 {
		goto b
	}
	Fn8678(m, b+704)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = f
	k = 0
	i = 6
	d = Fn10114(m, k, i)
	a = m.M
	g = *(*int32)(unsafe.Add(a, _consts[14]))
	ab = Fn10113(m, g+346, k)
	a = m.M
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	c = d + h
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_convert_i32_u(ab)
	Fn10056(m, d)
	a = m.M
	ac = Fn10113(m, g+347, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = base.F64_convert_i32_u(ac)
	Fn10056(m, d)
	a = m.M
	ad = Fn10113(m, g+348, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = base.F64_convert_i32_u(ad)
	Fn10056(m, d)
	a = m.M
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aF
	l = 2
	Fn9120(m, b+672, l)
	a = m.M
	bi = *(*float64)(unsafe.Add(a, uint32(b)+672))
	j = h + base.I32_trunc_sat_f64_u(bi)
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4607182418800017408
	ae = 1
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(ae)
	n = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[16])))
	if n != 0 {
		goto c
	}
	af = Fn10115(m, 123440)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(af)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = q
	aG = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aI
	Fn9394(m, b+592, b+448, 2101128, b+432)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
d:
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = r
	s = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = s
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = r
	aL = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aM
	Fn9304(m, b+592, b+416, b+400, b+384)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn10113(m, g+350, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(ai)
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aj == 0 {
		goto e
	}
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aQ
	Fn9166(m, b+688, b+368, 123464, b+352, 2693616, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	t = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = t
	bj = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = bj
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = t
	Fn9166(m, b+592, b+336, 123480, b+320, 2693688, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aV
	u = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = u
	bk = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = bk
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = u
	Fn9166(m, b+592, b+304, 123528, b+288, 2693760, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = a0
	an = Fn10113(m, g+349, d)
	a = m.M
	v = 6
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(an)
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = v
	Fn9166(m, b+592, b+272, 123560, b+256, 2693832, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	w = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = w
	bl = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = bl
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = w
	Fn9166(m, b+592, b+240, 123592, b+224, 2693904, 1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = a8
	aq = Fn10115(m, 123960)
	a = m.M
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = x
	W = base.F64_convert_i32_u(aq)
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = W
	ar = Fn10115(m, 124392)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = x
	X = base.F64_convert_i32_u(ar)
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = X
	as = Fn10115(m, 124504)
	a = m.M
	o = 3
	Fn9120(m, b+624, o)
	a = m.M
	bm = *(*float64)(unsafe.Add(a, uint32(b)+624))
	e = h + base.I32_trunc_sat_f64_u(bm)
	at = 72
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(at)
	au = 18504
	*(*uint16)(unsafe.Add(a, uint32(e)+17)) = uint16(au)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = W
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = X
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = base.F64_convert_i32_u(as)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[17])))
	if p != 0 {
		goto f
	}
	av = Fn10115(m, 124584)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(av)
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = y
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bb
	Fn9394(m, b+592, b+208, 2101200, b+192)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
g:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bd
	Fn10157(m, b+592, b+176, 124536, 2101272)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = A
	B = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = B
	C = 6
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = C
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = D
	E = 7
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	Fn8869(m, b+592, b+160, b+144, b+128)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bn = *(*float64)(unsafe.Add(a, uint32(b)+592))
	F = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(F)
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = bn
	if uint32(base.I32_wrap_i64(F)) < 3 {
		goto h
	}
	Fn10056(m, d)
	a = m.M
h:
	be = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bf
	Fn10157(m, b+592, b+112, 124552, 2101344)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = H
	I = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = I
	J = 6
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = J
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = K
	L = 7
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	Fn8869(m, b+592, b+96, b+80, b+64)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+592))
	N = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(N)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = bo
	if uint32(base.I32_wrap_i64(N)) < 3 {
		goto i
	}
	Fn10056(m, d)
	a = m.M
i:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bh
	Fn10157(m, b+592, b+48, 124568, 2101416)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = P
	Q = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = Q
	R = 6
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = R
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = S
	T = 7
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	Fn8869(m, b+592, b+32, b+16, b)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bp = *(*float64)(unsafe.Add(a, uint32(b)+592))
	U = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(U)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = bp
	if uint32(base.I32_wrap_i64(U)) < 3 {
		goto j
	}
	Fn10056(m, d)
	a = m.M
j:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
	m.G0 = b + 2752
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(n)
	goto d
e:
	Fn10017(m, 42, 96824)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(p)
	goto g
}
func Fn1590(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var K, b, L, N, f, g, h, O, P, Q, o, R, r, S, T, e int32
	var i, U, d, s, V, W, X, Y, Z, aa, j, ab, ac, ad, t, ae int32
	var af, ag, u, v, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var at, au, av, aw, ax, ay, az int32
	var c, p, aA, aB, aC, aD, w, aE, aF, aG, aH, aI, aJ, aK, aL, aM int64
	var aN, x, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, y, z, A, B int64
	var aY, q, C, D, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, E, a9 int64
	var ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, F, bl, bm, bn, bo int64
	var bp, k, bq, l, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC int64
	var bD, bE, bF, bG, bH, bI, bJ int64
	var bK, bL, bM, bN, G, H, n, bO, I, bP, bQ, J, bR, bS, bT float64
	K = m.G0
	b = K - 2864
	m.G0 = b
	if 33030144 <= uint32(b+816) {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(L-(b+816)) < 131073 {
		goto b
	}
	Fn8678(m, b+816)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c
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
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	g = Fn10114(m, l1, 1)
	a = m.M
	h = f + g
	bK = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = bK
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(p)
	if uint32(base.I32_wrap_i64(p)) < 3 {
		goto k
	}
	Fn10056(m, g)
	a = m.M
k:
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aB
	Fn10157(m, b+800, b+536, 743256, 5838864)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aD
	P = Fn10129(m, b+520, 683032, 8)
	a = m.M
	if P == 0 {
		goto l
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	o = f + Q
	bL = *(*float64)(unsafe.Add(a, uint32(o)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = bL
	w = int64(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = w
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	r = f + R
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[18]))))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aE
	bM = *(*float64)(unsafe.Add(a, uint32(r)+uint32(_consts[19])))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = bM
	aF = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = w
	Fn10157(m, b+720, b+504, 80, 5838936)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aH
	Fn10157(m, b+704, b+488, 368, 5839008)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aJ
	e = b + 624
	i = b + 472
	U = m.G0
	d = U - 48
	m.G0 = d
	s = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if s == 6 {
		goto m
	}
	if s != 33 {
		goto n
	}
	aK = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aL
	Fn8721(m, d+32, d+16)
	a = m.M
	aM = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = aN
	Fn8779(m, e, d)
	a = m.M
c:
	m.G0 = d + 48
	x = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if 1 < uint64(x+-1) {
		goto o
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+624))
	H = float64(0)
	if base.F64_gt(G, H)|base.F64_lt(G, H) == 1 {
		goto d
	}
e:
	Fn10017(m, 42, 243456)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
l:
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = a4
	ad = 0
	t = *(*int32)(unsafe.Add(a, _consts[14]))
	ae = Fn10113(m, t+7133, g)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(ae)
	af = *(*int32)(unsafe.Add(a, uint32(b)+808))
	if af == ad {
		goto p
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a8
	Fn9166(m, b+608, b+312, 726384, b+296, 5840304, 1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(u)
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 37
	v = f + u
	bP = *(*float64)(unsafe.Add(a, uint32(v)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = bP
	E = int64(*(*uint8)(unsafe.Add(a, uint32(v)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = E
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a9
	Fn10157(m, b+608, b+280, 523112, 5840376)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ba
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+608))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = bQ
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bc
	Fn10157(m, b+752, b+264, 3152, 5840448)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bk
	Fn9876(m, b+656, b+248, b+232, b+216, b+200)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+664))
	if ak != 33 {
		goto q
	}
	al = *(*int32)(unsafe.Add(a, _consts[20]))
	if al != 0 {
		J = float64(87832)
		goto r
	}
	am = Fn9365(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	J = base.F64_convert_i32_u(am)
r:
	*(*float64)(unsafe.Add(a, uint32(b)+568)) = J
	F = 6
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = F
	bl = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = F
	bn = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bn
	Fn9164(m, b+608, b+168, b+152)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
s:
	bR = *(*float64)(unsafe.Add(a, uint32(b)+608))
	if base.F64_eq(bR, float64(0)) != 0 {
		goto t
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = k
	bq = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bq
	if k == 0 {
		goto f
	}
	if k != 7 {
		goto u
	}
	bS = *(*float64)(unsafe.Add(a, uint32(b)+800))
	if base.I32_trunc_sat_f64_u(bS) == 0 {
		goto f
	}
u:
	ar = Fn10113(m, t+7134, g)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(ar)
	if base.I32_wrap_i64(k) != 32 {
		goto v
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = l
	br = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	Fn8768(m, b+608, b+40, b+24, b+8)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
g:
	bT = *(*float64)(unsafe.Add(a, uint32(b)+608))
	bD = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bD
	*(*float64)(unsafe.Add(a, uint32(l0))) = bT
w:
	m.G0 = b + 2864
	return
m:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	bN = *(*float64)(unsafe.Add(a, uint32(i)))
	W = *(*int32)(unsafe.Add(a, uint32(V+base.I32_trunc_sat_f64_u(bN))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[21]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(X)>>4) & 1)
	goto c
n:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto c
d:
	Fn9120(m, b+688, 2)
	a = m.M
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aR
	Fn10157(m, b+672, b+440, 376, 5839080)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aV
	Fn9306(m, b+608, b+424, b+408)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aX
	j = b + 392
	y = *(*int64)(unsafe.Add(a, uint32(j)+8))
	z = y + -1
	if 3 < uint64(z) {
		goto h
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto x
	}
	A = *(*int64)(unsafe.Add(a, uint32(j)))
	if 18444492273895866367 < uint64(A) {
		goto y
	}
	B = A
z:
	q = B
i:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = q
	C = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = D
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = D
	Fn9895(m, b+592, b+376, b+360, b+344, 1, b+584)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a2
	Fn10015(m, b+328)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if x == 0 {
		goto e
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aP
	Y = Fn10003(m, b+456)
	a = m.M
	if Y == 0 {
		goto e
	}
	goto d
j:
	q = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(I)) | -2251799813685248
	goto i
h:
	bO = *(*float64)(unsafe.Add(a, uint32(j)))
	I = bO
	goto j
x:
	n = *(*float64)(unsafe.Add(a, uint32(j)))
	if base.F64_ge(n, float64(0)) == 0 {
		goto A
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		I = n
		goto j
	}
A:
	aY = Fn9997(m, n)
	a = m.M
	q = aY
	goto i
y:
	B = 9221120237041090560
	goto z
B:
	Fn10017(m, 42, 96824)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 97192)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn10017(m, 42, 96824)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bp
	ap = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn9034(m, b+608, b+184, 32, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto s
t:
	if p&4294967295 == 0 {
		goto B
	}
	bE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bH
	Fn9166(m, b+608, b+136, 3152, b+120, 5840592, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bJ
	goto w
v:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bw
	Fn10157(m, b+640, b+104, 54560, 6312336)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bC
	Fn9870(m, b+608, b+88, b+72, b+56)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn1800(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var am, b, an, ao, ap, r, c, d, aq, e, n, ar, s, t, u, as int32
	var at, au, v, f, av, g, o, aw, w, x, y, ax, ay, z, h, az int32
	var i, p, aA, A, B, C, aB, aC, aD, aE, aF, aG, aH, D, j, aI int32
	var k, q, aJ, E, F, G, aK, aL, aM, aN, aO int32
	var l, aP, aQ, aR, aS, aT, aU, aV, aW, H, I, J, K, aX, aY, L int64
	var aZ, a0, a1, a2, a3, a4, N, O, P, Q, a5, a6, a7, a8, a9, ba int64
	var bb, bc, R, S, T, U, bd, be, V, bf, bg, bh, bi, W, X, bj int64
	var bk, Y, bl, bm, bn, bo, bp, bq, br, bs, Z, aa, bt, bu, ab, bv int64
	var bw, bx, by, ac, ad, bz, bA int64
	var bB, bC, ae, af, bD, bE, bF, bG, ag, ah, ai, aj, bH, bI, ak, al float64
	am = m.G0
	b = am - 2688
	m.G0 = b
	if 33030144 <= uint32(b+640) {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(an-(b+640)) < 131073 {
		goto f
	}
	Fn8678(m, b+640)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
f:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = l
	aP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aQ
	Fn9907(m, b+624, b+416)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aS
	r = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	bB = *(*float64)(unsafe.Add(a, uint32(l1)))
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aT == 7 {
		goto n
	}
	d = r
o:
	if d == 0 {
		e = r
		goto p
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = aq
p:
	if e == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[23])))
	if int32(uint32(n)>>16) != e {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	s = c + ar
	t = n & 65535
	u = t << 3
	aU = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aU
	bC = *(*float64)(unsafe.Add(a, uint32(s+u+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bC
q:
	H = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = I
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = J
	K = 4632655904192331776
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = H
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aX
	Fn9870(m, b+560, b+384, b+368, b+352)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if 1 < uint64(L+-1) {
		goto r
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+560))
	af = float64(0)
	if base.F64_gt(ae, af)|base.F64_lt(ae, af) == 1 {
		goto h
	}
i:
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a8
	z = 0
	bF = *(*float64)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a9 == 7 {
		goto s
	}
	h = z
t:
	if h == 0 {
		i = z
		goto u
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = az
u:
	if i == 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[24])))
	if int32(uint32(p)>>16) != i {
		goto j
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	A = c + aA
	B = p & 65535
	C = B << 3
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ba
	bG = *(*float64)(unsafe.Add(a, uint32(A+C+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bG
v:
	R = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = S
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = T
	U = 4638355772470722560
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = R
	bd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	be = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bd
	Fn9870(m, b+512, b+240, b+224, b+208)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if 1 < uint64(V+-1) {
		goto w
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+512))
	ah = float64(0)
	if base.F64_gt(ag, ah)|base.F64_lt(ag, ah) == 1 {
		goto k
	}
c:
	W = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = W
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = X
	bj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = W
	Fn9906(m, b+480, b+160, b+144)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if 1 < uint64(Y+-1) {
		goto x
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+480))
	aj = float64(0)
	if base.F64_gt(ai, aj)|base.F64_lt(ai, aj) != 1 {
		goto d
	}
y:
	bn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bo
	Fn9907(m, b+576, b+112)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	D = 0
	bH = *(*float64)(unsafe.Add(a, uint32(l1)))
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bp == 7 {
		goto z
	}
	j = D
A:
	if j == 0 {
		k = D
		goto B
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = aI
B:
	if k == 0 {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[25])))
	if int32(uint32(q)>>16) != k {
		goto l
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	E = c + aJ
	F = q & 65535
	G = F << 3
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bq
	bI = *(*float64)(unsafe.Add(a, uint32(E+G+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bI
C:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Z
	bt = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bu
	Fn9881(m, b+448, b+80, b+64)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if 1 < uint64(ab+-1) {
		goto D
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+448))
	al = float64(0)
	if base.F64_gt(ak, al)|base.F64_lt(ak, al) != 1 {
		goto b
	}
E:
	bx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = by
	Fn9907(m, b+576, b+32)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ac
	ad = 4633359591634108416
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ad
	bz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bz
	Fn9906(m, l0, b+16, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
e:
	m.G0 = b + 2688
	return
a:
	return
n:
	d = base.I32_trunc_sat_f64_u(bB)
	goto o
g:
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aW
	Fn9162(m, b+576, b+400, 264544, 3507216)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto q
h:
	v = 0
	bD = *(*float64)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a1 == 7 {
		goto F
	}
	f = v
G:
	if f == 0 {
		g = v
		goto H
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = av
H:
	if g == 0 {
		goto m
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[26])))
	if int32(uint32(o)>>16) != g {
		goto m
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	w = c + aw
	x = o & 65535
	y = x << 3
	a2 = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a2
	bE = *(*float64)(unsafe.Add(a, uint32(w+y+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bE
I:
	N = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = O
	P = 1
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = P
	Q = 4638355772470722560
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = N
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a5
	Fn9870(m, l0, b+304, b+288, b+272)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto e
r:
	if L == 0 {
		goto i
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a0
	au = Fn10003(m, b+336)
	a = m.M
	if au == 0 {
		goto i
	}
	goto h
F:
	f = base.I32_trunc_sat_f64_u(bD)
	goto G
m:
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a4
	Fn9162(m, b+576, b+320, 267832, 3507288)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto I
s:
	h = base.I32_trunc_sat_f64_u(bF)
	goto t
j:
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bc
	Fn9162(m, b+576, b+256, 267832, 3507360)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto v
k:
	bh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bi
	Fn9907(m, b+576, b+176)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto c
w:
	if V == 0 {
		goto c
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bg
	aD = Fn10003(m, b+192)
	a = m.M
	if aD == 0 {
		goto c
	}
	goto k
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto e
x:
	if Y == 0 {
		goto d
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bm
	aG = Fn10003(m, b+128)
	a = m.M
	if aG != 0 {
		goto y
	}
	goto d
z:
	j = base.I32_trunc_sat_f64_u(bH)
	goto A
l:
	br = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bs
	Fn9162(m, b+576, b+96, 304856, 3507432)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto C
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto e
D:
	if ab == 0 {
		goto b
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bw
	aM = Fn10003(m, b+48)
	a = m.M
	if aM != 0 {
		goto E
	}
	goto b
	goto b
}
func Fn3779(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aj, b, ak, al, am, A, an, ao, B, ap, d, C, f, aq, g, o int32
	var ar, D, E, F, as, at, c, G, h, au, i, p, av, H, I, J int32
	var aw, ax, ay, az, aA, K, j, aB, k, q, aC, L, N, O, aD, aE int32
	var aF, aG, P, l, aH, n, r, aI, Q, R, S, aJ, aK, aL int32
	var e, aM, aN, T, aO, aP, aQ, aR, aS, aT, aU, aV, s, t, U, V int64
	var aW, aX, aY, aZ, a0, a1, a2, a3, W, X, a4, a5, a6, a7, a8, a9 int64
	var ba, bb, bc, bd, u, be, bf, bg, bh, bi, bj, bk, bl, bm, v, w int64
	var Y, Z, bn, bo, bp, bq, x, br, bs, bt, bu, bv, bw, bx, by, bz int64
	var y, z, aa, ab, bA, bB, bC, bD, ac int64
	var ad, ae, bE, bF, bG, bH, af, ag, bI, bJ, ah, ai, bK, bL float64
	aj = m.G0
	b = aj - 2544
	m.G0 = b
	if 33030144 <= uint32(b+496) {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ak-(b+496)) < 131073 {
		goto e
	}
	Fn8678(m, b+496)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
e:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aN
	Fn10157(m, b+480, b+352, 130528, 3865560)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if 1 < uint64(T+-1) {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	ad = *(*float64)(unsafe.Add(a, uint32(b)+480))
	ae = float64(0)
	if base.F64_gt(ad, ae)|base.F64_lt(ad, ae) == 1 {
		d = A
		goto f
	}
	c = A
b:
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aZ
	G = 0
	bG = *(*float64)(unsafe.Add(a, uint32(l2)))
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a0 == 7 {
		goto n
	}
	h = G
o:
	if h == 0 {
		i = G
		goto p
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = au
p:
	if i == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[27])))
	if int32(uint32(p)>>16) != i {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	H = c + av
	I = p & 65535
	J = I << 3
	a1 = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a1
	bH = *(*float64)(unsafe.Add(a, uint32(H+J+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = bH
q:
	W = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = W
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a5
	Fn10157(m, b+432, b+240, 130592, 3865776)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	ba = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a8
	Fn9870(m, b+416, b+224, b+208, b+192)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bd
	Fn10157(m, b+416, b+176, 130528, 3865848)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = u
	be = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = be
	if 1 < uint64(u+-1) {
		goto r
	}
	af = *(*float64)(unsafe.Add(a, uint32(b)+480))
	ag = float64(0)
	if base.F64_gt(af, ag)|base.F64_lt(af, ag) == 1 {
		goto h
	}
c:
	bp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bq
	Fn10157(m, b+416, b+80, 128088, 3865992)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = x
	br = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = br
	if 1 < uint64(x+-1) {
		goto s
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+480))
	ai = float64(0)
	if base.F64_gt(ah, ai)|base.F64_lt(ah, ai) == 1 {
		goto i
	}
d:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aL == 0 {
		goto t
	}
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bD
u:
	m.G0 = b + 2544
	return
a:
	return
f:
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aR
	C = 0
	bE = *(*float64)(unsafe.Add(a, uint32(l2)))
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aS == 7 {
		goto v
	}
	f = C
w:
	if f == 0 {
		g = C
		goto x
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(d+f)+6)))
	g = aq
x:
	if g == 0 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(d+g<<2&28)+uint32(_consts[28])))
	if int32(uint32(o)>>16) != g {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d+f)+12))
	D = d + ar
	E = o & 65535
	F = E << 3
	aT = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aT
	bF = *(*float64)(unsafe.Add(a, uint32(D+F+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = bF
y:
	s = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = s
	U = 4636103972657037312
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = U
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = t
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = U
	Fn9870(m, b+416, b+304, b+288, b+272)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	c = d
	goto b
m:
	if T == 0 {
		an = *(*int32)(unsafe.Add(a, _consts[1]))
		c = an
		goto b
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aP
	ao = 0
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	ap = Fn10003(m, b+336)
	a = m.M
	if ap == ao {
		c = B
		goto b
	}
	d = B
	goto f
v:
	f = base.I32_trunc_sat_f64_u(bE)
	goto w
j:
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aV
	Fn9162(m, b+416, b+320, 444056, 3865632)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto y
n:
	h = base.I32_trunc_sat_f64_u(bG)
	goto o
g:
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a3
	Fn9162(m, b+416, b+256, 443768, 3865704)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto q
h:
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bi
	K = 0
	bI = *(*float64)(unsafe.Add(a, uint32(l2)))
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bj == 7 {
		goto z
	}
	j = K
A:
	if j == 0 {
		k = K
		goto B
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = aB
B:
	if k == 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[29])))
	if int32(uint32(q)>>16) != k {
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	L = c + aC
	N = q & 65535
	O = N << 3
	bk = int64(*(*uint8)(unsafe.Add(a, uint32(L+N+O&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bk
	bJ = *(*float64)(unsafe.Add(a, uint32(L+O+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = bJ
C:
	v = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = v
	Y = 4636244710145392640
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = Y
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = w
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Y
	Fn9870(m, b+416, b+128, b+112, b+96)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto c
r:
	if u == 0 {
		goto c
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bg
	aA = Fn10003(m, b+160)
	a = m.M
	if aA == 0 {
		goto c
	}
	goto h
z:
	j = base.I32_trunc_sat_f64_u(bI)
	goto A
k:
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bm
	Fn9162(m, b+416, b+144, 444056, 3865920)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto C
i:
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bv
	P = 0
	bK = *(*float64)(unsafe.Add(a, uint32(l2)))
	bw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bw == 7 {
		goto D
	}
	l = P
E:
	if l == 0 {
		n = P
		goto F
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = aH
F:
	if n == 0 {
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[30])))
	if int32(uint32(r)>>16) != n {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	Q = c + aI
	R = r & 65535
	S = R << 3
	bx = int64(*(*uint8)(unsafe.Add(a, uint32(Q+R+S&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bx
	bL = *(*float64)(unsafe.Add(a, uint32(Q+S+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = bL
G:
	y = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = y
	aa = 4634063279075885056
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aa
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(b))) = aa
	Fn9870(m, b+416, b+32, b+16, b)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto d
s:
	if x == 0 {
		goto d
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bt
	aG = Fn10003(m, b+64)
	a = m.M
	if aG == 0 {
		goto d
	}
	goto i
D:
	l = base.I32_trunc_sat_f64_u(bK)
	goto E
l:
	by = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bz
	Fn9162(m, b+416, b+48, 444056, 3866064)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto G
t:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto u
}
func Fn3887(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var X, b, Y, Z, d, g, e, h, v, n, aa, w, x, y, ab, ac int32
	var ad, ae, af, ag, ah, f, z, o, ai, A, B, C, p, D, aj, ak int32
	var q, al, am, i, j, E, an, ao, ap, r, F, aq, ar, as, at, au int32
	var c, G, H, av, aw, I, ax, ay, az, aA, aB, aC, J, K, L, N int64
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, O, P, aP, aQ int64
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, Q, a1, a2, a3, a4, a5 int64
	var k, a6, a7, R, a8, a9, ba, S, bb, bc, bd, be, bf, bg, bh, bi int64
	var bj, bk, bl, bm, bn, bo, bp, bq, l, br, bs, bt, bu, bv, bw, T int64
	var bx, by, s, U, bz, t, V, W, u, bA float64
	X = m.G0
	b = X - 2832
	m.G0 = b
	if 33030144 <= uint32(b+768) {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(Y-(b+768)) < 131073 {
		goto c
	}
	Fn8678(m, b+768)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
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
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	g = Fn10114(m, l1, 2)
	a = m.M
	e = d + g
	bx = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = bx
	G = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(G)
	if uint32(base.I32_wrap_i64(G)) < 3 {
		goto i
	}
	Fn10056(m, g)
	a = m.M
i:
	by = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = by
	H = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(H)
	if uint32(base.I32_wrap_i64(H)) < 3 {
		goto j
	}
	Fn10056(m, g)
	a = m.M
j:
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	v = d + h
	n = int32(*(*uint8)(unsafe.Add(a, uint32(v)+32)))
	s = *(*float64)(unsafe.Add(a, uint32(v)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = base.I64_extend_i32_u(n) & 255
	if 1 < uint32((n+-1)&255) {
		goto k
	}
	U = float64(0)
	if base.F64_gt(s, U)|base.F64_lt(s, U) == 1 {
		x = h
		goto d
	}
	f = h
e:
	z = d + f
	o = int32(*(*uint8)(unsafe.Add(a, uint32(z)+48)))
	t = *(*float64)(unsafe.Add(a, uint32(z)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = base.I64_extend_i32_u(o) & 255
	if 1 < uint32((o+-1)&255) {
		goto l
	}
	V = float64(0)
	if base.F64_gt(t, V)|base.F64_lt(t, V) == 1 {
		B = f
		goto f
	}
	r = f
g:
	F = d + r
	S = int64(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = S
	bA = *(*float64)(unsafe.Add(a, uint32(F)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bA
	if S != 6 {
		goto m
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bg
	Fn8974(m, b+704, b+80, b+64, b+48)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
n:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = l
	br = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	bt = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b))) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bu
	Fn9870(m, b+2816, b+32, b+16, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
b:
	au = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if au == 0 {
		goto o
	}
	bv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bw
p:
	m.G0 = b + 2832
	return
a:
	return
d:
	y = d + x
	I = int64(*(*uint8)(unsafe.Add(a, uint32(y)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = I
	bz = *(*float64)(unsafe.Add(a, uint32(y)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = bz
	if I != 6 {
		goto q
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aC
	Fn8974(m, b+736, b+480, b+464, b+448)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
r:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+744))
	if ae != 32 {
		goto s
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aO
	Fn8768(m, b+720, b+352, b+336, b+320)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
k:
	if n&255 == 0 {
		f = h
		goto e
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aw
	aa = Fn10003(m, b+576)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if aa == 0 {
		f = w
		goto e
	}
	x = w
	goto d
q:
	J = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = J
	Fn10157(m, b+704, b+560, 26152, 6243504)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = L
	aD = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aI
	Fn9876(m, b+736, b+544, b+528, b+512, b+496)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto r
s:
	O = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = O
	Fn10157(m, b+688, b+432, 54560, 6243576)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aW
	Fn9876(m, b+720, b+416, b+400, b+384, b+368)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
f:
	C = d + B
	p = int32(*(*uint8)(unsafe.Add(a, uint32(C)+48)))
	W = *(*float64)(unsafe.Add(a, uint32(C)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = base.I64_extend_i32_u(p)
	if p == 0 {
		goto h
	}
	if p != 7 {
		goto t
	}
	if base.I32_trunc_sat_f64_u(W) == 0 {
		goto h
	}
t:
	D = 0
	aj = *(*int32)(unsafe.Add(a, _consts[14]))
	ak = Fn10113(m, aj+4089, g)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(ak)
	q = Fn10106(m, D, 3)
	a = m.M
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a0
	Fn10109(m, q, D, b+288)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+q))) = 1
	u = base.F64_convert_i32_u(q)
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = u
	Q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Q
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a3
	Fn9212(m, b+2816, b+272, b+256)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	i = Fn10049(m, am, 72)
	a = m.M
	j = d + i
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = i + 16
	E = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a5
	Fn10109(m, i, E, b+240)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(i)
	k = 72
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a7
	Fn9301(m, b+2816, b+224, b+208)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = u
	R = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = R
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ba
	Fn9928(m, b+2816, b+192, b+176)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
l:
	if o&255 == 0 {
		r = f
		goto g
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aY
	ai = Fn10003(m, b+304)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if ai == 0 {
		r = A
		goto g
	}
	B = A
	goto f
h:
	Fn10017(m, 42, 97192)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bi
	Fn10157(m, b+672, b+160, 26152, 6243648)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bq
	Fn9876(m, b+704, b+144, b+128, b+112, b+96)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto n
o:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	goto p
}
func Fn4581(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64) {
	a := m.M
	var J, b, K, L, N, O, P, Q, R, S, T, U, V, W, q, d int32
	var X, Y, i, Z, e, f, r, aa, ab, ac, ad, ae, g, af, ag, ah int32
	var ai, aj, ak, al, am int32
	var c, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, s int64
	var t, u, v, j, k, w, aB, x, aC, y, aD, aE, aF, aG, aH, aI int64
	var aJ, aK, aL, z, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int64
	var A, B, aY, aZ, a0, a1, h, l, a2, a3, a4, C, D, a5, a6, a7 int64
	var E, a8, a9, F, ba, bb, bc, bd, be, bf, G int64
	var bg, n, bh, bi, bj, H, I, bk, o, p, bl, bm float64
	J = m.G0
	b = J - 2768
	m.G0 = b
	if 33030144 <= uint32(b+720) {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(K-(b+720)) < 131073 {
		goto c
	}
	Fn8678(m, b+720)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
c:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ao
	Fn10157(m, b+704, b+496, 183536, 4986672)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aq
	Fn10157(m, b+544, b+480, 368, 4986744)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if P != 7 {
		goto i
	}
	bg = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if base.I32_trunc_sat_f64_u(bg) == 0 {
		goto d
	}
i:
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = as
	Fn10157(m, b+688, b+464, 183536, 4986816)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = au
	Fn10157(m, b+672, b+448, 368, 4986888)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aw
	Fn10157(m, b+656, b+432, 139696, 4986960)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ay
	T = Fn10129(m, b+416, 469880, 5)
	a = m.M
	if T == 0 {
		goto d
	}
	if base.F64_ne(l4, float64(1)) != 0 {
		goto b
	}
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aA
	Fn10157(m, b+544, b+400, 183536, 4987032)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = s
	Fn10157(m, b+544, b+384, 368, 4987104)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = u
	Fn10157(m, b+544, b+368, 3152, 4987176)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 37
	n = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = n
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	d = q + l1
	w = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	bh = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = w
	aB = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = j
	Fn9900(m, b+624, b+352, b+336)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = x
	aC = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aC
	if base.I32_wrap_i64(x) != 0 {
		goto e
	}
	bi = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.I32_trunc_sat_f64_u(bi) != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = n
	y = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	bj = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = y
	aD = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aH
	Fn9901(m, b+544, b+208, b+192, b+176)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
b:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	m.G0 = b + 2768
	return
a:
	return
f:
	Fn10017(m, 42, 97192)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if base.F64_ne(l4, float64(0)) != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 37
	I = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = I
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	g = ae + l1
	aV = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aV
	bk = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = bk
	aW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aX
	Fn10157(m, b+544, b+160, 183536, 4987248)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = A
	Fn10157(m, b+608, b+144, 111736, 4987320)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a1
	Fn9900(m, b+544, b+128, b+112)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if h == 0 {
		goto j
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if h != 7 {
		p = o
		l = h
		goto g
	}
	if base.I32_trunc_sat_f64_u(o) != 0 {
		p = o
		l = h
		goto g
	}
j:
	p = float64(0)
	l = 1
g:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = p
	a2 = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	bl = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a4
	Fn10157(m, b+544, b+96, 183536, 4987392)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	Fn10157(m, b+544, b+80, 111736, 4987464)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if a7 != 1 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 1
	bm = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_add(bm, float64(1))
h:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b))) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bf
	Fn9901(m, b+544, b+32, b+16, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
e:
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = n
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	H = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = base.I64_extend_i32_u(i)
	if i == 0 {
		goto f
	}
	if i != 7 {
		goto l
	}
	if base.I32_trunc_sat_f64_u(H) == 0 {
		goto f
	}
l:
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	e = Fn10049(m, Z, 72)
	a = m.M
	f = q + e
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e + 16
	r = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	aI = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aJ
	Fn10109(m, e, r, b+320)
	a = m.M
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aL
	Fn10109(m, e, 1, b+304)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(e)
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = z
	aM = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aM
	Fn8761(m, b+592, b+288)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	aN = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aO
	Fn3499(m, b+576, ab, b+272)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aU
	Fn9901(m, b+544, b+256, b+240, b+224)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
k:
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = E
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a9
	F = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	Fn9558(m, b+592, b+64, b+48)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn5608(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var J, b, K, L, N, O, P, Q, R, S, T, r, U, V, W, s int32
	var X, Y, Z, g, k, aa, ab, t, f, ac, u, ad, ae, af, ag, ah int32
	var ai, aj, ak, v, d, w, x, al, am, an, ao int32
	var c, ap, aq, ar, as, at, au, av, aw, e, ax, ay, az, aA, h, l int64
	var aB, aC, n, o, y, aD, aE, z, A, aF, aG, aH, aI, aJ, aK, B int64
	var C, D, aL, E, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int64
	var aY, aZ, a0, a1, a2, i, a3, a4, a5, p, F, a6, a7, a8, a9, ba int64
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, G int64
	var H, bl, bm, bn, j, I, bo, q, bp float64
	_, _ = R, T
	J = m.G0
	b = J - 2880
	m.G0 = b
	if 33030144 <= uint32(b+816) {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(K-(b+816)) < 131073 {
		goto c
	}
	Fn8678(m, b+816)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
c:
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
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	ap = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aq
	Fn10157(m, b+784, b+512, 183536, 5031672)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = as
	Fn10157(m, b+768, b+496, 111736, 5031744)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aw
	Fn9900(m, b+752, b+480, b+464)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, _consts[14]))
	R = Fn10113(m, Q+8386, l1)
	a = m.M
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	ax = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aA
	Fn5610(m, b+800, b+448, l1, b+432, b+416, b+400)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	H = *(*float64)(unsafe.Add(a, uint32(b)+800))
	h = *(*int64)(unsafe.Add(a, uint32(b)+808))
	T = base.B2i32(h == 0)
	if h == 0 {
		goto h
	}
	r = base.I32_trunc_sat_f64_u(H)
	if h != 7 {
		goto d
	}
	if r != 0 {
		goto d
	}
h:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = l
	U = Fn10129(m, b+352, 666768, 3)
	a = m.M
	if U != 0 {
		goto e
	}
	if h == 0 {
		goto i
	}
	s = base.I32_trunc_sat_f64_u(H)
j:
	if h != 7 {
		goto f
	}
	if s != 0 {
		goto f
	}
i:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = y
k:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aG
	Y = Fn10129(m, b+320, 666728, 8)
	a = m.M
	if Y == 0 {
		goto l
	}
e:
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aK
	Fn10157(m, b+2864, b+304, 593312, 5031960)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = C
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	k = g + l1
	bl = *(*float64)(unsafe.Add(a, uint32(k)+1096))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = B
	D = int64(*(*uint8)(unsafe.Add(a, uint32(k)+1104)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = D
	aL = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aL
	Fn10157(m, b+688, b+288, 465008, 5032032)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	bm = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[31])))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[32]))))
	t = 3
	Fn9120(m, b+672, t)
	a = m.M
	bn = *(*float64)(unsafe.Add(a, uint32(b)+672))
	f = g + base.I32_trunc_sat_f64_u(bn)
	ac = 50115
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(ac)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(ab)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4693980203158863872
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 4693980271878340608
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = bm
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(t)
	u = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[33])))
	if u != 0 {
		goto m
	}
	ad = Fn10115(m, 668240)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(ad)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = E
	aM = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aO
	Fn9394(m, b+2864, b+272, 2425416, b+256)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
n:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aU
	Fn9870(m, b+656, b+240, b+224, b+208)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aW
	Fn10157(m, b+640, b+192, 593496, 5032104)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aY
	Fn10157(m, b+624, b+176, 139696, 5032176)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a0
	ai = Fn10129(m, b+160, 666728, 8)
	a = m.M
	if ai == 0 {
		goto b
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a2
	Fn10157(m, b+2864, b+144, 128032, 5032248)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+2864))
	i = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = j
	if 1 < uint64(i+-1) {
		goto o
	}
	I = float64(0)
	if base.F64_gt(j, I)|base.F64_lt(j, I) != 1 {
		goto b
	}
	q = j
	p = i
g:
	v = 3
	Fn9120(m, b+608, v)
	a = m.M
	bp = *(*float64)(unsafe.Add(a, uint32(b)+608))
	d = g + base.I32_trunc_sat_f64_u(bp)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(p)
	w = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(w)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 4693987693581828096
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(v)
	x = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[34])))
	if x != 0 {
		goto p
	}
	al = Fn10115(m, 668320)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(al)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a8
	Fn9394(m, b+2864, b+112, 2425488, b+96)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
q:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = be
	Fn9870(m, b+592, b+80, b+64, b+48)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b))) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bk
	Fn9870(m, b+2864, b+32, b+16, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
l:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	m.G0 = b + 2880
	return
a:
	return
f:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aE
	Fn10157(m, b+2864, b+336, 139696, 5031888)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = z
	goto k
d:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aC
	Fn10157(m, b+2864, b+384, 139696, 5031816)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = n
	W = Fn10129(m, b+368, 666768, 3)
	a = m.M
	if W != 0 {
		goto e
	}
	s = r
	goto j
m:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(u)
	goto n
b:
	a5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	bo = *(*float64)(unsafe.Add(a, uint32(l5)))
	q = bo
	p = a5
	goto g
o:
	if i == 0 {
		goto b
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a4
	ak = Fn10003(m, b+128)
	a = m.M
	if ak != 0 {
		q = j
		p = i
		goto g
	}
	goto b
p:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(x)
	goto q
}
func Fn5680(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var O, b, P, Q, k, c, R, S, T, U, V, W, X, n, d, o int32
	var Y, Z, aa, ab, ac, ad, ae, af, ag, ah int32
	var e, p, q, ai, aj, ak, al, r, am, an, ao, ap, aq, ar, as, at int64
	var au, av, s, t, h, aw, ax, ay, az, l, aA, u, aB, v, w, f int64
	var x, aC, y, z, g, A, aD, aE, B, aF, aG, aH, aI, aJ, aK, aL int64
	var aM, aN, C, aO, aP, D, E, i, aQ, aR, aS, aT, F, G, H, I int64
	var aU, aV, aW, aX, J, K, j, aY, aZ, a0, a1, a2, a3 int64
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, L, N, bh float64
	var bi, bj, bk float64
	O = m.G0
	b = O - 2896
	m.G0 = b
	if 33030144 <= uint32(b+848) {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(P-(b+848)) < 131073 {
		goto d
	}
	Fn8678(m, b+848)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = e
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	c = k + l1
	a4 = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = a4
	p = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = p
	q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))))
	a5 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = p
	ai = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = q
	al = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aj
	Fn9876(m, b+832, b+544, b+528, b+512, b+496)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if r == 0 {
		goto e
	}
	if r != 7 {
		goto g
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+832))
	if base.I32_trunc_sat_f64_u(a6) == 0 {
		goto e
	}
g:
	am = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = an
	Fn10157(m, b+784, b+480, 111736, 5859456)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ar
	Fn10157(m, b+768, b+464, 139696, 5859528)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+776))
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+768))
	Fn10157(m, b+720, b+448, 622176, 5859600)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+728))
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+720))
	a9 = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = a9
	s = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = s
	t = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = t
	ba = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = s
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = h
	aw = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = h
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = t
	az = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = az
	Fn9876(m, b+720, b+432, b+416, b+400, b+384)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = l
	aA = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aA
	if l == 0 {
		goto f
	}
	if l != 7 {
		goto h
	}
	bb = *(*float64)(unsafe.Add(a, uint32(b)+784))
	if base.I32_trunc_sat_f64_u(bb) == 0 {
		goto f
	}
h:
	u = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = u
	aB = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aB
	v = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = v
	w = 6
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = w
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = f
	x = 7
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = f
	bc = *(*float64)(unsafe.Add(a, uint32(l3)))
	bd = *(*float64)(unsafe.Add(a, uint32(l0)))
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	Fn8869(m, b+720, b+368, b+352, b+336)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	y = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = y
	z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = z
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = g
	A = 7
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = g
	be = *(*float64)(unsafe.Add(a, uint32(b)+720))
	aD = *(*int64)(unsafe.Add(a, uint32(b)+728))
	Fn8869(m, b+720, b+320, b+304, b+288)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	bf = *(*float64)(unsafe.Add(a, uint32(b)+720))
	aE = *(*int64)(unsafe.Add(a, uint32(b)+728))
	n = 6
	Fn9120(m, b+752, n)
	a = m.M
	bg = *(*float64)(unsafe.Add(a, uint32(b)+752))
	d = k + base.I32_trunc_sat_f64_u(bg)
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(aD)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(au)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(av)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(aC)
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(aE)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = bd
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = a7
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = a8
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = bc
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = be
	*(*float64)(unsafe.Add(a, uint32(d)+64)) = bf
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(n)
	o = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[39])))
	if o != 0 {
		goto i
	}
	Y = Fn10115(m, 842192)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(Y)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = B
	aF = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aH
	Fn9394(m, b+720, b+272, 2538744, b+256)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
j:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	aL = *(*int64)(unsafe.Add(a, uint32(l0)))
	aM = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aK
	Fn9901(m, b+720, b+240, b+224, b+208)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(C+-1) {
		goto k
	}
	L = *(*float64)(unsafe.Add(a, uint32(l4)))
	N = float64(0)
	if base.F64_gt(L, N)|base.F64_lt(L, N) == 1 {
		goto b
	}
c:
	m.G0 = b + 2896
	return
a:
	return
f:
	Fn10017(m, 42, 97192)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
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
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(o)
	goto j
b:
	bh = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = bh
	D = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = D
	E = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[40]))))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = E
	bi = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[41])))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = bi
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = E
	aT = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aT
	Fn9876(m, b+720, b+176, b+160, b+144, b+128)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = F
	Fn10157(m, b+720, b+112, 633880, 5859672)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = I
	aU = int64(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aU
	bj = *(*float64)(unsafe.Add(a, uint32(c)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = bj
	aV = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))))
	bk = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = H
	aW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aX
	Fn5678(m, b+720, b+96, b+80)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = K
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	aY = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	Fn9933(m, b+720, b+64, b+48, b+32, b+16, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto c
k:
	if C == 0 {
		goto c
	}
	aO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aP
	ab = Fn10003(m, b+192)
	a = m.M
	if ab == 0 {
		goto c
	}
	goto b
	goto b
}
func Fn5828(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var p, a, q, r, g, h, s, t, i, u, v, w, j, x, y, z int32
	var A, B, C, D, E, F, G, H int32
	var c, k, I, J, K, L, N, f, O, P, Q, R, S, T, U, V int64
	var d, W, X, Y, Z, aa, ab, ac, ad, l, ae, af, ag, ah, ai, aj int64
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, av, e, aw, ax, ay int64
	var az, aA, aB, aC, aD int64
	var aE, aF, aG, n, o float64
	p = m.G0
	a = p - 2592
	m.G0 = a
	if 33030144 <= uint32(a+544) {
		goto d
	}
	q = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(q-(a+544)) < 131073 {
		goto d
	}
	Fn8678(m, a+544)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	c = 0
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
	g = *(*int32)(unsafe.Add(b, _consts[1]))
	h = g + l1
	k = int64(*(*uint8)(unsafe.Add(b, uint32(h)+1120)))
	aE = *(*float64)(unsafe.Add(b, uint32(h)+1112))
	*(*float64)(unsafe.Add(b, uint32(a)+416)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = k
	I = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = I
	J = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = k
	Fn9164(m, a+432, a+352, a+336)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	aF = *(*float64)(unsafe.Add(b, uint32(a)+432))
	if base.F64_eq(aF, float64(0)) != 0 {
		goto h
	}
	L = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = L
	N = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = N
	Fn10157(m, a+528, a+320, 243488, 5384184)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+536))
	if f == 0 {
		goto e
	}
	aG = *(*float64)(unsafe.Add(b, uint32(a)+528))
	i = base.I32_trunc_sat_f64_u(aG)
	if f != 7 {
		goto i
	}
	if i == 0 {
		goto e
	}
i:
	u = 0
	v = *(*int32)(unsafe.Add(b, _consts[14]))
	w = Fn10113(m, v+8512, u)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+512)) = base.F64_convert_i32_u(w)
	j = base.I32_wrap_i64(f)
	if j == 81 {
		goto j
	}
	if j != 72 {
		goto k
	}
	x = *(*int32)(unsafe.Add(b, uint32(g+i)+12))
	if x == 0 {
		goto l
	}
	O = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = P
	Fn10157(m, a+464, a+160, 266656, 5384328)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = V
	Fn9870(m, a+480, a+144, a+128, a+112)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
m:
	aa = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = ab
f:
	aC = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(l0))) = aD
n:
	m.G0 = a + 2592
	return
a:
	return
g:
	aA = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = aB
	goto f
b:
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = e
	aw = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = e
	Fn9629(m, a+480, a+208, a+192, a+176)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto g
e:
	Fn10017(m, 42, 97192)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	goto n
k:
	ao = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ap
	Fn10157(m, a+448, a+48, 266656, 6286992)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a))) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = av
	Fn9870(m, a+496, a+32, a+16, a)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto f
j:
	ac = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = ad
	Fn8778(m, a+384, a+304)
	b = m.M
	l = *(*int64)(unsafe.Add(b, uint32(a)+392))
	if 1 < uint64(l+-1) {
		goto o
	}
	n = *(*float64)(unsafe.Add(b, uint32(a)+384))
	o = float64(0)
	if base.F64_gt(n, o)|base.F64_lt(n, o) == 1 {
		goto c
	}
	goto b
l:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = d
	W = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	Fn9195(m, a+480, a+96, a+80, a+64)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto m
c:
	ag = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = ah
	Fn10157(m, a+464, a+272, 266656, 5384400)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = an
	Fn9870(m, a+480, a+256, a+240, a+224)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto g
o:
	if l == 0 {
		goto b
	}
	ae = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = af
	B = Fn10003(m, a+288)
	b = m.M
	if B == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn6092(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var D, b, E, F, G, H, I, J, K, L, N, O, P, j, Q, R int32
	var S, k, T, l, U, V, W, X, e, g, n, Y, Z, aa, ab, ac int32
	var ad, o, ae, af, f, h, ag, d int32
	var c, ah, ai, p, q, r, aj, ak, al, am, an, ao, ap, aq, s, ar int64
	var as, i, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int64
	var aH, t, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, u, aT, aU int64
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int64
	var bb, bc, bd, be, bf, bg, bh, bi, v, bj, bk, bl, bm, bn, bo, bp int64
	var bq, br, bs, bt int64
	var bu, w, x, y, z, A, bv, B, C float64
	D = m.G0
	b = D - 2816
	m.G0 = b
	if 33030144 <= uint32(b+768) {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(E-(b+768)) < 131073 {
		goto f
	}
	Fn8678(m, b+768)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
f:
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
	G = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if G != 72 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 1
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	bu = *(*float64)(unsafe.Add(a, uint32(l2)))
	I = *(*int32)(unsafe.Add(a, uint32(H+base.I32_trunc_sat_f64_u(bu))))
	w = base.F64_convert_i32_u(I)
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = w
	y = w
l:
	if base.F64_eq(y, float64(1)) != 0 {
		goto g
	}
h:
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = i
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = at
	if i == 0 {
		goto m
	}
	bv = *(*float64)(unsafe.Add(a, uint32(b)+752))
	j = base.I32_trunc_sat_f64_u(bv)
	if i != 7 {
		goto i
	}
	if j != 0 {
		goto i
	}
m:
	Fn10017(m, 42, 97192)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	bs = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bt
	m.G0 = b + 2816
	return
g:
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = q
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = r
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	Fn9878(m, b+736, b+64, b+48)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+744))
	if L != 5 {
		goto n
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = am
	Fn6090(m, b+608, b+32)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ao
n:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	Fn9896(m, b+720, b+16)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if 1 < uint64(s+-1) {
		goto o
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+720))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) != 1 {
		goto c
	}
	d = b + 720
	goto b
p:
	if base.I32_wrap_i64(p) != 1 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(x) != 1 {
		goto h
	}
	goto g
k:
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ai
	Fn9872(m, b+752, b+544)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+752))
	p = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if p != 1 {
		goto p
	}
	y = x
	goto l
c:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = 4694351975528005632
	d = b + 720
	goto b
o:
	if s == 0 {
		goto c
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b))) = as
	P = Fn10003(m, b)
	a = m.M
	if P == 0 {
		goto c
	}
	d = b + 720
	goto b
i:
	R = *(*int32)(unsafe.Add(a, _consts[14]))
	S = Fn10113(m, R+7560, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 6
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(S)
	k = base.I32_wrap_i64(i)
	if k == 81 {
		goto q
	}
	if k != 72 {
		goto r
	}
	T = 0
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	U = *(*int32)(unsafe.Add(a, uint32(l+j)+12))
	if U == T {
		goto s
	}
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = av
	Fn10157(m, b+656, b+320, 221528, 5436816)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	aA = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ay
	Fn9876(m, b+672, b+304, b+288, b+272, b+256)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
t:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aQ
	d = b + 688
	goto b
j:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = br
	d = b + 688
	goto b
d:
	o = 0
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	af = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	f = Fn10049(m, af, 72)
	a = m.M
	h = ae + f
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(h))) = o
	bf = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bg
	Fn10109(m, f, o, b+416)
	a = m.M
	bh = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bi
	Fn10109(m, f, 1, b+400)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h))) = 2
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(f)
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	bl = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bj
	Fn8959(m, b+672, b+384, b+368, b+352, b+336)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto j
r:
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a6
	Fn10157(m, b+640, b+144, 221528, 6289872)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	bb = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a9
	Fn9876(m, b+688, b+128, b+112, b+96, b+80)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	d = b + 688
	goto b
q:
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aS
	Fn8778(m, b+576, b+528)
	a = m.M
	u = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if 1 < uint64(u+-1) {
		goto u
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+576))
	C = float64(0)
	if base.F64_gt(B, C)|base.F64_lt(B, C) == 1 {
		goto e
	}
	goto d
s:
	X = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	e = Fn10049(m, X, 72)
	a = m.M
	g = l + e
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e + 16
	n = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	aE = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aF
	Fn10109(m, e, n, b+240)
	a = m.M
	aG = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aH
	Fn10109(m, e, 1, b+224)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g))) = 2
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(e)
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	aK = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aI
	Fn9194(m, b+672, b+208, b+192, b+176, b+160)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto t
e:
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aW
	Fn10157(m, b+656, b+496, 221528, 5436888)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aZ
	Fn9876(m, b+672, b+480, b+464, b+448, b+432)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto j
u:
	if u == 0 {
		goto d
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aU
	Z = Fn10003(m, b+512)
	a = m.M
	if Z == 0 {
		goto d
	}
	goto e
	goto e
}
func Fn6122(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var an, b, ao, ap, w, c, d, aq, e, q, ar, x, y, z, as, at int32
	var A, f, au, g, r, av, B, C, D, aw, ax, E, h, ay, i, s int32
	var az, F, G, H, aA, aB, I, j, aC, k, t, aD, J, K, L, aE int32
	var aF, aG, N, l, aH, n, u, aI, O, P, Q, aJ, aK, R, o, aL int32
	var p, v, aM, S, T, U, aN, aO, aP, aQ int32
	var V, aR, aS, aT, aU, aV, aW, W, X, Y, Z, aX, aY, aZ, a0, a1 int64
	var a2, aa, ab, a3, a4, a5, a6, a7, a8, ac, ad, ae, af, a9, ba, bb int64
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br int64
	var bs, ag, ah, ai, aj, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, ak int64
	var al, bD, bE, bF, bG, bH, bI, am int64
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU float64
	an = m.G0
	b = an - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ao-(b+512)) < 131073 {
		goto b
	}
	Fn8678(m, b+512)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
b:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = V
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aS
	w = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	bJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aT == 7 {
		goto i
	}
	d = w
j:
	if d == 0 {
		e = w
		goto k
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = aq
k:
	if e == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[42])))
	if int32(uint32(q)>>16) != e {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	x = c + ar
	y = q & 65535
	z = y << 3
	aU = int64(*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aU
	bK = *(*float64)(unsafe.Add(a, uint32(x+z+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bK
l:
	W = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = X
	Y = 4683243884430491648
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Y
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = W
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aX
	Fn9870(m, b+448, b+368, b+352, b+336)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	A = 0
	bL = *(*float64)(unsafe.Add(a, uint32(l2)))
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aZ == 7 {
		goto m
	}
	f = A
n:
	if f == 0 {
		g = A
		goto o
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = au
o:
	if g == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[43])))
	if int32(uint32(r)>>16) != g {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	B = c + av
	C = r & 65535
	D = C << 3
	a0 = int64(*(*uint8)(unsafe.Add(a, uint32(B+C+D&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a0
	bM = *(*float64)(unsafe.Add(a, uint32(B+D+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bM
p:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aa
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a4
	Fn9881(m, b+448, b+304, b+288)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	E = 0
	bN = *(*float64)(unsafe.Add(a, uint32(l2)))
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a5 == 7 {
		goto q
	}
	h = E
r:
	if h == 0 {
		i = E
		goto s
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = ay
s:
	if i == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[44])))
	if int32(uint32(s)>>16) != i {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	F = c + az
	G = s & 65535
	H = G << 3
	a6 = int64(*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a6
	bO = *(*float64)(unsafe.Add(a, uint32(F+H+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bO
t:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ad
	ae = 4630826316843712512
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ae
	af = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ac
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a9
	Fn9870(m, b+448, b+256, b+240, b+224)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	I = 0
	bP = *(*float64)(unsafe.Add(a, uint32(l2)))
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bb == 7 {
		goto u
	}
	j = I
v:
	if j == 0 {
		k = I
		goto w
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = aC
w:
	if k == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[45])))
	if int32(uint32(t)>>16) != k {
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	J = c + aD
	K = t & 65535
	L = K << 3
	bc = int64(*(*uint8)(unsafe.Add(a, uint32(J+K+L&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bc
	bQ = *(*float64)(unsafe.Add(a, uint32(J+L+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bQ
x:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bi
	Fn10157(m, b+464, b+192, 97168, 3832656)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	bn = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bl
	Fn9870(m, b+448, b+176, b+160, b+144)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	N = 0
	bR = *(*float64)(unsafe.Add(a, uint32(l2)))
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bp == 7 {
		goto y
	}
	l = N
z:
	if l == 0 {
		n = N
		goto A
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = aH
A:
	if n == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[46])))
	if int32(uint32(u)>>16) != n {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	O = c + aI
	P = u & 65535
	Q = P << 3
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(O+P+Q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bq
	bS = *(*float64)(unsafe.Add(a, uint32(O+Q+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bS
B:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ah
	ai = 4630967054332067840
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ai
	aj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ag
	bt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bt
	Fn9870(m, b+448, b+112, b+96, b+80)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	R = 0
	bT = *(*float64)(unsafe.Add(a, uint32(l2)))
	bv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bv == 7 {
		goto C
	}
	o = R
D:
	if o == 0 {
		p = R
		goto E
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = aL
E:
	if p == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[47])))
	if int32(uint32(v)>>16) != p {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	S = c + aM
	T = v & 65535
	U = T << 3
	bw = int64(*(*uint8)(unsafe.Add(a, uint32(S+T+U&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bw
	bU = *(*float64)(unsafe.Add(a, uint32(S+U+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bU
F:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bC
	Fn10157(m, b+448, b+48, 127048, 3832872)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = al
	bD = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bF
	Fn9870(m, b+448, b+32, b+16, b)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aQ == 0 {
		goto G
	}
	bH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bI
H:
	m.G0 = b + 2560
	return
a:
	return
i:
	d = base.I32_trunc_sat_f64_u(bJ)
	goto j
c:
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aW
	Fn9162(m, b+448, b+384, 444072, 3832368)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto l
m:
	f = base.I32_trunc_sat_f64_u(bL)
	goto n
d:
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a2
	Fn9162(m, b+448, b+320, 444040, 3832440)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto p
q:
	h = base.I32_trunc_sat_f64_u(bN)
	goto r
e:
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a8
	Fn9162(m, b+448, b+272, 444056, 3832512)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto t
u:
	j = base.I32_trunc_sat_f64_u(bP)
	goto v
f:
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = be
	Fn9162(m, b+448, b+208, 443768, 3832584)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto x
y:
	l = base.I32_trunc_sat_f64_u(bR)
	goto z
g:
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bs
	Fn9162(m, b+448, b+128, 444056, 3832728)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto B
C:
	o = base.I32_trunc_sat_f64_u(bT)
	goto D
h:
	bx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = by
	Fn9162(m, b+448, b+64, 444624, 3832800)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto F
G:
	am = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto H
}
func Fn7468(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var I, b, J, K, L, k, d, c, q, h, N, r, O, s, i, P int32
	var t, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var e, l, aq, ar, u, as, at, au, v, w, av, aw, ax, ay, az, aA int64
	var aB, aC, x, aD, aE, aF, aG, aH, y, aI, aJ, aK, aL, aM, aN, aO int64
	var aP, aQ, aR, aS, z, aT, aU, aV, A, n, j, aW, aX, aY, aZ, a0 int64
	var a1, a2, a3, B, C, f, D, a4, a5, a6, a7, a8, a9, o, ba, bb int64
	var bc, E, F, g, G, bd, be, bf, bg, bh, bi, p, bj, H int64
	var bk, bl, bm, bn, bo, bp float64
	I = m.G0
	b = I - 2768
	m.G0 = b
	if 33030144 <= uint32(b+720) {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(J-(b+720)) < 131073 {
		goto b
	}
	Fn8678(m, b+720)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = e
	L = 0
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	d = Fn10114(m, L, 5)
	a = m.M
	c = k + d
	bk = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = bk
	l = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(l)
	q = base.I32_wrap_i64(l)
	if uint32(q) < 3 {
		goto c
	}
	Fn10056(m, d)
	a = m.M
c:
	h = *(*int32)(unsafe.Add(a, _consts[14]))
	N = Fn10113(m, h+2645, d)
	a = m.M
	r = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_convert_i32_u(N)
	Fn10056(m, d)
	a = m.M
	O = Fn10113(m, h+2646, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_convert_i32_u(O)
	Fn10056(m, d)
	a = m.M
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ar
	s = 2
	Fn9120(m, b+688, s)
	a = m.M
	bl = *(*float64)(unsafe.Add(a, uint32(b)+688))
	i = k + base.I32_trunc_sat_f64_u(bl)
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(s)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4607182418800017408
	P = 1
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(P)
	t = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[48])))
	if t != 0 {
		goto d
	}
	Q = Fn10115(m, 431512)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(Q)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = u
	as = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = au
	Fn9394(m, b+592, b+448, 2253984, b+432)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
e:
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = v
	w = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = w
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = v
	ax = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ay
	Fn9304(m, b+592, b+416, b+400, b+384)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = Fn10113(m, h+2644, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(T)
	if q == 0 {
		goto f
	}
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aC
	Fn9166(m, b+704, b+368, 431536, b+352, 3700104, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	x = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = x
	bm = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bm
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = x
	Fn9166(m, b+592, b+336, 431552, b+320, 3700176, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aH
	y = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = y
	bn = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bn
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = y
	Fn9166(m, b+592, b+304, 431568, b+288, 3700248, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aM
	X = Fn10113(m, h+2647, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(X)
	if l&4294967295 == 0 {
		goto g
	}
	aN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aQ
	Fn9166(m, b+592, b+272, 431584, b+256, 3700464, 1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aS
	Z = Fn10113(m, h+2648, d)
	a = m.M
	z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(Z)
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	Fn9166(m, b+592, b+240, 431608, b+224, 3700536, 1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = A
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = A
	if base.I32_wrap_i64(n) == 0 {
		goto h
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = j
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	Fn9166(m, b+624, b+208, 430584, b+192, 3700608, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+712))
	if ac == 0 {
		goto i
	}
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a1
	Fn9166(m, b+592, b+176, 268120, b+160, 3700680, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a3
	B = 4680779329116831744
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = B
	C = 6
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = C
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = f
	D = 7
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	Fn9127(m, b+592, b+144, b+128, b+112)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = a5
	af = *(*int32)(unsafe.Add(a, uint32(b)+712))
	if af == 0 {
		goto j
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a9
	Fn9166(m, b+592, b+96, 430584, b+80, 3700752, 1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = o
	ba = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ba
	bo = *(*float64)(unsafe.Add(a, uint32(b)+624))
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(o)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = bo
	if uint32(base.I32_wrap_i64(o)) < 3 {
		goto k
	}
	Fn10056(m, d)
	a = m.M
k:
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bc
	E = 4680779329116831744
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = E
	F = 6
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = F
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = g
	G = 7
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	Fn9127(m, b+592, b+64, b+48, b+32)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = be
	ai = *(*int32)(unsafe.Add(a, uint32(b)+712))
	if ai == 0 {
		goto l
	}
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b))) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bi
	Fn9166(m, b+592, b+16, 268120, b, 3700824, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = p
	bj = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bj
	bp = *(*float64)(unsafe.Add(a, uint32(b)+624))
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(p)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = bp
	if uint32(base.I32_wrap_i64(p)) < 3 {
		goto m
	}
	Fn10056(m, d)
	a = m.M
m:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	m.G0 = b + 2768
	return
a:
	return
d:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(t)
	goto e
l:
	Fn10017(m, 42, 96824)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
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
	Fn10017(m, 42, 96824)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn10017(m, 42, 96824)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn10017(m, 42, 96824)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 96824)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7597(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var O, b, P, Q, e, r, f, h, R, s, S, T, U, V, W, X int32
	var Y, Z, d, t, u, aa, ab, ac, ad, ae, af, v, l, ag, ah, ai int32
	var aj, ak, al, am, w, g, x, an, ao, ap, aq, ar, as, at int32
	var c, y, au, av, aw, z, A, ax, ay, az, aA, n, i, j, aB, aC int64
	var aD, aE, aF, aG, aH, aI, aJ, aK, B, k, aL, C, aM, aN, o, aO int64
	var aP, aQ, aR, aS, aT, aU, D, E, p, q, F, G, aV, aW, H, aX int64
	var aY, aZ, a0, a1, a2, I, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int64
	var bd, J, be, bf, bg, bh, bi, bj, bk, K int64
	var bl, bm, bn, L, N, bo, bp, bq, br float64
	O = m.G0
	b = O - 2720
	m.G0 = b
	if 33030144 <= uint32(b+672) {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(P-(b+672)) < 131073 {
		goto c
	}
	Fn8678(m, b+672)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
c:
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
	e = Fn10114(m, l1, 3)
	a = m.M
	r = 2
	Fn9120(m, b+640, r)
	a = m.M
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	bl = *(*float64)(unsafe.Add(a, uint32(b)+640))
	h = f + base.I32_trunc_sat_f64_u(bl)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4607182418800017408
	R = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(R)
	s = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[49])))
	if s != 0 {
		goto e
	}
	S = Fn10115(m, 589888)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(S)
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = y
	au = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aw
	Fn9394(m, b+656, b+432, 2345280, b+416)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
f:
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = z
	A = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = A
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = z
	az = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aA
	Fn9304(m, b+656, b+400, b+384, b+368)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = n
	i = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = n
	if base.I32_wrap_i64(i) == 0 {
		goto g
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = j
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = j
	Fn9166(m, b+608, b+352, 585576, b+336, 4529112, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+648))
	if W == 0 {
		goto h
	}
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aG
	Fn9166(m, b+592, b+320, 97168, b+304, 4529184, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+664))
	if Y == 0 {
		goto i
	}
	aH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aK
	Fn9166(m, b+496, b+288, 6328, b+272, 4529256, 1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 37
	d = f + e
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(t)
	u = f + t
	B = int64(*(*uint8)(unsafe.Add(a, uint32(u)+944)))
	bm = *(*float64)(unsafe.Add(a, uint32(u)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = B
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = k
	aL = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aL
	Fn9881(m, b+496, b+256, b+240)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	bn = *(*float64)(unsafe.Add(a, uint32(b)+496))
	C = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(C)
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = bn
	if uint32(base.I32_wrap_i64(C)) < 3 {
		goto j
	}
	Fn10056(m, e)
	a = m.M
j:
	aM = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aM
	aN = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aN
	Fn10157(m, b+656, b+224, 585592, 4529328)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = o
	aO = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aO
	if 1 < uint64(o+-1) {
		goto k
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+656))
	N = float64(0)
	if base.F64_gt(L, N)|base.F64_lt(L, N) != 1 {
		goto b
	}
d:
	D = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = D
	Fn10157(m, b+496, b+176, 123720, 4529472)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = p
	F = 4693314517587722240
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = F
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = p
	aV = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aW
	Fn9870(m, b+496, b+160, b+144, b+128)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+496))
	H = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(H)
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = bo
	if uint32(base.I32_wrap_i64(H)) < 3 {
		goto l
	}
	Fn10056(m, e)
	a = m.M
l:
	v = 0
	l = *(*int32)(unsafe.Add(a, _consts[14]))
	ag = Fn10113(m, l+5139, v)
	a = m.M
	ah = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(ah)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = base.F64_convert_i32_u(ag)
	Fn10056(m, e)
	a = m.M
	ai = Fn10113(m, l+5141, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(ai)
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aj == v {
		goto m
	}
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a0
	Fn9166(m, b+496, b+112, 585576, b+96, 4530768, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a2
	al = Fn10113(m, l+5142, e)
	a = m.M
	I = 6
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(al)
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = I
	Fn9166(m, b+496, b+80, 97168, b+64, 4530912, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a9
	w = 2
	Fn9120(m, b+496, w)
	a = m.M
	ba = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bb
	bp = *(*float64)(unsafe.Add(a, uint32(b)+624))
	g = f + base.I32_trunc_sat_f64_u(bp)
	bq = *(*float64)(unsafe.Add(a, uint32(b)+656))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = bq
	bc = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(bc)
	br = *(*float64)(unsafe.Add(a, uint32(b)+640))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = br
	bd = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(bd)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(w)
	x = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[52])))
	if x != 0 {
		goto n
	}
	an = Fn10115(m, 589936)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(an)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	be = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bg
	Fn9394(m, b+496, b+48, 2345352, b+32)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
o:
	bh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b))) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bk
	Fn9166(m, b+496, b+16, 6328, b, 4530984, 1)
	a = m.M
	ap = m.ExcPending
	if ap == 0 {
		K = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
		*(*int64)(unsafe.Add(a, uint32(l0))) = K
		m.G0 = b + 2720
		return
	}
a:
	return
e:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(s)
	goto f
m:
	Fn10017(m, 42, 96824)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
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
g:
	Fn10017(m, 42, 96824)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aR = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aR
	aS = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aS
	Fn10157(m, b+624, b+192, 48336, 4529400)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aU
	goto d
k:
	if o == 0 {
		goto b
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aQ
	ac = Fn10003(m, b+208)
	a = m.M
	if ac != 0 {
		goto d
	}
	goto b
n:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(x)
	goto o
}
func Fn8241(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var Q, b, R, S, h, f, T, U, n, i, V, W, X, o, j, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, p, ak, al, k, am int32
	var d, e, an, ao, q, r, ap, aq, ar, as, at, au, av, aw, ax, ay int64
	var l, az, s, aA, aB, aC, aD, aE, aF, aG, aH, t, u, aI, aJ, v int64
	var w, aK, aL, x, y, aM, aN, z, A, aO, aP, aQ, aR, B, C, aS int64
	var aT, aU, aV, aW, aX, aY, aZ, D, E, a0, a1, F, G, a2, a3, g int64
	var H, a4, a5, a6, I, a7, a8, a9, ba, bb, bc, bd, be int64
	var c, J, K, L, N, bf, O, P float64
	_ = T
	Q = m.G0
	b = Q - 2768
	m.G0 = b
	if 33030144 <= uint32(b+720) {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(R-(b+720)) < 131073 {
		goto h
	}
	Fn8678(m, b+720)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto e
	}
h:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d
	c = *(*float64)(unsafe.Add(a, uint32(l6)))
	e = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if e != 1 {
		goto m
	}
	if base.F64_eq(c, float64(144)) != 0 {
		goto a
	}
	if base.F64_eq(c, float64(133)) != 0 {
		goto a
	}
	if base.F64_eq(c, float64(108)) != 0 {
		goto i
	}
n:
	if base.F64_eq(c, float64(132)) != 0 {
		goto j
	}
o:
	if base.F64_eq(c, float64(224)) != 0 {
		goto a
	}
k:
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = v
	w = 4626604192193052672
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = w
	aK = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = v
	ab = Fn10154(m, b+352, b+336)
	a = m.M
	if ab == 0 {
		goto p
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ac == 0 {
		goto q
	}
	x = 2
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = x
	y = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = x
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aN
	Fn10004(m, l0, b+320, b+304)
	a = m.M
b:
	m.G0 = b + 2768
	return
e:
	return
a:
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aa == 0 {
		goto r
	}
	t = 2
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = t
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aJ
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto b
f:
	if base.I32_wrap_i64(e) != 1 {
		goto k
	}
	if base.I32_trunc_sat_f64_u(c) != 224 {
		goto k
	}
	goto a
j:
	ax = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ay
	Fn10157(m, b+656, b+432, 111688, 3792336)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto e
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = l
	az = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = az
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	L = *(*float64)(unsafe.Add(a, uint32(l4)))
	N = *(*float64)(unsafe.Add(a, uint32(b)+704))
	if l != 1 {
		goto s
	}
	if s != 1 {
		goto c
	}
	if base.F64_ne(N, L) != 0 {
		goto c
	}
	goto a
g:
	if base.I32_wrap_i64(e) != 1 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(c) != 132 {
		goto f
	}
	goto j
i:
	an = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ao
	Fn10157(m, b+704, b+512, 111688, 3792264)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto e
	}
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	J = *(*float64)(unsafe.Add(a, uint32(l4)))
	K = *(*float64)(unsafe.Add(a, uint32(b)+704))
	r = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if r != 1 {
		goto t
	}
	if q != 1 {
		goto d
	}
	if base.F64_ne(K, J) != 0 {
		goto d
	}
	goto a
m:
	h = base.I32_trunc_sat_f64_u(c)
	f = base.I32_wrap_i64(e)
	T = base.B2i32(f != 1)
	if f != 1 {
		goto u
	}
	if h == 144 {
		goto a
	}
u:
	if f != 1 {
		goto v
	}
	if h == 133 {
		goto a
	}
v:
	if f != 1 {
		goto g
	}
	if h != 108 {
		goto g
	}
	goto i
d:
	if e != 1 {
		goto g
	}
	goto n
t:
	n = base.I32_wrap_i64(q)
	i = base.I32_wrap_i64(r)
	if i&-129 != 67 {
		goto w
	}
	if n&-129 == 67 {
		goto x
	}
w:
	if i != n {
		goto d
	}
	if i != 4 {
		goto y
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = as
	V = Fn10146(m, b+496, b+480)
	a = m.M
	if V != 0 {
		goto d
	}
	goto a
x:
	at = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aw
	W = Fn10130(m, b+464, b+448)
	a = m.M
	if W != 0 {
		goto a
	}
	goto d
y:
	if base.I32_trunc_sat_f64_u(K) != base.I32_trunc_sat_f64_u(J) {
		goto d
	}
	goto a
c:
	if e != 1 {
		goto f
	}
	goto o
s:
	o = base.I32_wrap_i64(s)
	j = base.I32_wrap_i64(l)
	if j&-129 != 67 {
		goto z
	}
	if o&-129 == 67 {
		goto A
	}
z:
	if j != o {
		goto c
	}
	if j != 4 {
		goto B
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aD
	Y = Fn10146(m, b+416, b+400)
	a = m.M
	if Y != 0 {
		goto c
	}
	goto a
A:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aH
	Z = Fn10130(m, b+384, b+368)
	a = m.M
	if Z != 0 {
		goto a
	}
	goto c
B:
	if base.I32_trunc_sat_f64_u(N) != base.I32_trunc_sat_f64_u(L) {
		goto c
	}
	goto a
r:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
p:
	z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = z
	A = 4634485491540951040
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = A
	aO = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = z
	ad = Fn10154(m, b+288, b+272)
	a = m.M
	if ad == 0 {
		goto C
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aR
	Fn10157(m, b+656, b+256, 131176, 3792408)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto e
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = B
	aS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aT
	af = Fn10154(m, b+240, b+224)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(af)
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ag == 0 {
		goto D
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aX
	Fn10004(m, l0, b+208, b+192)
	a = m.M
	goto b
q:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
C:
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = D
	E = 4633641066610819072
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = E
	a0 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	ah = Fn10154(m, b+176, b+160)
	a = m.M
	if ah == 0 {
		goto E
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ai == 0 {
		goto F
	}
	F = 2
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = F
	G = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = F
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a3
	Fn10004(m, l0, b+144, b+128)
	a = m.M
	goto b
D:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aZ
	goto b
E:
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 37
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	p = aj + l1
	bf = *(*float64)(unsafe.Add(a, uint32(p)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = bf
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = g
	H = int64(*(*uint8)(unsafe.Add(a, uint32(p)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a6
	Fn9870(m, b+544, b+112, b+96, b+80)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto e
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if 1 < uint64(I+-1) {
		goto G
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+544))
	P = float64(0)
	k = base.F64_gt(O, P) | base.F64_lt(O, P) ^ 1
l:
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(k)
	am = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if am == 0 {
		goto H
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bc
	Fn10004(m, l0, b+48, b+32)
	a = m.M
	goto b
F:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
G:
	if base.B2i32(I == 0) != 0 {
		k = 1
		goto l
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
	al = Fn10003(m, b+64)
	a = m.M
	k = base.B2i32(al == 0)
	goto l
H:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(l0))) = be
	goto b
}
func Fn8424(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Y, b, Z, aa, k, i, d, g, ab, h, c, ac, ad, l, j, ae int32
	var n, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, o int32
	var e, at, au, p, av, aw, ax, ay, az, aA, aB, aC, aD int32
	var f, aE, aF, q, aG, aH, aI, r, s, aJ, aK, aL, aM, aN, aO, aP int64
	var aQ, t, aR, aS, aT, aU, aV, u, aW, aX, aY, aZ, a0, v, a1, a2 int64
	var a3, w, a4, a5, a6, a7, a8, x, y, a9, ba, bb, bc, bd, z, A int64
	var B, C, D, E, F, be, bf, G, H, I, J, K, L, N, bg, bh int64
	var O, P, Q, R, S, T, U, V int64
	var bi, bj, bk, bl, W, X, bm, bn, bo, bp float64
	Y = m.G0
	b = Y - 2752
	m.G0 = b
	if 33030144 <= uint32(b+704) {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(Z-(b+704)) < 131073 {
		goto b
	}
	Fn8678(m, b+704)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = f
	k = 0
	i = 6
	d = Fn10114(m, k, i)
	a = m.M
	g = *(*int32)(unsafe.Add(a, _consts[14]))
	ab = Fn10113(m, g+4879, k)
	a = m.M
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	c = d + h
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_convert_i32_u(ab)
	Fn10056(m, d)
	a = m.M
	ac = Fn10113(m, g+4880, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = base.F64_convert_i32_u(ac)
	Fn10056(m, d)
	a = m.M
	ad = Fn10113(m, g+4881, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = base.F64_convert_i32_u(ad)
	Fn10056(m, d)
	a = m.M
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aF
	l = 2
	Fn9120(m, b+672, l)
	a = m.M
	bi = *(*float64)(unsafe.Add(a, uint32(b)+672))
	j = h + base.I32_trunc_sat_f64_u(bi)
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4607182418800017408
	ae = 1
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(ae)
	n = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[53])))
	if n != 0 {
		goto c
	}
	af = Fn10115(m, 552336)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(af)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = q
	aG = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aI
	Fn9394(m, b+592, b+448, 2332464, b+432)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
d:
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = r
	s = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = s
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = r
	aL = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aM
	Fn9304(m, b+592, b+416, b+400, b+384)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn10113(m, g+4883, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(ai)
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aj == 0 {
		goto e
	}
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aQ
	Fn9166(m, b+688, b+368, 123464, b+352, 4480152, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	t = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = t
	bj = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = bj
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = t
	Fn9166(m, b+592, b+336, 123480, b+320, 4480224, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aV
	u = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = u
	bk = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = bk
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = u
	Fn9166(m, b+592, b+304, 123528, b+288, 4480296, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = a0
	an = Fn10113(m, g+4882, d)
	a = m.M
	v = 6
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(an)
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = v
	Fn9166(m, b+592, b+272, 123560, b+256, 4480368, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	w = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = w
	bl = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = bl
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = w
	Fn9166(m, b+592, b+240, 123592, b+224, 4480440, 1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = a8
	aq = Fn10115(m, 552360)
	a = m.M
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = x
	W = base.F64_convert_i32_u(aq)
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = W
	ar = Fn10115(m, 552656)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = x
	X = base.F64_convert_i32_u(ar)
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = X
	as = Fn10115(m, 552744)
	a = m.M
	o = 3
	Fn9120(m, b+624, o)
	a = m.M
	bm = *(*float64)(unsafe.Add(a, uint32(b)+624))
	e = h + base.I32_trunc_sat_f64_u(bm)
	at = 72
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(at)
	au = 18504
	*(*uint16)(unsafe.Add(a, uint32(e)+17)) = uint16(au)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = W
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = X
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = base.F64_convert_i32_u(as)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[54])))
	if p != 0 {
		goto f
	}
	av = Fn10115(m, 552776)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(av)
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = y
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bb
	Fn9394(m, b+592, b+208, 2332536, b+192)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
g:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bd
	Fn10157(m, b+592, b+176, 124536, 2332608)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = A
	B = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = B
	C = 6
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = C
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = D
	E = 7
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	Fn8869(m, b+592, b+160, b+144, b+128)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bn = *(*float64)(unsafe.Add(a, uint32(b)+592))
	F = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(F)
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = bn
	if uint32(base.I32_wrap_i64(F)) < 3 {
		goto h
	}
	Fn10056(m, d)
	a = m.M
h:
	be = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bf
	Fn10157(m, b+592, b+112, 124552, 2332680)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = H
	I = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = I
	J = 6
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = J
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = K
	L = 7
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	Fn8869(m, b+592, b+96, b+80, b+64)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+592))
	N = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(N)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = bo
	if uint32(base.I32_wrap_i64(N)) < 3 {
		goto i
	}
	Fn10056(m, d)
	a = m.M
i:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bh
	Fn10157(m, b+592, b+48, 124568, 2332752)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = P
	Q = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = Q
	R = 6
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = R
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = S
	T = 7
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	Fn8869(m, b+592, b+32, b+16, b)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bp = *(*float64)(unsafe.Add(a, uint32(b)+592))
	U = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(U)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = bp
	if uint32(base.I32_wrap_i64(U)) < 3 {
		goto j
	}
	Fn10056(m, d)
	a = m.M
j:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
	m.G0 = b + 2752
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(n)
	goto d
e:
	Fn10017(m, 42, 96824)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(p)
	goto g
}
func Fn8472(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var an, b, ao, ap, w, c, d, aq, e, q, ar, x, y, z, as, at int32
	var A, f, au, g, r, av, B, C, D, aw, ax, E, h, ay, i, s int32
	var az, F, G, H, aA, aB, I, j, aC, k, t, aD, J, K, L, aE int32
	var aF, aG, N, l, aH, n, u, aI, O, P, Q, aJ, aK, R, o, aL int32
	var p, v, aM, S, T, U, aN, aO, aP, aQ int32
	var V, aR, aS, aT, aU, aV, aW, W, X, Y, Z, aX, aY, aZ, a0, a1 int64
	var a2, aa, ab, a3, a4, a5, a6, a7, a8, ac, ad, ae, af, a9, ba, bb int64
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br int64
	var bs, ag, ah, ai, aj, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, ak int64
	var al, bD, bE, bF, bG, bH, bI, am int64
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU float64
	an = m.G0
	b = an - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ao-(b+512)) < 131073 {
		goto b
	}
	Fn8678(m, b+512)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
b:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = V
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aS
	w = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	bJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aT == 7 {
		goto i
	}
	d = w
j:
	if d == 0 {
		e = w
		goto k
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = aq
k:
	if e == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[55])))
	if int32(uint32(q)>>16) != e {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	x = c + ar
	y = q & 65535
	z = y << 3
	aU = int64(*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aU
	bK = *(*float64)(unsafe.Add(a, uint32(x+z+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bK
l:
	W = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = X
	Y = 4683244983942119424
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Y
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = W
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aX
	Fn9870(m, b+448, b+368, b+352, b+336)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	A = 0
	bL = *(*float64)(unsafe.Add(a, uint32(l2)))
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aZ == 7 {
		goto m
	}
	f = A
n:
	if f == 0 {
		g = A
		goto o
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = au
o:
	if g == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[56])))
	if int32(uint32(r)>>16) != g {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	B = c + av
	C = r & 65535
	D = C << 3
	a0 = int64(*(*uint8)(unsafe.Add(a, uint32(B+C+D&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a0
	bM = *(*float64)(unsafe.Add(a, uint32(B+D+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bM
p:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aa
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a4
	Fn9881(m, b+448, b+304, b+288)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	E = 0
	bN = *(*float64)(unsafe.Add(a, uint32(l2)))
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a5 == 7 {
		goto q
	}
	h = E
r:
	if h == 0 {
		i = E
		goto s
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = ay
s:
	if i == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[57])))
	if int32(uint32(s)>>16) != i {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	F = c + az
	G = s & 65535
	H = G << 3
	a6 = int64(*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a6
	bO = *(*float64)(unsafe.Add(a, uint32(F+H+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bO
t:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ad
	ae = 4630826316843712512
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ae
	af = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ac
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a9
	Fn9870(m, b+448, b+256, b+240, b+224)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	I = 0
	bP = *(*float64)(unsafe.Add(a, uint32(l2)))
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bb == 7 {
		goto u
	}
	j = I
v:
	if j == 0 {
		k = I
		goto w
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = aC
w:
	if k == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[58])))
	if int32(uint32(t)>>16) != k {
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	J = c + aD
	K = t & 65535
	L = K << 3
	bc = int64(*(*uint8)(unsafe.Add(a, uint32(J+K+L&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bc
	bQ = *(*float64)(unsafe.Add(a, uint32(J+L+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bQ
x:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bi
	Fn10157(m, b+464, b+192, 111656, 3833304)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	bn = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bl
	Fn9870(m, b+448, b+176, b+160, b+144)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	N = 0
	bR = *(*float64)(unsafe.Add(a, uint32(l2)))
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bp == 7 {
		goto y
	}
	l = N
z:
	if l == 0 {
		n = N
		goto A
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = aH
A:
	if n == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[59])))
	if int32(uint32(u)>>16) != n {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	O = c + aI
	P = u & 65535
	Q = P << 3
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(O+P+Q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bq
	bS = *(*float64)(unsafe.Add(a, uint32(O+Q+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bS
B:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ah
	ai = 4630967054332067840
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ai
	aj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ag
	bt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bt
	Fn9870(m, b+448, b+112, b+96, b+80)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	R = 0
	bT = *(*float64)(unsafe.Add(a, uint32(l2)))
	bv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bv == 7 {
		goto C
	}
	o = R
D:
	if o == 0 {
		p = R
		goto E
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = aL
E:
	if p == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[60])))
	if int32(uint32(v)>>16) != p {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	S = c + aM
	T = v & 65535
	U = T << 3
	bw = int64(*(*uint8)(unsafe.Add(a, uint32(S+T+U&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bw
	bU = *(*float64)(unsafe.Add(a, uint32(S+U+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bU
F:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bC
	Fn10157(m, b+448, b+48, 127048, 3833520)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = al
	bD = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bF
	Fn9870(m, b+448, b+32, b+16, b)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aQ == 0 {
		goto G
	}
	bH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bI
H:
	m.G0 = b + 2560
	return
a:
	return
i:
	d = base.I32_trunc_sat_f64_u(bJ)
	goto j
c:
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aW
	Fn9162(m, b+448, b+384, 444072, 3833016)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto l
m:
	f = base.I32_trunc_sat_f64_u(bL)
	goto n
d:
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a2
	Fn9162(m, b+448, b+320, 444040, 3833088)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto p
q:
	h = base.I32_trunc_sat_f64_u(bN)
	goto r
e:
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a8
	Fn9162(m, b+448, b+272, 444056, 3833160)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto t
u:
	j = base.I32_trunc_sat_f64_u(bP)
	goto v
f:
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = be
	Fn9162(m, b+448, b+208, 443768, 3833232)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto x
y:
	l = base.I32_trunc_sat_f64_u(bR)
	goto z
g:
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bs
	Fn9162(m, b+448, b+128, 444056, 3833376)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto B
C:
	o = base.I32_trunc_sat_f64_u(bT)
	goto D
h:
	bx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = by
	Fn9162(m, b+448, b+64, 444624, 3833448)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto F
G:
	am = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto H
}
func Fn8508(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, b, F, G, d, h, i, k, H, I, l, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, W, n, o, X, Y, Z, e, aa, p int32
	var ab, ac, ad, ae int32
	var c, q, j, af, ag, ah, ai, r, s, aj, ak, al, am, f, an, ao int64
	var ap, aq, ar, as, at, au, t, av, aw, ax, ay, az, aA, aB, aC, aD int64
	var aE, aF, aG, aH, aI, aJ, aK, u, v, aL, aM, aN, aO, g, aP, aQ int64
	var aR, aS, aT, aU, w, aV, aW, aX, aY, aZ, a0, a1, a2, x, a3, a4 int64
	var a5, a6, a7, a8, a9, ba, y, bb, bc, bd, be, bf, bg, bh, bi, bj int64
	var bk, bl, bm, bn, bo, bp, z int64
	var bq, br, A, B, C, D, bs, bt, bu float64
	E = m.G0
	b = E - 2848
	m.G0 = b
	if 33030144 <= uint32(b+800) {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(F-(b+800)) < 131073 {
		goto d
	}
	Fn8678(m, b+800)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
d:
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
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	h = Fn10114(m, l1, 1)
	a = m.M
	i = d + h
	bq = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = bq
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(q)
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto i
	}
	Fn10056(m, h)
	a = m.M
i:
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if j == 0 {
		goto e
	}
	br = *(*float64)(unsafe.Add(a, uint32(l3)))
	k = base.I32_trunc_sat_f64_u(br)
	if j != 7 {
		goto j
	}
	if k == 0 {
		goto e
	}
j:
	H = *(*int32)(unsafe.Add(a, _consts[14]))
	I = Fn10113(m, H+1596, h)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(I)
	l = base.I32_wrap_i64(j)
	if l == 81 {
		goto k
	}
	if l != 72 {
		goto l
	}
	J = *(*int32)(unsafe.Add(a, uint32(d+k)+12))
	if J == 0 {
		goto m
	}
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ai
	Fn10157(m, b+720, b+368, 266656, 3071472)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = s
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	al = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aj
	Fn9870(m, b+752, b+352, b+336, b+320)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
n:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = as
f:
	w = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if 1 < uint64(w+-1) {
		goto o
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+768))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) != 1 {
		goto b
	}
p:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	m.G0 = b + 2848
	return
a:
	return
g:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aU
	goto f
c:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = g
	aP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = g
	Fn9629(m, b+704, b+416, b+400, b+384)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto g
e:
	Fn10017(m, 42, 97192)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aK
	Fn10157(m, b+688, b+256, 266656, 6199800)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = v
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	aN = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aL
	Fn9870(m, b+768, b+240, b+224, b+208)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto f
k:
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = au
	Fn8778(m, b+592, b+512)
	a = m.M
	t = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if 1 < uint64(t+-1) {
		goto q
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+592))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) == 1 {
		goto h
	}
	goto c
m:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = f
	an = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	Fn9195(m, b+752, b+304, b+288, b+272)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto n
h:
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aA
	Fn10157(m, b+672, b+480, 266656, 6199728)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	aF = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aD
	Fn9870(m, b+704, b+464, b+448, b+432)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto g
q:
	if t == 0 {
		goto c
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aw
	O = Fn10003(m, b+496)
	a = m.M
	if O == 0 {
		goto c
	}
	goto h
b:
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a0
	Fn10155(m, b+736, b+176, 245448, 3071544, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 37
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(n)
	o = d + n
	x = int64(*(*uint8)(unsafe.Add(a, uint32(o)+144)))
	bs = *(*float64)(unsafe.Add(a, uint32(o)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = x
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a3
	Fn10157(m, b+560, b+160, 236240, 3071616)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a7
	Fn10155(m, b+656, b+144, 245536, 3071688, 1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a9
	Fn10157(m, b+640, b+128, 262944, 3071760)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	bt = *(*float64)(unsafe.Add(a, uint32(l3)))
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	Fn9120(m, b+624, 2)
	a = m.M
	bu = *(*float64)(unsafe.Add(a, uint32(b)+624))
	e = d + base.I32_trunc_sat_f64_u(bu)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(ba)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = bt
	aa = 1
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(aa)
	p = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[61])))
	if p != 0 {
		goto r
	}
	ab = Fn10115(m, 266664)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(ab)
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = y
	bb = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bd
	Fn9394(m, b+560, b+112, 2213160, b+96)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
s:
	be = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	bi = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bg
	bm = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bn
	Fn9933(m, b+528, b+80, b+64, b+48, b+32, b+16)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b))) = bp
	Fn10015(m, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if w == 0 {
		goto b
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aW
	V = Fn10003(m, b+192)
	a = m.M
	if V != 0 {
		goto p
	}
	goto b
r:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(p)
	goto s
}
func Fn9114(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, ac, ad, ae, af, ag, t, u, v, w, ah, k, x, y, ai, aj int64
	var ak, al, z, A, am, an, B, C, ao, ap, aq, ar, D, as, E, F int64
	var G, at, au, av, aw, e, ax, ay, f, H, I, az, aA, aB, aC, aD int64
	var aE, aF, aG, aH, J, K, aI, aJ, aK, aL, L, aM, aN, aO, aP, aQ int64
	var aR, N, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int64
	var a4, b, a5, O, a6, a7, a8, h, n, P, a9, ba, bb, bc, Q, bd int32
	var o, p, q, R, g, d, S, be, bf, T, bg, bh, bi, bj, U, bk int32
	var bl, bm, bn, bo, bp, i, V, W, l, r, bq int32
	var X, br, j, bs, bt, bu, bv, Y, Z, aa, ab, bw, s float64
	c = 0
	a4 = m.G0
	b = a4 - 592
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	a5 = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	O = Fn10049(m, a5, 41)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 41
	X = base.F64_convert_i32_u(O)
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = X
	a6 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if a6 != 0 {
		goto l
	}
	br = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(br) != 0 {
		goto l
	}
	k = -2251799813685248
d:
	a8 = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(h+O))) = k
	n = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if n&-129 == 67 {
		goto b
	}
	if n < 6 {
		goto b
	}
	bs = *(*float64)(unsafe.Add(a, uint32(l5)))
	P = 0
	if base.B2i32(n != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bs) != P) == P {
		goto b
	}
	x = 4664260266421125120
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = x
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = y
	ai = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = y
	Fn8774(m, b+480, b+368, b+352)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	bt = *(*float64)(unsafe.Add(a, uint32(b)+480))
	if base.F64_eq(bt, float64(0)) != 0 {
		goto b
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = al
	Fn9295(m, l0, b+336)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = z
	A = 4664260266421125120
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = A
	am = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = z
	Fn9303(m, b+560, b+320, b+304, 1689480292)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = B
	C = 4664260266421125120
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = C
	ao = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = B
	aq = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ar
	Fn9338(m, b+480, b+288, b+272, b+256, 10)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
b:
	Q = Fn10106(m, 0, 4)
	a = m.M
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(Q)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = F
	G = D & 4294967295
	if G == F {
		o = a8
		goto p
	}
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = au
	Fn9115(m, b+560, b+240)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aw
	Fn10116(m, b+224)
	a = m.M
	bu = *(*float64)(unsafe.Add(a, uint32(b)+560))
	o = base.I32_trunc_sat_f64_u(bu)
p:
	p = h + o
	bv = *(*float64)(unsafe.Add(a, uint32(l0)))
	q = h + base.I32_trunc_sat_f64_u(bv)
	R = 0
	g = R
	d = R
m:
	if G != 72 {
		goto q
	}
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	if S <= d {
		goto e
	}
	if uint32(S) <= uint32(d) {
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(be) <= uint32(d) {
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e = *(*int64)(unsafe.Add(a, uint32(h+bf+d<<3)))
	if e == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(e) {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = e
g:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aT
	i = d + 1
h:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 1
	s = base.F64_convert_i32_s(g)
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = s
	V = g + 1
	if -1 < g {
		l = g
		goto s
	}
	if base.F64_gt(s, float64(0)) != 0 {
		goto t
	}
	W = 0
u:
	l = W
s:
	if V < g {
		goto v
	}
	r = V
w:
	if 2147483646 < uint32(l) {
		goto n
	}
	if base.F64_ne(s, base.F64_convert_i32_u(l)) != 0 {
		goto n
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b))) = aX
	Fn10112(m, Q, l, b)
	a = m.M
	g = r
	d = i
	goto m
l:
	ac = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if ac&4294967167 != 67 {
		goto x
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ae
y:
	j = *(*float64)(unsafe.Add(a, uint32(b)+496))
	t = *(*int64)(unsafe.Add(a, uint32(b)+504))
	u = t + -1
	if 3 < uint64(u) {
		goto i
	}
	switch base.I32_wrap_i64(u) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto z
	}
	v = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(v) {
		goto A
	}
	w = v
B:
	k = w
	goto d
x:
	af = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ag
	Fn9072(m, b+496, b+384)
	a = m.M
	a7 = m.ExcPending
	if a7 == 0 {
		goto y
	}
a:
	return
i:
	k = t<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto d
z:
	if base.F64_ge(j, float64(0)) == 0 {
		goto C
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto i
	}
C:
	ah = Fn9997(m, j)
	a = m.M
	k = ah
	goto d
A:
	w = 9221120237041090560
	goto B
f:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = N
	goto g
e:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if aB != 0 {
		goto D
	}
	if o == 0 {
		goto E
	}
D:
	Fn10117(m)
	a = m.M
	aC = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aD
	Fn9116(m, b+480, b+176)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
E:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aF
	Fn9295(m, b+480, b+160)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aH
	J = 4678331816233402368
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = J
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = K
	aI = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	aK = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aL
	Fn9338(m, b+480, b+144, b+128, b+112, 10)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 41
	*(*float64)(unsafe.Add(a, uint32(l0))) = X
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(L+-1) {
		goto F
	}
	aa = *(*float64)(unsafe.Add(a, uint32(l1)))
	ab = float64(0)
	if base.F64_gt(aa, ab)|base.F64_lt(aa, ab) == 1 {
		goto o
	}
c:
	m.G0 = b + 592
	return
q:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ay
	Fn9207(m, b+512, b+208)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(bh) < 3 {
		goto j
	}
	bi = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(bi) <= 2 {
		goto j
	}
	bj = *(*int32)(unsafe.Add(a, uint32(p)+4))
	f = *(*int64)(unsafe.Add(a, uint32(h+bj)+16))
	if f == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(f) {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = f
k:
	I = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(I+-1) {
		goto H
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+416))
	Z = float64(0)
	if base.F64_gt(Y, Z)|base.F64_lt(Y, Z) != 1 {
		i = d
		goto h
	}
	goto e
r:
	if e&4398046511104 != 0 {
		T = b + 480
		*(*int64)(unsafe.Add(a, uint32(T)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(T))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto g
j:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = H
	goto k
G:
	if f&4398046511104 != 0 {
		U = b + 416
		*(*int64)(unsafe.Add(a, uint32(U)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(U))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto k
H:
	if I == 0 {
		i = d
		goto h
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aA
	bk = Fn10003(m, b+192)
	a = m.M
	if bk == 0 {
		i = d
		goto h
	}
	goto e
o:
	bw = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bw) == 87736 {
		goto c
	}
	aO = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aR
	Fn9117(m, b+480, b+80, b+64)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto c
F:
	if L == 0 {
		goto c
	}
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aN
	bo = Fn10003(m, b+96)
	a = m.M
	if bo == 0 {
		goto c
	}
	goto o
t:
	W = -1
	goto u
v:
	r = 2147483647
	goto w
n:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a3
	Fn9292(m, b+480, b+48, b+32, b+16)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	g = r
	d = i
	goto m
}
func Fn9622(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var O, P, Q, aC, aD, q, R, S, T, aE, U, aF, aG, V, aH, aI int64
	var aJ, D, i, W, aK, aL, aM, aN, l, X, Y, aO, aP, aQ, aR, aS int64
	var Z, aT, aa, aU, aV, aW, aX, aY, aZ, j, ab, E, ac, ad, a0, a1 int64
	var a2, a3, a4, a5 int64
	var a6, b, g, r, a7, a8, s, d, t, ae, a9, u, v, af, ag, p int32
	var F, ah, ai, G, aj, ak, al, H, ba, bb, h, am, c, w, bc, bd int32
	var be, bf, an, bg, ao, bh, x, y, I, ap, aq, ar, as, J, bi, bj int32
	var bk, bl, at, bm, bn, bo, au, bp, bq int32
	var br, av, z, n, e, aw, bs, k, A, ax, K, ay, az, L, bt, o float64
	var B, f, aA, bu, N, bv, aB, C float64
	O = 0
	a6 = m.G0
	b = a6 - 432
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = O
	P = 4678523131256635392
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = P
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = Q
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	br = *(*float64)(unsafe.Add(a, uint32(l2)))
	r = g + base.I32_trunc_sat_f64_u(br)
	a7 = *(*int32)(unsafe.Add(a, uint32(r)))
	aC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Q
	Fn9303(m, b+416, b+256, b+240, -342420663)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	av = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = av
	if q == 0 {
		goto j
	}
	s = base.I32_trunc_sat_f64_u(av)
	if q != 7 {
		goto t
	}
	if s == 0 {
		goto j
	}
t:
	d = base.I32_wrap_i64(q)
	if d == 7 {
		goto u
	}
	t = g + s
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	if ae != -1 {
		H = ae
		goto k
	}
	z = float64(0)
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	v = *(*int32)(unsafe.Add(a, uint32(g+(a9-u)+-4)))
	if v < 0 {
		e = z
		goto c
	}
	if 83 <= d {
		goto v
	}
	p = 1
f:
	F = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if -1 < F {
		goto w
	}
	if v < u {
		e = z
		goto c
	}
	n = base.F64_floor(base.F64_div(base.F64_convert_i32_s(v-u), base.F64_convert_i32_u(p)))
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto l
	}
	G = base.I32_trunc_sat_f64_s(n)
x:
	if G < 0 {
		e = z
		goto c
	}
	aj = G
y:
	e = base.F64_convert_i32_u(aj)
c:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto m
	}
	H = base.I32_trunc_sat_f64_s(e)
k:
	k = base.F64_convert_i32_s(H)
n:
	A = float64(0)
	if base.F64_gt(k, A)|base.F64_lt(k, A) != 1 {
		C = A
		goto d
	}
	if base.F64_eq(base.F64_abs(k), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		K = k
		goto z
	}
	ax = base.F64_trunc(k)
	if base.F64_eq(ax, float64(0)) != 0 {
		C = A
		goto d
	}
	K = ax
z:
	ay = float64(0)
	if base.F64_le(K, ay) != 0 {
		C = ay
		goto d
	}
	h = g + s
	am = 0
	c = am
	w = am
	az = float64(0)
A:
	if 80 < d {
		goto B
	}
	if d == 67 {
		goto o
	}
	if d == 72 {
		goto C
	}
D:
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(c)
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Y
	aO = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Y
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aQ
	Fn9290(m, b+416, b+112, b+96)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aS
g:
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = az
	Z = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = Z
	aT = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aT
	aa = 67
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aa
	if Z&4294967167 == aa {
		goto E
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aV
	Fn9072(m, b+416, b+80)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
E:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aZ
	Fn9234(m, b+272, b+64, b+48)
	a = m.M
	bu = *(*float64)(unsafe.Add(a, uint32(b)+272))
	N = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bu))
	at = c + 1
	if base.F64_eq(K, base.F64_convert_i32_u(at)) != 0 {
		C = N
		goto d
	}
	if a7 <= c {
		aB = N
		goto F
	}
	bm = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(bm) <= uint32(c) {
		goto h
	}
	bn = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(bn) <= uint32(c) {
		goto h
	}
	bo = *(*int32)(unsafe.Add(a, uint32(r)+4))
	j = *(*int64)(unsafe.Add(a, uint32(g+(w+bo))))
	if j == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(j) {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = j
i:
	E = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = E
	ac = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ac
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ac
	ad = 67
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ad
	if E&4294967167 == ad {
		goto H
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a1
	Fn9072(m, b+416, b+32)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
H:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b))) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a5
	Fn9234(m, b+272, b+16, b)
	a = m.M
	bv = *(*float64)(unsafe.Add(a, uint32(b)+272))
	aB = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bv))
F:
	c = at
	w = w + 8
	az = aB
	goto A
a:
	return
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l0))) = C
	m.G0 = b + 432
	return
j:
	Fn10017(m, 42, 60328)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(s)
	R = 7
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = R
	S = 4644900065679245312
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = S
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = T
	aE = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aE
	Fn9290(m, b+416, b+224, b+208)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+416))
	U = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aw
	if base.I32_wrap_i64(U) == 1 {
		k = aw
		goto n
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aG
	Fn9062(m, b+416, b+192)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bs = *(*float64)(unsafe.Add(a, uint32(b)+416))
	k = bs
	goto n
v:
	if !(85 <= uint32(d)) {
		p = 2
		goto f
	}
	if !(87 <= uint32(d)) {
		p = 4
		goto f
	}
	if d == 90 {
		goto I
	}
	af = 8
J:
	if d == 89 {
		goto K
	}
	ag = af
L:
	p = ag
	goto f
I:
	af = 4
	goto J
K:
	ag = 2
	goto L
l:
	if base.F64_lt(n, float64(0)) != 0 {
		goto M
	}
	ah = 2147483647
N:
	if base.F64_ne(n, n) != 0 {
		goto O
	}
	ai = ah
P:
	G = ai
	goto x
w:
	if F*p+u <= v {
		aj = F
		goto y
	}
	e = z
	goto c
M:
	ah = -2147483648
	goto N
O:
	ai = 0
	goto P
m:
	if base.F64_lt(e, float64(0)) != 0 {
		goto Q
	}
	ak = 2147483647
R:
	if base.F64_ne(e, e) != 0 {
		goto S
	}
	al = ak
T:
	H = al
	goto k
Q:
	ak = -2147483648
	goto R
S:
	al = 0
	goto T
U:
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if ao != -1 {
		J = ao
		goto p
	}
	B = float64(0)
	bh = *(*int32)(unsafe.Add(a, uint32(h)+4))
	x = *(*int32)(unsafe.Add(a, uint32(h)+8))
	y = *(*int32)(unsafe.Add(a, uint32(g+(bh-x)+-4)))
	if y < 0 {
		f = B
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if -1 < I {
		goto V
	}
	if y < x {
		f = B
		goto e
	}
	ap = y - x
	if 0 <= ap {
		aq = ap
		goto q
	}
	f = B
e:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto r
	}
	J = base.I32_trunc_sat_f64_s(f)
p:
	if uint32(c) < uint32(J) {
		goto W
	}
	X = 0
	aA = float64(0)
X:
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = X
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aA
	goto g
C:
	if c == 2147483647 {
		goto Y
	}
	L = float64(0)
	D = 0
	bd = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(bd) <= uint32(c) {
		l = D
		o = L
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(be) <= uint32(c) {
		l = D
		o = L
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = *(*int64)(unsafe.Add(a, uint32(g+(w+bf))))
	if i == 0 {
		l = D
		o = L
		goto b
	}
	if 18444492273895866367 < uint64(i) {
		goto Z
	}
	l = 1
	o = base.F64_reinterpret_i64(i)
b:
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = o
	goto g
o:
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(c)
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = V
	aH = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = V
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aJ
	Fn9060(m, b+368, b+176, b+160)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto g
B:
	if d == 81 {
		goto U
	}
	if base.B2i32(d == 195) == 0 {
		goto D
	}
	goto o
s:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+424))
	bt = *(*float64)(unsafe.Add(a, uint32(b)+416))
	l = aN
	o = bt
	goto b
Y:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(c)
	W = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = W
	aK = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = W
	aM = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aM
	Fn9290(m, b+416, b+144, b+128)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto s
Z:
	if i&4398046511104 != 0 {
		an = b + 416
		*(*int64)(unsafe.Add(a, uint32(an)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(an))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto s
	}
	l = int64(uint64(i)>>43) & 255
	o = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto b
q:
	f = base.F64_convert_i32_u(aq)
	goto e
V:
	if y < I+x {
		f = B
		goto e
	}
	aq = I
	goto q
r:
	if base.F64_lt(f, float64(0)) != 0 {
		goto aa
	}
	ar = 2147483647
ab:
	if base.F64_ne(f, f) != 0 {
		goto ac
	}
	as = ar
ad:
	J = as
	goto p
aa:
	ar = -2147483648
	goto ab
ac:
	as = 0
	goto ad
W:
	bi = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(g+(c+bi)+4))))
	X = 1
	aA = base.F64_convert_i32_u(bj)
	goto X
h:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ab
	goto i
G:
	if j&4398046511104 != 0 {
		au = b + 416
		*(*int64)(unsafe.Add(a, uint32(au)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(au))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto i
}
func Fn9722(m *base.Module, l0 int32) {
	a := m.M
	var S, b, T, U, V, W, B, X, Y, r, Z, aa, ab, C, D, s int32
	var t, E, u, e, f, ac, ad, ae, af, ag, v, ah, ai, aj, ak, F int32
	var w, g, x, al, y, d, am, an, ao, ap int32
	var c, aq, ar, as, at, h, au, G, H, av, aw, ax, ay, az, aA, aB int64
	var aC, aD, aE, aF, aG, I, aH, aI, aJ, aK, i, aL, aM, aN, aO, aP int64
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int64
	var a6, z, A, j, k, J, K, a7, a8, L, N, l, n, o, a9, ba int64
	var bb, bc, bd, be, O, P, p, q, Q, R, bf, bg int64
	var bh, bi float64
	S = m.G0
	b = S - 3024
	m.G0 = b
	if 33030144 <= uint32(b+976) {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(T-(b+976)) < 131073 {
		goto c
	}
	Fn8678(m, b+976)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c
	aq = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aq
	ar = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	Fn9881(m, b+960, b+608, b+592)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = at
	Fn9880(m, l0, b+576)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = h
	au = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = au
	if h == 0 {
		goto d
	}
	bh = *(*float64)(unsafe.Add(a, uint32(b)+960))
	B = base.I32_trunc_sat_f64_u(bh)
	if h != 7 {
		goto e
	}
	if B == 0 {
		goto d
	}
e:
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = G
	H = 4697657622877175808
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = H
	av = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = G
	Fn9674(m, b+944, b+560, b+544)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = 4607182418800017408
	if base.I32_wrap_i64(h) != 72 {
		goto f
	}
	Y = 0
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = *(*int32)(unsafe.Add(a, uint32(r+B)+12))
	if Z == Y {
		goto g
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ay
	Fn10157(m, b+880, b+448, 1110912, 6346392)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	aC = *(*int64)(unsafe.Add(a, uint32(l0)))
	aD = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aB
	Fn9876(m, b+896, b+432, b+416, b+400, b+384)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
h:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aU
i:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if af != 72 {
		goto j
	}
	ag = 0
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	bi = *(*float64)(unsafe.Add(a, uint32(l0)))
	ah = *(*int32)(unsafe.Add(a, uint32(v+base.I32_trunc_sat_f64_u(bi))+12))
	if ah == ag {
		goto k
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a6
	Fn10157(m, b+784, b+160, 1110912, 6346464)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = A
	j = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = j
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = J
	K = 4697657622877175808
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = z
	a7 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = K
	Fn9933(m, b+944, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
b:
	m.G0 = b + 3024
	return
a:
	return
d:
	Fn10017(m, 42, 1110960)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aV = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aW
	Fn10157(m, b+864, b+528, 1110912, 6351368)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	a0 = *(*int64)(unsafe.Add(a, uint32(l0)))
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aZ
	Fn9876(m, b+912, b+512, b+496, b+480, b+464)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto i
g:
	C = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	D = 72
	s = Fn10049(m, C, D)
	a = m.M
	t = r + s
	I = 2
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = I
	E = 16
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = s + E
	u = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	e = Fn10049(m, C, D)
	a = m.M
	f = r + e
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e + E
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	aH = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aI
	Fn10109(m, e, u, b+368)
	a = m.M
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aK
	Fn10109(m, e, 1, b+352)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f))) = 2
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(s)
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(e)
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = i
	aL = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	aM = *(*int64)(unsafe.Add(a, uint32(l0)))
	aN = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = i
	aO = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aL
	Fn8740(m, b+896, b+336, b+320, b+304, b+288, b+272)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto h
j:
	bd = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = be
	Fn10157(m, b+784, b+256, 1110912, 6351440)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = P
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = p
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = p
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Q
	R = 4697657622877175808
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = O
	bf = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	bg = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = R
	Fn9933(m, b+784, b+240, b+224, b+208, b+192, b+176)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
k:
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	F = 72
	w = Fn10049(m, ak, F)
	a = m.M
	g = v + w
	L = -536561673212232
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = L
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	x = 16
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = w + x
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	al = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	y = Fn10049(m, al, F)
	a = m.M
	d = v + y
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = L
	N = -2243003720663040
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = N
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = N
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = y + x
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = l
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(w)
	o = 72
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(y)
	a9 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	ba = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	bb = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	bc = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b))) = bc
	Fn8740(m, b+944, b+64, b+48, b+32, b+x, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9768(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, b, R, S, T, f, g, U, V, W, X, Y, x, Z, aa, ab int32
	var ac, ad, ae, af, ag, ah, ai, aj, i, j, y, ak, z, d, A, o int32
	var al, am, an, B, ao, ap, aq, ar, as, k, at, C int32
	var h, au, av, D, E, aw, ax, ay, az, aA, aB, aC, aD, p, l, aE int64
	var aF, aG, aH, F, aI, aJ, aK, aL, aM, G, aN, aO, aP, aQ, aR, H int64
	var I, aS, aT, aU, aV, aW, aX, J, aY, aZ, e, a0, q, K, a1, a2 int64
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, n, r, L, bf int64
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, s, t int64
	var c, bt, N, O, bu, bv, bw, bx, by, bz, bA, P, bB, u, bC, bD float64
	var v, w float64
	_, _ = U, ac
	Q = m.G0
	b = Q - 2592
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(R-(b+512)) < 131073 {
		goto g
	}
	Fn8678(m, b+512)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
g:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = h
	T = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = base.B2i32(g != 72)
	c = float64(0)
p:
	if g != 72 {
		goto q
	}
	bt = *(*float64)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(bt))))
	O = base.F64_convert_i32_u(V)
r:
	if base.F64_lt(c, O) != 0 {
		goto h
	}
s:
	v = *(*float64)(unsafe.Add(a, uint32(b)+496))
	s = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if s&-129 != 67 {
		w = v
		t = s
		goto i
	}
	k = -32
t:
	at = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[66])))
	if at != base.I32_trunc_sat_f64_u(v) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[67]))) = 0
u:
	C = k + 4
	if C != 0 {
		k = C
		goto t
	}
	w = v
	t = s
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*float64)(unsafe.Add(a, uint32(l0))) = w
	m.G0 = b + 2592
	return
a:
	return
v:
	w = float64(0)
	t = 7
	goto i
h:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = c
	if g != 195 {
		goto d
	}
	if base.F64_ge(c, float64(0)) == 0 {
		goto d
	}
	bu = *(*float64)(unsafe.Add(a, uint32(l1)))
	x = f + base.I32_trunc_sat_f64_u(bu)
	Z = *(*int32)(unsafe.Add(a, uint32(x)))
	if base.F64_lt(c, base.F64_convert_i32_s(Z)) == 0 {
		goto d
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(x+base.I32_trunc_sat_f64_u(c))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(aa)
w:
	bv = *(*float64)(unsafe.Add(a, uint32(b)+464))
	p = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = 4638637247447433216
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = l
	ac = base.B2i32(p != l)
	if p != l {
		goto x
	}
	bw = *(*float64)(unsafe.Add(a, uint32(b)+464))
	if base.F64_gt(bw, float64(127)) == 0 {
		goto j
	}
y:
	goto v
z:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = az
	X = Fn10149(m, b+384, b+368)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != -1 {
		goto s
	}
	goto h
q:
	au = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = av
	Fn9872(m, b+2576, b+400)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	D = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = N
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = E
	if D != E {
		goto z
	}
	O = N
	goto r
d:
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aD
	Fn9869(m, b+464, b+352, b+336)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto w
j:
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = 4634274385308418048
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = F
	aI = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if aI != F {
		goto A
	}
	bx = *(*float64)(unsafe.Add(a, uint32(b)+464))
	if base.F64_ge(bx, float64(65)) != 0 {
		goto k
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = c
	if g != 72 {
		goto B
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto l
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto l
	}
	d = base.I32_trunc_sat_f64_u(c)
C:
	if 2147483646 < uint32(d) {
		goto m
	}
	if base.F64_ne(c, base.F64_convert_i32_u(d)) != 0 {
		goto m
	}
	bz = *(*float64)(unsafe.Add(a, uint32(l1)))
	A = base.I32_trunc_sat_f64_u(bz)
	o = f + A
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(al) <= uint32(d) {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(am) <= uint32(d) {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e = *(*int64)(unsafe.Add(a, uint32(f+an+d<<3)))
	if e == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(e) {
		goto D
	}
	u = base.F64_reinterpret_i64(e)
	n = 1
n:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = u
	r = n
E:
	L = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if L&4294967167 != 67 {
		goto F
	}
	if r&4294967167 != 67 {
		goto f
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b))) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bi
	Fn10122(m, b+2576, b+16, b)
	a = m.M
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bk
o:
	br = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bs
	c = base.F64_add(c, float64(1))
	goto p
x:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aH
	ad = Fn10149(m, b+320, b+304)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 1 {
		goto y
	}
	goto j
k:
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = 4636033603912859648
	G = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = G
	aN = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if aN != G {
		goto G
	}
	by = *(*float64)(unsafe.Add(a, uint32(b)+464))
	if base.F64_le(by, float64(90)) == 0 {
		goto e
	}
H:
	if p != l {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_add(bv, float64(32))
J:
	i = Fn10049(m, T, 72)
	a = m.M
	j = f + i
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = i + 16
	y = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = y
	aW = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aX
	Fn10109(m, i, y, b+192)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(i)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	aY = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aY
	Fn9495(m, b+480, b+176)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	r = aZ
	goto E
A:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aM
	af = Fn10149(m, b+288, b+272)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if 1 < uint32(af) {
		goto e
	}
	goto k
G:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aR
	ah = Fn10149(m, b+256, b+240)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if 0 < ah {
		goto e
	}
	goto H
I:
	H = 4629700416936869888
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = H
	I = 1
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = I
	aS = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = I
	Fn9558(m, b+2576, b+224, b+208)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aV
	goto J
c:
	be = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	bB = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	u = bB
	n = be
	goto n
B:
	if g&-129 != 67 {
		goto K
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a9
	Fn9060(m, b+2576, b+128, b+112)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto c
l:
	if base.F64_gt(c, float64(0)) != 0 {
		goto L
	}
	z = 0
M:
	d = z
	goto C
L:
	z = -1
	goto M
m:
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a5
	Fn9878(m, b+2576, b+96, b+80)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto c
b:
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(A)
	K = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = K
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a1
	Fn9424(m, b+2576, b+64, d)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto c
D:
	if e&4398046511104 == 0 {
		goto N
	}
	B = b + 2576
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	bA = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	P = bA
	q = a0
O:
	if base.I32_wrap_i64(q) != 0 {
		u = P
		n = q
		goto n
	}
	goto b
N:
	P = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	q = int64(uint64(e)>>43) & 255
	goto O
K:
	ba = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bd
	Fn9878(m, b+2576, b+160, b+144)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto c
f:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bo
	Fn9559(m, b+2576, b+48, b+32)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bq
	goto o
F:
	if L != 1 {
		goto f
	}
	if r != 1 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 1
	bC = *(*float64)(unsafe.Add(a, uint32(b)+496))
	bD = *(*float64)(unsafe.Add(a, uint32(b)+480))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_add(bC, bD)
	goto o
}
func Fn9787(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var az, b, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var a4, a5, B, a6, C, h, p, D, E, F, i, G, H, I, J, q int32
	var j, k, K, L, r, N, O, l int32
	var P, a7, a8, a9, ba, bb, Q, bc, bd, be, bf, bg, R, bh, bi, bj int64
	var bk, bl, S, bm, bn, bo, bp, bq, T, br, bs, bt, bu, bv, U, bw int64
	var bx, by, bz, bA, V, bB, bC, bD, bE, bF, W, bG, bH, bI, bJ, bK int64
	var X, bL, bM, bN, bO, bP, Y, bQ, bR, bS, bT, bU, Z, bV, bW, bX int64
	var bY, bZ, aa, b0, b1, b2, b3, b4, ab, b5, b6, b7, b8, b9, ac, ca int64
	var cb, cc, cd, ce, ad, ae, af, cf, cg, ch, ci, e, s, d, ag, ah int64
	var ai, aj, ak, al, am, an, ao, ap, aq, t, u, v, w, ar, as, x int64
	var y, n, z, at, A, au int64
	var cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy float64
	var c, o, av, aw, f, ax, ay, g float64
	az = m.G0
	b = az - 2576
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto o
	}
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aA-(b+512)) < 131073 {
		goto o
	}
	Fn8678(m, b+512)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
o:
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = 4661507089305174016
	P = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = P
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a7 != P {
		goto B
	}
	cj = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(cj, float64(4352)) != 0 {
		goto p
	}
g:
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = 4676192166605750272
	R = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = R
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bh != R {
		goto C
	}
	cl = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(cl, float64(43360)) != 0 {
		goto q
	}
h:
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = 4661612642421440512
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = T
	br = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if br != T {
		goto D
	}
	cn = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(cn, float64(4448)) != 0 {
		goto r
	}
i:
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = 4677821642838114304
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = V
	bB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bB != V {
		goto E
	}
	cp = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(cp, float64(55216)) != 0 {
		goto s
	}
j:
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = 4661691807258640384
	X = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = X
	bL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bL != X {
		goto F
	}
	cr = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(cr, float64(4520)) != 0 {
		goto t
	}
k:
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = 4677825353689858048
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = Z
	bV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bV != Z {
		goto G
	}
	ct = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(ct, float64(55243)) != 0 {
		goto u
	}
l:
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = 4676284525582483456
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = ab
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if b5 != ab {
		goto H
	}
	cv = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(cv, float64(44032)) != 0 {
		goto v
	}
m:
	g = float64(0)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = g
	m.G0 = b + 2576
	return
a:
	return
c:
	g = float64(1.233968e+06)
	goto b
p:
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = 4661611542909812736
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = Q
	bc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bc != Q {
		goto I
	}
	ck = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(ck, float64(4447)) == 0 {
		goto g
	}
	goto c
B:
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bb
	aC = Fn10149(m, b+480, b+464)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if 1 < uint32(aC) {
		goto g
	}
	goto p
I:
	bd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bg
	aE = Fn10149(m, b+448, b+432)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE < 1 {
		goto c
	}
	goto g
q:
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = 4676196014896447488
	S = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = S
	bm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bm != S {
		goto J
	}
	cm = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(cm, float64(43388)) != 0 {
		goto c
	}
	goto h
C:
	bi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bl
	aG = Fn10149(m, b+416, b+400)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if 1 < uint32(aG) {
		goto h
	}
	goto q
J:
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bq
	aI = Fn10149(m, b+384, b+368)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI < 1 {
		goto c
	}
	goto h
d:
	g = float64(1.233976e+06)
	goto b
r:
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = 4661690707747012608
	U = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = U
	bw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bw != U {
		goto K
	}
	co = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(co, float64(4519)) == 0 {
		goto i
	}
	goto d
D:
	bs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bv
	aK = Fn10149(m, b+352, b+336)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if 1 < uint32(aK) {
		goto i
	}
	goto r
K:
	bx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bA
	aM = Fn10149(m, b+320, b+304)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM < 1 {
		goto d
	}
	goto i
s:
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = 4677824666495090688
	W = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = W
	bG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bG != W {
		goto L
	}
	cq = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(cq, float64(55238)) != 0 {
		goto d
	}
	goto j
E:
	bC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bF
	aO = Fn10149(m, b+288, b+272)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if 1 < uint32(aO) {
		goto j
	}
	goto s
L:
	bH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bK
	aQ = Fn10149(m, b+256, b+240)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ < 1 {
		goto d
	}
	goto j
e:
	g = float64(1.19968e+06)
	goto b
t:
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = 4661787464770256896
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = Y
	bQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bQ != Y {
		goto M
	}
	cs = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(cs, float64(4607)) == 0 {
		goto k
	}
	goto e
F:
	bM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bP
	aS = Fn10149(m, b+224, b+208)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if 1 < uint32(aS) {
		goto k
	}
	goto t
M:
	bR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bU
	aU = Fn10149(m, b+192, b+176)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU < 1 {
		goto e
	}
	goto k
u:
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = 4677831950759624704
	aa = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = aa
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if b0 != aa {
		goto N
	}
	cu = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(cu, float64(55291)) != 0 {
		goto e
	}
	goto l
G:
	bW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bZ
	aW = Fn10149(m, b+160, b+144)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if 1 < uint32(aW) {
		goto l
	}
	goto u
N:
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b4
	aY = Fn10149(m, b+128, b+112)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY < 1 {
		goto e
	}
	goto l
v:
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = 4677819856131719168
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = ac
	ca = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ca != ac {
		goto O
	}
	cw = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(cw, float64(55203)) == 0 {
		goto m
	}
P:
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if base.I32_wrap_i64(ad) != 4 {
		goto Q
	}
	ae = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ae
	af = 4676284525582483456
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = af
	cf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = af
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cf
	Fn9070(m, b+2560, 1, b+16, b)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	cx = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	c = cx
R:
	if base.F64_gt(c, float64(0)) == 0 {
		goto n
	}
	if base.F64_le(c, float64(2.147483647e+09)) == 0 {
		goto n
	}
	if base.F64_ne(c, base.F64_trunc(c)) != 0 {
		goto n
	}
	a6 = base.I32_rem_s(base.I32_trunc_sat_f64_s(c), int32(28))
	ax = base.F64_convert_i32_s(a6)
S:
	if base.F64_eq(ax, float64(0)) != 0 {
		goto T
	}
	ay = float64(1.233992e+06)
U:
	g = ay
	goto b
H:
	b6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b9
	a0 = Fn10149(m, b+96, b+80)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if 1 < uint32(a0) {
		goto m
	}
	goto v
O:
	cb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ce
	a2 = Fn10149(m, b+64, b+48)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if 0 < a2 {
		goto m
	}
	goto P
Q:
	if ad == 1 {
		B = l1
		goto V
	}
	ch = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ci
	Fn9067(m, b+2560, b+32)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	B = b + 2560
V:
	cy = *(*float64)(unsafe.Add(a, uint32(B)))
	c = base.F64_add(cy, float64(-44032))
	goto R
n:
	o = float64(28)
	e = base.I64_reinterpret_f64(o)
	s = e << 1
	if s == 0 {
		goto w
	}
	if base.F64_ne(o, o) != 0 {
		goto w
	}
	d = base.I64_reinterpret_f64(c)
	C = 2047
	h = base.I32_wrap_i64(int64(uint64(d)>>52)) & C
	if h != C {
		goto W
	}
w:
	av = base.F64_mul(c, o)
	f = base.F64_div(av, av)
f:
	ax = f
	goto S
W:
	ag = d << 1
	if uint64(s) < uint64(ag) {
		goto X
	}
	if ag == s {
		goto Y
	}
	aw = c
Z:
	f = aw
	goto f
X:
	p = base.I32_wrap_i64(int64(uint64(e)>>52)) & 2047
	if h != 0 {
		goto aa
	}
	D = 0
	ah = d << 12
	if ah < 0 {
		i = D
		goto ab
	}
	ai = ah
	E = D
ac:
	F = E + -1
	aj = ai << 1
	if -1 < aj {
		ai = aj
		E = F
		goto ac
	}
	i = F
ab:
	ak = d << (uint(base.I64_extend_i32_u(1-i)) % 64)
	if p != 0 {
		am = ak
		G = i
		goto x
	}
	an = ak
	H = i
ad:
	ao = e << 12
	if 0 <= ao {
		goto ae
	}
	q = 0
af:
	t = e << (uint(base.I64_extend_i32_u(1-q)) % 64)
	u = an
	j = H
	k = q
ag:
	if j <= k {
		x = u
		r = j
		goto y
	}
	v = u
	K = j
ah:
	w = v - t
	if w <= -1 {
		ar = v
		goto z
	}
	if w != 0 {
		ar = w
		goto z
	}
	f = base.F64_mul(c, float64(0))
	goto f
Y:
	aw = base.F64_mul(c, float64(0))
	goto Z
x:
	t = e&4503599627370495 | 4503599627370496
	u = am
	j = G
	k = p
	goto ag
aa:
	al = d&4503599627370495 | 4503599627370496
	if p == 0 {
		an = al
		H = h
		goto ad
	}
	am = al
	G = h
	goto x
ae:
	ap = ao
	I = 0
ai:
	J = I + -1
	aq = ap << 1
	if -1 < aq {
		ap = aq
		I = J
		goto ai
	}
	q = J
	goto af
y:
	y = x - t
	if y <= -1 {
		n = x
		goto A
	}
	if y != 0 {
		n = y
		goto A
	}
	f = base.F64_mul(c, float64(0))
	goto f
aj:
	x = as
	r = k
	goto y
z:
	as = ar << 1
	L = K + -1
	if k < L {
		v = as
		K = L
		goto ah
	}
	goto aj
A:
	if 4503599627370495 < uint64(n) {
		A = n
		l = r
		goto ak
	}
	z = n
	N = r
al:
	O = N + -1
	at = z << 1
	if uint64(z) < 2251799813685248 {
		z = at
		N = O
		goto al
	}
	A = at
	l = O
ak:
	if l <= 0 {
		goto am
	}
	au = A + -4503599627370496 | base.I64_extend_i32_u(l)<<52
an:
	f = base.F64_reinterpret_i64(au | d&int64(-9223372036854775807-1))
	goto f
am:
	au = int64(uint64(A) >> (uint(base.I64_extend_i32_u(1-l)) % 64))
	goto an
T:
	ay = float64(1.233984e+06)
	goto U
}
func Fn9901(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, b, y, z, j, A, B, C, D, E, k, l, F, G, H, I int32
	var J, K, L, N, n, o, O, P, Q, R, S, T, p, q, U, V int32
	var W, g, X, Y, Z, h, aa, ab, ac, i, ad, ae, af, ag int32
	var c, ah, ai, r, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int64
	var d, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int64
	var aK, s, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, e, aX int64
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int64
	var be, f, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs int64
	var bt, bu, bv, bw, bx, by, bz, bA, bB, bC int64
	var t, u, bD, v, w, bE, bF float64
	_, _, _ = Y, ab, ae
	x = m.G0
	b = x - 2896
	m.G0 = b
	if 33030144 <= uint32(b+816) {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(y-(b+816)) < 131073 {
		goto d
	}
	Fn8678(m, b+816)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j == 81 {
		goto j
	}
	if j == 31 {
		goto k
	}
	if j != 12 {
		goto l
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ai
	Fn8778(m, b+720, b+384)
	a = m.M
	r = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if 1 < uint64(r+-1) {
		goto m
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+720))
	u = float64(0)
	if base.F64_gt(t, u)|base.F64_lt(t, u) == 1 {
		goto e
	}
f:
	bv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bA
	Fn8759(m, b+800, b+192, b+176, b+160)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
n:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bC
b:
	m.G0 = b + 2896
	return
a:
	return
g:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bu
	goto b
c:
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bs
	Fn9107(m, b+768, b+480, b+464, b+448)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto g
o:
	ac = m.G0
	i = ac - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 33554442
	*(*int32)(unsafe.Add(a, uint32(i))) = 33554836
	ad = *(*int32)(unsafe.Add(a, _consts[68]))
	ae = Fn9991(m, ad, 33554854, i)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Z = m.G0
	h = Z - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 33554442
	*(*int32)(unsafe.Add(a, uint32(h))) = 33554836
	aa = *(*int32)(unsafe.Add(a, _consts[68]))
	ab = Fn9991(m, aa, 33554854, h)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	W = m.G0
	g = W - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 33554442
	*(*int32)(unsafe.Add(a, uint32(g))) = 33554836
	X = *(*int32)(unsafe.Add(a, _consts[68]))
	Y = Fn9991(m, X, 33554854, g)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a6
	Fn10157(m, b+752, b+144, 3128, 6359936)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+760))
	if R == 6 {
		goto r
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = be
	Fn9875(m, b+704, b+128, b+112, b+96, b+80)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
h:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bm
	goto b
j:
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aK
	Fn8778(m, b+688, b+672)
	a = m.M
	s = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if 1 < uint64(s+-1) {
		goto s
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+688))
	w = float64(0)
	if base.F64_gt(v, w)|base.F64_lt(v, w) == 1 {
		goto i
	}
	goto c
k:
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aI
	Fn8810(m, l0, b+432, b+416, b+400)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
e:
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = am
	Fn10157(m, b+784, b+352, 3128, 6354104)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+792))
	if C == 6 {
		goto t
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = au
	Fn9875(m, b+704, b+336, b+320, b+304, b+288)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
u:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aC
	goto n
m:
	if r == 0 {
		goto f
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ak
	A = Fn10003(m, b+368)
	a = m.M
	if A == 0 {
		goto f
	}
	goto e
t:
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	bD = *(*float64)(unsafe.Add(a, uint32(b)+784))
	k = base.I32_trunc_sat_f64_u(bD)
	l = *(*int32)(unsafe.Add(a, uint32(E+k)))
	if 10033 <= uint32(l) {
		goto q
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = d
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	F = *(*int32)(unsafe.Add(a, uint32(l<<2)+uint32(_consts[69])))
	m.T0[F].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+704, base.I64_extend_i32_u(k)|8589934592, b+272, b+256, b+240, b+224, b+208)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto u
i:
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aO
	Fn10157(m, b+736, b+640, 3128, 6359864)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+744))
	if K == 6 {
		goto v
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aW
	Fn9875(m, b+704, b+624, b+608, b+592, b+576)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
w:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = a4
	goto g
s:
	if s == 0 {
		goto c
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aM
	I = Fn10003(m, b+656)
	a = m.M
	if I == 0 {
		goto c
	}
	goto i
v:
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	bE = *(*float64)(unsafe.Add(a, uint32(b)+736))
	n = base.I32_trunc_sat_f64_u(bE)
	o = *(*int32)(unsafe.Add(a, uint32(N+n)))
	if 10033 <= uint32(o) {
		goto p
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = e
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e
	O = *(*int32)(unsafe.Add(a, uint32(o<<2)+uint32(_consts[69])))
	m.T0[O].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+704, base.I64_extend_i32_u(n)|8589934592, b+560, b+544, b+528, b+512, b+496)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto w
r:
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	bF = *(*float64)(unsafe.Add(a, uint32(b)+752))
	p = base.I32_trunc_sat_f64_u(bF)
	q = *(*int32)(unsafe.Add(a, uint32(T+p)))
	if 10033 <= uint32(q) {
		goto o
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = f
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	U = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[69])))
	m.T0[U].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+704, base.I64_extend_i32_u(p)|8589934592, b+64, b+48, b+32, b+16, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn9931(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var x, b, y, z, j, A, B, C, D, E, k, l, F, G, H, I int32
	var J, K, L, N, n, o, O, P, Q, R, S, T, p, q, U, V int32
	var W, d, X, Y, Z, e, aa, ab, ac, f, ad, ae, af, ag int32
	var c, ah, ai, r, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int64
	var av, aw, g, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int64
	var aK, aL, aM, aN, aO, s, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int64
	var aZ, a0, a1, a2, h, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int64
	var be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, i, bp, bq, br, bs int64
	var bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI int64
	var bJ, bK, bL, bM, bN, bO int64
	var t, u, bP, v, w, bQ, bR float64
	_, _, _ = Y, ab, ae
	x = m.G0
	b = x - 2896
	m.G0 = b
	if 33030144 <= uint32(b+832) {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(y-(b+832)) < 131073 {
		goto d
	}
	Fn8678(m, b+832)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j == 81 {
		goto j
	}
	if j == 31 {
		goto k
	}
	if j != 12 {
		goto l
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ai
	Fn8778(m, b+768, b+416)
	a = m.M
	r = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if 1 < uint64(r+-1) {
		goto m
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+768))
	u = float64(0)
	if base.F64_gt(t, u)|base.F64_lt(t, u) == 1 {
		goto e
	}
f:
	bH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bM
	Fn8759(m, b+816, b+208, b+192, b+176)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
n:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bO
b:
	m.G0 = b + 2896
	return
a:
	return
g:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bG
	goto b
c:
	bz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bE
	Fn9107(m, b+816, b+512, b+496, b+480)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto g
o:
	ac = m.G0
	f = ac - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 33554442
	*(*int32)(unsafe.Add(a, uint32(f))) = 33554836
	ad = *(*int32)(unsafe.Add(a, _consts[68]))
	ae = Fn9991(m, ad, 33554854, f)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Z = m.G0
	e = Z - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 33554442
	*(*int32)(unsafe.Add(a, uint32(e))) = 33554836
	aa = *(*int32)(unsafe.Add(a, _consts[68]))
	ab = Fn9991(m, aa, 33554854, e)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	W = m.G0
	d = W - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33554442
	*(*int32)(unsafe.Add(a, uint32(d))) = 33554836
	X = *(*int32)(unsafe.Add(a, _consts[68]))
	Y = Fn9991(m, X, 33554854, d)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = be
	Fn10157(m, b+784, b+160, 3128, 6361952)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+792))
	if R == 6 {
		goto r
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bo
	Fn9932(m, b+752, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
h:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(l0))) = by
	goto b
j:
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aO
	Fn8778(m, b+736, b+720)
	a = m.M
	s = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if 1 < uint64(s+-1) {
		goto s
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+736))
	w = float64(0)
	if base.F64_gt(v, w)|base.F64_lt(v, w) == 1 {
		goto i
	}
	goto c
k:
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aM
	Fn8810(m, l0, b+464, b+448, b+432)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
e:
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = am
	Fn10157(m, b+800, b+384, 3128, 6356120)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+808))
	if C == 6 {
		goto t
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aw
	Fn9932(m, b+752, b+368, b+352, b+336, b+320, b+304)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
u:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aG
	goto n
m:
	if r == 0 {
		goto f
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ak
	A = Fn10003(m, b+400)
	a = m.M
	if A == 0 {
		goto f
	}
	goto e
t:
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	bP = *(*float64)(unsafe.Add(a, uint32(b)+800))
	k = base.I32_trunc_sat_f64_u(bP)
	l = *(*int32)(unsafe.Add(a, uint32(E+k)))
	if 10033 <= uint32(l) {
		goto q
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = g
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g
	F = *(*int32)(unsafe.Add(a, uint32(l<<2)+uint32(_consts[69])))
	m.T0[F].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+752, base.I64_extend_i32_u(k)|12884901888, b+288, b+272, b+256, b+240, b+224)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto u
i:
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aS
	Fn10157(m, b+800, b+688, 3128, 6356192)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+808))
	if K == 6 {
		goto v
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a2
	Fn9932(m, b+752, b+672, b+656, b+640, b+624, b+608)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
w:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bc
	goto g
s:
	if s == 0 {
		goto c
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aQ
	I = Fn10003(m, b+704)
	a = m.M
	if I == 0 {
		goto c
	}
	goto i
v:
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+800))
	n = base.I32_trunc_sat_f64_u(bQ)
	o = *(*int32)(unsafe.Add(a, uint32(N+n)))
	if 10033 <= uint32(o) {
		goto p
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = h
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = h
	O = *(*int32)(unsafe.Add(a, uint32(o<<2)+uint32(_consts[69])))
	m.T0[O].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+752, base.I64_extend_i32_u(n)|12884901888, b+592, b+576, b+560, b+544, b+528)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto w
r:
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	bR = *(*float64)(unsafe.Add(a, uint32(b)+784))
	p = base.I32_trunc_sat_f64_u(bR)
	q = *(*int32)(unsafe.Add(a, uint32(T+p)))
	if 10033 <= uint32(q) {
		goto o
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = i
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bw
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	U = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[69])))
	m.T0[U].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+752, base.I64_extend_i32_u(p)|12884901888, b+64, b+48, b+32, b+16, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto h
	goto h
}
