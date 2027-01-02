package p231

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p230"
	"unsafe"
)

func Fn601(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var G, b, H, I, l, h, J, K, L, N, O, P, Q, R, S, T int32
	var U, V, W, X, Y, Z, aa, ab, ac, f, g, ad, ae, n, af, ag int32
	var i, ah, ai, j, aj, o, d, ak, al, p, am, an, q, e, ao, ap int32
	var r, aq, ar, as int32
	var c, s, t, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int64
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int64
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, u, a7, a8, a9, ba int64
	var bb, v, w, bc, bd, x, y, be, bf, bg, bh, bi, bj, bk, bl, bm int64
	var bn, bo, bp, bq, br, z, A, k, bs, bt, B, bu, C, bv, bw, bx int64
	var by, bz, D, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int64
	var E, F, bN, bO, bP, bQ, bR float64
	G = m.G0
	b = G - 2928
	m.G0 = b
	if 33030144 <= uint32(b+880) {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(H-(b+880)) < 131073 {
		goto e
	}
	Fn8678(m, b+880)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c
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
	E = *(*float64)(unsafe.Add(a, uint32(l2)))
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	F = *(*float64)(unsafe.Add(a, uint32(l3)))
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if t != 1 {
		goto g
	}
	if s != 1 {
		goto c
	}
	if base.F64_eq(E, F) != 0 {
		goto d
	}
c:
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aC
	L = Fn10129(m, b+512, 654776, 11)
	a = m.M
	if L != 0 {
		goto h
	}
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aE
	N = Fn10129(m, b+496, 654776, 11)
	a = m.M
	if N == 0 {
		goto i
	}
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4693871695105097728
a:
	m.G0 = b + 2928
	return
b:
	return
d:
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bM
	goto a
g:
	l = base.I32_wrap_i64(s)
	h = base.I32_wrap_i64(t)
	if h&-129 != 67 {
		goto j
	}
	if l&-129 == 67 {
		goto k
	}
j:
	if h != l {
		goto c
	}
	if h != 4 {
		goto l
	}
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aw
	J = Fn10146(m, b+576, b+560)
	a = m.M
	if J == 0 {
		goto d
	}
	goto c
l:
	if base.I32_trunc_sat_f64_u(E) == base.I32_trunc_sat_f64_u(F) {
		goto d
	}
	goto c
k:
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aA
	K = Fn10130(m, b+544, b+528)
	a = m.M
	if K == 0 {
		goto c
	}
	goto d
i:
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aG
	O = Fn10129(m, b+480, 645296, 7)
	a = m.M
	if O != 0 {
		goto m
	}
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aI
	P = Fn10129(m, b+464, 645296, 7)
	a = m.M
	if P == 0 {
		goto n
	}
m:
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aK
	Q = Fn10129(m, b+448, 645368, 6)
	a = m.M
	if Q != 0 {
		goto o
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aM
	R = Fn10129(m, b+432, 645368, 6)
	a = m.M
	if R == 0 {
		goto p
	}
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4693871695105097728
	goto a
n:
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aS
	U = Fn10129(m, b+384, 263232, 7)
	a = m.M
	if U != 0 {
		goto q
	}
	aT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aU
	V = Fn10129(m, b+368, 263232, 7)
	a = m.M
	if V == 0 {
		goto r
	}
q:
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aW
	W = Fn10129(m, b+352, 645368, 6)
	a = m.M
	if W != 0 {
		goto s
	}
	aX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aY
	X = Fn10129(m, b+336, 645368, 6)
	a = m.M
	if X == 0 {
		goto t
	}
s:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4693871695105097728
	goto a
p:
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aO
	S = Fn10129(m, b+416, 263232, 7)
	a = m.M
	if S != 0 {
		goto u
	}
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aQ
	T = Fn10129(m, b+400, 263232, 7)
	a = m.M
	if T == 0 {
		goto v
	}
u:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4688265903790358528
	goto a
v:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4693790262525165568
	goto a
r:
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a0
	Y = Fn10129(m, b+320, 645368, 6)
	a = m.M
	if Y != 0 {
		goto w
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a2
	Z = Fn10129(m, b+304, 645368, 6)
	a = m.M
	if Z == 0 {
		goto x
	}
w:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4693790881000456192
	goto a
t:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4688265903790358528
	goto a
x:
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a4
	aa = Fn10129(m, b+288, 175624, 6)
	a = m.M
	if aa != 0 {
		goto y
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a6
	ab = Fn10129(m, b+272, 175624, 6)
	a = m.M
	if ab == 0 {
		goto z
	}
y:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4685274407529086976
	goto a
z:
	ac = 0
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	g = f + l1
	bN = *(*float64)(unsafe.Add(a, uint32(g)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = bN
	u = int64(*(*uint8)(unsafe.Add(a, uint32(g)+1120)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = u
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a7
	Fn10157(m, b+848, b+256, 487464, 6060984)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bb
	ae = Fn10129(m, b+240, 647096, 9)
	a = m.M
	if ae == 0 {
		i = ac
		goto f
	}
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = v
	w = 4693805724407431168
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = w
	bc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = v
	n = Fn10151(m, b+224, b+208)
	a = m.M
	if n != 2 {
		i = n
		goto f
	}
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = x
	y = 4693805724407431168
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = y
	be = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = x
	af = Fn9093(m, b+192, b+176)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	i = af
f:
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_s(i)
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bg&4294967167 != 67 {
		goto A
	}
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bi
B:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bn&4294967167 != 67 {
		goto C
	}
	bo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bp
D:
	z = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = A
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = 4695876791997300736
	bs = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 4695876929436254208
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = k
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = B
	Fn10143(m, b+704, 5, b+624)
	a = m.M
	bu = *(*int64)(unsafe.Add(a, uint32(b)+712))
	bO = *(*float64)(unsafe.Add(a, uint32(b)+704))
	j = Fn10106(m, 0, 2)
	a = m.M
	bP = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[2])))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[3]))))
	o = 3
	Fn9120(m, b+768, o)
	a = m.M
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+768))
	d = f + base.I32_trunc_sat_f64_u(bQ)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(aj)
	ak = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ak)
	al = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(al)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = bP
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = B
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[4])))
	if p != 0 {
		goto E
	}
	am = Fn10115(m, 888232)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(am)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = C
	bv = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bx
	Fn9394(m, b+704, b+128, 2602176, b+112)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
F:
	by = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bz
	Fn10112(m, j, 0, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+j))) = 1
	q = 3
	Fn9120(m, b+752, q)
	a = m.M
	bR = *(*float64)(unsafe.Add(a, uint32(b)+752))
	e = f + base.I32_trunc_sat_f64_u(bR)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(bu)
	ao = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(ao)
	ap = 72
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(ap)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4695876379680440320
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = bO
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = base.F64_convert_i32_u(j)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(q)
	r = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[5])))
	if r != 0 {
		goto G
	}
	aq = Fn10115(m, 888272)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(aq)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	bA = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bC
	Fn9394(m, b+704, b+80, 2602248, b+64)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
H:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b))) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bK
	Fn9876(m, b+704, b+48, b+32, b+16, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4693805724407431168
	goto a
A:
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bk
	Fn9072(m, b+704, b+160)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	goto B
C:
	bq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = br
	Fn9072(m, b+704, b+144)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	goto D
E:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(p)
	goto F
G:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(r)
	goto H
}
func Fn1614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var as, b, at, au, av, c, r, s, e, aw, f, t, ax, B, C, D int32
	var ay, az, aA, E, g, aB, h, u, aC, F, G, H, aD, I, J, aE int32
	var K, i, aF, j, v, aG, L, N, O, aH, aI, aJ, aK, P, k, aL int32
	var l, w, aM, Q, R, S, aN, aO, aP, aQ, T, n, aR, o, x, aS int32
	var U, V, W, aT, aU, aV, aW, aX, aY, aZ, p, a0, q, y, a1, X int32
	var Y, Z, a2, a3, a4, a5 int32
	var d, aa, a6, a7, a8, a9, ab, ac, ad, ba, bb, bc, bd, be, bf, bg int64
	var bh, ae, af, ag, bi, bj, bk, bl, bm, ah, ai, bn, bo, bp, bq, br int64
	var bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, aj, ak, bD, bE, bF int64
	var bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, al, am, an, bR, bS int64
	var bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, z, A, ao, ap, b4 int64
	var b5, b6, b7 int64
	var b8, b9, ca, aq, ar, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl float64
	as = m.G0
	b = as - 2688
	m.G0 = b
	if 33030144 <= uint32(b+640) {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(at-(b+640)) < 131073 {
		goto c
	}
	Fn8678(m, b+640)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d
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
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	av = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	r = Fn10114(m, l1, 1)
	a = m.M
	s = c + r
	b8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(s)+8)) = b8
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(s)+16)) = uint8(aa)
	if uint32(base.I32_wrap_i64(aa)) < 3 {
		goto l
	}
	Fn10056(m, r)
	a = m.M
l:
	b9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a6 == 7 {
		goto m
	}
	e = 0
n:
	if e == 0 {
		f = av
		goto o
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = aw
o:
	if f == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[6])))
	if int32(uint32(t)>>16) != f {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	B = c + ax
	C = t & 65535
	D = C << 3
	a7 = int64(*(*uint8)(unsafe.Add(a, uint32(B+C+D&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a7
	ca = *(*float64)(unsafe.Add(a, uint32(B+D+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = ca
p:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ab
	Fn10157(m, b+608, b+416, 124552, 3411240)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if 1 < uint64(ad+-1) {
		goto q
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+608))
	ar = float64(0)
	if base.F64_gt(aq, ar)|base.F64_lt(aq, ar) == 1 {
		goto e
	}
b:
	bv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bw
	Fn9907(m, b+464, b+256)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = by
	P = 0
	cg = *(*float64)(unsafe.Add(a, uint32(l2)))
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bz == 7 {
		goto r
	}
	k = P
s:
	if k == 0 {
		l = P
		goto t
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aL
t:
	if l == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[7])))
	if int32(uint32(w)>>16) != l {
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	Q = c + aM
	R = w & 65535
	S = R << 3
	bA = int64(*(*uint8)(unsafe.Add(a, uint32(Q+R+S&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bA
	ch = *(*float64)(unsafe.Add(a, uint32(Q+S+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = ch
u:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aj
	bD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bE
	Fn9881(m, b+592, b+224, b+208)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+632))
	if aP == 0 {
		goto v
	}
	bF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bI
	Fn9166(m, b+576, b+192, 111656, b+176, 3411672, 1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bM
	T = 0
	ci = *(*float64)(unsafe.Add(a, uint32(l2)))
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bN == 7 {
		goto w
	}
	n = T
x:
	if n == 0 {
		o = T
		goto y
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = aR
y:
	if o == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[8])))
	if int32(uint32(x)>>16) != o {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	U = c + aS
	V = x & 65535
	W = V << 3
	bO = int64(*(*uint8)(unsafe.Add(a, uint32(U+V+W&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bO
	cj = *(*float64)(unsafe.Add(a, uint32(U+W+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = cj
z:
	al = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = al
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[9]))
	aW = Fn10113(m, aV+2102, r)
	a = m.M
	an = 6
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = an
	bR = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bR
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(aW)
	bS = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = an
	bV = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bT
	Fn9870(m, b+544, b+144, b+128, b+112)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+632))
	if aY == 0 {
		goto A
	}
	bW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bZ
	Fn9166(m, b+528, b+96, 127048, b+80, 3411888, 1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ck = *(*float64)(unsafe.Add(a, uint32(l2)))
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b0 == 7 {
		goto B
	}
	p = 0
C:
	if p == 0 {
		q = aU
		goto D
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = a0
D:
	if q == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[10])))
	if int32(uint32(y)>>16) != q {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	X = c + a1
	Y = y & 65535
	Z = Y << 3
	b1 = int64(*(*uint8)(unsafe.Add(a, uint32(X+Y+Z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b1
	cl = *(*float64)(unsafe.Add(a, uint32(X+Z+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = cl
i:
	z = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = A
	ao = 4682110287942254592
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ao
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b7
	*(*int64)(unsafe.Add(a, uint32(b))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	a3 = m.ExcPending
	if a3 == 0 {
		m.G0 = b + 2688
		return
	}
a:
	return
m:
	e = base.I32_trunc_sat_f64_u(b9)
	goto n
d:
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a9
	Fn9162(m, b+464, b+432, 245536, 3411168)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto p
e:
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bd
	E = 0
	cb = *(*float64)(unsafe.Add(a, uint32(l2)))
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if be == 7 {
		goto E
	}
	g = E
F:
	if g == 0 {
		h = E
		goto G
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = aB
G:
	if h == 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[11])))
	if int32(uint32(u)>>16) != h {
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	F = c + aC
	G = u & 65535
	H = G << 3
	bf = int64(*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bf
	cc = *(*float64)(unsafe.Add(a, uint32(F+H+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = cc
H:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 37
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(I)
	J = c + I
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(J)+144)))
	cd = *(*float64)(unsafe.Add(a, uint32(J)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ag
	bi = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bi
	Fn10157(m, b+512, b+368, 240336, 3411384)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	K = 0
	ce = *(*float64)(unsafe.Add(a, uint32(l2)))
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bj == 7 {
		goto I
	}
	i = K
J:
	if i == 0 {
		j = K
		goto K
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aF
K:
	if j == 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[12])))
	if int32(uint32(v)>>16) != j {
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	L = c + aG
	N = v & 65535
	O = N << 3
	bk = int64(*(*uint8)(unsafe.Add(a, uint32(L+N+O&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bk
	cf = *(*float64)(unsafe.Add(a, uint32(L+O+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = cf
L:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ah
	Fn10157(m, b+480, b+336, 262944, 3411528)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bq = *(*int64)(unsafe.Add(a, uint32(l2)))
	br = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bp
	Fn9876(m, b+464, b+320, b+304, b+288, b+272)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
q:
	if ad == 0 {
		goto b
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bb
	aA = Fn10003(m, b+400)
	a = m.M
	if aA == 0 {
		goto b
	}
	goto e
E:
	g = base.I32_trunc_sat_f64_u(cb)
	goto F
j:
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bh
	Fn9162(m, b+464, b+384, 245448, 3411312)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto H
I:
	i = base.I32_trunc_sat_f64_u(ce)
	goto J
k:
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bm
	Fn9162(m, b+464, b+352, 245536, 3411456)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto L
r:
	k = base.I32_trunc_sat_f64_u(cg)
	goto s
f:
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bC
	Fn9162(m, b+464, b+240, 294576, 3411600)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto u
A:
	Fn10017(m, 42, 96824)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn10017(m, 42, 96824)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	n = base.I32_trunc_sat_f64_u(ci)
	goto x
g:
	bP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bQ
	Fn9162(m, b+464, b+160, 292560, 3411744)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto z
B:
	p = base.I32_trunc_sat_f64_u(ck)
	goto C
h:
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b3
	Fn9162(m, b+464, b+64, 245008, 3411960)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn1983(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var G, a, H, I, J, K, d, j, e, n, o, L, N, O, P, Q int32
	var R, S, T, U, V, f, g, p, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, h, i, q, r, ah, ai, aj, ak, al, am int32
	var c, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int64
	var aC, aD, aE, aF, aG, s, t, k, aH, aI, aJ, aK, aL, aM, aN, aO int64
	var aP, aQ, aR, aS, u, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int64
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, v, w, x, bf, bg int64
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, y, z, A, bs, bt int64
	var B, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, C, D, E int64
	var bG, bH, bI, bJ, bK, bL, F int64
	var bM, l float64
	G = m.G0
	a = G - 3088
	m.G0 = a
	if 33030144 <= uint32(a+1040) {
		goto c
	}
	H = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(H-(a+1040)) < 131073 {
		goto c
	}
	Fn8678(m, a+1040)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = c
	an = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = ao
	Fn10157(m, a+800, a+528, 97168, 4678584)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	bM = *(*float64)(unsafe.Add(b, uint32(a)+800))
	K = *(*int32)(unsafe.Add(b, uint32(a)+808))
	d = *(*int32)(unsafe.Add(b, _consts[1]))
	j = d + l1
	l = *(*float64)(unsafe.Add(b, uint32(j)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+1024)) = l
	e = int32(*(*uint8)(unsafe.Add(b, uint32(j)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = base.I64_extend_i32_u(e) & 255
	if K != 7 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(bM) == 0 {
		goto g
	}
f:
	n = e & 255
	if n == 0 {
		goto d
	}
	o = base.I32_trunc_sat_f64_u(l)
	if n != 7 {
		goto h
	}
	if o == 0 {
		goto d
	}
h:
	ap = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = aq
	Fn10157(m, a+1008, a+512, 97168, 4678656)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(b, uint32(j)))
	ar = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = as
	Fn1976(m, a+992, N, a+496)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	if at&4294967167 != 67 {
		goto i
	}
	au = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = av
j:
	ay = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = aB
	Fn10157(m, a+960, a+464, 142488, 4678728)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(b, uint32(a)+968))
	if aC&4294967167 != 67 {
		goto k
	}
	aD = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = aE
l:
	s = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = t
	k = 195
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = 4693615096578965504
	aH = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = 4693615234017918976
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = 0
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = k
	Fn10143(m, a+928, 5, a+720)
	b = m.M
	if e&255 != 72 {
		goto m
	}
	S = *(*int32)(unsafe.Add(b, uint32(d+o)+12))
	if S == 0 {
		goto n
	}
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aK
	Fn10157(m, a+880, a+368, 111680, 4678800)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aQ
	Fn9870(m, a+896, a+352, a+336, a+320)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
b:
	F = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = F
	*(*int64)(unsafe.Add(b, uint32(l0))) = F
	m.G0 = a + 3088
	return
a:
	return
d:
	Fn10017(m, 42, 97192)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if e&255 != 72 {
		goto o
	}
	Z = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(l))+12))
	if Z == 0 {
		goto p
	}
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = a5
	Fn10157(m, a+976, a+160, 111680, 4678872)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = a9
	Fn10157(m, a+944, a+144, 142488, 4678944)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(b, uint32(a)+952))
	if ba&4294967167 != 67 {
		goto q
	}
	bb = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = bc
r:
	v = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = w
	x = 195
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = 4693615302737395712
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = 0
	Fn10143(m, a+912, 3, a+656)
	b = m.M
	bf = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bk
	Fn9870(m, a+1008, a+112, a+96, a+80)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
i:
	aw = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = ax
	Fn9072(m, a+800, a+480)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto j
k:
	aF = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aG
	Fn9072(m, a+800, a+448)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto l
m:
	aW = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aX
	Fn10157(m, a+864, a+432, 111680, 6269208)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = a3
	Fn9870(m, a+912, a+416, a+400, a+384)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
n:
	V = int32(*(*uint8)(unsafe.Add(b, _consts[13])))
	f = Fn10049(m, V, 72)
	b = m.M
	g = d + f
	*(*int64)(unsafe.Add(b, uint32(g)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(g)+4)) = f + 16
	p = 0
	*(*int32)(unsafe.Add(b, uint32(g))) = p
	aR = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = aS
	Fn10109(m, f, p, a+304)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(g))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+704)) = base.F64_convert_i32_u(f)
	u = 72
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = u
	aT = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aV
	Fn9301(m, a+896, a+288, a+272)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
o:
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = by
	Fn10157(m, a+864, a+256, 111680, 6269280)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bA
	Fn10157(m, a+848, a+240, 142488, 6269352)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(b, uint32(a)+856))
	if bB&4294967167 != 67 {
		goto s
	}
	bC = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = bD
e:
	C = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = D
	E = 195
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = 4693615302737395712
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = 0
	Fn10143(m, a+816, 3, a+544)
	b = m.M
	bG = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bL
	Fn9870(m, a+800, a+208, a+192, a+176)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
p:
	bl = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bm
	Fn10157(m, a+992, a+64, 142488, 4679016)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	if bn&4294967167 != 67 {
		goto t
	}
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = bp
u:
	y = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = z
	A = 195
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = 4693615302737395712
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = 0
	Fn10143(m, a+960, 3, a+608)
	b = m.M
	ag = int32(*(*uint8)(unsafe.Add(b, _consts[13])))
	h = Fn10049(m, ag, 72)
	b = m.M
	i = d + h
	*(*int64)(unsafe.Add(b, uint32(i)+8)) = 2
	q = 16
	*(*int32)(unsafe.Add(b, uint32(i)+4)) = h + q
	r = 0
	*(*int32)(unsafe.Add(b, uint32(i))) = r
	bs = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bt
	Fn10109(m, h, r, a+32)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(i))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+592)) = base.F64_convert_i32_u(h)
	B = 72
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = B
	bu = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a))) = bw
	Fn9301(m, a+1008, a+q, a)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
q:
	bd = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = be
	Fn9072(m, a+800, a+128)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto r
t:
	bq = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = br
	Fn9072(m, a+800, a+48)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto u
s:
	bE = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bF
	Fn9072(m, a+800, a+224)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn2082(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aF, b, aG, aH, C, c, d, aI, e, u, aJ, D, E, F, aK, aL int32
	var G, f, aM, g, v, aN, H, I, J, aO, aP, K, h, aQ, i, w int32
	var aR, L, N, O, aS, aT, P, j, aU, k, x, aV, Q, R, S, aW int32
	var aX, T, l, aY, n, y, aZ, U, V, W, a0, a1, X, o, a2, p int32
	var z, a3, Y, Z, aa, a4, a5, ab, q, a6, r, A, a7, ac, ad, ae int32
	var a8, a9, ba, af, s, bb, t, B, bc, ag, ah, ai, bd, be, bf int32
	var aj, bg, bh, bi, bj, bk, bl, ak, al, am, an, bm, bn, bo, bp, bq int64
	var br, ao, ap, bs, bt, bu, bv, bw, bx, by, bz, aq, ar, as, at, bA int64
	var bB, bC, bD, bE, bF, au, av, bG, bH, bI, bJ, bK, bL, bM, bN, aw int64
	var ax, ay, az, bO, bP, bQ, bR, bS, bT, aA, aB, bU, bV, bW, bX, bY int64
	var bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce int64
	var cf, aC, aD, cg, ch, ci, cj, aE int64
	var ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz float64
	aF = m.G0
	b = aF - 2624
	m.G0 = b
	if 33030144 <= uint32(b+576) {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aG-(b+576)) < 131073 {
		goto b
	}
	Fn8678(m, b+576)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
b:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aj
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bh
	C = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	ck = *(*float64)(unsafe.Add(a, uint32(l2)))
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bi == 7 {
		goto k
	}
	d = C
l:
	if d == 0 {
		e = C
		goto m
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = aI
m:
	if e == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[14])))
	if int32(uint32(u)>>16) != e {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	D = c + aJ
	E = u & 65535
	F = E << 3
	bj = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bj
	cl = *(*float64)(unsafe.Add(a, uint32(D+F+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = cl
n:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = al
	am = 4683248282477002752
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = am
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ak
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bm
	Fn9870(m, b+512, b+432, b+416, b+400)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	G = 0
	cm = *(*float64)(unsafe.Add(a, uint32(l2)))
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bo == 7 {
		goto o
	}
	f = G
p:
	if f == 0 {
		g = G
		goto q
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = aM
q:
	if g == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[15])))
	if int32(uint32(v)>>16) != g {
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	H = c + aN
	I = v & 65535
	J = I << 3
	bp = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bp
	cn = *(*float64)(unsafe.Add(a, uint32(H+J+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = cn
r:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ao
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bt
	Fn9881(m, b+512, b+368, b+352)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bv
	K = 0
	co = *(*float64)(unsafe.Add(a, uint32(l2)))
	bw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bw == 7 {
		goto s
	}
	h = K
t:
	if h == 0 {
		i = K
		goto u
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = aQ
u:
	if i == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[16])))
	if int32(uint32(w)>>16) != i {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	L = c + aR
	N = w & 65535
	O = N << 3
	bx = int64(*(*uint8)(unsafe.Add(a, uint32(L+N+O&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bx
	cp = *(*float64)(unsafe.Add(a, uint32(L+O+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = cp
v:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ar
	as = 4687769474290417664
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = as
	at = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aq
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bA
	Fn9870(m, b+512, b+320, b+304, b+288)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	P = 0
	cq = *(*float64)(unsafe.Add(a, uint32(l2)))
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bC == 7 {
		goto w
	}
	j = P
x:
	if j == 0 {
		k = P
		goto y
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = aU
y:
	if k == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[17])))
	if int32(uint32(x)>>16) != k {
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	Q = c + aV
	R = x & 65535
	S = R << 3
	bD = int64(*(*uint8)(unsafe.Add(a, uint32(Q+R+S&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bD
	cr = *(*float64)(unsafe.Add(a, uint32(Q+S+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = cr
z:
	au = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = au
	bG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bH
	Fn9881(m, b+512, b+256, b+240)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bJ
	T = 0
	cs = *(*float64)(unsafe.Add(a, uint32(l2)))
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bK == 7 {
		goto A
	}
	l = T
B:
	if l == 0 {
		n = T
		goto C
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = aY
C:
	if n == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[18])))
	if int32(uint32(y)>>16) != n {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	U = c + aZ
	V = y & 65535
	W = V << 3
	bL = int64(*(*uint8)(unsafe.Add(a, uint32(U+V+W&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bL
	ct = *(*float64)(unsafe.Add(a, uint32(U+W+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = ct
D:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ax
	ay = 4684929710633779200
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ay
	az = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aw
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bO
	Fn9870(m, b+512, b+208, b+192, b+176)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	X = 0
	cu = *(*float64)(unsafe.Add(a, uint32(l2)))
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bQ == 7 {
		goto E
	}
	o = X
F:
	if o == 0 {
		p = X
		goto G
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = a2
G:
	if p == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[19])))
	if int32(uint32(z)>>16) != p {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	Y = c + a3
	Z = z & 65535
	aa = Z << 3
	bR = int64(*(*uint8)(unsafe.Add(a, uint32(Y+Z+aa&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bR
	cv = *(*float64)(unsafe.Add(a, uint32(Y+aa+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = cv
H:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aA
	bU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bV
	Fn9881(m, b+512, b+144, b+128)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bX
	ab = 0
	cw = *(*float64)(unsafe.Add(a, uint32(l2)))
	bY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bY == 7 {
		goto I
	}
	q = ab
J:
	if q == 0 {
		r = ab
		goto K
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = a6
K:
	if r == 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[20])))
	if int32(uint32(A)>>16) != r {
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	ac = c + a7
	ad = A & 65535
	ae = ad << 3
	bZ = int64(*(*uint8)(unsafe.Add(a, uint32(ac+ad+ae&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bZ
	cx = *(*float64)(unsafe.Add(a, uint32(ac+ae+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = cx
L:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b5
	Fn10157(m, b+528, b+96, 111736, 3869232)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	ca = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b8
	Fn9870(m, b+512, b+80, b+64, b+48)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	af = 0
	cy = *(*float64)(unsafe.Add(a, uint32(l2)))
	cc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cc == 7 {
		goto M
	}
	s = af
N:
	if s == 0 {
		t = af
		goto O
	}
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = bb
O:
	if t == 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[21])))
	if int32(uint32(B)>>16) != t {
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	ag = c + bc
	ah = B & 65535
	ai = ah << 3
	cd = int64(*(*uint8)(unsafe.Add(a, uint32(ag+ah+ai&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cd
	cz = *(*float64)(unsafe.Add(a, uint32(ag+ai+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = cz
P:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aC
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ch
	Fn9881(m, b+512, b+16, b)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bf == 0 {
		goto Q
	}
	ci = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cj
R:
	m.G0 = b + 2624
	return
a:
	return
k:
	d = base.I32_trunc_sat_f64_u(ck)
	goto l
c:
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bl
	Fn9162(m, b+512, b+448, 444072, 3868728)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto n
o:
	f = base.I32_trunc_sat_f64_u(cm)
	goto p
d:
	bq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = br
	Fn9162(m, b+512, b+384, 444040, 3868800)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto r
s:
	h = base.I32_trunc_sat_f64_u(co)
	goto t
e:
	by = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bz
	Fn9162(m, b+512, b+336, 444072, 3868872)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto v
w:
	j = base.I32_trunc_sat_f64_u(cq)
	goto x
f:
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bF
	Fn9162(m, b+512, b+272, 444040, 3868944)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto z
A:
	l = base.I32_trunc_sat_f64_u(cs)
	goto B
g:
	bM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bN
	Fn9162(m, b+512, b+224, 444072, 3869016)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto D
E:
	o = base.I32_trunc_sat_f64_u(cu)
	goto F
h:
	bS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bT
	Fn9162(m, b+512, b+160, 444040, 3869088)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto H
I:
	q = base.I32_trunc_sat_f64_u(cw)
	goto J
i:
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b1
	Fn9162(m, b+512, b+112, 443768, 3869160)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto L
M:
	s = base.I32_trunc_sat_f64_u(cy)
	goto N
j:
	ce = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cf
	Fn9162(m, b+512, b+32, 268064, 3869304)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto P
Q:
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aE
	*(*int64)(unsafe.Add(a, uint32(l0))) = aE
	goto R
}
func Fn2632(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var V, a, W, X, Y, d, Z, aa, ab, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, al, am, an, ao, ap, k, g, aq, ar, as, at, au, av int32
	var c, l, n, o, aw, ax, ay, az, aA, aB, aC, p, aD, aE, q, r int64
	var s, t, aF, aG, aH, aI, aJ, aK, u, v, aL, aM, aN, aO, aP, aQ int64
	var aR, aS, w, x, aT, aU, aV, aW, aX, aY, h, aZ, a0, a1, e, y int64
	var z, a2, a3, a4, a5, a6, a7, a8, a9, A, B, i, j, ba, bb, bc int64
	var bd, be, bf, C, D, bg, bh, bi, bj, E, F, bk, bl, bm, bn, bo int64
	var bp, bq, br, G, H, f, bs, bt, bu, bv, I, J, K, L, bw, bx int64
	var N, O, by, bz, bA, bB int64
	var bC, bD, bE, P, Q, R, S, bF, bG, T, U, bH, bI float64
	V = m.G0
	a = V - 3088
	m.G0 = a
	if 33030144 <= uint32(a+1040) {
		goto d
	}
	W = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(W-(a+1040)) < 131073 {
		goto d
	}
	Fn8678(m, a+1040)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = c
	Y = *(*int32)(unsafe.Add(b, _consts[1]))
	d = Y + l1
	l = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[22]))))
	bC = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[23])))
	*(*float64)(unsafe.Add(b, uint32(a)+1008)) = bC
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = l
	bD = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[24])))
	n = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[25]))))
	*(*float64)(unsafe.Add(b, uint32(a)+976)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = n
	*(*float64)(unsafe.Add(b, uint32(a)+992)) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = 37
	bE = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[26])))
	o = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[27]))))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = o
	*(*float64)(unsafe.Add(b, uint32(a)+960)) = bE
	aw = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = c
	ax = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = o
	aA = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = aA
	Fn9933(m, a+944, a+736, a+720, a+704, a+688, a+672)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(b, uint32(a)+952))
	if aa != 6 {
		goto j
	}
	aB = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = aC
	Fn8778(m, a+800, a+576)
	b = m.M
	p = *(*int64)(unsafe.Add(b, uint32(a)+808))
	if 1 < uint64(p+-1) {
		goto k
	}
	P = *(*float64)(unsafe.Add(b, uint32(a)+800))
	Q = float64(0)
	if base.F64_gt(P, Q)|base.F64_lt(P, Q) == 1 {
		goto e
	}
f:
	w = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = w
	aT = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aW
	Fn9870(m, a+912, a+464, a+448, a+432)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
l:
	aX = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = aY
m:
	h = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = h
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = aZ
	if 1 < uint64(h+-1) {
		goto n
	}
	R = *(*float64)(unsafe.Add(b, uint32(a)+928))
	S = float64(0)
	if base.F64_gt(R, S)|base.F64_lt(R, S) == 1 {
		goto g
	}
h:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
i:
	m.G0 = a + 3088
	return
a:
	return
j:
	u = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = u
	Fn10157(m, a+832, a+656, 96720, 6313200)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = aS
	Fn9876(m, a+928, a+640, a+624, a+608, a+592)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto m
e:
	q = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = q
	Fn10157(m, a+880, a+544, 96720, 5857152)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = s
	aF = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = aK
	Fn9876(m, a+912, a+528, a+512, a+496, a+480)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto l
k:
	if p == 0 {
		goto f
	}
	aD = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = aE
	ab = Fn10003(m, a+560)
	b = m.M
	if ab == 0 {
		goto f
	}
	goto e
g:
	bF = *(*float64)(unsafe.Add(b, uint32(d)+248))
	*(*float64)(unsafe.Add(b, uint32(a)+1008)) = bF
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = e
	y = int64(*(*uint8)(unsafe.Add(b, uint32(d)+256)))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = y
	bG = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[28])))
	z = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[29]))))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = z
	*(*float64)(unsafe.Add(b, uint32(a)+992)) = bG
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = z
	Fn9876(m, a+976, a+400, a+384, a+368, a+352)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = a7
	Fn10157(m, a+960, a+336, 596736, 5857224)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = a9
	Fn10157(m, a+768, a+320, 268120, 5857296)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = A
	Fn10157(m, a+768, a+304, 317016, 5857368)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = i
	j = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = i
	Fn10157(m, a+896, a+288, 433120, 5857440)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bd
	Fn10157(m, a+864, a+272, 214592, 5857512)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bf
	Fn10157(m, a+768, a+256, 368, 5857584)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = D
	bg = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = C
	Fn9870(m, a+848, a+240, a+224, a+208)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	T = *(*float64)(unsafe.Add(b, uint32(a)+1024))
	E = *(*int64)(unsafe.Add(b, uint32(a)+856))
	U = *(*float64)(unsafe.Add(b, uint32(a)+848))
	F = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	if F != 1 {
		goto o
	}
	if E != 1 {
		goto b
	}
	if base.F64_eq(T, U) != 0 {
		goto c
	}
b:
	bH = *(*float64)(unsafe.Add(b, uint32(d)+248))
	*(*float64)(unsafe.Add(b, uint32(a)+1008)) = bH
	G = int64(*(*uint8)(unsafe.Add(b, uint32(d)+256)))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = G
	H = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[29]))))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = H
	bI = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[28])))
	*(*float64)(unsafe.Add(b, uint32(a)+992)) = bI
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = f
	bs = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = H
	bv = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bv
	Fn9876(m, a+768, a+128, a+112, a+96, a+80)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = I
	Fn10157(m, a+768, a+64, 594864, 5857656)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = K
	bw = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bx
	Fn10157(m, a+768, a+48, 183536, 5857728)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = O
	by = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bB
	*(*int64)(unsafe.Add(b, uint32(a))) = O
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = N
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto i
n:
	if h == 0 {
		goto h
	}
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = a1
	ah = Fn10003(m, a+416)
	b = m.M
	if ah == 0 {
		goto h
	}
	goto g
c:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	goto i
o:
	k = base.I32_wrap_i64(E)
	g = base.I32_wrap_i64(F)
	if g&-129 != 67 {
		goto p
	}
	if k&-129 == 67 {
		goto q
	}
p:
	if g != k {
		goto b
	}
	if g != 4 {
		goto r
	}
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bn
	aq = Fn10146(m, a+192, a+176)
	b = m.M
	if aq == 0 {
		goto c
	}
	goto b
r:
	if base.I32_trunc_sat_f64_u(T) == base.I32_trunc_sat_f64_u(U) {
		goto c
	}
	goto b
q:
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = br
	ar = Fn10130(m, a+160, a+144)
	b = m.M
	if ar == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn3267(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aq, b, ar, as, at, f, v, au, av, aw, ax, p, w, ay, az, aA int32
	var aB, aC, aD, aE, aF, x, h, i, aG, j, q, aH, y, z, A, aI int32
	var aJ, aK, aL, aM, B, aN, aO, aP, aQ, aR, C, aS, aT, aU int32
	var c, D, aV, aW, E, aX, aY, aZ, a0, a1, F, a2, a3, a4, G, a5 int64
	var H, I, e, k, l, a6, a7, J, a8, a9, ba, bb, bc, bd, be, bf int64
	var K, L, bg, bh, bi, bj, bk, bl, N, bm, bn, bo, bp, r, bq, br int64
	var bs, bt, bu, bv, bw, bx, by, bz, bA, s, t, bB, bC, bD, bE, O int64
	var bF, bG, P, bH, bI, Q, bJ, R, S, bK, bL, T, bM, bN, bO, bP int64
	var U, bQ, V, W, bR, bS, X, bT, bU int64
	var u, Y, Z, bV, bW, bX, aa, bY, ab, n, d, o, ac, ad, ae, af float64
	var ag, ah, bZ, b0, ai, aj, ak, b1, al, am, an, b2, ao, ap, g float64
	_ = ax
	aq = m.G0
	b = aq - 2688
	m.G0 = b
	if 33030144 <= uint32(b+624) {
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ar-(b+624)) < 131073 {
		goto k
	}
	Fn8678(m, b+624)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
k:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(D+-1) {
		goto r
	}
	u = float64(0)
	Y = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_gt(Y, u)|base.F64_lt(Y, u) == 1 {
		goto l
	}
	g = u
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = g
	m.G0 = b + 2688
	return
a:
	return
l:
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 2
	E = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	f = base.I32_wrap_i64(E)
	v = base.B2i32(2 < uint32(f&-5)) & base.B2i32(f&-129 != 67)
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(v)
	if v == 0 {
		goto s
	}
	aX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aY
	Fn10157(m, b+592, b+464, 434464, 3737616)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+600))
	bV = *(*float64)(unsafe.Add(a, uint32(b)+592))
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a1
	Fn10157(m, b+2672, b+448, 435032, 3737688)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = F
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a2
	bW = *(*float64)(unsafe.Add(a, uint32(b)+592))
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a4
	Fn10157(m, b+2672, b+432, 435048, 3737760)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = G
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a5
	bX = *(*float64)(unsafe.Add(a, uint32(b)+592))
	n = bX
	e = aZ
	d = bV
	k = F
	o = bW
	l = G
t:
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a7
	p = base.I32_wrap_i64(l)
m:
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = l
	J = *(*int64)(unsafe.Add(a, uint32(b)+584))
	ac = *(*float64)(unsafe.Add(a, uint32(b)+576))
	if l != 1 {
		goto u
	}
	if J != 1 {
		goto c
	}
	if base.F64_ne(n, ac) != 0 {
		goto c
	}
d:
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = k
	if 1 < uint64(k+-1) {
		goto v
	}
	ah = float64(0)
	if base.F64_gt(o, ah)|base.F64_lt(o, ah) != 1 {
		goto h
	}
g:
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = e
	P = e + -1
	if 1 < uint64(P) {
		goto w
	}
	ak = float64(0)
	if base.F64_gt(d, ak)|base.F64_lt(d, ak) == 1 {
		goto x
	}
n:
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(l1)
	aM = *(*int32)(unsafe.Add(a, _consts[1]))
	B = aM + l1
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	b1 = *(*float64)(unsafe.Add(a, uint32(B)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bJ
	Fn10157(m, b+2672, b+128, 318968, 3738048)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	bK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bL
	Fn9889(m, b+512, b+112, b+96)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if 1 < uint64(T+-1) {
		goto y
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+512))
	am = float64(0)
	if base.F64_gt(al, am)|base.F64_lt(al, am) == 1 {
		goto b
	}
o:
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = d
	if 1 < uint64(P) {
		goto z
	}
x:
	an = float64(0)
	if base.F64_gt(d, an)|base.F64_lt(d, an) != 1 {
		goto i
	}
e:
	g = float64(0)
	goto f
r:
	Z = float64(0)
	if D == 0 {
		g = Z
		goto f
	}
	aV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aW
	at = Fn10003(m, b+480)
	a = m.M
	if at == 0 {
		g = Z
		goto f
	}
	goto l
s:
	aa = float64(0)
	bY = *(*float64)(unsafe.Add(a, uint32(l4)))
	ax = base.B2i32(f == 2)
	if f == 2 {
		goto A
	}
	ab = aa
B:
	H = 0
	if f == 2 {
		goto C
	}
	I = H
D:
	n = aa
	e = I
	d = ab
	k = 0
	o = float64(0)
	l = H
	goto t
A:
	ab = bY
	goto B
C:
	I = E
	goto D
b:
	g = float64(1)
	goto f
c:
	K = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = K
	Fn10157(m, b+560, b+352, 435008, 3737904)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bl
	Fn9870(m, b+544, b+336, b+320, b+304)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if 1 < uint64(N+-1) {
		goto E
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+544))
	ae = float64(0)
	if base.F64_gt(ad, ae)|base.F64_lt(ad, ae) != 1 {
		goto j
	}
	goto b
u:
	w = base.I32_wrap_i64(J)
	if p&-129 != 67 {
		goto F
	}
	if w&-129 == 67 {
		goto G
	}
F:
	if p != w {
		goto c
	}
	if p != 4 {
		goto H
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bb
	ay = Fn10146(m, b+416, b+400)
	a = m.M
	if ay != 0 {
		goto c
	}
	goto d
G:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bf
	az = Fn10130(m, b+384, b+368)
	a = m.M
	if az != 0 {
		goto d
	}
	goto c
H:
	if base.I32_trunc_sat_f64_u(n) != base.I32_trunc_sat_f64_u(ac) {
		goto c
	}
	goto d
j:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bp
	Fn10157(m, b+608, b+272, 317016, 3737832)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = r
	bq = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bq
	if 1 < uint64(r+-1) {
		goto I
	}
	af = *(*float64)(unsafe.Add(a, uint32(b)+608))
	ag = float64(0)
	if base.F64_gt(af, ag)|base.F64_lt(af, ag) == 1 {
		goto m
	}
	goto d
E:
	if N == 0 {
		goto j
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bn
	aC = Fn10003(m, b+288)
	a = m.M
	if aC != 0 {
		goto b
	}
	goto j
I:
	if r == 0 {
		goto d
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bs
	aE = Fn10003(m, b+256)
	a = m.M
	if aE != 0 {
		goto m
	}
	goto d
h:
	bv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bw
	x = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	bZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	bx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bx == 7 {
		goto J
	}
	i = x
K:
	if i == 0 {
		j = x
		goto L
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(h+i)+6)))
	j = aG
L:
	if j == 0 {
		goto p
	}
	q = *(*int32)(unsafe.Add(a, uint32(h+j<<2&28)+uint32(_consts[30])))
	if int32(uint32(q)>>16) != j {
		goto p
	}
	aH = *(*int32)(unsafe.Add(a, uint32(h+i)+12))
	y = h + aH
	z = q & 65535
	A = z << 3
	by = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = by
	b0 = *(*float64)(unsafe.Add(a, uint32(y+A+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = b0
M:
	s = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = t
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bE
	Fn9870(m, b+528, b+208, b+192, b+176)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if 1 < uint64(O+-1) {
		goto N
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+528))
	aj = float64(0)
	if base.F64_gt(ai, aj)|base.F64_lt(ai, aj) == 1 {
		goto b
	}
	goto g
v:
	if k == 0 {
		goto h
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bu
	aF = Fn10003(m, b+240)
	a = m.M
	if aF != 0 {
		goto g
	}
	goto h
J:
	i = base.I32_trunc_sat_f64_u(bZ)
	goto K
p:
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bA
	Fn9162(m, b+2672, b+224, 434432, 3737976)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto M
N:
	if O == 0 {
		goto g
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bG
	aK = Fn10003(m, b+160)
	a = m.M
	if aK != 0 {
		goto b
	}
	goto g
i:
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(l1)
	aR = *(*int32)(unsafe.Add(a, _consts[1]))
	C = aR + l1
	U = int64(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	b2 = *(*float64)(unsafe.Add(a, uint32(C)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bQ
	Fn10157(m, b+2672, b+48, 435064, 3738120)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	bR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bS
	Fn9889(m, b+496, b+32, b+16)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if 1 < uint64(X+-1) {
		goto O
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+496))
	ap = float64(0)
	if base.F64_gt(ao, ap)|base.F64_lt(ao, ap) == 1 {
		goto b
	}
	goto e
q:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bP
	aQ = Fn10003(m, b+64)
	a = m.M
	if aQ != 0 {
		goto e
	}
	goto i
z:
	if e == 0 {
		goto i
	}
	goto q
w:
	if e == 0 {
		goto n
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bI
	aL = Fn10003(m, b+144)
	a = m.M
	if aL == 0 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = d
	goto q
y:
	if T == 0 {
		goto o
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bN
	aP = Fn10003(m, b+80)
	a = m.M
	if aP != 0 {
		goto b
	}
	goto o
O:
	if X == 0 {
		goto e
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b))) = bU
	aU = Fn10003(m, b)
	a = m.M
	if aU != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn3385(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var h, a, i, j, d, k, l, f, n, o, p int32
	var q, r, s float64
	var c, g, t, u, v, w, x, y, z, A, B, C, D, E, F, G int64
	var e, H int64
	h = m.G0
	a = h - 2272
	m.G0 = a
	if 33030144 <= uint32(a+224) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(i-(a+224)) < 131073 {
		goto b
	}
	Fn8678(m, a+224)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	d = *(*int32)(unsafe.Add(b, _consts[1]))
	k = *(*int32)(unsafe.Add(b, uint32(d+l1)))
	l = *(*int32)(unsafe.Add(b, uint32(d+k)))
	f = d + l
	q = *(*float64)(unsafe.Add(b, uint32(f)+uint32(_consts[31])))
	*(*float64)(unsafe.Add(b, uint32(a)+192)) = q
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	g = int64(*(*uint8)(unsafe.Add(b, uint32(f)+uint32(_consts[32]))))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	t = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = v
	Fn9870(m, a+208, a+64, a+48, a+32)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+216))
	if w&4294967167 != 67 {
		goto d
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = y
e:
	B = *(*int64)(unsafe.Add(b, uint32(a)+168))
	r = *(*float64)(unsafe.Add(b, uint32(a)+160))
	C = *(*int64)(unsafe.Add(b, uint32(a)+216))
	if C&4294967167 != 67 {
		goto f
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = E
c:
	e = 195
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = 4694728008504705024
	H = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = H
	s = *(*float64)(unsafe.Add(b, uint32(a)+160))
	*(*float64)(unsafe.Add(b, uint32(a)+128)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = 4694727733626798080
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = B
	*(*float64)(unsafe.Add(b, uint32(a)+96)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = 4694727596187844608
	Fn10143(m, l0, 5, a+80)
	b = m.M
	m.G0 = a + 2272
	return
a:
	return
d:
	z = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = A
	Fn9072(m, a+160, a+16)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto e
f:
	F = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a))) = G
	Fn9072(m, a+160, a)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn3405(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var as, b, at, au, t, d, E, av, aw, ax, F, ay, az, e, aA, aB int32
	var aC, aD, aE, aF, aG, aH int32
	var g, G, o, H, I, u, aI, aJ, J, p, aK, K, aL, aM, aN, aO int64
	var aP, L, aQ, N, aR, aS, q, O, P, Q, R, aT, v, h, S, T int64
	var U, aU, w, V, W, X, aV, x, aW, aX, aY, aZ, a0, a1, a2, a3 int64
	var a4, r, Y, Z, aa, ab, a5, y, ac, ad, ae, a6, z, af, ag, ah int64
	var a7, A, a8, a9, ba, bb, bc, bd, be, bf, bg, s, ai, aj, ak, al int64
	var bh, B, am, an, ao, bi, C, ap, aq, ar, bj, D, bk, bl, bm, bn int64
	var bo, bp, bq, br, bs, bt, bu, bv int64
	var bw, i, bx, by, f, bz, bA, bB, j, c, bC, k, l, bD, n float64
	as = m.G0
	b = as - 2640
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto k
	}
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(at-(b+592)) < 131073 {
		goto k
	}
	Fn8678(m, b+592)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
k:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = g
	G = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if base.I32_wrap_i64(G) != 0 {
		o = G
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(l4))) = 0
	o = 7
u:
	H = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.I32_wrap_i64(H) != 0 {
		u = H
		goto v
	}
	I = 7
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
	u = I
v:
	aI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aJ
	bw = *(*float64)(unsafe.Add(a, uint32(l6)))
	i = *(*float64)(unsafe.Add(a, uint32(l4)))
	J = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	Fn9120(m, b+544, 5)
	a = m.M
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	bx = *(*float64)(unsafe.Add(a, uint32(b)+544))
	d = t + base.I32_trunc_sat_f64_u(bx)
	E = base.I32_wrap_i64(J)
	if E != 0 {
		goto w
	}
	p = 7
x:
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(p)
	av = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(av)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(o)
	aK = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(aK)
	aw = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(aw)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681819467116707840
	by = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = by
	if E != 0 {
		goto y
	}
	f = float64(0)
z:
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = 0
	ax = 5
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(ax)
	F = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[33])))
	if F != 0 {
		goto A
	}
	ay = Fn10115(m, 195472)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(ay)
	K = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = K
	aL = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aN
	Fn9394(m, b+496, b+264, 2181480, b+248)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
B:
	e = t + l1
	bz = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bz
	aO = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aP
	L = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = L
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aQ
	Fn10157(m, b+496, b+232, 103072, 2830992)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bA = *(*float64)(unsafe.Add(a, uint32(b)+496))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = bA
	N = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = N
	aR = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aR
	bB = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bB
	aS = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = N
	Fn10157(m, b+496, b+216, 162144, 2831064)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = q
	j = *(*float64)(unsafe.Add(a, uint32(b)+496))
	O = *(*int64)(unsafe.Add(a, uint32(b)+504))
	P = O + -1
	if 3 < uint64(P) {
		goto b
	}
	switch base.I32_wrap_i64(P) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto C
	}
	Q = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(Q) {
		goto D
	}
	R = Q
E:
	v = R
l:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = v
	c = *(*float64)(unsafe.Add(a, uint32(b)+576))
	h = *(*int64)(unsafe.Add(a, uint32(b)+584))
	S = h + -1
	if 3 < uint64(S) {
		goto c
	}
	switch base.I32_wrap_i64(S) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto F
	}
	T = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(T) {
		goto G
	}
	U = T
H:
	w = U
m:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = -536561674192544
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = w
	V = o + -1
	if 3 < uint64(V) {
		goto d
	}
	switch base.I32_wrap_i64(V) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto I
	}
	W = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(W) {
		goto J
	}
	X = W
K:
	x = X
n:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = x
	aW = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a1
	Fn9895(m, b+496, b+200, b+184, b+168, 5, b+424)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	a2 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a2
	bC = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bC
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a4
	Fn10157(m, b+496, b+152, 6328, 2831136)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = r
	k = *(*float64)(unsafe.Add(a, uint32(b)+496))
	Y = *(*int64)(unsafe.Add(a, uint32(b)+504))
	Z = Y + -1
	if 3 < uint64(Z) {
		goto e
	}
	switch base.I32_wrap_i64(Z) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto L
	}
	aa = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(aa) {
		goto M
	}
	ab = aa
N:
	y = ab
o:
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = y
	ac = h + -1
	if 3 < uint64(ac) {
		goto f
	}
	switch base.I32_wrap_i64(ac) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto O
	}
	ad = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(ad) {
		goto P
	}
	ae = ad
Q:
	z = ae
p:
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = -536561674348360
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = z
	l = *(*float64)(unsafe.Add(a, uint32(l5)))
	af = u + -1
	if 3 < uint64(af) {
		goto g
	}
	switch base.I32_wrap_i64(af) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto R
	}
	ag = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(ag) {
		goto S
	}
	ah = ag
T:
	A = ah
q:
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = A
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bd
	Fn9895(m, b+496, b+136, b+120, b+104, 5, b+352)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	be = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = be
	bD = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bD
	bf = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bg
	Fn10157(m, b+496, b+88, 153424, 2831208)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	n = *(*float64)(unsafe.Add(a, uint32(b)+496))
	ai = *(*int64)(unsafe.Add(a, uint32(b)+504))
	aj = ai + -1
	if 3 < uint64(aj) {
		goto h
	}
	switch base.I32_wrap_i64(aj) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto U
	}
	ak = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(ak) {
		goto V
	}
	al = ak
W:
	B = al
r:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = B
	am = h + -1
	if 3 < uint64(am) {
		goto i
	}
	switch base.I32_wrap_i64(am) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto X
	}
	an = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(an) {
		goto Y
	}
	ao = an
Z:
	C = ao
s:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = -536561674201264
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = C
	ap = p + -1
	if 3 < uint64(ap) {
		goto j
	}
	switch base.I32_wrap_i64(ap) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto aa
	}
	aq = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(aq) {
		goto ab
	}
	ar = aq
ac:
	D = ar
t:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = D
	bk = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bp
	Fn9895(m, b+496, b+72, b+56, b+40, 5, b+280)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aH == 0 {
		goto ad
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bt
	Fn10004(m, l0, b+24, b+8)
	a = m.M
ae:
	m.G0 = b + 2640
	return
a:
	return
w:
	p = J
	goto x
y:
	f = bw
	goto z
A:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(F)
	goto B
b:
	v = O<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto l
C:
	if base.F64_ge(j, float64(0)) == 0 {
		goto af
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto b
	}
af:
	aT = Fn9997(m, j)
	a = m.M
	v = aT
	goto l
D:
	R = 9221120237041090560
	goto E
c:
	w = h<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto m
F:
	if base.F64_ge(c, float64(0)) == 0 {
		goto ag
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
ag:
	aU = Fn9997(m, c)
	a = m.M
	w = aU
	goto m
G:
	U = 9221120237041090560
	goto H
d:
	x = o<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto n
I:
	if base.F64_ge(i, float64(0)) == 0 {
		goto ah
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto d
	}
ah:
	aV = Fn9997(m, i)
	a = m.M
	x = aV
	goto n
J:
	X = 9221120237041090560
	goto K
e:
	y = Y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto o
L:
	if base.F64_ge(k, float64(0)) == 0 {
		goto ai
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto e
	}
ai:
	a5 = Fn9997(m, k)
	a = m.M
	y = a5
	goto o
M:
	ab = 9221120237041090560
	goto N
f:
	z = h<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto p
O:
	if base.F64_ge(c, float64(0)) == 0 {
		goto aj
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
aj:
	a6 = Fn9997(m, c)
	a = m.M
	z = a6
	goto p
P:
	ae = 9221120237041090560
	goto Q
g:
	A = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto q
R:
	if base.F64_ge(l, float64(0)) == 0 {
		goto ak
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto g
	}
ak:
	a7 = Fn9997(m, l)
	a = m.M
	A = a7
	goto q
S:
	ah = 9221120237041090560
	goto T
h:
	B = ai<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto r
U:
	if base.F64_ge(n, float64(0)) == 0 {
		goto al
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto h
	}
al:
	bh = Fn9997(m, n)
	a = m.M
	B = bh
	goto r
V:
	al = 9221120237041090560
	goto W
i:
	C = h<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto s
X:
	if base.F64_ge(c, float64(0)) == 0 {
		goto am
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto i
	}
am:
	bi = Fn9997(m, c)
	a = m.M
	C = bi
	goto s
Y:
	ao = 9221120237041090560
	goto Z
j:
	D = p<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto t
aa:
	if base.F64_ge(f, float64(0)) == 0 {
		goto an
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto j
	}
an:
	bj = Fn9997(m, f)
	a = m.M
	D = bj
	goto t
ab:
	ar = 9221120237041090560
	goto ac
ad:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bv
	goto ae
}
func Fn3426(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var X, a, Y, Z, e, k, g, t, u, aa, ab, ac, v, w, ad, ae int32
	var af, l, x, n, y, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, at, au, av, aw, ax, ay, az, aA int32
	var c, z, aB, aC, aD, A, B, aE, aF, aG, aH, aI, aJ, C, h, D int64
	var aK, aL, aM, aN, aO, aP, aQ, f, E, F, o, p, aR, aS, aT, aU int64
	var aV, aW, i, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, G, a7, a8 int64
	var H, I, q, r, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk int64
	var bl, bm, bn, bo, j, bp, bq, br, bs, bt, bu, bv, bw, J, bx, by int64
	var bz, K, L, N, O, bA, bB, bC, bD, P, bE, bF, Q, R, S, d int64
	var T, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP int64
	var bQ, bR, bS, s, U, V, W float64
	X = m.G0
	a = X - 3152
	m.G0 = a
	if 33030144 <= uint32(a+1104) {
		goto c
	}
	Y = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(Y-(a+1104)) < 131073 {
		goto c
	}
	Fn8678(m, a+1104)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = c
	e = *(*int32)(unsafe.Add(b, _consts[1]))
	k = Fn10114(m, l1, 1)
	b = m.M
	g = e + k
	t = *(*int32)(unsafe.Add(b, uint32(g)))
	u = e + t
	bQ = *(*float64)(unsafe.Add(b, uint32(u)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+1072)) = bQ
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = 37
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = c
	*(*float64)(unsafe.Add(b, uint32(a)+1088)) = base.F64_convert_i32_u(t)
	z = int64(*(*uint8)(unsafe.Add(b, uint32(u)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = z
	aB = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = aB
	Fn9881(m, a+1056, a+720, a+704)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = aD
	Fn10157(m, a+1040, a+688, 317072, 4400808)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = A
	aE = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = aJ
	Fn9876(m, a+1008, a+672, a+656, a+640, a+624)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	if C == 0 {
		goto d
	}
	if C != 7 {
		goto i
	}
	bR = *(*float64)(unsafe.Add(b, uint32(a)+1008))
	if base.I32_trunc_sat_f64_u(bR) == 0 {
		goto d
	}
i:
	v = *(*int32)(unsafe.Add(b, uint32(g)))
	*(*float64)(unsafe.Add(b, uint32(a)+992)) = base.F64_convert_i32_u(v)
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = 37
	w = e + v
	bS = *(*float64)(unsafe.Add(b, uint32(w)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+976)) = bS
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = h
	D = int64(*(*uint8)(unsafe.Add(b, uint32(w)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = h
	aK = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = aK
	Fn9881(m, a+960, a+608, a+592)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = aM
	Fn10157(m, a+944, a+576, 472824, 4400880)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = aQ
	Fn9888(m, a+880, a+560, a+544)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(b, uint32(a)+880))
	f = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*uint8)(unsafe.Add(b, uint32(g)+16)) = uint8(f)
	*(*float64)(unsafe.Add(b, uint32(g)+8)) = s
	l = base.I32_wrap_i64(f)
	if uint32(l) < 3 {
		goto j
	}
	Fn10056(m, k)
	b = m.M
j:
	x = Fn10106(m, 0, 2)
	b = m.M
	n = e + x
	*(*int32)(unsafe.Add(b, uint32(n))) = 1
	*(*int64)(unsafe.Add(b, uint32(n)+16)) = -536561674227024
	*(*float64)(unsafe.Add(b, uint32(a)+1088)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = f
	if f == 0 {
		goto e
	}
	y = base.I32_trunc_sat_f64_u(s)
	if f != 7 {
		goto k
	}
	if y == 0 {
		goto e
	}
k:
	ag = *(*int32)(unsafe.Add(b, _consts[9]))
	ah = Fn10113(m, ag+4444, k)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+1072)) = base.F64_convert_i32_u(ah)
	if l == 81 {
		goto l
	}
	if l != 72 {
		goto m
	}
	ai = *(*int32)(unsafe.Add(b, uint32(e+y)+12))
	if ai == 0 {
		goto n
	}
	E = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = E
	Fn10157(m, a+880, a+384, 97256, 4400952)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = o
	aR = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = aU
	Fn9870(m, a+880, a+368, a+352, a+336)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = aW
o:
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = a4
f:
	W = base.F64_convert_i32_u(x)
	*(*float64)(unsafe.Add(b, uint32(a)+816)) = W
	J = 72
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = J
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bz
	Fn9212(m, a+880, a+208, a+192)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+1040)) = W
	av = *(*int32)(unsafe.Add(b, uint32(n)+12))
	if av == 0 {
		goto p
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = K
	Fn10157(m, a+992, a+176, 97264, 4401096)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	N = 195
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = N
	O = 0
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = N
	bA = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bD
	Fn9870(m, a+1024, a+160, a+144, a+128)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
q:
	R = 4680774381314506752
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = R
	S = 6
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = S
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = d
	T = 7
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = T
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = d
	Fn9511(m, a+880, a+80, a+64, a+48, a+32)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = bJ
	aA = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if aA == 0 {
		goto r
	}
	bK = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bN
	Fn10004(m, l0, a+16, a)
	b = m.M
s:
	m.G0 = a + 3152
	return
a:
	return
g:
	bv = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = bw
	goto f
b:
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = j
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = j
	Fn9106(m, a+880, a+432, a+416, a+400)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = bu
	goto g
e:
	Fn10017(m, 42, 97192)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn10017(m, 42, 97192)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bf = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bg
	Fn10157(m, a+928, a+272, 97256, 6248616)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bm
	Fn9870(m, a+880, a+256, a+240, a+224)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = bo
	goto f
l:
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = a6
	Fn8778(m, a+848, a+528)
	b = m.M
	G = *(*int64)(unsafe.Add(b, uint32(a)+856))
	if 1 < uint64(G+-1) {
		goto t
	}
	U = *(*float64)(unsafe.Add(b, uint32(a)+848))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) == 1 {
		goto h
	}
	goto b
n:
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = i
	aX = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = i
	Fn8733(m, a+880, a+320, a+304, a+288)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = a2
	goto o
h:
	H = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = H
	Fn10157(m, a+880, a+496, 97256, 4401024)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = q
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = bc
	Fn9870(m, a+880, a+480, a+464, a+448)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = be
	goto g
t:
	if G == 0 {
		goto b
	}
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = a8
	am = Fn10003(m, a+512)
	b = m.M
	if am == 0 {
		goto b
	}
	goto h
p:
	P = 195
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = P
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bF
	Q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = P
	Fn9192(m, a+1024, a+112, a+96)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto q
r:
	bO = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(l0))) = bP
	goto s
}
func Fn3655(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var Y, b, Z, aa, ab, t, e, u, ac, ad, ae, v, w, af, ag, ah int32
	var ai, aj, l, x, d, ak, al, y, am, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, z, A, ax, ay, az, aA, aB, g, h, B, C, aC, aD int32
	var aE, aF int32
	var c, D, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, i, j int64
	var E, aS, aT, aU, aV, aW, aX, aY, aZ, F, a0, a1, a2, a3, G, a4 int64
	var a5, a6, a7, a8, a9, ba, bb, bc, n, bd, be, bf, bg, bh, bi, bj int64
	var H, I, bk, bl, bm, bn, bo, bp, bq, br, f, J, K, k, bs, bt int64
	var bu, bv, bw, L, N, o, p, bx, by, bz, bA, bB, bC, bD, bE, O int64
	var bF, bG, bH, bI, bJ, bK, bL, P, Q, bM, bN, bO, bP, R int64
	var S, T, q, r, s, U, V, bQ, bR, bS, W, X, bT, bU float64
	Y = m.G0
	b = Y - 2880
	m.G0 = b
	if 33030144 <= uint32(b+832) {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(Z-(b+832)) < 131073 {
		goto e
	}
	Fn8678(m, b+832)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
e:
	c = 0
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
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(D+-1) {
		goto j
	}
	S = *(*float64)(unsafe.Add(a, uint32(l2)))
	T = float64(0)
	if base.F64_gt(S, T)|base.F64_lt(S, T) != 1 {
		goto c
	}
b:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	m.G0 = b + 2880
	return
a:
	return
f:
	Fn10017(m, 42, 97192)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aL
	t = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	u = Fn10106(m, t, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+u))) = t
	aM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aN
	Fn10157(m, b+784, b+544, 721928, 5651304)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aP
	Fn10157(m, b+768, b+528, 722080, 5651376)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aR
	Fn10157(m, b+752, b+512, 430584, 5651448)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if i == 0 {
		goto k
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+752))
	if i != 7 {
		j = i
		r = q
		goto g
	}
	if base.I32_trunc_sat_f64_u(q) != 0 {
		j = i
		r = q
		goto g
	}
k:
	v = 0
	w = Fn10106(m, v, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+w))) = v
	j = 72
	r = base.F64_convert_i32_u(w)
g:
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = r
	s = base.F64_convert_i32_u(u)
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = j
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = j
	aS = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aT
	Fn9212(m, b+624, b+496, b+480)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = s
	aU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aV
	Fn10157(m, b+704, b+464, 721928, 5651520)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aX
	Fn10157(m, b+688, b+448, 722080, 5651592)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aZ
	Fn10157(m, b+672, b+432, 721672, 5651664)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(F+-1) {
		goto l
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+672))
	V = float64(0)
	l = base.F64_gt(U, V) | base.F64_lt(U, V) ^ 1
h:
	x = 5
	Fn9120(m, b+656, x)
	a = m.M
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+656))
	d = e + base.I32_trunc_sat_f64_u(bQ)
	ak = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ak)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4694448182795436032
	bR = *(*float64)(unsafe.Add(a, uint32(b)+816))
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = bR
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(a2)
	bS = *(*float64)(unsafe.Add(a, uint32(b)+800))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = bS
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(a3)
	al = 584
	*(*uint16)(unsafe.Add(a, uint32(d)+19)) = uint16(al)
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = s
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = base.F64_convert_i32_u(l)
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(x)
	y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[34])))
	if y != 0 {
		goto m
	}
	am = Fn10115(m, 758552)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(am)
	G = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = G
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a6
	Fn9394(m, b+624, b+400, 2504832, b+384)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
n:
	a7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a8
	Fn10157(m, b+816, b+368, 721928, 5651736)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ba
	Fn10157(m, b+800, b+352, 722080, 5651808)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bc
	Fn10157(m, b+624, b+336, 135176, 5651880)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = n
	bd = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bd
	if 1 < uint64(n+-1) {
		goto o
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+784))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) == 1 {
		goto i
	}
d:
	bq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = br
	Fn10157(m, b+624, b+224, 710344, 5652168)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = f
	J = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = J
	if f == 0 {
		goto f
	}
	bT = *(*float64)(unsafe.Add(a, uint32(b)+800))
	z = base.I32_trunc_sat_f64_u(bT)
	if f != 7 {
		goto p
	}
	if z == 0 {
		goto f
	}
p:
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(l1)
	A = e + l1
	K = int64(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[35]))))
	bU = *(*float64)(unsafe.Add(a, uint32(A)+uint32(_consts[36])))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = K
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	bs = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bu
	Fn9870(m, b+624, b+208, b+192, b+176)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bw
	if base.I32_wrap_i64(f) != 72 {
		goto q
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e+z)+12))
	if ay == 0 {
		goto r
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = L
	Fn10157(m, b+624, b+96, 111680, 5652240)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	bx = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bA
	Fn9870(m, b+624, b+80, b+64, b+48)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bC
	goto b
j:
	if D == 0 {
		goto c
	}
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aH
	ab = Fn10003(m, b+560)
	a = m.M
	if ab != 0 {
		goto b
	}
	goto c
l:
	if base.B2i32(F == 0) != 0 {
		l = 1
		goto h
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a1
	aj = Fn10003(m, b+416)
	a = m.M
	l = base.B2i32(aj == 0)
	goto h
m:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(y)
	goto n
i:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bj
	Fn10157(m, b+624, b+304, 721928, 5651952)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = H
	Fn10157(m, b+736, b+288, 722080, 5652024)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bl
	Fn10157(m, b+720, b+272, 135176, 5652096)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bp
	Fn9166(m, b+624, b+256, 135176, b+240, 2504904, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto d
o:
	if n == 0 {
		goto d
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bf
	ar = Fn10003(m, b+320)
	a = m.M
	if ar == 0 {
		goto d
	}
	goto i
q:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bL
	Fn10157(m, b+624, b+160, 111680, 6311328)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	bM = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bP
	Fn9870(m, b+624, b+144, b+128, b+112)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
r:
	aB = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	g = Fn10049(m, aB, 72)
	a = m.M
	h = e + g
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	B = 16
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g + B
	C = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = C
	bD = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bE
	Fn10109(m, g, C, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(g)
	O = 72
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	bF = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b))) = bH
	Fn9301(m, b+624, b+B, b)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bJ
	goto b
}
func Fn3728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aB, b, aC, aD, F, c, f, j, aE, k, w, aF, G, H, I, aG int32
	var J, l, aH, n, x, aI, K, L, N, aJ, aK, aL, O, o, aM, p int32
	var y, aN, P, Q, R, aO, S, g, q, aP, d, T, aQ, aR, aS, aT int32
	var aU, aV, aW, U, r, aX, s, z, aY, V, W, X, aZ, a0, a1, Y int32
	var t, a2, u, A, a3, Z, aa, ab, a4, ac, a5, a6, a7 int32
	var e, a8, a9, ba, bb, bc, ad, ae, bd, be, bf, bg, af, ag, v, ah int64
	var ai, bh, bi, bj, bk, bl, bm, aj, bn, bo, bp, bq, br, bs, bt, bu int64
	var bv, bw, bx, B, by, bz, bA, bB, bC, bD, ak, bE, bF, bG, bH, bI int64
	var bJ, bK, bL, al, am, an, ao, bM, C, ap, aq, ar, bN, D, as, at int64
	var bO, bP, bQ, bR, bS, bT, au, av, bU, bV, bW, bX, aw, bY, bZ, b0 int64
	var b1, b2, b3, b4, E, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf int64
	var cg, ch int64
	var ci, cj, ck, cl, cm, cn, co, cp, cq, h, cr, ax, ay, i, cs, ct float64
	var az, aA, cu, cv float64
	aB = m.G0
	b = aB - 2720
	m.G0 = b
	if 33030144 <= uint32(b+672) {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aC-(b+672)) < 131073 {
		goto e
	}
	Fn8678(m, b+672)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
e:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = e
	F = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	f = c + l1
	ci = *(*float64)(unsafe.Add(a, uint32(f)+120))
	a8 = int64(*(*uint8)(unsafe.Add(a, uint32(f)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a8
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = ci
	cj = *(*float64)(unsafe.Add(a, uint32(l3)))
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if a9 == 7 {
		goto r
	}
	j = F
s:
	if j == 0 {
		k = F
		goto t
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = aE
t:
	if k == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[37])))
	if int32(uint32(w)>>16) != k {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	G = c + aF
	H = w & 65535
	I = H << 3
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ba
	ck = *(*float64)(unsafe.Add(a, uint32(G+I+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = ck
u:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ad
	J = 0
	cl = *(*float64)(unsafe.Add(a, uint32(l3)))
	bd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bd == 7 {
		goto v
	}
	l = J
w:
	if l == 0 {
		n = J
		goto x
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = aH
x:
	if n == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[38])))
	if int32(uint32(x)>>16) != n {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	K = c + aI
	L = x & 65535
	N = L << 3
	be = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = be
	cm = *(*float64)(unsafe.Add(a, uint32(K+N+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = cm
y:
	af = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ag
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = v
	ah = 4691785577949822976
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ah
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ai
	bh = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ah
	bj = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ag
	bl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bm
	Fn9924(m, b+560, b+432, b+416, b+400, b+384, b+368, b+352)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(l1)
	cn = *(*float64)(unsafe.Add(a, uint32(f)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = cn
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(f)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aj
	bn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bo = *(*int64)(unsafe.Add(a, uint32(l4)))
	bp = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bn
	Fn9164(m, b+560, b+336, b+320)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	co = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if base.F64_ne(co, float64(0)) != 0 {
		goto h
	}
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(f)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bq
	cp = *(*float64)(unsafe.Add(a, uint32(f)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = cp
	br = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bs
	O = 0
	cq = *(*float64)(unsafe.Add(a, uint32(l3)))
	bt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bt == 7 {
		goto z
	}
	o = O
A:
	if o == 0 {
		p = O
		goto B
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = aM
B:
	if p == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[39])))
	if int32(uint32(y)>>16) != p {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	P = c + aN
	Q = y & 65535
	R = Q << 3
	bu = int64(*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))))
	S = P + R + y&65528 + 8
	B = bu
C:
	h = *(*float64)(unsafe.Add(a, uint32(S)))
	by = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bz
	g = b + 496
	q = b + 288
	aP = m.G0
	d = aP - 48
	m.G0 = d
	T = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if T == 6 {
		goto D
	}
	if T != 33 {
		goto E
	}
	bA = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bB
	Fn8721(m, d+32, d+16)
	a = m.M
	bC = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = bD
	Fn8779(m, g, d)
	a = m.M
j:
	m.G0 = d + 48
	ak = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if 1 < uint64(ak+-1) {
		goto F
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+496))
	ay = float64(0)
	if base.F64_gt(ax, ay)|base.F64_lt(ax, ay) == 1 {
		goto k
	}
l:
	Fn10017(m, 42, 243456)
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
r:
	j = base.I32_trunc_sat_f64_u(cj)
	goto s
f:
	bb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bc
	Fn9162(m, b+560, b+464, 312776, 4208208)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto u
v:
	l = base.I32_trunc_sat_f64_u(cl)
	goto w
g:
	bf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bg
	Fn9162(m, b+560, b+448, 149184, 4208280)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto y
h:
	U = 0
	cs = *(*float64)(unsafe.Add(a, uint32(l3)))
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bQ == 7 {
		goto G
	}
	r = U
H:
	if r == 0 {
		s = U
		goto I
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = aX
I:
	if s == 0 {
		goto m
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[40])))
	if int32(uint32(z)>>16) != s {
		goto m
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	V = c + aY
	W = z & 65535
	X = W << 3
	bR = int64(*(*uint8)(unsafe.Add(a, uint32(V+W+X&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bR
	ct = *(*float64)(unsafe.Add(a, uint32(V+X+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = ct
J:
	au = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = au
	bU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bX
	Fn9870(m, b+624, b+144, b+128, b+112)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if 1 < uint64(aw+-1) {
		goto K
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+624))
	aA = float64(0)
	if base.F64_gt(az, aA)|base.F64_lt(az, aA) != 1 {
		goto b
	}
n:
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a6 == 0 {
		goto L
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cf
	Fn10004(m, l0, b+16, b)
	a = m.M
M:
	m.G0 = b + 2720
	return
z:
	o = base.I32_trunc_sat_f64_u(cq)
	goto A
i:
	bv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bw
	Fn9162(m, b+560, b+304, 149184, 4208352)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+568))
	S = b + 560
	B = bx
	goto C
D:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	aQ = *(*int32)(unsafe.Add(a, _consts[1]))
	cr = *(*float64)(unsafe.Add(a, uint32(q)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+base.I32_trunc_sat_f64_u(cr))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+uint32(_consts[41]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(aS)>>4) & 1)
	goto j
E:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto j
k:
	Fn9120(m, b+592, 8)
	a = m.M
	bG = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bH
	Fn10157(m, b+576, b+256, 376, 4208424)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bL
	Fn9306(m, b+560, b+240, b+224)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+608))
	al = *(*int64)(unsafe.Add(a, uint32(b)+616))
	am = al + -1
	if 3 < uint64(am) {
		goto c
	}
	switch base.I32_wrap_i64(am) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto N
	}
	an = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(an) {
		goto O
	}
	ao = an
P:
	C = ao
o:
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = C
	ap = B + -1
	if 3 < uint64(ap) {
		goto d
	}
	switch base.I32_wrap_i64(ap) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto Q
	}
	aq = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(aq) {
		goto R
	}
	ar = aq
S:
	D = ar
p:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = D
	as = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = at
	bO = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = at
	Fn9895(m, l4, b+208, b+192, b+176, 2, b+480)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto h
F:
	if ak == 0 {
		goto l
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bF
	aT = Fn10003(m, b+272)
	a = m.M
	if aT == 0 {
		goto l
	}
	goto k
c:
	C = al<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto o
N:
	if base.F64_ge(i, float64(0)) == 0 {
		goto T
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto c
	}
T:
	bM = Fn9997(m, i)
	a = m.M
	C = bM
	goto o
O:
	ao = 9221120237041090560
	goto P
d:
	D = B<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto p
Q:
	if base.F64_ge(h, float64(0)) == 0 {
		goto U
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto d
	}
U:
	bN = Fn9997(m, h)
	a = m.M
	D = bN
	goto p
R:
	ar = 9221120237041090560
	goto S
G:
	r = base.I32_trunc_sat_f64_u(cs)
	goto H
m:
	bS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bT
	Fn9162(m, b+560, b+160, 468128, 4208496)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto J
b:
	Y = 0
	cu = *(*float64)(unsafe.Add(a, uint32(l3)))
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if b0 == 7 {
		goto V
	}
	t = Y
W:
	if t == 0 {
		u = Y
		goto X
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = a2
X:
	if u == 0 {
		goto q
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[42])))
	if int32(uint32(A)>>16) != u {
		goto q
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	Z = c + a3
	aa = A & 65535
	ab = aa << 3
	b1 = int64(*(*uint8)(unsafe.Add(a, uint32(Z+aa+ab&524224))))
	ac = Z + ab + A&65528 + 8
	E = b1
Y:
	cv = *(*float64)(unsafe.Add(a, uint32(ac)))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b9
	Fn9870(m, b+560, b+64, b+48, b+32)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cb
	goto n
K:
	if aw == 0 {
		goto b
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bZ
	a1 = Fn10003(m, b+96)
	a = m.M
	if a1 != 0 {
		goto n
	}
	goto b
V:
	t = base.I32_trunc_sat_f64_u(cu)
	goto W
q:
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b3
	Fn9162(m, b+560, b+80, 468144, 4208568)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	ac = b + 560
	E = b4
	goto Y
L:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ch
	goto M
}
func Fn4304(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var O, b, P, Q, h, R, S, i, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, j, ag, f, ah, ai, k, aj, ak, l, al, am int32
	var an, ao, ap, n, aq, ar, as, at, o, au, av, aw, p, ax, ay int32
	var c, g, az, aA, aB, aC, q, r, aD, aE, aF, aG, d, aH, aI, aJ int64
	var aK, aL, aM, aN, aO, s, aP, aQ, aR, aS, aT, aU, t, u, aV, aW int64
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, e, a9, ba, bb int64
	var bc, bd, be, v, w, bf, bg, x, bh, bi, bj, bk, bl, bm, bn, y int64
	var bo, z, A, bp, bq, br, bs, bt, bu, B, bv, bw, C, D, bx, by int64
	var E, bz, bA, bB, bC, bD, bE, bF, bG, bH, F, bI, bJ, bK, bL, bM int64
	var bN, bO, bP, bQ, G, bR, H, I, bS, bT, bU, bV int64
	var bW, J, K, bX, bY, bZ, L, N, b0, b1, b2 float64
	O = m.G0
	b = O - 2992
	m.G0 = b
	if 33030144 <= uint32(b+944) {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(P-(b+944)) < 131073 {
		goto e
	}
	Fn8678(m, b+944)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if g == c {
		goto f
	}
	bW = *(*float64)(unsafe.Add(a, uint32(l2)))
	h = base.I32_trunc_sat_f64_u(bW)
	if g != 7 {
		goto l
	}
	if h == 0 {
		goto f
	}
l:
	R = *(*int32)(unsafe.Add(a, _consts[9]))
	S = Fn10113(m, R+7568, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(S)
	i = base.I32_wrap_i64(g)
	if i == 81 {
		goto m
	}
	if i != 72 {
		goto n
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	V = *(*int32)(unsafe.Add(a, uint32(U+h)+12))
	if V == T {
		goto o
	}
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aC
	Fn10157(m, b+880, b+528, 97256, 5434656)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = r
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	aF = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aD
	Fn9870(m, l0, b+512, b+496, b+480)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
p:
	aL = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aM
g:
	j = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if j == 81 {
		goto q
	}
	if j != 72 {
		goto r
	}
	ag = 0
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	bX = *(*float64)(unsafe.Add(a, uint32(b)+912))
	ah = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(bX))+12))
	if ah == ag {
		goto s
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	Fn10157(m, b+864, b+192, 97264, 5434800)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bg
	k = f + l1
	bY = *(*float64)(unsafe.Add(a, uint32(k)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = bY
	x = int64(*(*uint8)(unsafe.Add(a, uint32(k)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = x
	bh = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bh
	Fn10157(m, b+816, b+176, 710568, 5434872)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bn
	Fn9870(m, b+896, b+160, b+144, b+128)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
t:
	br = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bs
h:
	m.G0 = b + 2992
	return
a:
	return
i:
	bd = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = be
	goto g
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = e
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e
	Fn9106(m, l0, b+576, b+560, b+544)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto i
f:
	Fn10017(m, 42, 97192)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a2
	Fn10157(m, b+848, b+416, 97256, 6289368)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a5
	Fn9870(m, b+912, b+400, b+384, b+368)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto g
m:
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aO
	Fn8778(m, b+736, b+672)
	a = m.M
	s = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if 1 < uint64(s+-1) {
		goto u
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+736))
	K = float64(0)
	if base.F64_gt(J, K)|base.F64_lt(J, K) == 1 {
		goto j
	}
	goto b
o:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = d
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	Fn8733(m, l0, b+464, b+448, b+432)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto p
j:
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aU
	Fn10157(m, b+880, b+640, 97256, 5434728)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = u
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	aX = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aV
	Fn9870(m, l0, b+624, b+608, b+592)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto i
u:
	if s == 0 {
		goto b
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aQ
	Z = Fn10003(m, b+656)
	a = m.M
	if Z == 0 {
		goto b
	}
	goto j
k:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bV
	goto h
c:
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(l1)
	aw = *(*int32)(unsafe.Add(a, _consts[1]))
	p = aw + l1
	G = int64(*(*uint8)(unsafe.Add(a, uint32(p)+32)))
	b2 = *(*float64)(unsafe.Add(a, uint32(p)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = G
	bR = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bR
	Fn10157(m, b+784, b+240, 710568, 5435160)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = I
	bS = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = H
	Fn9179(m, b+896, b+224, b+208)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto k
r:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bH
	Fn10157(m, b+800, b+64, 97264, 6289440)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, _consts[1]))
	o = at + l1
	b1 = *(*float64)(unsafe.Add(a, uint32(o)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = b1
	F = int64(*(*uint8)(unsafe.Add(a, uint32(o)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	bI = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bI
	Fn10157(m, b+768, b+48, 710568, 6289512)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b))) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bO
	Fn9870(m, b+688, b+32, b+16, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bQ
	goto h
q:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bu
	Fn8778(m, b+704, b+352)
	a = m.M
	B = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if 1 < uint64(B+-1) {
		goto v
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+704))
	N = float64(0)
	if base.F64_gt(L, N)|base.F64_lt(L, N) == 1 {
		goto d
	}
	goto c
s:
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(l1)
	l = f + l1
	y = int64(*(*uint8)(unsafe.Add(a, uint32(l)+32)))
	bZ = *(*float64)(unsafe.Add(a, uint32(l)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	bo = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bo
	Fn10157(m, b+784, b+112, 710568, 5434944)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = A
	bp = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	Fn9192(m, b+896, b+96, b+80)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto t
d:
	C = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = C
	Fn10157(m, b+864, b+320, 97264, 5435016)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = by
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	n = ap + l1
	b0 = *(*float64)(unsafe.Add(a, uint32(n)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = b0
	E = int64(*(*uint8)(unsafe.Add(a, uint32(n)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = E
	bz = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bz
	Fn10157(m, b+816, b+304, 710568, 5435088)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bF
	Fn9870(m, b+896, b+288, b+272, b+256)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto k
v:
	if B == 0 {
		goto c
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bw
	an = Fn10003(m, b+336)
	a = m.M
	if an == 0 {
		goto c
	}
	goto d
	goto d
}
func Fn4543(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aq, b, ar, as, r, y, c, z, g, e, at, A, au, i, s, av int32
	var B, C, D, aw, ax, ay, az, j, t, aA, E, F, G, aB, aC, aD int32
	var aE, aF, H, k, aG, l, u, aH, I, J, K, aI, aJ, aK, aL, aM int32
	var aN, n, v, aO, L, N, O, aP, aQ, aR, aS, o, w, aT, P, Q int32
	var R, aU, aV, p, q, S, T, aW int32
	var d, aX, aY, aZ, a0, U, V, a1, a2, a3, a4, W, a5, a6, a7, a8 int64
	var a9, X, Y, Z, aa, ba, bb, bc, bd, be, bf, ab, bg, bh, ac, bi int64
	var bj, bk, bl, bm, bn, ad, ae, bo, bp, bq, br, bs, bt, bu, bv, bw int64
	var bx, by, bz, bA, af, ag, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK int64
	var bL, bM, bN, bO, bP, bQ, bR, ah, ai, bS, bT, bU, bV, bW, bX, bY int64
	var bZ, b0, b1, aj, b2, b3, b4, b5, b6 int64
	var b7, f, b8, ak, al, x, b9, am, an, ao, ap, ca, cb, h, cc, cd float64
	aq = m.G0
	b = aq - 2816
	m.G0 = b
	if 33030144 <= uint32(b+768) {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ar-(b+768)) < 131073 {
		goto e
	}
	Fn8678(m, b+768)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d
	r = 0
	y = Fn10106(m, r, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(y)
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	z = y + c
	*(*int32)(unsafe.Add(a, uint32(z))) = r
	b7 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aX == 7 {
		goto p
	}
	g = r
q:
	e = c + g
	at = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	f = float64(1)
f:
	A = 0
	if g == A {
		i = A
		goto r
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	i = au
r:
	if i == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+3356808+i<<2&28)))
	if int32(uint32(s)>>16) != i {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)+12))
	B = c + av
	C = s & 65535
	D = C << 3
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(B+C+D&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aY
	b8 = *(*float64)(unsafe.Add(a, uint32(B+D+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = b8
s:
	U = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = U
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a4
	Fn9870(m, b+640, b+560, b+544, b+528)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if 1 < uint64(W+-1) {
		goto t
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+640))
	al = float64(0)
	if base.F64_gt(ak, al)|base.F64_lt(ak, al) != 1 {
		goto b
	}
h:
	m.G0 = b + 2816
	return
a:
	return
p:
	g = base.I32_trunc_sat_f64_u(b7)
	goto q
g:
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a0
	Fn9162(m, b+656, b+576, 264544, 3356808)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto s
b:
	x = float64(0)
	if base.F64_gt(f, x)|base.F64_lt(f, x) != 0 {
		h = x
		goto c
	}
	if g != 0 {
		goto u
	}
	j = 0
v:
	if j == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+3356880+j<<2&28)))
	if int32(uint32(t)>>16) != j {
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	E = c + aA
	F = t & 65535
	G = F << 3
	a7 = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a7
	b9 = *(*float64)(unsafe.Add(a, uint32(E+G+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = b9
w:
	X = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = Y
	Z = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = Z
	aa = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = X
	ba = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ba
	Fn9870(m, b+656, b+480, b+464, b+448)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bf
	Fn9906(m, b+608, b+432, b+416)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if 1 < uint64(ab+-1) {
		goto x
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+608))
	an = float64(0)
	if base.F64_gt(am, an)|base.F64_lt(am, an) == 1 {
		goto j
	}
	h = f
c:
	aL = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if aL == 0 {
		goto y
	}
	bu = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bv
	Fn10157(m, b+720, b+288, 111680, 3357024)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bx
	if g != 0 {
		goto z
	}
	n = 0
A:
	if n == 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+3357096+n<<2&28)))
	if int32(uint32(v)>>16) != n {
		goto k
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = c + aO
	N = v & 65535
	O = N << 3
	by = int64(*(*uint8)(unsafe.Add(a, uint32(L+N+O&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = by
	cc = *(*float64)(unsafe.Add(a, uint32(L+O+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = cc
B:
	af = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ag
	bB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bI
	Fn9933(m, b+672, b+256, b+240, b+224, b+208, b+192)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	bM = *(*int64)(unsafe.Add(a, uint32(l0)))
	bN = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bL
	Fn9870(m, b+736, b+176, b+160, b+144)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	f = h
	goto f
t:
	if W == 0 {
		goto b
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a6
	ay = Fn10003(m, b+512)
	a = m.M
	if ay != 0 {
		goto h
	}
	goto b
u:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	j = az
	goto v
i:
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a9
	Fn9162(m, b+656, b+496, 268080, 3356880)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto w
j:
	ac = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(ac+-1) {
		goto C
	}
	ao = *(*float64)(unsafe.Add(a, uint32(l5)))
	ap = float64(0)
	if base.F64_gt(ao, ap)|base.F64_lt(ao, ap) == 1 {
		goto l
	}
d:
	bs = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bt
	Fn9907(m, b+656, b+304)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto h
x:
	if base.B2i32(ab == 0) != 0 {
		h = f
		goto c
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bh
	aE = Fn10003(m, b+400)
	a = m.M
	if aE == 0 {
		h = f
		goto c
	}
	goto j
l:
	H = 0
	ca = *(*float64)(unsafe.Add(a, uint32(l1)))
	bk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bk == 7 {
		goto D
	}
	k = H
E:
	if k == 0 {
		l = H
		goto F
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aG
F:
	if l == 0 {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[43])))
	if int32(uint32(u)>>16) != l {
		goto m
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	I = c + aH
	J = u & 65535
	K = J << 3
	bl = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bl
	cb = *(*float64)(unsafe.Add(a, uint32(I+K+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = cb
G:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ad
	bo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = br
	Fn9870(m, b+656, b+352, b+336, b+320)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto d
C:
	if ac == 0 {
		goto d
	}
	bi = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bj
	aF = Fn10003(m, b+384)
	a = m.M
	if aF == 0 {
		goto d
	}
	goto l
D:
	k = base.I32_trunc_sat_f64_u(ca)
	goto E
m:
	bm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bn
	Fn9162(m, b+656, b+368, 290928, 3356952)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto G
y:
	if g != 0 {
		goto H
	}
	o = 0
I:
	if o == 0 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+3357168+o<<2&28)))
	if int32(uint32(w)>>16) != o {
		goto n
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	P = c + aT
	Q = w & 65535
	R = Q << 3
	bP = int64(*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bP
	cd = *(*float64)(unsafe.Add(a, uint32(P+R+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = cd
o:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ai
	bS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bZ
	Fn9933(m, b+704, b+112, b+96, b+80, b+64, b+48)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	p = Fn10049(m, at, 72)
	a = m.M
	q = c + p
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	S = 16
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = p + S
	T = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b1
	Fn10109(m, p, T, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
	aj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aj
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(p)
	b2 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	b3 = *(*int64)(unsafe.Add(a, uint32(l0)))
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b))) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b2
	Fn9301(m, b+656, b+S, b)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = b6
	f = h
	goto f
z:
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	n = aN
	goto A
k:
	bz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bA
	Fn9162(m, b+656, b+272, 290960, 3357096)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto B
H:
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	o = aS
	goto I
n:
	bQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bR
	Fn9162(m, b+656, b+128, 290960, 3357168)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto o
	goto o
}
func Fn5614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var U, b, V, W, X, Y, Z, aa, ab, ac, ad, x, ae, af, ag, o int32
	var ah, ai, aj, y, ak, al, am, an, ao, ap, h, k, aq, ar, z, f int32
	var as, A, at, au, av, aw, ax, ay, az, aA, B, d, C, D, aB, aC int32
	var aD, aE int32
	var c, aF, aG, aH, aI, aJ, aK, aL, aM, E, e, aN, aO, aP, g, l int64
	var aQ, aR, p, q, n, aS, aT, r, s, F, aU, aV, G, H, aW, aX int64
	var aY, aZ, t, a0, I, a1, a2, a3, J, a4, a5, a6, a7, a8, a9, K int64
	var L, N, ba, O, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm int64
	var bn, bo, bp, bq, br, i, bs, bt, bu, u, P, bv, bw, bx, by, bz int64
	var bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, Q int64
	var v, bK, bL, R, S, bM, bN, bO, j, T, bP, w, bQ float64
	_ = ad
	U = m.G0
	b = U - 2976
	m.G0 = b
	if 33030144 <= uint32(b+912) {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(V-(b+912)) < 131073 {
		goto e
	}
	Fn8678(m, b+912)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
e:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c
	aF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aG
	Fn10157(m, b+880, b+608, 183536, 5028648)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aI
	Fn10157(m, b+864, b+592, 111736, 5028720)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aM
	Fn9900(m, b+848, b+576, b+560)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, _consts[9]))
	ab = Fn10113(m, aa+8386, l1)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(ab)
	E = 6
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = E
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e
	aN = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aP
	Fn5615(m, b+896, b+544, l1, b+528, b+512, b+496)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+896))
	g = *(*int64)(unsafe.Add(a, uint32(b)+904))
	ad = base.B2i32(g == 0)
	if g == 0 {
		goto k
	}
	x = base.I32_trunc_sat_f64_u(v)
	if g != 7 {
		goto f
	}
	if x != 0 {
		goto f
	}
k:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = l
	ae = Fn10129(m, b+448, 666768, 3)
	a = m.M
	if ae != 0 {
		goto b
	}
	if g == 0 {
		goto l
	}
	o = base.I32_trunc_sat_f64_u(v)
m:
	if g != 7 {
		goto g
	}
	if o != 0 {
		goto g
	}
l:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = n
	ah = Fn10129(m, b+400, 666728, 8)
	a = m.M
	if ah != 0 {
		goto b
	}
	if g == 0 {
		goto n
	}
	y = base.I32_trunc_sat_f64_u(v)
o:
	if g != 7 {
		goto h
	}
	if y != 0 {
		goto h
	}
n:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = F
p:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aX
	al = Fn10129(m, b+368, 667112, 9)
	a = m.M
	if al == 0 {
		goto c
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aZ
	Fn10157(m, b+2960, b+352, 667232, 5029008)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = t
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = a0
	if t == 0 {
		goto q
	}
	if t != 7 {
		goto i
	}
	bK = *(*float64)(unsafe.Add(a, uint32(b)+848))
	if base.I32_trunc_sat_f64_u(bK) != 0 {
		goto i
	}
q:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = I
r:
	J = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if 1 < uint64(J+-1) {
		goto s
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+816))
	S = float64(0)
	if base.F64_gt(R, S)|base.F64_lt(R, S) == 1 {
		goto b
	}
c:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	m.G0 = b + 2976
	return
a:
	return
b:
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a9
	Fn10157(m, b+2960, b+304, 593312, 5029152)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = L
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	k = h + l1
	bM = *(*float64)(unsafe.Add(a, uint32(k)+1096))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = K
	N = int64(*(*uint8)(unsafe.Add(a, uint32(k)+1104)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = N
	ba = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ba
	Fn10157(m, b+784, b+288, 465008, 5029224)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bN = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[44])))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[45]))))
	z = 3
	Fn9120(m, b+768, z)
	a = m.M
	bO = *(*float64)(unsafe.Add(a, uint32(b)+768))
	f = h + base.I32_trunc_sat_f64_u(bO)
	as = 50115
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(as)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(ar)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4693980203158863872
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 4693980271878340608
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = bN
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(z)
	A = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[46])))
	if A != 0 {
		goto t
	}
	at = Fn10115(m, 667984)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(at)
	O = 72
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = O
	bb = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bd
	Fn9394(m, b+2960, b+272, 2424768, b+256)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
u:
	be = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bj
	Fn9870(m, b+752, b+240, b+224, b+208)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bl
	Fn10157(m, b+736, b+192, 593496, 5029296)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bn
	Fn10157(m, b+720, b+176, 139696, 5029368)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bp
	ay = Fn10129(m, b+160, 666728, 8)
	a = m.M
	if ay == 0 {
		goto d
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = br
	Fn10157(m, b+2960, b+144, 128032, 5029440)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	i = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = j
	if 1 < uint64(i+-1) {
		goto v
	}
	T = float64(0)
	if base.F64_gt(j, T)|base.F64_lt(j, T) != 1 {
		goto d
	}
	w = j
	u = i
j:
	B = 3
	Fn9120(m, b+704, B)
	a = m.M
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+704))
	d = h + base.I32_trunc_sat_f64_u(bQ)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(u)
	C = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(C)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 4693985494558572544
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(B)
	D = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[47])))
	if D != 0 {
		goto w
	}
	aB = Fn10115(m, 668088)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(aB)
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = P
	bv = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bx
	Fn9394(m, b+2960, b+112, 2424840, b+96)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
x:
	by = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bD
	Fn9870(m, b+688, b+80, b+64, b+48)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b))) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bJ
	Fn9870(m, b+2960, b+32, b+16, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto c
h:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aV
	Fn10157(m, b+2960, b+384, 139696, 5028936)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = G
	goto p
g:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aT
	Fn10157(m, b+2960, b+432, 139696, 5028864)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = r
	aj = Fn10129(m, b+416, 666728, 8)
	a = m.M
	if aj != 0 {
		goto b
	}
	y = o
	goto o
f:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aR
	Fn10157(m, b+2960, b+480, 139696, 5028792)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = p
	ag = Fn10129(m, b+464, 666768, 3)
	a = m.M
	if ag != 0 {
		goto b
	}
	o = x
	goto m
i:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a2
	Fn10157(m, b+2960, b+336, 667240, 5029080)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = a3
	bL = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = bL
	goto r
s:
	if J == 0 {
		goto c
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a5
	ao = Fn10003(m, b+320)
	a = m.M
	if ao == 0 {
		goto c
	}
	goto b
t:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(A)
	goto u
d:
	bu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	bP = *(*float64)(unsafe.Add(a, uint32(l5)))
	w = bP
	u = bu
	goto j
v:
	if i == 0 {
		goto d
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bt
	aA = Fn10003(m, b+128)
	a = m.M
	if aA != 0 {
		w = j
		u = i
		goto j
	}
	goto d
w:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(D)
	goto x
}
func Fn5644(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ao, b, ap, aq, ar, j, k, h, l, as, d, x, at, au, av, aw int32
	var ax, ay, az, aA, aB, n, aC, y, q, r, s, aD, aE, aF, o, t int32
	var z, A, aG, u, v, B, i, p, aH, e, C, aI, aJ, aK, D, aL int32
	var aM, aN, aO, aP, aQ, E, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var c, F, G, H, I, a1, a2, a3, a4, a5, J, a6, a7, a8, a9, ba int64
	var bb, bc, bd, K, L, be, bf, bg, bh, bi, bj, bk, bl, N, O, g int64
	var P, Q, bm, bn, bo, f, R, bp, bq, br, bs, bt, S, w, bu, T int64
	var U, V, bv, bw, W, X, bx, by, bz, bA, bB, bC, bD, bE, bF, bG int64
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, Y, Z, bT, bU int64
	var aa, ab, bV, bW, ac, ad, bX, bY, bZ, b0, ae, b1, b2, af, ag, b3 int64
	var b4, b5, b6, b7, b8, b9, ca int64
	var cb, cc, ah, ai, cd, ce, cf, aj, ak, al, am, an float64
	ao = m.G0
	b = ao - 3120
	m.G0 = b
	if 33030144 <= uint32(b+1072) {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ap-(b+1072)) < 131073 {
		goto d
	}
	Fn8678(m, b+1072)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = c
	F = 6
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = F
	G = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = G
	H = 7
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c
	Fn8869(m, b+1056, b+688, b+672, b+656)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	k = j + l1
	cb = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[48])))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = cb
	I = int64(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[49]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = I
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a1
	h = b + 832
	l = b + 640
	as = m.G0
	d = as - 48
	m.G0 = d
	x = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if x == 6 {
		goto m
	}
	if x != 33 {
		goto n
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = a3
	Fn8721(m, d+32, d+16)
	a = m.M
	a4 = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = a5
	Fn8779(m, h, d)
	a = m.M
e:
	m.G0 = d + 48
	J = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if 1 < uint64(J+-1) {
		goto o
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+832))
	ai = float64(0)
	if base.F64_gt(ah, ai)|base.F64_lt(ah, ai) == 1 {
		goto f
	}
g:
	Fn10017(m, 42, 243456)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
m:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	at = *(*int32)(unsafe.Add(a, _consts[1]))
	cc = *(*float64)(unsafe.Add(a, uint32(l)))
	au = *(*int32)(unsafe.Add(a, uint32(at+base.I32_trunc_sat_f64_u(cc))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au)+uint32(_consts[41]))))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(int32(uint32(av)>>4) & 1)
	goto e
n:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	goto e
f:
	Fn9120(m, b+1024, 4)
	a = m.M
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = a9
	Fn10157(m, b+1008, b+608, 376, 5272872)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bd
	Fn9306(m, b+816, b+592, b+576)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = -2251799813685248
	K = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = L
	be = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = L
	Fn9895(m, b+992, b+560, b+544, b+528, 0, b+808)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bl
	Fn5620(m, b+816, b+512, b+496, b+480)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	N = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = N
	O = 6
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = O
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = g
	P = 7
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = g
	Fn9121(m, b+976, b+464, b+448, b+432)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	cd = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	n = j + base.I32_trunc_sat_f64_u(cd)
	aC = *(*int32)(unsafe.Add(a, uint32(n)+20))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	q = aC
	r = y
	s = y
p:
	if r != s {
		goto q
	}
	o = q
	t = r
r:
	z = j + t
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if A <= o {
		goto s
	}
	aG = *(*int32)(unsafe.Add(a, uint32(z)+4))
	u = o
	v = j + (aG + o<<3)
t:
	f = *(*int64)(unsafe.Add(a, uint32(v)))
	if f != -1 {
		goto u
	}
	B = u + 1
	if A != B {
		u = B
		v = v + 8
		goto t
	}
s:
	ce = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[50])))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = ce
	R = int64(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[51]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = R
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bp
	i = b + 712
	p = b + 160
	aH = m.G0
	e = aH - 48
	m.G0 = e
	C = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if C == 6 {
		goto v
	}
	if C != 33 {
		goto w
	}
	bq = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = br
	Fn8721(m, e+32, e+16)
	a = m.M
	bs = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = bt
	Fn8779(m, i, e)
	a = m.M
h:
	m.G0 = e + 48
	S = *(*int64)(unsafe.Add(a, uint32(b)+720))
	if 1 < uint64(S+-1) {
		goto x
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+712))
	ak = float64(0)
	if base.F64_gt(aj, ak)|base.F64_lt(aj, ak) == 1 {
		goto i
	}
j:
	Fn10017(m, 42, 243456)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if J == 0 {
		goto g
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a7
	aw = Fn10003(m, b+624)
	a = m.M
	if aw == 0 {
		goto g
	}
	goto f
q:
	*(*float64)(unsafe.Add(a, uint32(b)+744)) = base.F64_convert_i32_s(s)
	Q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = Q
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = Q
	bo = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bo
	aD = Fn8894(m, b+416, b+400, q)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(n)))
	o = aD
	t = aF
	goto r
k:
	aY = *(*int32)(unsafe.Add(a, uint32(n)))
	q = u + 1
	r = aY
	s = t
	goto p
b:
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = al
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b2
	Fn8760(m, b+816, b+240)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = af
	Fn5682(m, b+944, l1, b+224)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b8
	Fn8759(m, b+816, b+208, b+192, b+176)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ca
	goto k
i:
	E = b + 816
	Fn9120(m, E, 4)
	a = m.M
	bP = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bS
	Fn10157(m, E, b+128, 376, 5273016)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = Z
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Y
	Fn9306(m, b+816, b+112, b+96)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = -2251799813685248
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ab
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ab
	Fn9895(m, b+816, b+80, b+64, b+48, 0, b+704)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ad
	bX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b))) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b0
	Fn5620(m, b+816, b+32, b+16, b)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(l0))) = ae
	m.G0 = b + 3120
	return
x:
	if S == 0 {
		goto j
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bO
	aQ = Fn10003(m, b+144)
	a = m.M
	if aQ == 0 {
		goto j
	}
	goto i
u:
	if 18444492273895866367 < uint64(f) {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = f
l:
	w = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = w
	bu = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bu
	T = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = U
	al = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	Fn8778(m, b+728, b+384)
	a = m.M
	V = *(*int64)(unsafe.Add(a, uint32(b)+736))
	if 1 < uint64(V+-1) {
		goto z
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+728))
	an = float64(0)
	if base.F64_gt(am, an)|base.F64_lt(am, an) == 1 {
		goto c
	}
	goto b
v:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	aI = *(*int32)(unsafe.Add(a, _consts[1]))
	cf = *(*float64)(unsafe.Add(a, uint32(p)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI+base.I32_trunc_sat_f64_u(cf))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+uint32(_consts[41]))))
	*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_convert_i32_u(int32(uint32(aK)>>4) & 1)
	goto h
w:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	goto h
y:
	if f&4398046511104 != 0 {
		D = b + 816
		*(*int64)(unsafe.Add(a, uint32(D)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(D))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto l
c:
	W = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = W
	Fn10157(m, b+960, b+352, 3128, 5272944)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = al
	bx = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bA
	Fn8760(m, b+912, b+336)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bC
	Fn5682(m, b+896, l1, b+320)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bK
	Fn9876(m, b+816, b+304, b+288, b+272, b+256)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bM
	goto k
z:
	if V == 0 {
		goto b
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bw
	aL = Fn10003(m, b+368)
	a = m.M
	if aL == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn6744(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var al, b, am, an, ao, A, B, q, c, ap, C, aq, ar, d, as, at int32
	var au, av, aw, ax, ay, az, aA, aB int32
	var f, D, aC, aD, aE, aF, r, aG, aH, E, aI, aJ, aK, aL, aM, F int64
	var aN, G, H, aO, s, aP, k, I, J, K, aQ, t, l, L, N, O int64
	var aR, u, P, Q, R, aS, v, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int64
	var w, a2, n, S, T, U, a3, x, V, W, X, a4, y, Y, Z, aa int64
	var ab, a5, z, a6, a7, a8, a9, ba, bb, bc, bd, be, ac, ad, o, ae int64
	var af, bf, bg, bh, bi, bj, bk, bl, bm, bn, ag, ah, p, ai, aj, bo int64
	var bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz int64
	var bA, ak, g, bB, bC, bD, bE, bF, h, e, bG, i, j, bH, bI float64
	al = m.G0
	b = al - 2800
	m.G0 = b
	if 33030144 <= uint32(b+752) {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(am-(b+752)) < 131073 {
		goto h
	}
	Fn8678(m, b+752)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
h:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = f
	ao = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if ao != 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l6))) = 0
o:
	D = int64(*(*uint32)(unsafe.Add(a, uint32(l7)+8)))
	if D == 0 {
		goto p
	}
	bA = *(*float64)(unsafe.Add(a, uint32(l7)))
	A = base.I32_wrap_i64(D)
	ak = bA
q:
	aC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aF
	r = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	g = *(*float64)(unsafe.Add(a, uint32(l4)))
	B = 5
	Fn9120(m, b+688, B)
	a = m.M
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	bB = *(*float64)(unsafe.Add(a, uint32(b)+688))
	c = q + base.I32_trunc_sat_f64_u(bB)
	bC = *(*float64)(unsafe.Add(a, uint32(b)+720))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = bC
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = g
	ap = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(ap)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681738103256252416
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(r)
	aG = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(aG)
	bD = *(*float64)(unsafe.Add(a, uint32(b)+704))
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = bD
	aH = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(aH)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(A)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(B)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = ak
	C = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[52])))
	if C != 0 {
		goto r
	}
	aq = Fn10115(m, 185880)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(aq)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = E
	aI = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aK
	Fn9394(m, b+640, b+416, 2172264, b+400)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
s:
	d = q + l1
	bE = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bE
	aL = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aM
	F = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = F
	aN = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aN
	Fn10157(m, b+704, b+384, 101888, 2794056)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = H
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aO
	bF = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = G
	Fn10157(m, b+640, b+368, 111656, 2794128)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = s
	aP = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aP
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = k
	h = *(*float64)(unsafe.Add(a, uint32(b)+704))
	I = s + -1
	if 3 < uint64(I) {
		goto b
	}
	switch base.I32_wrap_i64(I) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto t
	}
	J = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(J) {
		goto u
	}
	K = J
v:
	t = K
i:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = t
	e = *(*float64)(unsafe.Add(a, uint32(b)+736))
	l = *(*int64)(unsafe.Add(a, uint32(b)+744))
	L = l + -1
	if 3 < uint64(L) {
		goto c
	}
	switch base.I32_wrap_i64(L) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto w
	}
	N = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(N) {
		goto x
	}
	O = N
y:
	u = O
j:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = -536561674243032
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = u
	P = r + -1
	if 3 < uint64(P) {
		goto d
	}
	switch base.I32_wrap_i64(P) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto z
	}
	Q = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(Q) {
		goto A
	}
	R = Q
B:
	v = R
k:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = v
	aT = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aY
	Fn9895(m, b+640, b+352, b+336, b+320, 5, b+568)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	aZ = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aZ
	bG = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bG
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a1
	Fn10157(m, b+640, b+304, 111688, 2794200)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = w
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a2
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = n
	i = *(*float64)(unsafe.Add(a, uint32(b)+704))
	S = w + -1
	if 3 < uint64(S) {
		goto e
	}
	switch base.I32_wrap_i64(S) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto C
	}
	T = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(T) {
		goto D
	}
	U = T
E:
	x = U
l:
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = x
	V = l + -1
	if 3 < uint64(V) {
		goto f
	}
	switch base.I32_wrap_i64(V) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto F
	}
	W = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(W) {
		goto G
	}
	X = W
H:
	y = X
m:
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = -536561674243000
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = y
	j = *(*float64)(unsafe.Add(a, uint32(l5)))
	Y = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	Z = Y + -1
	if 3 < uint64(Z) {
		goto g
	}
	switch base.I32_wrap_i64(Z) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto I
	}
	aa = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(aa) {
		goto J
	}
	ab = aa
K:
	z = ab
n:
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = z
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bb
	Fn9895(m, b+640, b+288, b+272, b+256, 5, b+496)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bc = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bc
	bH = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bH
	bd = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = be
	Fn10157(m, b+640, b+240, 130528, 2794272)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ad
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = o
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ae
	af = 4683706229069971456
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	bf = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ac
	bh = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = af
	bj = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bk
	Fn9924(m, b+640, b+224, b+208, b+192, b+176, b+160, b+144)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bl = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bl
	bI = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bI
	bm = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bn
	Fn10157(m, b+640, b+128, 128088, 2794344)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ah
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = p
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ai
	aj = 4683538553546735616
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	bo = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ag
	bq = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aj
	bs = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bt
	Fn9924(m, b+640, b+112, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aB == 0 {
		goto L
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bx
	Fn10004(m, l0, b+16, b)
	a = m.M
M:
	m.G0 = b + 2800
	return
a:
	return
p:
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l7))) = 0
	A = 7
	ak = float64(0)
	goto q
r:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(C)
	goto s
b:
	t = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto i
t:
	if base.F64_ge(h, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto b
	}
N:
	aQ = Fn9997(m, h)
	a = m.M
	t = aQ
	goto i
u:
	K = 9221120237041090560
	goto v
c:
	u = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto j
w:
	if base.F64_ge(e, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto c
	}
O:
	aR = Fn9997(m, e)
	a = m.M
	u = aR
	goto j
x:
	O = 9221120237041090560
	goto y
d:
	v = r<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto k
z:
	if base.F64_ge(g, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto d
	}
P:
	aS = Fn9997(m, g)
	a = m.M
	v = aS
	goto k
A:
	R = 9221120237041090560
	goto B
e:
	x = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto l
C:
	if base.F64_ge(i, float64(0)) == 0 {
		goto Q
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto e
	}
Q:
	a3 = Fn9997(m, i)
	a = m.M
	x = a3
	goto l
D:
	U = 9221120237041090560
	goto E
f:
	y = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto m
F:
	if base.F64_ge(e, float64(0)) == 0 {
		goto R
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto f
	}
R:
	a4 = Fn9997(m, e)
	a = m.M
	y = a4
	goto m
G:
	X = 9221120237041090560
	goto H
g:
	z = Y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto n
I:
	if base.F64_ge(j, float64(0)) == 0 {
		goto S
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto g
	}
S:
	a5 = Fn9997(m, j)
	a = m.M
	z = a5
	goto n
J:
	ab = 9221120237041090560
	goto K
L:
	by = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bz
	goto M
}
func Fn7005(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, f, aq, ar, as, at, au, av, D, E, aw, i, F, ax, ay, az int64
	var aA, aB, aC, aD, aE, aF, G, aG, aH, aI, j, aJ, aK, aL, aM, aN int64
	var aO, aP, aQ, aR, aS, H, aT, aU, aV, aW, aX, aY, aZ, a0, a1, I int64
	var d, J, K, a2, a3, a4, a5, k, L, a6, a7, a8, a9, ba, o, bb int64
	var bc, g, bd, p, q, r, s, N, be, bf, O, bg, bh, bi, P, Q int64
	var bj, bk, bl, bm, bn, bo, bp, bq, R int64
	var br, b, S, bs, t, bt, T, bu, u, bv, l, bw, bx, by, bz, v int32
	var n, bA, bB, bC, bD, U, e, bE, V, bF, bG, bH, bI, bJ, w, W int32
	var bK, X, Y, Z, bL, x, bM, bN, bO, y, bP, z, A, bQ, bR, bS int32
	var aa, bT, ab, bU, B, bV, ac, bW, bX, ad, ae, h, bY, af, bZ, ag int32
	var ah, b0, b1, b2 int32
	var ai, b3, b4, b5, b6, b7, aj, ak, b8, b9, al, C, am, an, ao, ca float64
	var ap float64
	_ = bx
	c = 0
	br = m.G0
	b = br - 704
	m.G0 = b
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
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	S = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if S != 0 {
		goto n
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	if 1 <= t {
		goto o
	}
	o = -2251799813685248
p:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	B = t
d:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bc
	if B < 2 {
		p = -2251799813685248
		goto e
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	g = *(*int64)(unsafe.Add(a, uint32(l1+bV)+176))
	if 18444492273895866367 < uint64(g) {
		goto q
	}
	r = 1
	C = base.F64_reinterpret_i64(g)
r:
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = C
	N = r
	an = C
s:
	if N != 7 {
		goto t
	}
	if base.I32_trunc_sat_f64_u(an) == 0 {
		goto f
	}
t:
	be = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bf
	Fn10157(m, b+480, b+16, 504008, 4386480)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = O
	ao = *(*float64)(unsafe.Add(a, uint32(b)+480))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = ao
	if O != 0 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(ao) != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 4682408805349195776
g:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b))) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bh
	Fn10157(m, b+480, b, 97528, 4386552)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+488))
	ca = *(*float64)(unsafe.Add(a, uint32(b)+480))
	P = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = P
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = P
	ad = 1
	ae = bs
	Q = bi
	ap = ca
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = ad
	bj = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(l1)+168)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(l1)+176)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(l1)+184)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(l1)+192)) = bm
	*(*int64)(unsafe.Add(a, uint32(l1)+208)) = Q
	*(*float64)(unsafe.Add(a, uint32(l1)+200)) = ap
	bn = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l1)+216)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l1)+224)) = bo
	*(*int32)(unsafe.Add(a, uint32(l1)+232)) = ae
	h = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	if h == 0 {
		goto c
	}
	bY = 0
	af = *(*int32)(unsafe.Add(a, _consts[54]))
	if af == bY {
		goto c
	}
	if uint32(h) < uint32(af) {
		goto v
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[55]))
	ag = int32(uint32(h) >> 5)
	ah = bZ + ag&134217472 + ag&224
	bp = *(*int64)(unsafe.Add(a, uint32(ah)))
	bq = *(*int64)(unsafe.Add(a, uint32(ah)+16))
	if bp&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(h)>>4)))%64))&(bq^-1) == 0 {
		goto c
	}
v:
	b0 = *(*int32)(unsafe.Add(a, _consts[56]))
	b1 = 1
	*(*uint8)(unsafe.Add(a, uint32(b0+int32(uint32(h)>>9)))) = uint8(b1)
c:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
h:
	m.G0 = b + 704
	return
f:
	Fn10017(m, 42, 96968)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l1)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l1)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = av
	u = *(*int32)(unsafe.Add(a, uint32(l1)+232))
	D = *(*int64)(unsafe.Add(a, uint32(l1)+208))
	ai = *(*float64)(unsafe.Add(a, uint32(l1)+200))
	switch S + -1 {
	case 0:
		goto w
	case 1:
		goto i
	default:
	}
	bv = m.G0
	l = bv - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 33554495
	*(*int32)(unsafe.Add(a, uint32(l))) = 33554836
	bw = *(*int32)(unsafe.Add(a, _consts[57]))
	bx = Fn9991(m, bw, 33554854, l)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	f = *(*int64)(unsafe.Add(a, uint32(l1+bt)+168))
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(b)+488)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+480)) = f
		B = t
		goto d
	}
	if f&4398046511104 == 0 {
		o = f
		goto p
	}
	T = b + 480
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(T))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	B = bu
	goto d
j:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a1
	Fn9150(m, b+496, b+112, b+96, y)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	b7 = *(*float64)(unsafe.Add(a, uint32(b)+528))
	A = z + base.I32_trunc_sat_f64_u(b7)
	bQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(bQ) < 3 {
		goto x
	}
	bR = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if 2 < uint32(bR) {
		goto y
	}
x:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = I
b:
	K = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if 1 < uint64(K+-1) {
		goto z
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+400))
	ak = float64(0)
	if base.F64_gt(aj, ak)|base.F64_lt(aj, ak) == 1 {
		goto k
	}
l:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = ba
	ad = 2
	ae = u
	Q = D
	ap = ai
	goto u
A:
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aX
	Fn10015(m, b+368)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	w = l1 + 64
B:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = W
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if bK == W {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	if aT == 38 {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = 1
E:
	x = w
F:
	aU = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aV
	bM = *(*int32)(unsafe.Add(a, _consts[53]))
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if bN == 2 {
		goto B
	}
	y = bM
	goto j
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = 0
	by = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if by != 0 {
		goto A
	}
	bz = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = bz
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	n = v + u
	b3 = *(*float64)(unsafe.Add(a, uint32(n)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = b3
	E = int64(*(*uint8)(unsafe.Add(a, uint32(n)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = E
	aw = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aw
	Fn10157(m, b+624, b+352, 503560, 4386624)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	b4 = *(*float64)(unsafe.Add(a, uint32(n)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = b4
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = i
	F = int64(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = i
	ax = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ax
	Fn9881(m, b+592, b+336, b+320)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = az
	Fn10157(m, b+576, b+304, 317072, 4386696)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aF
	Fn9870(m, b+560, b+288, b+272, b+256)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	U = 2
	Fn9120(m, b+544, U)
	a = m.M
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+544))
	e = v + base.I32_trunc_sat_f64_u(b5)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(D)
	bE = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(bE)
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 4692413261650329600
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = ai
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(U)
	V = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[58])))
	if V != 0 {
		goto G
	}
	bF = Fn10115(m, 504664)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(bF)
	G = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = G
	aG = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aI
	Fn9394(m, b+480, b+240, 2306976, b+224)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
H:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = j
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	aL = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aQ
	Fn9933(m, b+432, b+208, b+192, b+176, b+160, b+144)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aS
	Fn9115(m, b+528, b+128)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = H
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if bJ != 2 {
		y = 0
		goto j
	}
	goto i
a:
	return
G:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(V)
	goto H
C:
	bL = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = bL
	goto E
D:
	b6 = *(*float64)(unsafe.Add(a, uint32(w)))
	X = base.I32_trunc_sat_f64_u(b6)
	if X != 0 {
		goto I
	}
	Y = 2
J:
	*(*int32)(unsafe.Add(a, _consts[53])) = Y
	if X != 0 {
		goto K
	}
	Z = l1 + 48
L:
	x = Z
	goto F
I:
	Y = 1
	goto J
K:
	Z = w
	goto L
y:
	bS = *(*int32)(unsafe.Add(a, uint32(A)+4))
	d = *(*int64)(unsafe.Add(a, uint32(z+bS)+16))
	if d == 0 {
		J = 0
		*(*int64)(unsafe.Add(a, uint32(b)+408)) = J
		*(*int64)(unsafe.Add(a, uint32(b)+400)) = J
		goto b
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(b)+408)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
		goto b
	}
	if d&4398046511104 != 0 {
		aa = b + 400
		*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aa))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto b
k:
	if y != 2 {
		goto M
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a5
	goto h
z:
	if K == 0 {
		goto l
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a3
	bT = Fn10003(m, b+80)
	a = m.M
	if bT == 0 {
		goto l
	}
	goto k
M:
	ab = z + u
	b8 = *(*float64)(unsafe.Add(a, uint32(ab)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = b8
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = k
	L = int64(*(*uint8)(unsafe.Add(a, uint32(ab)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
	Fn9870(m, l0, b+64, b+48, b+32)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto h
N:
	Fn9120(m, b+480, 2)
	a = m.M
	s = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = s
	am = *(*float64)(unsafe.Add(a, uint32(b)+480))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = am
	if s == 0 {
		goto f
	}
	N = s
	an = am
	goto s
m:
	if base.I32_wrap_i64(q) == 0 {
		goto N
	}
	r = q
	C = al
	goto r
e:
	q = int64(uint64(p)>>43) & 255
	al = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto m
q:
	if g&4398046511104 == 0 {
		p = g
		goto e
	}
	ac = b + 480
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ac))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
	bd = *(*int64)(unsafe.Add(a, uint32(b)+488))
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	q = bd
	al = b9
	goto m
}
func Fn7158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var L, b, N, O, P, Q, R, S, T, U, V, W, X, Y, e, n int32
	var f, Z, aa, o, g, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var am, an, ao, p, h, ap, q, aq, r, i, ar, as, d, s, t, at int32
	var c, j, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int64
	var aI, k, aJ, u, v, aK, aL, aM, aN, aO, aP, aQ, aR, w, x, aS int64
	var aT, aU, aV, aW, aX, aY, aZ, y, z, a0, a1, a2, a3, a4, a5, a6 int64
	var a7, a8, a9, ba, bb, bc, bd, l, be, bf, bg, bh, bi, bj, bk, bl int64
	var bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB int64
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, A, bL, bM, bN, bO, B, bP int64
	var bQ, bR, C, D, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int64
	var b2, b3, b4, b5, E, F, G, H, b6, b7, b8, b9, ca, cb, I, J float64
	var K float64
	L = m.G0
	b = L - 2816
	m.G0 = b
	if 33030144 <= uint32(b+768) {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(N-(b+768)) < 131073 {
		goto g
	}
	Fn8678(m, b+768)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
g:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c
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
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if j == c {
		goto h
	}
	if j != 7 {
		goto p
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(b2) == 0 {
		goto h
	}
p:
	au = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = av
	Fn10157(m, b+736, b+560, 437840, 3756984)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = az
	Fn10157(m, b+704, b+544, 437856, 3757056)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aB
	if base.I32_wrap_i64(j) != 9 {
		goto q
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aD
	Fn9604(m, b+608, b+512)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
r:
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+608))
	aG = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aG
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = 0
	T = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if T != 72 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	b4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	V = *(*int32)(unsafe.Add(a, uint32(U+base.I32_trunc_sat_f64_u(b4))))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(V)
	e = b + 736
i:
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 1
	b5 = *(*float64)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_add(b5, float64(-1))
t:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aR
	E = *(*float64)(unsafe.Add(a, uint32(l5)))
	w = *(*int64)(unsafe.Add(a, uint32(b)+760))
	F = *(*float64)(unsafe.Add(a, uint32(b)+752))
	x = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if x != 1 {
		goto u
	}
	if w != 1 {
		goto b
	}
	if base.F64_eq(E, F) != 0 {
		goto d
	}
b:
	ag = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if ag == 0 {
		goto v
	}
	bl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bo
	Fn9166(m, b+608, b+144, 437840, b+128, 3757200, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bu
	Fn9166(m, b+608, b+112, 437856, b+96, 3757272, 1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bB = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bA
	bD = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bE
	Fn7157(m, b+704, l1, b+80, b+64, b+48, b+32)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+744))
	if ak == 0 {
		goto w
	}
	bF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b))) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bI
	Fn9166(m, b+608, b+16, 304, b, 3757344, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+608))
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bJ
	*(*float64)(unsafe.Add(a, uint32(l0))) = b9
x:
	m.G0 = b + 2816
	return
a:
	return
e:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 37
	bK = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bK
	A = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(l1)
	if A == 1 {
		goto y
	}
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	h = ao
z:
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bO
	Fn9878(m, b+640, b+304, b+288)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	q = h + l1
	cb = *(*float64)(unsafe.Add(a, uint32(q)+424))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = cb
	B = int64(*(*uint8)(unsafe.Add(a, uint32(q)+432)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = B
	bP = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = B
	bR = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bR
	Fn9878(m, b+576, b+272, b+256)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	I = *(*float64)(unsafe.Add(a, uint32(l3)))
	J = *(*float64)(unsafe.Add(a, uint32(b)+576))
	D = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if D != 1 {
		goto A
	}
	d = base.B2i32(C == 1) & base.F64_eq(J, I)
f:
	s = h
	K = base.F64_convert_i32_s(d)
B:
	t = s + l1
	at = 2
	*(*uint8)(unsafe.Add(a, uint32(t)+512)) = uint8(at)
	*(*float64)(unsafe.Add(a, uint32(t)+504)) = K
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b1
	goto x
j:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bk
	goto b
k:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bi
	goto b
l:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bg
	goto k
h:
	Fn10017(m, 42, 96968)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aF
	Fn10157(m, b+608, b+528, 304, 3757128)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto r
s:
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aI
	Fn9872(m, b+608, b+496)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = k
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aJ
	if base.I32_wrap_i64(k) != 4 {
		goto C
	}
	u = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = u
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = v
	aK = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = v
	Fn9070(m, b+608, 1, b+464, b+448)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aN
	goto t
C:
	if k == 1 {
		e = b + 736
		goto i
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aP
	Fn9067(m, b+608, b+480)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	e = b + 608
	goto i
d:
	G = *(*float64)(unsafe.Add(a, uint32(l3)))
	y = *(*int64)(unsafe.Add(a, uint32(b)+728))
	H = *(*float64)(unsafe.Add(a, uint32(b)+720))
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if z != 1 {
		goto D
	}
	if y != 1 {
		goto c
	}
	if base.F64_eq(G, H) != 0 {
		goto e
	}
c:
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if a8 != 1 {
		goto m
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if a9 != 1 {
		goto m
	}
	b6 = *(*float64)(unsafe.Add(a, uint32(l3)))
	b7 = *(*float64)(unsafe.Add(a, uint32(b)+720))
	if base.F64_ge(b6, b7) != 0 {
		goto n
	}
	goto j
u:
	n = base.I32_wrap_i64(w)
	f = base.I32_wrap_i64(x)
	if f&-129 != 67 {
		goto E
	}
	if n&-129 == 67 {
		goto F
	}
E:
	if f != n {
		goto b
	}
	if f != 4 {
		goto G
	}
	aS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aV
	Z = Fn10146(m, b+432, b+416)
	a = m.M
	if Z == 0 {
		goto d
	}
	goto b
F:
	aW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aZ
	aa = Fn10130(m, b+400, b+384)
	a = m.M
	if aa == 0 {
		goto b
	}
	goto d
G:
	if base.I32_trunc_sat_f64_u(E) == base.I32_trunc_sat_f64_u(F) {
		goto d
	}
	goto b
D:
	o = base.I32_wrap_i64(y)
	g = base.I32_wrap_i64(z)
	if g&-129 != 67 {
		goto H
	}
	if o&-129 == 67 {
		goto I
	}
H:
	if g != o {
		goto c
	}
	if g != 4 {
		goto J
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a3
	ab = Fn10146(m, b+368, b+352)
	a = m.M
	if ab == 0 {
		goto e
	}
	goto c
J:
	if base.I32_trunc_sat_f64_u(G) == base.I32_trunc_sat_f64_u(H) {
		goto e
	}
	goto c
I:
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a7
	ac = Fn10130(m, b+336, b+320)
	a = m.M
	if ac == 0 {
		goto c
	}
	goto e
n:
	l = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = l
	be = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = be
	if l == 1 {
		goto K
	}
	if base.I32_wrap_i64(l) == 1 {
		goto o
	}
	goto l
m:
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bd
	ad = Fn10149(m, b+176, b+160)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if 1 < uint32(ad) {
		goto j
	}
	goto n
o:
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = 0
	goto k
K:
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+736))
	if base.F64_ne(b8, float64(-1)) != 0 {
		goto l
	}
	goto o
w:
	Fn10017(m, 42, 96824)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn10017(m, 42, 96824)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	ca = *(*float64)(unsafe.Add(a, uint32(b)+704))
	if base.F64_ne(ca, float64(-1)) != 0 {
		h = p
		goto z
	}
	s = p
	K = float64(0)
	goto B
A:
	r = base.I32_wrap_i64(C)
	i = base.I32_wrap_i64(D)
	if i&-129 != 67 {
		goto L
	}
	if r&-129 == 67 {
		bS = *(*int64)(unsafe.Add(a, uint32(b)+584))
		*(*int64)(unsafe.Add(a, uint32(b)+216)) = bS
		bT = *(*int64)(unsafe.Add(a, uint32(b)+576))
		*(*int64)(unsafe.Add(a, uint32(b)+208)) = bT
		bU = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(b)+192)) = bU
		bV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+200)) = bV
		ar = Fn10130(m, b+208, b+192)
		a = m.M
		d = ar
		goto f
	}
L:
	if i != r {
		d = 0
		goto f
	}
	if i == 4 {
		bW = *(*int64)(unsafe.Add(a, uint32(b)+584))
		*(*int64)(unsafe.Add(a, uint32(b)+248)) = bW
		bX = *(*int64)(unsafe.Add(a, uint32(b)+576))
		*(*int64)(unsafe.Add(a, uint32(b)+240)) = bX
		bY = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(b)+224)) = bY
		bZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+232)) = bZ
		as = Fn10146(m, b+240, b+224)
		a = m.M
		d = base.B2i32(as == 0)
		goto f
	}
	d = base.B2i32(base.I32_trunc_sat_f64_u(J) == base.I32_trunc_sat_f64_u(I))
	goto f
}
func Fn8225(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ap, b, aq, ar, s, d, as, E, at, F, au, av, e, aw, ax, ay int32
	var az, aA, aB, aC, aD, aE int32
	var g, aF, aG, G, t, aH, o, H, aI, aJ, aK, aL, aM, I, aN, u int64
	var aO, aP, p, J, K, L, N, aQ, v, h, O, P, Q, aR, w, R int64
	var S, T, aS, x, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, U int64
	var q, V, W, X, a4, y, Y, Z, aa, a5, z, ab, ac, ad, ae, a6 int64
	var A, a7, a8, a9, ba, bb, bc, bd, be, bf, r, af, ag, ah, ai, bg int64
	var B, aj, ak, al, bh, C, am, an, ao, bi, D, bj, bk, bl, bm, bn int64
	var bo, bp, bq, br, bs, bt, bu int64
	var bv, i, bw, bx, f, by, bz, bA, j, c, bB, k, l, bC, n float64
	ap = m.G0
	b = ap - 2656
	m.G0 = b
	if 33030144 <= uint32(b+608) {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aq-(b+608)) < 131073 {
		goto k
	}
	Fn8678(m, b+608)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
k:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = g
	aF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aG
	bv = *(*float64)(unsafe.Add(a, uint32(l6)))
	i = *(*float64)(unsafe.Add(a, uint32(l4)))
	G = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	Fn9120(m, b+560, 4)
	a = m.M
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	bw = *(*float64)(unsafe.Add(a, uint32(b)+560))
	d = s + base.I32_trunc_sat_f64_u(bw)
	aH = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(aH)
	as = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(as)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(t)
	E = base.I32_wrap_i64(G)
	if E != 0 {
		goto u
	}
	o = 7
v:
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(o)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681608910639988736
	bx = *(*float64)(unsafe.Add(a, uint32(b)+576))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = bx
	if E != 0 {
		goto w
	}
	f = float64(0)
x:
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = f
	at = 4
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(at)
	F = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[59])))
	if F != 0 {
		goto y
	}
	au = Fn10115(m, 183760)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(au)
	H = 72
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = H
	aI = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aK
	Fn9394(m, b+512, b+280, 2170176, b+264)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
z:
	e = s + l1
	by = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = by
	aL = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aM
	I = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = I
	aN = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aN
	Fn10157(m, b+512, b+248, 100008, 2785632)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bz = *(*float64)(unsafe.Add(a, uint32(b)+512))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = bz
	u = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = u
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aO
	bA = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bA
	aP = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = u
	Fn10157(m, b+512, b+232, 146936, 2785704)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = p
	j = *(*float64)(unsafe.Add(a, uint32(b)+512))
	J = *(*int64)(unsafe.Add(a, uint32(b)+520))
	K = J + -1
	if 3 < uint64(K) {
		goto b
	}
	switch base.I32_wrap_i64(K) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto A
	}
	L = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(L) {
		goto B
	}
	N = L
C:
	v = N
l:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = v
	c = *(*float64)(unsafe.Add(a, uint32(b)+592))
	h = *(*int64)(unsafe.Add(a, uint32(b)+600))
	O = h + -1
	if 3 < uint64(O) {
		goto c
	}
	switch base.I32_wrap_i64(O) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto D
	}
	P = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(P) {
		goto E
	}
	Q = P
F:
	w = Q
m:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = -536561674207752
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = w
	R = t + -1
	if 3 < uint64(R) {
		goto d
	}
	switch base.I32_wrap_i64(R) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto G
	}
	S = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(S) {
		goto H
	}
	T = S
I:
	x = T
n:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = x
	aT = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aY
	Fn9895(m, b+512, b+216, b+200, b+184, 5, b+440)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	aZ = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aZ
	bB = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bB
	if base.I32_wrap_i64(u) != 9 {
		goto J
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a1
	Fn8799(m, b+512, b+152)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
K:
	U = *(*int64)(unsafe.Add(a, uint32(b)+520))
	k = *(*float64)(unsafe.Add(a, uint32(b)+512))
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = q
	V = U + -1
	if 3 < uint64(V) {
		goto e
	}
	switch base.I32_wrap_i64(V) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto L
	}
	W = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(W) {
		goto M
	}
	X = W
N:
	y = X
o:
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = y
	Y = h + -1
	if 3 < uint64(Y) {
		goto f
	}
	switch base.I32_wrap_i64(Y) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto O
	}
	Z = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(Z) {
		goto P
	}
	aa = Z
Q:
	z = aa
p:
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = -536561674308400
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = z
	l = *(*float64)(unsafe.Add(a, uint32(l5)))
	ab = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	ac = ab + -1
	if 3 < uint64(ac) {
		goto g
	}
	switch base.I32_wrap_i64(ac) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto R
	}
	ad = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(ad) {
		goto S
	}
	ae = ad
T:
	A = ae
q:
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = A
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bc
	Fn9895(m, b+512, b+136, b+120, b+104, 5, b+368)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bd = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bd
	bC = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bC
	be = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bf
	Fn10157(m, b+512, b+88, 146384, 2785848)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = r
	n = *(*float64)(unsafe.Add(a, uint32(b)+512))
	af = *(*int64)(unsafe.Add(a, uint32(b)+520))
	ag = af + -1
	if 3 < uint64(ag) {
		goto h
	}
	switch base.I32_wrap_i64(ag) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto U
	}
	ah = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(ah) {
		goto V
	}
	ai = ah
W:
	B = ai
r:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = B
	aj = h + -1
	if 3 < uint64(aj) {
		goto i
	}
	switch base.I32_wrap_i64(aj) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto X
	}
	ak = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(ak) {
		goto Y
	}
	al = ak
Z:
	C = al
s:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = -536561674208304
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = C
	am = o + -1
	if 3 < uint64(am) {
		goto j
	}
	switch base.I32_wrap_i64(am) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto aa
	}
	an = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(an) {
		goto ab
	}
	ao = an
ac:
	D = ao
t:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = D
	bj = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bo
	Fn9895(m, b+512, b+72, b+56, b+40, 5, b+296)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aE == 0 {
		goto ad
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bs
	Fn10004(m, l0, b+24, b+8)
	a = m.M
ae:
	m.G0 = b + 2656
	return
a:
	return
u:
	o = G
	goto v
w:
	f = bv
	goto x
y:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(F)
	goto z
b:
	v = J<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto l
A:
	if base.F64_ge(j, float64(0)) == 0 {
		goto af
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto b
	}
af:
	aQ = Fn9997(m, j)
	a = m.M
	v = aQ
	goto l
B:
	N = 9221120237041090560
	goto C
c:
	w = h<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto m
D:
	if base.F64_ge(c, float64(0)) == 0 {
		goto ag
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
ag:
	aR = Fn9997(m, c)
	a = m.M
	w = aR
	goto m
E:
	Q = 9221120237041090560
	goto F
d:
	x = t<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto n
G:
	if base.F64_ge(i, float64(0)) == 0 {
		goto ah
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto d
	}
ah:
	aS = Fn9997(m, i)
	a = m.M
	x = aS
	goto n
H:
	T = 9221120237041090560
	goto I
J:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a3
	Fn10157(m, b+512, b+168, 46288, 2785776)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto K
e:
	y = U<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto o
L:
	if base.F64_ge(k, float64(0)) == 0 {
		goto ai
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto e
	}
ai:
	a4 = Fn9997(m, k)
	a = m.M
	y = a4
	goto o
M:
	X = 9221120237041090560
	goto N
f:
	z = h<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto p
O:
	if base.F64_ge(c, float64(0)) == 0 {
		goto aj
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
aj:
	a5 = Fn9997(m, c)
	a = m.M
	z = a5
	goto p
P:
	aa = 9221120237041090560
	goto Q
g:
	A = ab<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto q
R:
	if base.F64_ge(l, float64(0)) == 0 {
		goto ak
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto g
	}
ak:
	a6 = Fn9997(m, l)
	a = m.M
	A = a6
	goto q
S:
	ae = 9221120237041090560
	goto T
h:
	B = af<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto r
U:
	if base.F64_ge(n, float64(0)) == 0 {
		goto al
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto h
	}
al:
	bg = Fn9997(m, n)
	a = m.M
	B = bg
	goto r
V:
	ai = 9221120237041090560
	goto W
i:
	C = h<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto s
X:
	if base.F64_ge(c, float64(0)) == 0 {
		goto am
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto i
	}
am:
	bh = Fn9997(m, c)
	a = m.M
	C = bh
	goto s
Y:
	al = 9221120237041090560
	goto Z
j:
	D = o<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto t
aa:
	if base.F64_ge(f, float64(0)) == 0 {
		goto an
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto j
	}
an:
	bi = Fn9997(m, f)
	a = m.M
	D = bi
	goto t
ab:
	ao = 9221120237041090560
	goto ac
ad:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bu
	goto ae
}
func Fn8420(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var al, b, am, an, d, o, f, g, ao, p, ap, aq, ar, as, c, at int32
	var q, au, r, s, av, aw, t, ax, u, v, ay, az, aA, e, aB, aC int32
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, aU, aV, aW int32
	var h, w, aX, aY, aZ, x, y, a0, a1, a2, a3, z, a4, i, a5, a6 int64
	var a7, a8, A, j, a9, B, C, k, ba, D, l, bb, E, F, n, bc int64
	var G, H, bd, be, I, J, bf, K, L, N, O, bg, bh, P, Q, R int64
	var bi, bj, bk, S, T, U, bl, bm, bn, V, W, X, bo, bp, bq, Y int64
	var Z, aa, br, bs, bt, ab, ac, ad, bu, bv, bw, ae, af, ag, bx, by int64
	var bz, ah, ai, aj, bA, bB, bC, bD, bE, bF, bG, ak int64
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ float64
	al = m.G0
	b = al - 3168
	m.G0 = b
	if 33030144 <= uint32(b+1120) {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(am-(b+1120)) < 131073 {
		goto b
	}
	Fn8678(m, b+1120)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = h
	d = Fn10114(m, l1, 4)
	a = m.M
	o = 2
	Fn9120(m, b+1088, o)
	a = m.M
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	bH = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	g = f + base.I32_trunc_sat_f64_u(bH)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4607182418800017408
	ao = 1
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(ao)
	p = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[60])))
	if p != 0 {
		goto d
	}
	ap = Fn10115(m, 464944)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(ap)
	w = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = w
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aZ
	Fn9394(m, b+1104, b+672, 2278608, b+656)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
e:
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = x
	y = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = y
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = x
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a3
	Fn9304(m, b+1104, b+640, b+624, b+608)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = z
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = a4
	if base.I32_wrap_i64(z) == 0 {
		goto f
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = i
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = i
	Fn9166(m, b+1008, b+592, 6328, b+576, 4181784, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = a8
	c = f + d
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	q = f + at
	A = int64(*(*uint8)(unsafe.Add(a, uint32(q)+2432)))
	bI = *(*float64)(unsafe.Add(a, uint32(q)+2424))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = A
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = j
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a9
	Fn9881(m, b+1008, b+560, b+544)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	B = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = bJ
	if uint32(base.I32_wrap_i64(B)) < 3 {
		goto g
	}
	Fn10056(m, d)
	a = m.M
g:
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 37
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(r)
	s = f + r
	C = int64(*(*uint8)(unsafe.Add(a, uint32(s)+576)))
	bK = *(*float64)(unsafe.Add(a, uint32(s)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = bK
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = k
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ba
	Fn9881(m, b+1072, b+528, b+512)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	t = f + aw
	D = int64(*(*uint8)(unsafe.Add(a, uint32(t)+1776)))
	bL = *(*float64)(unsafe.Add(a, uint32(t)+1768))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = D
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = l
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bb
	Fn9881(m, b+1008, b+496, b+480)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bM = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	E = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(E)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = bM
	if uint32(base.I32_wrap_i64(E)) < 3 {
		goto h
	}
	Fn10056(m, d)
	a = m.M
h:
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 37
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(u)
	v = f + u
	F = int64(*(*uint8)(unsafe.Add(a, uint32(v)+2656)))
	bN = *(*float64)(unsafe.Add(a, uint32(v)+2648))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = F
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = n
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bc
	Fn9881(m, b+1008, b+464, b+448)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bO = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	G = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(G)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = bO
	if uint32(base.I32_wrap_i64(G)) < 3 {
		goto i
	}
	Fn10056(m, d)
	a = m.M
i:
	H = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if H == 0 {
		goto c
	}
	if H != 7 {
		goto j
	}
	bP = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	if base.I32_trunc_sat_f64_u(bP) == 0 {
		goto c
	}
j:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = be
	Fn10157(m, b+1104, b+432, 128408, 4181856)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	I = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = bQ
	if uint32(base.I32_wrap_i64(I)) < 3 {
		goto k
	}
	Fn10056(m, d)
	a = m.M
k:
	aA = 0
	e = *(*int32)(unsafe.Add(a, _consts[9]))
	aB = Fn10113(m, e+3702, aA)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(aB)
	J = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = J
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bf
	Fn10157(m, b+1008, b+416, 376, 4182360)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = L
	N = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = N
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = O
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = K
	Fn9136(m, b+1008, b+400, b+384, b+368, 0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = Fn10113(m, e+3703, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(aE)
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = P
	Q = 4691732114196922368
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = Q
	R = 6
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = R
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bk
	Fn9430(m, b+1008, b+352, b+336, b+320)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = Fn10113(m, e+3704, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(aG)
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = S
	T = 4691732389074829312
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = T
	U = 6
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = U
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bn
	Fn9430(m, b+1008, b+304, b+288, b+272)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = Fn10113(m, e+3705, 0)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(aI)
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = V
	W = 4691135079383040000
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = W
	X = 6
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = X
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bq
	Fn9430(m, b+1008, b+256, b+240, b+224)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = Fn10113(m, e+3706, 0)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(aK)
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = Y
	Z = 4691733763464364032
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = Z
	aa = 6
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aa
	br = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bt
	Fn9430(m, b+1008, b+208, b+192, b+176)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = Fn10113(m, e+3707, 0)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(aM)
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ab
	ac = 4691734450659131392
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ac
	ad = 6
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ad
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bw
	Fn9430(m, b+1008, b+160, b+144, b+128)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = Fn10113(m, e+3708, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(aO)
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ae
	af = 4691734175781224448
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = af
	ag = 6
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ag
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bz
	Fn9430(m, b+1008, b+112, b+96, b+80)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = Fn10113(m, e+3709, 0)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(aQ)
	ah = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ah
	ai = 4691706687990530048
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ai
	aj = 6
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aj
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bC
	Fn9430(m, b+1008, b+64, b+48, b+32)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aS == 0 {
		goto l
	}
	bD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b))) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bG
	Fn9166(m, b+1008, b+16, 6328, b, 4185816, 1)
	a = m.M
	aT = m.ExcPending
	if aT == 0 {
		ak = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
		*(*int64)(unsafe.Add(a, uint32(l0))) = ak
		m.G0 = b + 3168
		return
	}
a:
	return
d:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(p)
	goto e
l:
	Fn10017(m, 42, 96824)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn10017(m, 42, 96968)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 96824)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8473(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var as, b, at, au, E, e, l, F, p, av, aw, ax, ay, az, aA, q int32
	var aB, G, aC, aD, aE, aF, aG, aH, H, t, I, r, u, aI, J, K int32
	var v, w, x, y, f, j, z, aJ, aK, aL, L, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, k, a1, d, N, O, a2 int32
	var A, a3, P, Q, R, g, a4, a5, a6, S, a7, a8, a9, ba, bb, T int32
	var c, bc, bd, U, be, bf, bg, bh, h, V, W, bi, bj, bk, bl, bm int64
	var bn, X, bo, bp, Y, Z, bq, br, aa, bs, bt, bu, bv, bw, ab, ac int64
	var bx, by, bz, bA, bB, ad, ae, bC, bD, af, bE, bF, bG, bH, bI, bJ int64
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, ag, bT, bU, bV, bW, bX, bY int64
	var n, ah, bZ, b0, b1, b2, b3, i, b4, B, ai, b5, b6, C, b7, b8 int64
	var b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co int64
	var s, cp, cq, cr, cs, ct, cu, aj int64
	var cv, cw, cx, ak, al, cy, o, am, an, cz, ao, ap, cA, aq, cB, cC float64
	var ar, cD, D float64
	_, _ = ax, aE
	as = m.G0
	b = as - 2784
	m.G0 = b
	if 33030144 <= uint32(b+736) {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(at-(b+736)) < 131073 {
		goto j
	}
	Fn8678(m, b+736)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
j:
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
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bd
	E = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	U = int64(*(*uint32)(unsafe.Add(a, uint32(b)+728)))
	if U != 7 {
		q = E
		goto g
	}
	cv = *(*float64)(unsafe.Add(a, uint32(b)+720))
	l = base.I32_trunc_sat_f64_u(cv)
	F = e + l
	p = int32(*(*uint16)(unsafe.Add(a, uint32(F)+6)))
	if p == 0 {
		q = l
		goto g
	}
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bf
	av = Fn9094(m, b+512)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		q = l
		goto g
	}
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	az = *(*int32)(unsafe.Add(a, _consts[61]))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(ay+az+p*24)+22)))
	if aA == 0 {
		goto r
	}
	q = l
g:
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bh
	Fn8826(m, b+592, b+496)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	cw = *(*float64)(unsafe.Add(a, uint32(b)+592))
	G = base.I32_trunc_sat_f64_u(cw)
	aC = *(*int32)(unsafe.Add(a, uint32(e+G)))
	H = E
	t = q
	I = G
	r = 65536
	u = aC
s:
	aI = *(*int32)(unsafe.Add(a, _consts[62]))
	if u == 0 {
		goto t
	}
	J = e + l1
	K = e + t
	v = e + I
	cx = *(*float64)(unsafe.Add(a, uint32(l2)))
	w = base.I32_trunc_sat_f64_u(cx)
	x = e + w
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = 0
	j = H + e + 9
	z = e
u:
	if r != 65536 {
		goto v
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(aJ) <= uint32(f) {
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(aK) <= uint32(f) {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(v)+4))
	h = *(*int64)(unsafe.Add(a, uint32(z+aL)))
	if h == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(h) {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = h
i:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bj
x:
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(K)+6)))
	if r == aO {
		goto d
	}
	if U != 7 {
		goto y
	}
	aP = *(*int32)(unsafe.Add(a, _consts[62]))
	if aP == aI {
		goto d
	}
y:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bn
	Fn9434(m, b+576, b+480, b+464)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if 1 < uint64(X+-1) {
		goto z
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+576))
	al = float64(0)
	if base.F64_gt(ak, al)|base.F64_lt(ak, al) == 1 {
		goto d
	}
b:
	T = f + 1
	if u != T {
		f = T
		j = j + 12
		z = z + 8
		goto u
	}
t:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(l0))) = aj
	m.G0 = b + 2784
	return
a:
	return
r:
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[1]))
	aG = *(*int32)(unsafe.Add(a, _consts[61]))
	aH = *(*int32)(unsafe.Add(a, uint32(aF+aG+p*24)+8))
	H = aH + 8
	t = l
	I = 0
	r = p
	u = aD
	goto s
h:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = W
	goto i
v:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(j+-1))))
	if aM&4 == 0 {
		goto b
	}
	V = int64(*(*uint8)(unsafe.Add(a, uint32(j))))
	if V == 5 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = V
	aN = *(*int32)(unsafe.Add(a, uint32(j+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(aN)
	goto x
w:
	if h&4398046511104 != 0 {
		L = b + 592
		*(*int64)(unsafe.Add(a, uint32(L)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(L))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto i
d:
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(J)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = Y
	cy = *(*float64)(unsafe.Add(a, uint32(J)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = cy
	Z = *(*int64)(unsafe.Add(a, uint32(b)+712))
	o = *(*float64)(unsafe.Add(a, uint32(b)+704))
	if Y != 6 {
		goto A
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = br
	Fn8778(m, b+560, b+352)
	a = m.M
	aa = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if 1 < uint64(aa+-1) {
		goto B
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+560))
	an = float64(0)
	if base.F64_gt(am, an)|base.F64_lt(am, an) == 1 {
		goto k
	}
l:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bM = *(*int64)(unsafe.Add(a, uint32(l2)))
	bN = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bL
	Fn9870(m, b+592, b+240, b+224, b+208)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bQ
C:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bS
D:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(ag+-1) {
		goto E
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+672))
	ap = float64(0)
	if base.F64_gt(ao, ap)|base.F64_lt(ao, ap) == 1 {
		goto m
	}
	goto b
z:
	if X == 0 {
		goto b
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bp
	aR = Fn10003(m, b+448)
	a = m.M
	if aR == 0 {
		goto b
	}
	goto d
A:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ad
	Fn10157(m, b+592, b+432, 96720, 6222408)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	cz = *(*float64)(unsafe.Add(a, uint32(b)+592))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = cz
	bC = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bD
	af = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = af
	bE = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bI
	Fn9876(m, b+672, b+416, b+400, b+384, b+368)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto D
k:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bv
	Fn10157(m, b+640, b+320, 96720, 3901344)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bw
	ab = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ac
	bx = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bB
	Fn9876(m, b+656, b+304, b+288, b+272, b+256)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto C
B:
	if aa == 0 {
		goto l
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bt
	aS = Fn10003(m, b+336)
	a = m.M
	if aS == 0 {
		goto l
	}
	goto k
m:
	bV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bW
	if y == 72 {
		goto F
	}
	if y != 7 {
		goto G
	}
	if t != w {
		goto c
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(K)+6)))
	if r != aZ {
		goto c
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(j+-1))))
	if a0&1 != 0 {
		goto c
	}
	bX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bY
	k = b + 592
	a1 = m.G0
	d = a1 - 48
	m.G0 = d
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	cA = *(*float64)(unsafe.Add(a, uint32(b+128)))
	O = N + base.I32_trunc_sat_f64_u(cA)
	a2 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	A = N + a2
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(O)+6)))
	if a3 != 0 {
		goto H
	}
	P = A + f*20
	aq = *(*float64)(unsafe.Add(a, uint32(P)+8))
	n = int64(*(*uint8)(unsafe.Add(a, uint32(P)+17)))
	if n != 58 {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = n
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = aq
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = n
	ah = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ah
	*(*int64)(unsafe.Add(a, uint32(d))) = ah
	Fn10127(m, d+32, d)
	a = m.M
	bZ = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(k))) = b0
n:
	m.G0 = d + 48
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = b3
J:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = s
	cp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	cr = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b))) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cu
	Fn9876(m, b+592, b+48, b+32, b+16, b)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto b
E:
	if ag == 0 {
		goto b
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bU
	aY = Fn10003(m, b+192)
	a = m.M
	if aY == 0 {
		goto b
	}
	goto m
e:
	cn = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = co
	goto J
c:
	ch = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ck
	Fn9878(m, b+592, b+112, b+96)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cm
	goto e
G:
	if y&-129 != 67 {
		goto c
	}
	if Z != 1 {
		goto c
	}
	cb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ce
	Fn9060(m, b+592, b+80, b+64)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cg
	goto e
F:
	if Z != 1 {
		goto c
	}
	if base.F64_gt(o, float64(-1)) == 0 {
		goto o
	}
	if base.F64_lt(o, float64(4.294967296e+09)) == 0 {
		goto o
	}
	g = base.I32_trunc_sat_f64_u(o)
K:
	if 2147483646 < uint32(g) {
		goto p
	}
	if base.F64_ne(o, base.F64_convert_i32_u(g)) != 0 {
		goto p
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(a4) <= uint32(g) {
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if uint32(a5) <= uint32(g) {
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	i = *(*int64)(unsafe.Add(a, uint32(e+a6+g<<3)))
	if i == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(i) {
		goto L
	}
	C = 1
	D = base.F64_reinterpret_i64(i)
q:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = D
	goto e
H:
	Q = f << 3
	b1 = int64(*(*uint8)(unsafe.Add(a, uint32(A+f+Q&-64))))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = b1
	cB = *(*float64)(unsafe.Add(a, uint32(A+Q+f&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(k))) = cB
	goto n
I:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = n
	*(*float64)(unsafe.Add(a, uint32(k))) = aq
	goto n
o:
	if base.F64_gt(o, float64(0)) != 0 {
		goto M
	}
	R = 0
N:
	g = R
	goto K
M:
	R = -1
	goto N
p:
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ca
	Fn9878(m, b+624, b+176, b+160)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto e
f:
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(w)
	ai = 72
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ai
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b5
	Fn9424(m, b+592, b+144, g)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	cD = *(*float64)(unsafe.Add(a, uint32(b)+592))
	C = b6
	D = cD
	goto q
L:
	if i&4398046511104 == 0 {
		goto O
	}
	S = b + 592
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(S))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	cC = *(*float64)(unsafe.Add(a, uint32(b)+592))
	B = b4
	ar = cC
P:
	if base.I32_wrap_i64(B) != 0 {
		C = B
		D = ar
		goto q
	}
	goto f
O:
	B = int64(uint64(i)>>43) & 255
	ar = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto P
}
func Fn8610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var O, b, P, Q, R, g, S, T, U, V, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, ah, ai, aj, l, i, ak, al, am, an, ao, ap int32
	var aq, ar, n, as int32
	var h, o, at, au, p, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int64
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, f, q, aR, aS, r int64
	var aT, aU, aV, aW, s, t, aX, aY, aZ, a0, a1, a2, u, v, a3, a4 int64
	var a5, a6, a7, a8, a9, ba, c, j, bb, bc, bd, be, bf, bg, bh, bi int64
	var bj, bk, bl, bm, bn, bo, bp, bq, w, x, br, bs, bt, bu, bv, bw int64
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int64
	var y, bN, bO, bP, bQ, bR, bS, bT int64
	var z, bU, A, B, e, bV, C, D, d, E, F, G, H, I, J, K float64
	var L, bW, bX, N, k float64
	O = m.G0
	b = O - 2800
	m.G0 = b
	if 33030144 <= uint32(b+736) {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(P-(b+736)) < 131073 {
		goto g
	}
	Fn8678(m, b+736)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
g:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 37
	z = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = z
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	g = R + l1
	o = int64(*(*uint8)(unsafe.Add(a, uint32(g)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = o
	bU = *(*float64)(unsafe.Add(a, uint32(g)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bU
	if o != 9 {
		goto w
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = au
	Fn8778(m, b+656, b+560)
	a = m.M
	p = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if 1 < uint64(p+-1) {
		goto x
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+656))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) == 1 {
		goto h
	}
i:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aQ
	Fn8800(m, b+2784, b+464, b+448)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
j:
	f = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	e = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = z
	q = int64(*(*uint8)(unsafe.Add(a, uint32(g)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = q
	bV = *(*float64)(unsafe.Add(a, uint32(g)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bV
	if q != 9 {
		goto y
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aS
	Fn8778(m, b+640, b+368)
	a = m.M
	r = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if 1 < uint64(r+-1) {
		goto z
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+640))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto k
	}
l:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ba
	Fn8800(m, b+2784, b+272, b+256)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
m:
	c = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	d = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = f
	j = f + -1
	if 1 < uint64(j) {
		goto A
	}
	E = float64(0)
	if base.F64_gt(e, E)|base.F64_lt(e, E) == 1 {
		goto n
	}
b:
	G = *(*float64)(unsafe.Add(a, uint32(l4)))
	w = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	H = *(*float64)(unsafe.Add(a, uint32(l5)))
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if x != 1 {
		goto B
	}
	if w != 1 {
		goto c
	}
	if base.F64_eq(G, H) != 0 {
		goto d
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = e
	if 1 < uint64(j) {
		goto C
	}
	I = float64(0)
	if base.F64_gt(e, I)|base.F64_lt(e, I) == 1 {
		goto o
	}
p:
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = c
	if 1 < uint64(c+-1) {
		goto D
	}
E:
	K = float64(0)
	if base.F64_gt(d, K)|base.F64_lt(d, K) == 1 {
		goto q
	}
e:
	bH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if bH != 1 {
		goto r
	}
	bI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if bI != 1 {
		goto r
	}
	bW = *(*float64)(unsafe.Add(a, uint32(l4)))
	bX = *(*float64)(unsafe.Add(a, uint32(l5)))
	n = base.F64_lt(bW, bX)
F:
	if n != 0 {
		goto G
	}
	N = float64(1)
H:
	k = N
s:
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = k
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = y
	bN = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bN
I:
	as = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if as == 0 {
		goto J
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bR
	Fn10004(m, l0, b+16, b)
	a = m.M
K:
	m.G0 = b + 2800
	return
a:
	return
w:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aG
	Fn10157(m, b+672, b+624, 97168, 6238392)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aM
	Fn9870(m, b+2784, b+608, b+592, b+576)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto j
h:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ay
	Fn10157(m, b+688, b+528, 97168, 4208928)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aE
	Fn9870(m, b+2784, b+512, b+496, b+480)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto j
x:
	if p == 0 {
		goto i
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aw
	S = Fn10003(m, b+544)
	a = m.M
	if S == 0 {
		goto i
	}
	goto h
y:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a2
	Fn10157(m, b+2784, b+432, 97168, 6238464)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = u
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a6
	Fn9870(m, b+2784, b+416, b+400, b+384)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto m
k:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aW
	Fn10157(m, b+2784, b+336, 97168, 4209000)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	aX = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a0
	Fn9870(m, b+2784, b+320, b+304, b+288)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto m
z:
	if r == 0 {
		goto l
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aU
	Y = Fn10003(m, b+352)
	a = m.M
	if Y == 0 {
		goto l
	}
	goto k
n:
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = c
	if 1 < uint64(c+-1) {
		goto L
	}
	F = float64(0)
	if base.F64_gt(d, F)|base.F64_lt(d, F) == 1 {
		goto t
	}
	goto b
A:
	if f == 0 {
		goto b
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bc
	ae = Fn10003(m, b+240)
	a = m.M
	if ae == 0 {
		goto b
	}
	goto n
t:
	ag = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if ag != 1 {
		goto M
	}
	bf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = bg
N:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(l4))) = bk
	ai = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if ai != 1 {
		goto O
	}
	bl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = bm
P:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(l5))) = bq
	goto b
L:
	if c == 0 {
		goto b
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = be
	af = Fn10003(m, b+224)
	a = m.M
	if af == 0 {
		goto b
	}
	goto t
M:
	bh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bi
	Fn9062(m, b+2784, b+208)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto N
O:
	bn = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bo
	Fn9062(m, b+2784, b+192)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto P
d:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = 0
	goto I
B:
	l = base.I32_wrap_i64(w)
	i = base.I32_wrap_i64(x)
	if i&-129 != 67 {
		goto Q
	}
	if l&-129 == 67 {
		goto R
	}
Q:
	if i != l {
		goto c
	}
	if i != 4 {
		goto S
	}
	br = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bu
	ak = Fn10146(m, b+176, b+160)
	a = m.M
	if ak == 0 {
		goto d
	}
	goto c
S:
	if base.I32_trunc_sat_f64_u(G) == base.I32_trunc_sat_f64_u(H) {
		goto d
	}
	goto c
R:
	bv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = by
	al = Fn10130(m, b+144, b+128)
	a = m.M
	if al == 0 {
		goto c
	}
	goto d
f:
	k = float64(1)
	goto s
q:
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = e
	if 1 < uint64(j) {
		goto T
	}
	L = float64(0)
	if base.F64_gt(e, L)|base.F64_lt(e, L) == 1 {
		goto e
	}
	goto f
u:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bE
	ao = Fn10003(m, b+80)
	a = m.M
	if ao == 0 {
		goto e
	}
	goto q
D:
	if c == 0 {
		goto e
	}
	goto u
o:
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = c
	if 1 < uint64(c+-1) {
		goto U
	}
	J = float64(0)
	if base.F64_gt(d, J)|base.F64_lt(d, J) == 1 {
		goto E
	}
v:
	k = float64(-1)
	goto s
C:
	if f == 0 {
		goto p
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bA
	am = Fn10003(m, b+112)
	a = m.M
	if am == 0 {
		goto p
	}
	goto o
U:
	if c == 0 {
		goto v
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bC
	an = Fn10003(m, b+96)
	a = m.M
	if an == 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = d
	goto u
T:
	if f == 0 {
		goto f
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bG
	ap = Fn10003(m, b+64)
	a = m.M
	if ap == 0 {
		goto f
	}
	goto e
r:
	bJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bM
	aq = Fn10149(m, b+48, b+32)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	n = base.B2i32(aq == -1)
	goto F
G:
	N = float64(-1)
	goto H
J:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bT
	goto K
}
func Fn9113(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var az, b, H, aA, I, aB, J, e, u, v, aC, K, L, aD, aE, w int32
	var aF, N, O, aG, x, aH, P, Q, aI, y, aJ, R, S, aK, z, aL int32
	var T, U, aM, A, aN, V, W, aO, B, aP, X, Y, aQ, C, aR, Z int32
	var aa int32
	var j, aS, aT, aU, ab, k, ac, aV, aW, n, ad, aX, aY, aZ, o, ae int64
	var a0, a1, a2, p, af, a3, a4, a5, ag, q, a6, a7, a8, ah, r, a9 int64
	var ba, bb, ai, s, bc, bd, be, aj, t, bf, bg, bh int64
	var D, h, ak, al, am, an, E, F, g, ao, bi, ap, aq, ar, as, at float64
	var f, l, c, d, i, au, av, aw, ax, G, ay float64
	_, _, _, _, _, _, _, _ = aD, aE, aG, aI, aK, aM, aO, aQ
	az = m.G0
	b = az - 608
	m.G0 = b
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = j
	aS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aT
	H = b + 592
	D = *(*float64)(unsafe.Add(a, uint32(b+384)))
	h = base.F64_add(base.F64_floor(base.F64_div(D, float64(3.1556952e+10))), float64(1970))
	ak = base.F64_mul(base.F64_add(base.F64_floor(base.F64_div(base.F64_add(h, float64(-1601)), float64(400))), base.F64_sub(base.F64_add(base.F64_mul(base.F64_add(h, float64(-1970)), float64(365)), base.F64_floor(base.F64_mul(base.F64_add(h, float64(-1969)), float64(0.25)))), base.F64_floor(base.F64_div(base.F64_add(h, float64(-1901)), float64(100))))), float64(8.64e+07))
	if base.F64_gt(ak, D) == 0 {
		goto f
	}
	F = base.F64_add(h, float64(-1))
c:
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(H))) = F
	g = *(*float64)(unsafe.Add(a, uint32(b)+592))
	aA = 0
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	aB = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	J = Fn10049(m, aB, 195)
	a = m.M
	e = I + J
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 195
	ao = base.F64_convert_i32_u(J)
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = ao
	if base.F64_lt(g, float64(0)) != 0 {
		goto g
	}
	if base.F64_ge(g, float64(10000)) == 0 {
		goto h
	}
g:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aU
	bi = *(*float64)(unsafe.Add(a, uint32(b)+576))
	u = I + base.I32_trunc_sat_f64_u(bi)
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = g
	if base.F64_gt(g, float64(0)) != 0 {
		goto i
	}
	ap = float64(45)
j:
	aC = base.I32_trunc_sat_f64_s(ap)
	*(*uint8)(unsafe.Add(a, uint32(u+v)+4)) = uint8(aC)
	K = -1
	if K < v {
		goto k
	}
	L = K
l:
	*(*int32)(unsafe.Add(a, uint32(u))) = L + 1
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_abs(g)
	ab = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ab
	k = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = k
	ac = 4618441417868443648
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k
	aV = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ab
	aW = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aW
	aD = Fn9089(m, b+320, b+304, b+288)
	a = m.M
m:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	aF = 45
	*(*uint8)(unsafe.Add(a, uint32(e+w)+4)) = uint8(aF)
	N = -1
	if N < w {
		goto n
	}
	O = N
o:
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	aq = float64(0)
	ar = float64(1)
	as = float64(400)
	if base.F64_eq(base.F64_sub(g, base.F64_mul(base.F64_floor(base.F64_div(g, as)), as)), aq) != 0 {
		f = ar
		goto d
	}
	at = float64(100)
	if base.F64_eq(base.F64_sub(g, base.F64_mul(base.F64_floor(base.F64_div(g, at)), at)), float64(0)) != 0 {
		goto p
	}
	if base.F64_eq(base.F64_add(g, base.F64_mul(base.F64_floor(base.F64_mul(g, float64(0.25))), float64(-4))), float64(0)) != 0 {
		f = ar
		goto d
	}
p:
	f = float64(0)
d:
	l = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = base.F64_sub(base.F64_floor(base.F64_div(l, float64(8.64e+07))), base.F64_add(base.F64_floor(base.F64_div(base.F64_add(g, float64(-1601)), float64(400))), base.F64_sub(base.F64_add(base.F64_mul(base.F64_add(g, float64(-1970)), float64(365)), base.F64_floor(base.F64_mul(base.F64_add(g, float64(-1969)), float64(0.25)))), base.F64_floor(base.F64_div(base.F64_add(g, float64(-1901)), float64(100))))))
	if base.F64_lt(c, float64(31)) != 0 {
		d = aq
		goto a
	}
	if base.F64_lt(c, base.F64_add(f, float64(59))) == 0 {
		goto q
	}
	d = float64(1)
a:
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_add(d, float64(1))
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = o
	ae = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = o
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = o
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a2
	aG = Fn9089(m, b+272, b+256, b+240)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	aH = 45
	*(*uint8)(unsafe.Add(a, uint32(e+x)+4)) = uint8(aH)
	P = -1
	if P < x {
		goto r
	}
	Q = P
s:
	*(*int32)(unsafe.Add(a, uint32(e))) = Q + 1
	if base.F64_ne(d, float64(0)) != 0 {
		goto t
	}
	i = base.F64_add(c, float64(1))
b:
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = i
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = p
	af = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = p
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = p
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a5
	aI = Fn9089(m, b+224, b+208, b+192)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	aJ = 84
	*(*uint8)(unsafe.Add(a, uint32(e+y)+4)) = uint8(aJ)
	R = -1
	if R < y {
		goto u
	}
	S = R
v:
	*(*int32)(unsafe.Add(a, uint32(e))) = S + 1
	au = base.F64_floor(base.F64_div(l, float64(3.6e+06)))
	av = float64(24)
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_sub(au, base.F64_mul(base.F64_floor(base.F64_div(au, av)), av))
	ag = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ag
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ag
	aK = Fn9089(m, b+176, b+160, b+144)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	aL = 58
	*(*uint8)(unsafe.Add(a, uint32(e+z)+4)) = uint8(aL)
	T = -1
	if T < z {
		goto w
	}
	U = T
x:
	*(*int32)(unsafe.Add(a, uint32(e))) = U + 1
	aw = base.F64_floor(base.F64_div(l, float64(60000)))
	ax = float64(60)
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_sub(aw, base.F64_mul(base.F64_floor(base.F64_div(aw, ax)), ax))
	ah = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ah
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ah
	aM = Fn9089(m, b+128, b+112, b+96)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	aN = 58
	*(*uint8)(unsafe.Add(a, uint32(e+A)+4)) = uint8(aN)
	V = -1
	if V < A {
		goto y
	}
	W = V
z:
	*(*int32)(unsafe.Add(a, uint32(e))) = W + 1
	G = base.F64_floor(base.F64_div(l, float64(1000)))
	ay = float64(60)
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_sub(G, base.F64_mul(base.F64_floor(base.F64_div(G, ay)), ay))
	ai = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ai
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	bc = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ai
	aO = Fn9089(m, b+80, b+64, b+48)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	aP = 46
	*(*uint8)(unsafe.Add(a, uint32(e+B)+4)) = uint8(aP)
	X = -1
	if X < B {
		goto A
	}
	Y = X
B:
	*(*int32)(unsafe.Add(a, uint32(e))) = Y + 1
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_sub(l, base.F64_mul(G, float64(1000)))
	aj = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aj
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	bf = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bh
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	aQ = Fn9089(m, b+32, b+16, b)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = ao
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	aR = 90
	*(*uint8)(unsafe.Add(a, uint32(e+C)+4)) = uint8(aR)
	Z = -1
	if Z < C {
		goto C
	}
	aa = Z
D:
	*(*int32)(unsafe.Add(a, uint32(e))) = aa + 1
	m.G0 = b + 608
	return
f:
	al = float64(366)
	am = float64(400)
	if base.F64_eq(base.F64_sub(h, base.F64_mul(base.F64_floor(base.F64_div(h, am)), am)), float64(0)) != 0 {
		E = al
		goto e
	}
	an = float64(100)
	if base.F64_eq(base.F64_sub(h, base.F64_mul(base.F64_floor(base.F64_div(h, an)), an)), float64(0)) != 0 {
		goto E
	}
	if base.F64_eq(base.F64_add(h, base.F64_mul(base.F64_floor(base.F64_mul(h, float64(0.25))), float64(-4))), float64(0)) != 0 {
		E = al
		goto e
	}
E:
	E = float64(365)
e:
	if base.F64_le(base.F64_add(base.F64_mul(E, float64(8.64e+07)), ak), D) == 0 {
		F = h
		goto c
	}
	F = base.F64_add(h, float64(1))
	goto c
h:
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = g
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = n
	ad = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = n
	aX = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = n
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aZ
	aE = Fn9089(m, b+368, b+352, b+336)
	a = m.M
	goto m
i:
	ap = float64(43)
	goto j
k:
	L = v
	goto l
n:
	O = w
	goto o
q:
	if base.F64_lt(c, base.F64_add(f, float64(90))) != 0 {
		d = float64(2)
		goto a
	}
	if base.F64_lt(c, base.F64_add(f, float64(120))) != 0 {
		d = float64(3)
		goto a
	}
	if base.F64_lt(c, base.F64_add(f, float64(151))) != 0 {
		d = float64(4)
		goto a
	}
	if base.F64_lt(c, base.F64_add(f, float64(181))) != 0 {
		d = float64(5)
		goto a
	}
	if base.F64_lt(c, base.F64_add(f, float64(212))) != 0 {
		d = float64(6)
		goto a
	}
	if base.F64_lt(c, base.F64_add(f, float64(243))) != 0 {
		d = float64(7)
		goto a
	}
	if base.F64_lt(c, base.F64_add(f, float64(273))) != 0 {
		d = float64(8)
		goto a
	}
	if base.F64_lt(c, base.F64_add(f, float64(304))) != 0 {
		d = float64(9)
		goto a
	}
	if base.F64_lt(c, base.F64_add(f, float64(334))) != 0 {
		d = float64(10)
		goto a
	}
	d = float64(11)
	goto a
r:
	Q = x
	goto s
t:
	if base.F64_ne(d, float64(1)) == 0 {
		i = base.F64_add(c, float64(-30))
		goto b
	}
	if base.F64_ne(d, float64(2)) == 0 {
		i = base.F64_sub(base.F64_add(c, float64(-58)), f)
		goto b
	}
	if base.F64_ne(d, float64(3)) == 0 {
		i = base.F64_sub(base.F64_add(c, float64(-89)), f)
		goto b
	}
	if base.F64_ne(d, float64(4)) == 0 {
		i = base.F64_sub(base.F64_add(c, float64(-119)), f)
		goto b
	}
	if base.F64_ne(d, float64(5)) == 0 {
		i = base.F64_sub(base.F64_add(c, float64(-150)), f)
		goto b
	}
	if base.F64_ne(d, float64(6)) == 0 {
		i = base.F64_sub(base.F64_add(c, float64(-180)), f)
		goto b
	}
	if base.F64_ne(d, float64(7)) == 0 {
		i = base.F64_sub(base.F64_add(c, float64(-211)), f)
		goto b
	}
	if base.F64_ne(d, float64(8)) == 0 {
		i = base.F64_sub(base.F64_add(c, float64(-242)), f)
		goto b
	}
	if base.F64_ne(d, float64(9)) == 0 {
		i = base.F64_sub(base.F64_add(c, float64(-272)), f)
		goto b
	}
	if base.F64_ne(d, float64(10)) == 0 {
		i = base.F64_sub(base.F64_add(c, float64(-303)), f)
		goto b
	}
	i = base.F64_sub(base.F64_add(c, float64(-333)), f)
	goto b
u:
	S = y
	goto v
w:
	U = z
	goto x
y:
	W = A
	goto z
A:
	Y = B
	goto B
C:
	aa = C
	goto D
}
func Fn9809(m *base.Module, l0 int32) {
	a := m.M
	var aq, b, ar, as, at, au, e, n, av, aw, ax, ay, az, B, f, C int32
	var q, aA, aB, aC, D, aD, aE, aF, aG, aH, E, F, r, aI, aJ, aK int32
	var G, aL, aM, aN, aO, s, aP, H, o, aQ, aR, aS, I, p, J, K int32
	var t, aT, aU, j, L, N, aV, aW, aX, O, P, Q, R, S, aY, T int32
	var U, aZ, a0, a1 int32
	var c, V, a2, a3, W, X, Y, Z, a4, a5, a6, u, a7, a8, a9, ba int64
	var g, bb, v, aa, bc, bd, w, be, bf, bg, bh, bi, bj, bk, bl, bm int64
	var bn, bo, bp, bq, br, bs, bt, ab, bu, bv, ac, x, h, ad, bw, bx int64
	var ae, af, ag, by, bz, bA, bB, ah, ai, bC, aj, bD, bE, bF, bG, bH int64
	var ak, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW int64
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, al int64
	var d, cb, cc, y, cd, ce, am, cf, z, cg, ch, k, ci, cj, i, l float64
	var ck, cl, an, A, ao, cm, cn, ap float64
	_ = av
	aq = m.G0
	b = aq - 2832
	m.G0 = b
	if 33030144 <= uint32(b+768) {
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ar-(b+768)) < 131073 {
		goto h
	}
	Fn8678(m, b+768)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
h:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c
	V = 7
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = V
	a2 = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a2
	a3 = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	Fn9870(m, l0, b+528, b+512, b+496)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	W = 67
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = W
	X = 4697488298086498304
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = X
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Y
	Z = 4697659547022524416
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = Y
	Fn9644(m, b+736, b+480, b+464)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, uint32(b)+744))
	av = base.B2i32(n != 72)
	d = float64(0)
r:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = d
	if n != 72 {
		goto s
	}
	cb = *(*float64)(unsafe.Add(a, uint32(b)+736))
	aw = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(cb))))
	y = base.F64_convert_i32_u(aw)
	u = 1
t:
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = u
	if u != 1 {
		goto u
	}
	if base.F64_lt(d, y) != 0 {
		goto i
	}
v:
	m.G0 = b + 2832
	return
a:
	return
w:
	Fn10017(m, 42, 1103048)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a5
	Fn9872(m, b+2816, b+448)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	cc = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	y = cc
	u = a6
	goto t
i:
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = d
	if n != 72 {
		goto x
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto j
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto j
	}
	f = base.I32_trunc_sat_f64_u(d)
y:
	if 2147483646 < uint32(f) {
		goto k
	}
	if base.F64_ne(d, base.F64_convert_i32_u(f)) != 0 {
		goto k
	}
	cd = *(*float64)(unsafe.Add(a, uint32(b)+736))
	C = base.I32_trunc_sat_f64_u(cd)
	q = e + C
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(aA) <= uint32(f) {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(aB) <= uint32(f) {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(q)+4))
	g = *(*int64)(unsafe.Add(a, uint32(e+aC+f<<3)))
	if g == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(g) {
		goto z
	}
	z = base.F64_reinterpret_i64(g)
	w = 1
l:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = z
d:
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ab
	bu = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bv
	ac = 4697488263726759936
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ab
	Fn9644(m, b+720, b+288, b+272)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+728))
	E = base.I32_wrap_i64(x)
	if E != 72 {
		goto A
	}
	cg = *(*float64)(unsafe.Add(a, uint32(b)+720))
	F = base.I32_trunc_sat_f64_u(cg)
	r = e + F
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	if aI == 0 {
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if aJ == 0 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(r)+4))
	h = *(*int64)(unsafe.Add(a, uint32(e+aK)))
	if h == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(h) {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = h
f:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ai
	bC = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bC
	if base.I32_wrap_i64(ai) != 0 {
		goto C
	}
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(F)
	aj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aj
	bD = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bD
	Fn9424(m, b+2816, b+192, 0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bF
C:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bH
m:
	ak = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+712))
	if aO != 1 {
		goto D
	}
	s = base.I32_wrap_i64(ak)
	if s == 72 {
		goto E
	}
	if s == 81 {
		goto F
	}
	if s != 0 {
		goto G
	}
	Fn10017(m, 42, 1103048)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ba
	ay = Fn10149(m, b+432, b+416)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != -1 {
		goto v
	}
	goto i
x:
	if n&-129 != 67 {
		goto H
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bl
	Fn9060(m, b+2816, b+368, b+352)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bn
	goto d
j:
	if base.F64_gt(d, float64(0)) != 0 {
		goto I
	}
	B = 0
J:
	f = B
	goto y
I:
	B = -1
	goto J
k:
	be = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bh
	Fn9878(m, b+688, b+336, b+320)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto d
b:
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(C)
	aa = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aa
	bc = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bc
	Fn9424(m, b+2816, b+304, f)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	cf = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	z = cf
	w = bd
	goto l
z:
	if g&4398046511104 == 0 {
		goto K
	}
	D = b + 2816
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(D))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	ce = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	am = ce
	v = bb
L:
	if base.I32_wrap_i64(v) != 0 {
		z = am
		w = v
		goto l
	}
	goto b
K:
	am = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	v = int64(uint64(g)>>43) & 255
	goto L
H:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = br
	Fn9878(m, b+2816, b+400, b+384)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bt
	goto d
e:
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = ah
	goto f
A:
	if E&-129 != 67 {
		goto M
	}
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ad
	bw = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bx
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ad
	Fn9060(m, b+704, b+224, b+208)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto m
B:
	if h&4398046511104 != 0 {
		G = b + 2816
		*(*int64)(unsafe.Add(a, uint32(G)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(G))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto f
M:
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = af
	ag = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ag
	by = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ag
	Fn9878(m, b+2816, b+256, b+240)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bB
	goto m
n:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = al
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = ap
	d = base.F64_add(d, float64(1))
	goto r
g:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	cn = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	ap = cn
	al = ca
	goto n
D:
	if ak == 0 {
		goto w
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b9
	Fn9292(m, b+2816, b+176, b+160, b+144)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto g
G:
	bY = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b))) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b3
	Fn9292(m, b+2816, b+32, b+16, b)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto g
c:
	cm = *(*float64)(unsafe.Add(a, uint32(b)+720))
	ap = cm
	al = x
	goto n
F:
	if x != 1 {
		goto N
	}
	ci = *(*float64)(unsafe.Add(a, uint32(b)+720))
	i = ci
O:
	l = *(*float64)(unsafe.Add(a, uint32(b)+704))
	if base.F64_gt(l, float64(-1)) == 0 {
		goto o
	}
	if base.F64_lt(l, float64(4.294967296e+09)) == 0 {
		goto o
	}
	p = base.I32_trunc_sat_f64_u(l)
P:
	if base.F64_ne(l, base.F64_convert_i32_u(p)) != 0 {
		goto c
	}
	ck = *(*float64)(unsafe.Add(a, uint32(l0)))
	J = e + base.I32_trunc_sat_f64_u(ck)
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if K != -1 {
		S = K
		goto Q
	}
	bU = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bV
	t = b + 112
	aT = 0
	aU = m.G0
	j = aU - 16
	m.G0 = j
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	cl = *(*float64)(unsafe.Add(a, uint32(t)))
	N = L + base.I32_trunc_sat_f64_u(cl)
	aV = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(N)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(aV-aW+L)))
	if aX&2147483647 == 2147483646 {
		R = aT
		goto R
	}
	bW = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(j))) = bX
	O = Fn9061(m, j)
	a = m.M
	P = 0
	if P < O {
		goto S
	}
	Q = P
T:
	R = Q
R:
	m.G0 = j + 16
	S = R
Q:
	if uint32(S) <= uint32(p) {
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto U
	}
	U = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
V:
	*(*uint8)(unsafe.Add(a, uint32(e+aY+p)+4)) = uint8(U)
	goto c
E:
	ch = *(*float64)(unsafe.Add(a, uint32(l0)))
	k = *(*float64)(unsafe.Add(a, uint32(b)+704))
	if base.F64_gt(k, float64(-1)) == 0 {
		goto p
	}
	if base.F64_lt(k, float64(4.294967296e+09)) == 0 {
		goto p
	}
	o = base.I32_trunc_sat_f64_u(k)
W:
	if 2147483646 < uint32(o) {
		goto q
	}
	if base.F64_ne(k, base.F64_convert_i32_u(o)) != 0 {
		goto q
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bJ
	Fn10112(m, base.I32_trunc_sat_f64_u(ch), o, b+48)
	a = m.M
	goto c
p:
	if base.F64_gt(k, float64(0)) != 0 {
		goto X
	}
	H = 0
Y:
	o = H
	goto W
X:
	H = -1
	goto Y
q:
	bK = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bP
	Fn9292(m, b+2816, b+96, b+80, b+64)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto g
N:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+728))
	if aR != 1 {
		goto Z
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = bR
aa:
	cj = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	i = cj
	goto O
Z:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bT
	Fn9062(m, b+2816, b+128)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto aa
o:
	if base.F64_gt(l, float64(0)) != 0 {
		goto ab
	}
	I = 0
ac:
	p = I
	goto P
ab:
	I = -1
	goto ac
S:
	Q = O
	goto T
U:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		T = 0
		goto ad
	}
	an = float64(4.294967296e+09)
	A = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), an)), i)
	if base.F64_lt(A, float64(0)) != 0 {
		goto ae
	}
	ao = A
af:
	T = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ao))
ad:
	U = T
	goto V
ae:
	ao = base.F64_add(A, an)
	goto af
}
