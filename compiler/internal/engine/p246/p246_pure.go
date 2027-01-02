package p246

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p245"
	"math"
	"unsafe"
)

func Fn58(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var Q, b, R, S, e, o, i, T, U, V, j, W, q, X, Y, r int32
	var k, Z, aa, s, f, t, ab, ac, ad, u, ae, af, ag, g, l, ah int32
	var d, v, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av int32
	var c, w, aw, ax, ay, az, aA, aB, aC, x, y, z, aD, A, aE, aF int64
	var aG, aH, aI, aJ, aK, B, C, aL, aM, aN, D, aO, aP, aQ, aR, aS int64
	var aT, aU, n, aV, aW, aX, aY, aZ, a0, a1, a2, E, a3, a4, a5, a6 int64
	var F, a7, a8, a9, ba, bb, bc, bd, be, G, H, I, bf, p, J, K int64
	var bg, bh, bi, bj, L, N, bk, bl, bm, bn, bo, bp, bq, br, bs, bt int64
	var bu, bv, bw, bx, by, bz, bA, h, bB, O, P float64
	Q = m.G0
	b = Q - 2800
	m.G0 = b
	if 33030144 <= uint32(b+752) {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(R-(b+752)) < 131073 {
		goto c
	}
	Fn8678(m, b+752)
	a = m.M
	S = m.ExcPending
	if S != 0 {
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
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	o = Fn10114(m, l1, 1)
	a = m.M
	i = e + o
	bu = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = bu
	w = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(w)
	if uint32(base.I32_wrap_i64(w)) < 3 {
		goto h
	}
	Fn10056(m, o)
	a = m.M
h:
	T = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if T != 0 {
		goto i
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ax
	Fn10157(m, b+736, b+440, 368, 5490456)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if ay&4294967167 != 67 {
		goto j
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aA
k:
	x = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = y
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = 4694463369799794688
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = 0
	Fn10143(m, b+576, 3, b+528)
	a = m.M
	bv = *(*float64)(unsafe.Add(a, uint32(b)+576))
	aD = *(*int64)(unsafe.Add(a, uint32(b)+584))
	Fn9120(m, b+704, 2)
	a = m.M
	bw = *(*float64)(unsafe.Add(a, uint32(b)+704))
	j = e + base.I32_trunc_sat_f64_u(bw)
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(aD)
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = bv
	W = 1
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(W)
	q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[6])))
	if q != 0 {
		goto l
	}
	X = Fn10115(m, 723688)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(X)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = A
	aE = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aG
	Fn9394(m, b+576, b+408, 2479056, b+392)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
m:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(l5))) = aI
i:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 37
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(r)
	k = e + r
	aJ = int64(*(*uint8)(unsafe.Add(a, uint32(k)+2000)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aJ
	bx = *(*float64)(unsafe.Add(a, uint32(k)+1992))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bx
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(k)+1616)))
	by = *(*float64)(unsafe.Add(a, uint32(k)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aK
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	aa = Fn10113(m, Z+7187, o)
	a = m.M
	s = 4
	Fn9120(m, b+672, s)
	a = m.M
	bz = *(*float64)(unsafe.Add(a, uint32(b)+672))
	f = e + base.I32_trunc_sat_f64_u(bz)
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 33997763
	B = 4694448182795436032
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = B
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = base.F64_convert_i32_u(aa)
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(s)
	t = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[2])))
	if t != 0 {
		goto n
	}
	ab = Fn10115(m, 723712)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(ab)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = C
	aL = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aN
	Fn9394(m, b+576, b+376, 2479128, b+360)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
o:
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	u = e + ad
	bA = *(*float64)(unsafe.Add(a, uint32(u)+uint32(_consts[3])))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = bA
	D = int64(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[4]))))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = D
	aO = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aO
	Fn10157(m, b+640, b+344, 721384, 5490528)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aU
	Fn9870(m, b+624, b+328, b+312, b+296)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n
	aV = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a0
	Fn9876(m, b+576, b+280, b+264, b+248, b+232)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a2
	E = *(*int64)(unsafe.Add(a, uint32(b)+584))
	h = *(*float64)(unsafe.Add(a, uint32(b)+576))
	g = b + 464
	l = b + 216
	ah = m.G0
	d = ah - 48
	m.G0 = d
	v = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if v == 6 {
		goto p
	}
	if v != 33 {
		goto q
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = a4
	Fn8721(m, d+32, d+16)
	a = m.M
	a5 = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = a6
	Fn8779(m, g, d)
	a = m.M
d:
	m.G0 = d + 48
	F = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if 1 < uint64(F+-1) {
		goto r
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+464))
	P = float64(0)
	if base.F64_gt(O, P)|base.F64_lt(O, P) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
j:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aC
	Fn9072(m, b+576, b+424)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto k
l:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(q)
	goto m
n:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(t)
	goto o
p:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	bB = *(*float64)(unsafe.Add(a, uint32(l)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+base.I32_trunc_sat_f64_u(bB))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[7]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(ak)>>4) & 1)
	goto d
q:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto d
e:
	Fn9120(m, b+608, 4)
	a = m.M
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ba
	Fn10157(m, b+592, b+184, 376, 5490600)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = be
	Fn9306(m, b+576, b+168, b+152)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	G = E + -1
	if 3 < uint64(G) {
		goto b
	}
	switch base.I32_wrap_i64(G) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto s
	}
	H = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(H) {
		goto t
	}
	I = H
u:
	p = I
g:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = p
	J = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = K
	bg = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	Fn9895(m, b+688, b+136, b+120, b+104, 1, b+456)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bj
	Fn10157(m, b+576, b+88, 721928, 5490672)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = L
	Fn10157(m, b+720, b+72, 723760, 5490744)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+728))
	if ar == 0 {
		goto v
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bn
	Fn9166(m, b+576, b+56, 145480, b+40, 5490816, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if at == 0 {
		goto w
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = br
	Fn10004(m, l0, b+24, b+8)
	a = m.M
x:
	m.G0 = b + 2800
	return
r:
	if F == 0 {
		goto f
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a8
	al = Fn10003(m, b+200)
	a = m.M
	if al == 0 {
		goto f
	}
	goto e
b:
	p = E<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto g
s:
	if base.F64_ge(h, float64(0)) == 0 {
		goto y
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto b
	}
y:
	bf = Fn9997(m, h)
	a = m.M
	p = bf
	goto g
t:
	I = 9221120237041090560
	goto u
v:
	Fn10017(m, 42, 96824)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bt
	goto x
}
func Fn108(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var O, b, P, Q, w, d, f, R, g, p, S, x, y, z, T, U int32
	var V, A, W, B, C, q, h, X, Y, Z, aa, e, D, ab, i, r int32
	var j, ac, k, s, ad, E, F, G, ae, af, ag, ah, H, ai, aj, ak int32
	var al, am, an, ao, ap, aq, ar, as, at, au int32
	var c, av, aw, ax, ay, l, I, az, aA, aB, aC, aD, aE, t, aF, aG int64
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, n, o int64
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int64
	var bb, J, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp int64
	var bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF int64
	var K int64
	var bG, bH, bI, bJ, bK, bL, u, v, L, N float64
	O = m.G0
	b = O - 2800
	m.G0 = b
	if 33030144 <= uint32(b+752) {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(P-(b+752)) < 131073 {
		goto d
	}
	Fn8678(m, b+752)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
d:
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
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	w = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	bG = *(*float64)(unsafe.Add(a, uint32(l1)))
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if av == 7 {
		goto l
	}
	f = w
m:
	if f == 0 {
		g = w
		goto n
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(d+f)+6)))
	g = R
n:
	if g == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(d+g<<2&28)+uint32(_consts[8])))
	if int32(uint32(p)>>16) != g {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(d+f)+12))
	x = d + S
	y = p & 65535
	z = y << 3
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aw
	bH = *(*float64)(unsafe.Add(a, uint32(x+z+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bH
o:
	l = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = l
	I = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = l
	if l == 0 {
		goto f
	}
	if l != 7 {
		goto p
	}
	bI = *(*float64)(unsafe.Add(a, uint32(b)+720))
	if base.I32_trunc_sat_f64_u(bI) == 0 {
		goto f
	}
p:
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aA
	Fn10157(m, b+704, b+464, 183536, 6138816)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aC
	Fn10157(m, b+688, b+448, 111736, 6138888)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aE
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if t == 0 {
		goto g
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(l1)))
	A = base.I32_trunc_sat_f64_u(bJ)
	if t != 7 {
		goto q
	}
	if A == 0 {
		goto g
	}
q:
	W = 2
	B = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[10]))))
	q = B * 12
	h = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[11])))
	X = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[12])))
	if uint32(X) <= uint32(h) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[11]))) = h + C
	Y = *(*int32)(unsafe.Add(a, _consts[13]))
	Z = 72
	*(*uint8)(unsafe.Add(a, uint32(Y+int32(uint32(h)>>4)))) = uint8(Z)
	e = h
s:
	D = 0
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	i = ab + e
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = e + 16
	*(*int32)(unsafe.Add(a, uint32(i))) = D
	aF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aG
	r = 0
	Fn10109(m, e, r, b+432)
	a = m.M
	bK = *(*float64)(unsafe.Add(a, uint32(l1)))
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aH == 7 {
		goto t
	}
	j = r
u:
	if j == 0 {
		k = r
		goto v
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(d+j)+6)))
	k = ac
v:
	if k == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(d+k<<2&28)+uint32(_consts[14])))
	if int32(uint32(s)>>16) != k {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d+j)+12))
	E = d + ad
	F = s & 65535
	G = F << 3
	aI = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aI
	bL = *(*float64)(unsafe.Add(a, uint32(E+G+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bL
w:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aO
	Fn10157(m, b+640, b+400, 183536, 6139032)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aQ
	Fn10157(m, b+624, b+384, 111736, 6139104)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aU
	Fn9900(m, b+512, b+368, b+352)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if n == 0 {
		goto x
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if n != 7 {
		o = n
		v = u
		goto i
	}
	if base.I32_trunc_sat_f64_u(u) != 0 {
		o = n
		v = u
		goto i
	}
x:
	o = 195
	v = float64(589576)
i:
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = o
	aV = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aV
	Fn10112(m, e, 1, b+336)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(e)
	H = base.I32_wrap_i64(t)
	if H == 81 {
		goto y
	}
	if H != 72 {
		goto z
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d+A)+12))
	if ai == 0 {
		goto A
	}
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aX
	Fn10157(m, b+544, b+192, 97264, 6139176)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a0
	Fn9870(m, b+560, b+176, b+160, b+144)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
B:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a9
j:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b))) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bF
	Fn9901(m, b+512, b+32, b+16, b)
	a = m.M
	au = m.ExcPending
	if au == 0 {
		K = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
		*(*int64)(unsafe.Add(a, uint32(l0))) = K
		m.G0 = b + 2800
		return
	}
a:
	return
l:
	f = base.I32_trunc_sat_f64_u(bG)
	goto m
e:
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ay
	Fn9162(m, b+512, b+480, 97256, 6138744)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto o
k:
	by = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bz
	goto j
b:
	bu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bx
	Fn9179(m, b+560, b+224, b+208)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto k
g:
	Fn10017(m, 42, 97192)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 97192)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aa = Fn10019(m, C, 72)
	a = m.M
	e = aa
	goto s
t:
	j = base.I32_trunc_sat_f64_u(bK)
	goto u
h:
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aK
	Fn9162(m, b+512, b+416, 97256, 6138960)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto w
z:
	bm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bn
	Fn10157(m, b+528, b+96, 97264, 6325944)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	br = *(*int64)(unsafe.Add(a, uint32(l1)))
	bs = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bq
	Fn9870(m, b+576, b+80, b+64, b+48)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto j
y:
	ba = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bb
	Fn8778(m, b+496, b+320)
	a = m.M
	J = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if 1 < uint64(J+-1) {
		goto C
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+496))
	N = float64(0)
	if base.F64_gt(L, N)|base.F64_lt(L, N) == 1 {
		goto c
	}
	goto b
A:
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a7
	Fn9192(m, b+560, b+128, b+112)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto B
c:
	be = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bf
	Fn10157(m, b+544, b+288, 97264, 6139248)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bj = *(*int64)(unsafe.Add(a, uint32(l1)))
	bk = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bi
	Fn9870(m, b+560, b+272, b+256, b+240)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto k
C:
	if J == 0 {
		goto b
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bd
	am = Fn10003(m, b+304)
	a = m.M
	if am == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn148(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, c, k, l int32
	var n, o float64
	var d, e, f, p, q, r, s, t, u, v, w, x, y int64
	g = m.G0
	b = g - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(h-(b+160)) < 131073 {
		goto a
	}
	Fn8678(m, b+160)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = j + l1
	n = *(*float64)(unsafe.Add(a, uint32(c)+2696))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = n
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[15])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = o
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[16]))))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2704)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	p = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	Fn9876(m, b+112, b+80, b+64, b+48, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn10004(m, l0, b+16, b)
	a = m.M
d:
	m.G0 = b + 2208
	return
b:
	return
c:
	x = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto d
}
func Fn226(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var Y, b, Z, aa, ab, r, ac, ad, s, ae, d, t, f, af, g, l int32
	var ag, u, v, w, ah, ai, x, h, aj, i, n, ak, y, z, A, al int32
	var am, e, B, an, ao, ap, aq, ar, as, at, C, j, au, k, o, av int32
	var D, E, F, aw, ax, ay, az, aA int32
	var c, G, aB, aC, H, aD, aE, aF, aG, aH, aI, aJ, aK, p, q, I int64
	var J, aL, aM, aN, aO, aP, aQ, K, L, aR, aS, N, aT, aU, O, aV int64
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb int64
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br int64
	var bs, bt, bu, P, Q, bv, bw, R, S, bx, by, bz, bA, bB, bC, bD int64
	var bE, bF, bG, T int64
	var bH, U, V, bI, bJ, bK, bL, bM, W, X, bN, bO float64
	Y = m.G0
	b = Y - 2688
	m.G0 = b
	if 33030144 <= uint32(b+640) {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(Z-(b+640)) < 131073 {
		goto c
	}
	Fn8678(m, b+640)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	G = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if G == c {
		goto d
	}
	if G != 7 {
		goto k
	}
	bH = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(bH) == 0 {
		goto d
	}
k:
	aB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aC
	Fn10157(m, b+624, b+480, 153848, 3872112)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if 1 < uint64(H+-1) {
		goto l
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	U = *(*float64)(unsafe.Add(a, uint32(b)+624))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) == 1 {
		d = r
		goto e
	}
	e = r
b:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(l1)
	B = e + l1
	N = int64(*(*uint8)(unsafe.Add(a, uint32(B)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = N
	bM = *(*float64)(unsafe.Add(a, uint32(B)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bM
	if N != 6 {
		goto m
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aU
	Fn8778(m, b+496, b+256)
	a = m.M
	O = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if 1 < uint64(O+-1) {
		goto n
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+496))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) == 1 {
		goto f
	}
g:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bm
	Fn9870(m, b+576, b+144, b+128, b+112)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
o:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bo
p:
	bp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bq
	C = 0
	bN = *(*float64)(unsafe.Add(a, uint32(l3)))
	br = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if br == 7 {
		goto q
	}
	j = C
r:
	if j == 0 {
		k = C
		goto s
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(e+j)+6)))
	k = au
s:
	if k == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(e+k<<2&28)+uint32(_consts[17])))
	if int32(uint32(o)>>16) != k {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(e+j)+12))
	D = e + av
	E = o & 65535
	F = E << 3
	bs = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bs
	bO = *(*float64)(unsafe.Add(a, uint32(D+F+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = bO
t:
	P = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = P
	bv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bw
	Fn10157(m, b+528, b+80, 127912, 3872472)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = S
	bx = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bz
	Fn9870(m, b+528, b+64, b+48, b+32)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bE
	Fn224(m, b+528, b+16, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aA == 0 {
		goto u
	}
	bF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bG
v:
	m.G0 = b + 2688
	return
a:
	return
d:
	Fn10017(m, 42, 96968)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aG
	t = 0
	bI = *(*float64)(unsafe.Add(a, uint32(l3)))
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aH == 7 {
		goto w
	}
	f = t
x:
	if f == 0 {
		g = t
		goto y
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(d+f)+6)))
	g = af
y:
	if g == 0 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(d+g<<2&28)+uint32(_consts[18])))
	if int32(uint32(l)>>16) != g {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d+f)+12))
	u = d + ag
	v = l & 65535
	w = v << 3
	aI = int64(*(*uint8)(unsafe.Add(a, uint32(u+v+w&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aI
	bJ = *(*float64)(unsafe.Add(a, uint32(u+w+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = bJ
z:
	p = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = p
	I = 4684526189866385408
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = I
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = q
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = I
	Fn9870(m, b+528, b+432, b+416, b+400)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	x = 0
	bK = *(*float64)(unsafe.Add(a, uint32(l3)))
	aN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aN == 7 {
		goto A
	}
	h = x
B:
	if h == 0 {
		i = x
		goto C
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(d+h)+6)))
	i = aj
C:
	if i == 0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(d+i<<2&28)+uint32(_consts[19])))
	if int32(uint32(n)>>16) != i {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d+h)+12))
	y = d + ak
	z = n & 65535
	A = z << 3
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aO
	bL = *(*float64)(unsafe.Add(a, uint32(y+A+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = bL
D:
	K = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = K
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aS
	Fn9881(m, b+528, b+368, b+352)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	e = d
	goto b
l:
	if H == 0 {
		ac = *(*int32)(unsafe.Add(a, _consts[0]))
		e = ac
		goto b
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aE
	ad = 0
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = Fn10003(m, b+464)
	a = m.M
	if ae == ad {
		e = s
		goto b
	}
	d = s
	goto e
w:
	f = base.I32_trunc_sat_f64_u(bI)
	goto x
i:
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aK
	Fn9162(m, b+528, b+448, 444072, 3872184)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto z
A:
	h = base.I32_trunc_sat_f64_u(bK)
	goto B
j:
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aQ
	Fn9162(m, b+528, b+384, 444040, 3872256)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto D
m:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a8
	Fn10157(m, b+544, b+336, 96720, 6221472)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bg
	Fn9876(m, b+592, b+320, b+304, b+288, b+272)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto p
f:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aY
	Fn10157(m, b+560, b+224, 96720, 3872328)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a6
	Fn9876(m, b+576, b+208, b+192, b+176, b+160)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto o
n:
	if O == 0 {
		goto g
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aW
	an = Fn10003(m, b+240)
	a = m.M
	if an == 0 {
		goto g
	}
	goto f
q:
	j = base.I32_trunc_sat_f64_u(bN)
	goto r
h:
	bt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bu
	Fn9162(m, b+528, b+96, 443768, 3872400)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto t
u:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	goto v
}
func Fn338(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Q, b, R, S, e, d, c, T, l, U, V, W, n, X, f, Y int32
	var Z, aa, o, ab, ac, ad, ae, p, af, ag, ah, ai, q, aj, ak, al int32
	var am, r, an, ao, ap, aq, ar, as, at int32
	var s, t, u, v, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int64
	var aG, aH, w, g, x, y, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int64
	var z, h, A, B, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, C, i int64
	var D, E, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, F, j, G, H int64
	var bc, bd, be, bf, bg, bh, bi, bj, I, J, K, k, L, N, bk, bl int64
	var bm, bn, bo, bp, bq, O, br, bs, bt, bu, P int64
	var bv, bw, bx, by, bz, bA, bB, bC, bD float64
	Q = m.G0
	b = Q - 2896
	m.G0 = b
	if 33030144 <= uint32(b+848) {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(R-(b+848)) < 131073 {
		goto b
	}
	Fn8678(m, b+848)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = s
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	d = Fn10114(m, l1, 2)
	a = m.M
	c = e + d
	bv = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = bv
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(t)
	if uint32(base.I32_wrap_i64(t)) < 3 {
		goto c
	}
	Fn10056(m, d)
	a = m.M
c:
	bw = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = bw
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(u)
	if uint32(base.I32_wrap_i64(u)) < 3 {
		goto d
	}
	Fn10056(m, d)
	a = m.M
d:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	l = e + T
	bx = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[20])))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = bx
	v = int64(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[21]))))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = v
	au = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = au
	Fn10157(m, b+816, b+592, 127168, 5648712)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aC
	Fn9876(m, b+800, b+576, b+560, b+544, b+528)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	n = e + W
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[22]))))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aD
	by = *(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[23])))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = by
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aF
	Fn10157(m, b+800, b+512, 721928, 5648784)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aH
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	Y = Fn10113(m, f+6413, d)
	a = m.M
	w = 6
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = w
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = g
	x = 4694442685237297152
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = x
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(Y)
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = y
	aI = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = w
	aM = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aM
	Fn9933(m, b+800, b+496, b+480, b+464, b+448, b+432)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	o = e + aa
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[22]))))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aN
	bz = *(*float64)(unsafe.Add(a, uint32(o)+uint32(_consts[23])))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = bz
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aP
	Fn10157(m, b+800, b+416, 721928, 5648928)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aR
	ac = Fn10113(m, f+6414, d)
	a = m.M
	z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = z
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = h
	A = 4683978083319939072
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = A
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(ac)
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = B
	aS = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = z
	aW = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aW
	Fn9933(m, b+800, b+400, b+384, b+368, b+352, b+336)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	p = e + ae
	aX = int64(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[22]))))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aX
	bA = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[23])))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = bA
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aZ
	Fn10157(m, b+800, b+320, 721928, 5649288)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = a1
	ag = Fn10113(m, f+6415, d)
	a = m.M
	C = 6
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = C
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = i
	D = 4694723747897147392
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = D
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(ag)
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = E
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = C
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a6
	Fn9933(m, b+800, b+304, b+288, b+272, b+256, b+240)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	q = e + ai
	a7 = int64(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[22]))))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = a7
	bB = *(*float64)(unsafe.Add(a, uint32(q)+uint32(_consts[23])))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = bB
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a9
	Fn10157(m, b+800, b+224, 721928, 5649648)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bb
	ak = Fn10113(m, f+6416, d)
	a = m.M
	F = 6
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = F
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = j
	G = 4694607543261986816
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = G
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(ak)
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = H
	bc = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = F
	bg = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bg
	Fn9933(m, b+800, b+208, b+192, b+176, b+160, b+144)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	r = e + am
	bh = int64(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[22]))))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bh
	bC = *(*float64)(unsafe.Add(a, uint32(r)+uint32(_consts[23])))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = bC
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bj
	Fn10157(m, b+640, b+128, 721928, 5650008)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = I
	ao = Fn10113(m, f+6417, d)
	a = m.M
	K = 6
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = K
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = k
	L = 4694607680700940288
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = L
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(ao)
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = N
	bk = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	bo = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bo
	Fn9933(m, b+640, b+112, b+96, b+80, b+64, b+48)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bq
	Fn10157(m, b+640, b+32, 721928, 5650368)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = O
	bD = *(*float64)(unsafe.Add(a, uint32(b)+640))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = bD
	ar = Fn10113(m, f+6418, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(ar)
	if base.I32_wrap_i64(O) != 0 {
		goto e
	}
	Fn10017(m, 42, 96824)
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
e:
	br = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b))) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bu
	Fn9166(m, b+800, b+16, 244040, b, 5650728, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	P = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	m.G0 = b + 2896
	return
}
func Fn465(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var S, b, T, U, e, n, g, s, o, t, V, W, u, X, Y, Z int32
	var aa, ab, p, ac, ad, ae, af, ag, ah, ai, aj, ak, al, v, h, am int32
	var w, an, ao, ap, aq, ar, as, f, at, au, av, aw, ax int32
	var c, x, q, i, ay, az, aA, j, aB, aC, aD, aE, aF, y, aG, z int64
	var aH, A, B, aI, aJ, C, aK, aL, D, E, aM, aN, F, k, aO, aP int64
	var aQ, aR, aS, G, H, aT, I, aU, aV, aW, l, aX, aY, aZ, a0, a1 int64
	var a2, r, a3, a4, a5, J, K, a6, a7, a8, a9, ba, bb, bc, bd, be int64
	var bf, bg, bh, L int64
	var bi, bj, N, d, O, P, bk, bl, Q, R float64
	S = m.G0
	b = S - 2688
	m.G0 = b
	if 33030144 <= uint32(b+640) {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(T-(b+640)) < 131073 {
		goto f
	}
	Fn8678(m, b+640)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
f:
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
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	n = Fn10114(m, l1, 1)
	a = m.M
	g = e + n
	bi = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = bi
	x = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(x)
	if uint32(base.I32_wrap_i64(x)) < 3 {
		goto k
	}
	Fn10056(m, n)
	a = m.M
k:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	o = e + s
	t = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if uint32(t&251) < 3 {
		goto c
	}
	if t&127 == 67 {
		goto c
	}
	q = int64(*(*uint8)(unsafe.Add(a, uint32(o)+32)))
	if q == 0 {
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(s)
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = q
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = i
	bj = *(*float64)(unsafe.Add(a, uint32(o)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = bj
	ay = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = i
	aA = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = q
	Fn9870(m, b+512, b+400, b+384, b+368)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	u = e + W
	j = int64(*(*uint8)(unsafe.Add(a, uint32(u)+32)))
	N = *(*float64)(unsafe.Add(a, uint32(u)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	aB = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aB
	Fn466(m, b+560, b+352)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if j == 0 {
		goto l
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aF
	Fn9166(m, b+544, b+336, 96504, b+320, 3744456, 1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
g:
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aw == 0 {
		goto m
	}
	bg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bh
n:
	m.G0 = b + 2688
	return
a:
	return
o:
	Fn10017(m, 42, 96824)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = d
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = z
	aH = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aH
	ad = Fn10129(m, b+288, 96600, 8)
	a = m.M
	if ad == 0 {
		goto d
	}
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = A
	B = 4691230187138842624
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = A
	Fn9239(m, b+576, b+272, 1230987464)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aJ
	Fn10157(m, b+560, b+256, 435792, 3744528)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if 1 < uint64(C+-1) {
		goto p
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+560))
	P = float64(0)
	if base.F64_gt(O, P)|base.F64_lt(O, P) == 1 {
		goto h
	}
d:
	v = 2
	Fn9120(m, b+512, v)
	a = m.M
	G = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = G
	Fn9120(m, b+544, v)
	a = m.M
	bk = *(*float64)(unsafe.Add(a, uint32(b)+544))
	h = e + base.I32_trunc_sat_f64_u(bk)
	bl = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = bl
	aT = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(aT)
	am = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(am)
	w = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[24])))
	if w != 0 {
		goto q
	}
	an = Fn10115(m, 435824)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(an)
	I = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = I
	aU = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aW
	Fn9394(m, b+512, b+144, 2256504, b+128)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
r:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = l
	aX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a2
	Fn9870(m, b+512, b+112, b+96, b+80)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, _consts[25]))
	if aq == 0 {
		goto s
	}
	f = 35130656
e:
	a8 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bb
	Fn466(m, b+560, b+32)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+584))
	if au == 0 {
		goto o
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b))) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bf
	Fn9166(m, b+512, b+16, 435856, b, 3744672, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto g
t:
	d = float64(96584)
	goto b
l:
	Fn10017(m, 42, 96824)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Z = Fn9404(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(Z)
	y = 7
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = y
	aG = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aG
	Fn10157(m, b+608, b+304, 435776, 2256432)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+616))
	switch p {
	case 0:
		goto u
	case 1:
		d = float64(216)
		goto b
	case 2:
		goto t
	case 3:
		goto i
	case 4:
		goto v
	case 5:
		goto w
	case 6:
		goto x
	default:
	}
	if p == 67 {
		goto y
	}
	if p != 195 {
		goto i
	}
y:
	d = float64(2856)
	goto b
i:
	d = float64(111656)
	goto b
v:
	d = float64(96632)
	goto b
w:
	d = float64(96616)
	goto b
x:
	d = float64(96600)
	goto b
u:
	d = float64(536)
	goto b
h:
	D = 4691230187138842624
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = D
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	Fn9239(m, b+512, b+224, 1230987464)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aN
	ai = Fn10115(m, 435800)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(ai)
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	ak = Fn10113(m, aj+2732, n)
	a = m.M
	F = 6
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(ak)
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	aO = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = F
	aS = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aS
	Fn9876(m, b+512, b+208, b+192, b+176, b+160)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto g
p:
	if C == 0 {
		goto d
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aL
	ag = Fn10003(m, b+240)
	a = m.M
	if ag == 0 {
		goto d
	}
	goto h
q:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(w)
	goto r
s:
	r = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = r
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a3
	if 1 < uint64(r+-1) {
		goto z
	}
	Q = *(*float64)(unsafe.Add(a, uint32(l4)))
	R = float64(0)
	if base.F64_gt(Q, R)|base.F64_lt(Q, R) == 1 {
		f = b + 560
		goto e
	}
j:
	J = 4691231424089423872
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = J
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	Fn9239(m, b+512, b+48, -1368812677)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a7
	f = b + 560
	goto e
z:
	if r == 0 {
		goto j
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a5
	ar = Fn10003(m, b+64)
	a = m.M
	if ar == 0 {
		goto j
	}
	f = b + 560
	goto e
m:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
	goto n
}
func Fn653(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var U, b, V, W, u, d, e, X, f, n, Y, v, w, x, Z, aa int32
	var ab, ac, ad, ae, af, ag, g, h, y, ah, ai, aj, z, i, ak, j int32
	var o, al, A, B, C, am, an, D, k, ao, l, p, ap, E, F, G int32
	var aq, ar, as, at, au, av, aw int32
	var c, ax, ay, az, aA, aB, aC, q, r, aD, aE, aF, aG, aH, aI, aJ int64
	var aK, H, I, aL, aM, aN, aO, aP, aQ, J, aR, aS, aT, aU, aV, K int64
	var L, N, O, aW, aX, aY, aZ, a0, a1, a2, a3, s, t, a4, a5, a6 int64
	var a7, a8, a9, ba, bb, P, Q, bc, bd, be, bf, bg, bh, bi, bj, bk int64
	var bl, bm, bn, bo, bp, R, S, bq, br, bs, bt, bu, bv, bw, bx, T int64
	var by, bz, bA, bB, bC, bD, bE float64
	U = m.G0
	b = U - 2784
	m.G0 = b
	if 33030144 <= uint32(b+736) {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(V-(b+736)) < 131073 {
		goto b
	}
	Fn8678(m, b+736)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c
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
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ay
	u = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	by = *(*float64)(unsafe.Add(a, uint32(l1)))
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if az == 7 {
		goto g
	}
	e = u
h:
	if e == 0 {
		f = u
		goto i
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = X
i:
	if f == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[26])))
	if int32(uint32(n)>>16) != f {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	v = d + Y
	w = n & 65535
	x = w << 3
	aA = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aA
	bz = *(*float64)(unsafe.Add(a, uint32(v+x+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = bz
j:
	q = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = r
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aG
	Fn9870(m, b+720, b+464, b+448, b+432)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aI
	Fn10157(m, b+704, b+416, 127048, 3441696)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+712))
	if ac != 72 {
		goto k
	}
	bA = *(*float64)(unsafe.Add(a, uint32(b)+704))
	ad = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(bA))+12))
	if ad == 0 {
		goto l
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aK
	Fn10157(m, b+656, b+336, 111680, 3441768)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = H
	aL = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aO
	Fn9870(m, b+672, b+320, b+304, b+288)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
m:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aV
n:
	z = 0
	bB = *(*float64)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a0 == 7 {
		goto o
	}
	i = z
p:
	if i == 0 {
		j = z
		goto q
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(d+i)+6)))
	j = ak
q:
	if j == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(d+j<<2&28)+uint32(_consts[27])))
	if int32(uint32(o)>>16) != j {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(d+i)+12))
	A = d + al
	B = o & 65535
	C = B << 3
	a1 = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a1
	bC = *(*float64)(unsafe.Add(a, uint32(A+C+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = bC
r:
	s = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = s
	Fn10157(m, b+528, b+208, 266896, 3441912)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a7
	D = 0
	bD = *(*float64)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a8 == 7 {
		goto s
	}
	k = D
t:
	if k == 0 {
		l = D
		goto u
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(d+k)+6)))
	l = ao
u:
	if l == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(d+l<<2&28)+uint32(_consts[28])))
	if int32(uint32(p)>>16) != l {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d+k)+12))
	E = d + ap
	F = p & 65535
	G = F << 3
	a9 = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a9
	bE = *(*float64)(unsafe.Add(a, uint32(E+G+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = bE
f:
	P = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = P
	bc = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bd
	Fn10157(m, b+608, b+176, 130592, 3442056)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bh = *(*int64)(unsafe.Add(a, uint32(l1)))
	bi = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bg
	Fn9870(m, b+592, b+160, b+144, b+128)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bl
	Fn10157(m, b+576, b+112, 130592, 3442128)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bn
	Fn10157(m, b+560, b+96, 128032, 3442200)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bp
	Fn10157(m, b+544, b+80, 128016, 3442272)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	R = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = R
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	bq = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b))) = bx
	Fn9933(m, b+528, b+64, b+48, b+32, b+16, b)
	a = m.M
	aw = m.ExcPending
	if aw == 0 {
		T = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
		*(*int64)(unsafe.Add(a, uint32(l0))) = T
		m.G0 = b + 2784
		return
	}
a:
	return
g:
	e = base.I32_trunc_sat_f64_u(by)
	goto h
c:
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aC
	Fn9162(m, b+528, b+480, 245120, 3441624)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto j
k:
	K = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = K
	Fn10157(m, b+624, b+400, 111680, 6205920)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = N
	aW = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aZ
	Fn9870(m, b+688, b+384, b+368, b+352)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto n
l:
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	g = Fn10049(m, ag, 72)
	a = m.M
	h = d + g
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g + 16
	y = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	aP = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aQ
	Fn10109(m, g, y, b+272)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(g)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = J
	aR = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aT
	Fn9301(m, b+672, b+256, b+240)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto m
o:
	i = base.I32_trunc_sat_f64_u(bB)
	goto p
d:
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a3
	Fn9162(m, b+528, b+224, 245368, 3441840)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto r
s:
	k = base.I32_trunc_sat_f64_u(bD)
	goto t
e:
	ba = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bb
	Fn9162(m, b+528, b+192, 244872, 3441984)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn1093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var G, b, H, I, l, J, K, n, L, N, O, P, Q, R, S, T int32
	var U, V, W, X, Y, o, d, Z, aa, ab, ac, ad, ae, af, ag, ah int32
	var ai int32
	var c, e, aj, ak, al, p, q, am, an, ao, ap, f, aq, ar, as, at int64
	var au, av, aw, ax, r, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int64
	var aJ, aK, aL, aM, aN, s, t, aO, aP, aQ, aR, g, aS, aT, aU, aV int64
	var aW, aX, u, aY, aZ, a0, j, k, h, a1, a2, a3, a4, v, w, a5 int64
	var a6, x, a7, a8, a9, ba, bb, bc, y, bd, z, A, i, be, bf, bg int64
	var bh, bi, bj, bk, bl, bm, bn int64
	var bo, B, C, bp, bq, D, E, F, br float64
	G = m.G0
	b = G - 2880
	m.G0 = b
	if 33030144 <= uint32(b+832) {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(H-(b+832)) < 131073 {
		goto d
	}
	Fn8678(m, b+832)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c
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
	e = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = e
	aj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aj
	if e == c {
		goto e
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+800))
	l = base.I32_trunc_sat_f64_u(bo)
	if e != 7 {
		goto k
	}
	if l == 0 {
		goto e
	}
k:
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	K = Fn10113(m, J+1086, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(K)
	n = base.I32_wrap_i64(e)
	if n == 81 {
		goto l
	}
	if n != 72 {
		goto m
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	O = *(*int32)(unsafe.Add(a, uint32(N+l)+12))
	if O == L {
		goto n
	}
	ak = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = al
	Fn10157(m, b+736, b+400, 97256, 2901624)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	am = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	an = *(*int64)(unsafe.Add(a, uint32(l4)))
	ao = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = am
	Fn9870(m, b+752, b+384, b+368, b+352)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
o:
	au = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = av
f:
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(l1)
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	d = o + l1
	u = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	bp = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = bp
	aY = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = u
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a0
	Fn10157(m, b+608, b+224, 6328, 2901696)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = k
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a2
	Fn9870(m, b+704, b+208, b+192, b+176)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+712))
	if ab != 72 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 1
	bq = *(*float64)(unsafe.Add(a, uint32(b)+704))
	ac = *(*int32)(unsafe.Add(a, uint32(o+base.I32_trunc_sat_f64_u(bq))))
	D = base.F64_convert_i32_u(ac)
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = D
	F = D
q:
	if base.F64_eq(F, float64(1)) != 0 {
		goto g
	}
h:
	y = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	br = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	bd = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bd
	Fn10157(m, b+608, b+144, 195008, 2901768)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = A
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	be = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bf
	Fn9870(m, b+608, b+128, b+112, b+96)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bh
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ai == 0 {
		goto r
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bl
	Fn10004(m, l0, b+80, b+64)
	a = m.M
b:
	m.G0 = b + 2880
	return
a:
	return
i:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aX
	goto f
c:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = g
	aS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = g
	Fn9106(m, b+720, b+448, b+432, b+416)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto i
e:
	Fn10017(m, 42, 97192)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aN
	Fn10157(m, b+688, b+288, 97256, 6192384)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	aO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aP = *(*int64)(unsafe.Add(a, uint32(l4)))
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aO
	Fn9870(m, b+768, b+272, b+256, b+240)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto f
l:
	aw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ax
	Fn8778(m, b+640, b+544)
	a = m.M
	r = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if 1 < uint64(r+-1) {
		goto s
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+640))
	C = float64(0)
	if base.F64_gt(B, C)|base.F64_lt(B, C) == 1 {
		goto j
	}
	goto c
n:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = f
	aq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	Fn8733(m, b+752, b+336, b+320, b+304)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto o
j:
	aA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aD
	Fn10157(m, b+672, b+512, 97256, 6192312)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aH = *(*int64)(unsafe.Add(a, uint32(l4)))
	aI = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aG
	Fn9870(m, b+720, b+496, b+480, b+464)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto i
s:
	if r == 0 {
		goto c
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = az
	S = Fn10003(m, b+528)
	a = m.M
	if S == 0 {
		goto c
	}
	goto j
g:
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = w
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a6
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	Fn9878(m, b+784, b+48, b+32)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if af == 0 {
		goto t
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ba
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto b
u:
	if base.I32_wrap_i64(v) != 1 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(E) != 1 {
		goto h
	}
	goto g
p:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a4
	Fn9872(m, b+800, b+160)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+800))
	v = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if v != 1 {
		goto u
	}
	F = E
	goto q
t:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bc
	goto b
r:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bn
	goto b
}
func Fn1562(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var as, b, at, au, C, c, e, av, f, r, aw, D, E, F, ax, ay int32
	var G, g, az, h, s, aA, H, I, J, aB, aC, aD, K, i, aE, j int32
	var t, aF, L, N, O, aG, P, k, aH, l, u, aI, Q, R, S, aJ int32
	var aK, T, n, aL, o, v, aM, U, V, W, aN, X, w, aO, aP, aQ int32
	var aR, Y, d, aS, p, x, aT, Z, aa, ab, ac, aU, aV, aW, aX int32
	var q, aY, aZ, a0, a1, y, a2, a3, a4, a5, a6, a7, a8, z, a9, ba int64
	var bb, bc, bd, ad, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, ae, af int64
	var bo, bp, bq, br, bs, bt, A, bu, ag, bv, bw, bx, by, bz, bA, bB int64
	var bC, bD, B, bE, bF, bG, bH, bI, ah, bJ, bK, bL, bM, bN, bO, ai int64
	var bP, bQ, aj int64
	var bR, bS, ak, al, bT, bU, am, an, bV, bW, bX, bY, bZ, b0, ao, ap float64
	var aq, ar, b1, b2 float64
	as = m.G0
	b = as - 2368
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(at-(b+304)) < 131073 {
		goto g
	}
	Fn8678(m, b+304)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
g:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = q
	C = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bR = *(*float64)(unsafe.Add(a, uint32(l2)))
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aY == 7 {
		goto r
	}
	e = C
s:
	if e == 0 {
		f = C
		goto t
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = av
t:
	if f == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[29])))
	if int32(uint32(r)>>16) != f {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	D = c + aw
	E = r & 65535
	F = E << 3
	aZ = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = aZ
	bS = *(*float64)(unsafe.Add(a, uint32(D+F+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = bS
u:
	y = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = y
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a2
	if 1 < uint64(y+-1) {
		goto v
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+288))
	al = float64(0)
	if base.F64_gt(ak, al)|base.F64_lt(ak, al) == 1 {
		goto i
	}
b:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aD == 0 {
		goto w
	}
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bd
c:
	m.G0 = b + 2368
	return
a:
	return
r:
	e = base.I32_trunc_sat_f64_u(bR)
	goto s
h:
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a1
	Fn9162(m, b+2352, b+240, 317016, 4190064)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto u
j:
	K = 0
	bV = *(*float64)(unsafe.Add(a, uint32(l2)))
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if be == 7 {
		goto x
	}
	i = K
y:
	if i == 0 {
		j = K
		goto z
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aE
z:
	if j == 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[30])))
	if int32(uint32(t)>>16) != j {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	L = c + aF
	N = t & 65535
	O = N << 3
	bf = int64(*(*uint8)(unsafe.Add(a, uint32(L+N+O&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = bf
	bW = *(*float64)(unsafe.Add(a, uint32(L+O+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = bW
A:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bj
	P = 0
	bX = *(*float64)(unsafe.Add(a, uint32(l2)))
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bk == 7 {
		goto B
	}
	k = P
C:
	if k == 0 {
		l = P
		goto D
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aH
D:
	if l == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[31])))
	if int32(uint32(u)>>16) != l {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	Q = c + aI
	R = u & 65535
	S = R << 3
	bl = int64(*(*uint8)(unsafe.Add(a, uint32(Q+R+S&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = bl
	bY = *(*float64)(unsafe.Add(a, uint32(Q+S+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = bY
E:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = af
	bo = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ae
	Fn9878(m, b+256, b+144, b+128)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	T = 0
	bZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	bq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bq == 7 {
		goto F
	}
	n = T
G:
	if n == 0 {
		o = T
		goto H
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = aL
H:
	if o == 0 {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[32])))
	if int32(uint32(v)>>16) != o {
		goto m
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	U = c + aM
	V = v & 65535
	W = V << 3
	br = int64(*(*uint8)(unsafe.Add(a, uint32(U+V+W&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = br
	b0 = *(*float64)(unsafe.Add(a, uint32(U+W+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = b0
I:
	A = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = A
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bu
	ag = *(*int64)(unsafe.Add(a, uint32(b)+264))
	ao = *(*float64)(unsafe.Add(a, uint32(b)+256))
	ap = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if A != 1 {
		goto J
	}
	if ag != 1 {
		goto d
	}
	if base.F64_eq(ap, ao) != 0 {
		goto e
	}
d:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bD
	B = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = B
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bF
	if 1 < uint64(B+-1) {
		goto K
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+256))
	ar = float64(0)
	if base.F64_gt(aq, ar)|base.F64_lt(aq, ar) != 1 {
		goto f
	}
n:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if aR == 0 {
		goto L
	}
	Y = 0
	b1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bI == 7 {
		goto M
	}
	d = Y
N:
	if d == 0 {
		p = Y
		goto O
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	p = aS
O:
	if p == 0 {
		goto o
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[33])))
	if int32(uint32(x)>>16) != p {
		goto o
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+280))
	aT = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	Z = c + aT
	aa = x & 65535
	ab = 3
	ac = aa << (uint(ab) % 32)
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+272))
	*(*float64)(unsafe.Add(a, uint32(Z+ac+x&65528)+8)) = b2
	*(*uint8)(unsafe.Add(a, uint32(Z+aa+ac&524224))) = uint8(ah)
	if uint32(base.I32_wrap_i64(ah)) < uint32(ab) {
		goto p
	}
	Fn10056(m, d)
	a = m.M
p:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aV == 0 {
		goto P
	}
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bO
	goto c
i:
	G = 0
	bT = *(*float64)(unsafe.Add(a, uint32(l2)))
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a5 == 7 {
		goto Q
	}
	g = G
R:
	if g == 0 {
		h = G
		goto S
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = az
S:
	if h == 0 {
		goto q
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[34])))
	if int32(uint32(s)>>16) != h {
		goto q
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	H = c + aA
	I = s & 65535
	J = I << 3
	a6 = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = a6
	bU = *(*float64)(unsafe.Add(a, uint32(H+J+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = bU
T:
	z = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = z
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a9
	if 1 < uint64(z+-1) {
		goto U
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+272))
	an = float64(0)
	if base.F64_gt(am, an)|base.F64_lt(am, an) != 1 {
		goto b
	}
	goto j
v:
	if y == 0 {
		goto b
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a4
	ay = Fn10003(m, b+224)
	a = m.M
	if ay == 0 {
		goto b
	}
	goto i
Q:
	g = base.I32_trunc_sat_f64_u(bT)
	goto R
q:
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a8
	Fn9162(m, b+2352, b+208, 456616, 4190136)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto T
U:
	if z == 0 {
		goto b
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bb
	aC = Fn10003(m, b+192)
	a = m.M
	if aC != 0 {
		goto j
	}
	goto b
w:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(l0))) = ad
	goto c
x:
	i = base.I32_trunc_sat_f64_u(bV)
	goto y
k:
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bh
	Fn9162(m, b+2352, b+176, 317016, 4190208)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto A
B:
	k = base.I32_trunc_sat_f64_u(bX)
	goto C
l:
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bn
	Fn9162(m, b+2352, b+160, 430920, 4190280)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto E
F:
	n = base.I32_trunc_sat_f64_u(bZ)
	goto G
m:
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bt
	Fn9162(m, b+2352, b+112, 430904, 4190352)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto I
e:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aX == 0 {
		goto V
	}
	bP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bQ
	goto c
J:
	X = base.I32_wrap_i64(ag)
	w = base.I32_wrap_i64(A)
	if w&-129 != 67 {
		goto W
	}
	if X&-129 == 67 {
		goto X
	}
W:
	if w != X {
		goto d
	}
	if w != 4 {
		goto Y
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = by
	aO = Fn10146(m, b+96, b+80)
	a = m.M
	if aO == 0 {
		goto e
	}
	goto d
Y:
	if base.I32_trunc_sat_f64_u(ap) == base.I32_trunc_sat_f64_u(ao) {
		goto e
	}
	goto d
X:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bC
	aP = Fn10130(m, b+64, b+48)
	a = m.M
	if aP == 0 {
		goto d
	}
	goto e
f:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = 0
	goto n
K:
	if B == 0 {
		goto f
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bH
	aQ = Fn10003(m, b+32)
	a = m.M
	if aQ != 0 {
		goto n
	}
	goto f
L:
	Fn10017(m, 42, 96824)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	d = base.I32_trunc_sat_f64_u(b1)
	goto N
o:
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bM
	Fn9166(m, b+2352, b+16, 430904, b, 4190424, 1)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto p
P:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai
	goto c
V:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(l0))) = aj
	goto c
}
func Fn1770(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var T, b, U, V, e, n, o, W, X, p, Y, t, f, g, Z, d int32
	var u, aa, ab, ac, ad, ae, af, h, ag, ah, v, ai, aj, ak, al, am int32
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, q int32
	var aC, aD, i, aE, aF, aG int32
	var c, w, aH, aI, aJ, aK, x, aL, aM, aN, aO, aP, y, aQ, aR, aS int64
	var aT, aU, aV, aW, aX, z, A, B, C, D, E, aY, r, F, G, aZ int64
	var a0, a1, a2, H, a3, a4, a5, I, J, a6, a7, a8, a9, ba, bb, bc int64
	var bd, K, be, bf, bg, bh, bi, j, bj, k, bk, bl, bm, bn, bo, bp int64
	var bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF int64
	var s, bG, bH, bI, bJ, bK, bL, bM int64
	var bN, bO, bP, L, N, l, bQ, O, bR, P, bS, bT, bU, Q, R, S float64
	T = m.G0
	b = T - 2816
	m.G0 = b
	if 33030144 <= uint32(b+768) {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(U-(b+768)) < 131073 {
		goto b
	}
	Fn8678(m, b+768)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
b:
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
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	n = Fn10114(m, l1, 1)
	a = m.M
	o = e + n
	bN = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(o)+8)) = bN
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(w)
	if uint32(base.I32_wrap_i64(w)) < 3 {
		goto l
	}
	Fn10056(m, n)
	a = m.M
l:
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aI
	Fn10157(m, b+752, b+520, 743256, 5628912)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aK
	X = Fn10129(m, b+504, 683032, 8)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if X == 0 {
		goto m
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e+p)))
	t = e + Y
	x = int64(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[35]))))
	bO = *(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[36])))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = x
	aL = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aL
	f = b + 624
	g = b + 488
	Z = m.G0
	d = Z - 48
	m.G0 = d
	u = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if u == 6 {
		goto n
	}
	if u != 33 {
		goto o
	}
	aM = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aN
	Fn8721(m, d+32, d+16)
	a = m.M
	aO = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = aP
	Fn8779(m, f, d)
	a = m.M
c:
	m.G0 = d + 48
	y = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if 1 < uint64(y+-1) {
		goto p
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+624))
	N = float64(0)
	if base.F64_gt(L, N)|base.F64_lt(L, N) == 1 {
		goto d
	}
e:
	Fn10017(m, 42, 243456)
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
m:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(p)
	v = e + p
	H = int64(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	bR = *(*float64)(unsafe.Add(a, uint32(v)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = H
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a3
	Fn10157(m, b+720, b+328, 721248, 5629056)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a5
	Fn10157(m, b+704, b+312, 721928, 5629128)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = I
	Fn10157(m, b+672, b+296, 455464, 5629200)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bd
	Fn9876(m, b+656, b+280, b+264, b+248, b+232)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+664))
	if am != 33 {
		goto q
	}
	an = *(*int32)(unsafe.Add(a, _consts[37]))
	if an != 0 {
		P = float64(87832)
		goto r
	}
	ao = Fn9365(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	P = base.F64_convert_i32_u(ao)
r:
	*(*float64)(unsafe.Add(a, uint32(b)+552)) = P
	K = 6
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = K
	be = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = K
	bg = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bg
	Fn9164(m, b+608, b+200, b+184)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
s:
	bS = *(*float64)(unsafe.Add(a, uint32(b)+608))
	if base.F64_eq(bS, float64(0)) != 0 {
		goto t
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = j
	bj = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bj
	if j == 0 {
		goto f
	}
	if j != 7 {
		goto u
	}
	bT = *(*float64)(unsafe.Add(a, uint32(b)+752))
	if base.I32_trunc_sat_f64_u(bT) == 0 {
		goto f
	}
u:
	at = *(*int32)(unsafe.Add(a, _consts[1]))
	au = Fn10113(m, at+6359, n)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(au)
	if base.I32_wrap_i64(j) != 32 {
		goto v
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = k
	bk = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	Fn8768(m, b+608, b+40, b+24, b+8)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bp
	i = b + 720
g:
	bL = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bM
	m.G0 = b + 2816
	return
n:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	bP = *(*float64)(unsafe.Add(a, uint32(g)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+base.I32_trunc_sat_f64_u(bP))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[7]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(ac)>>4) & 1)
	goto c
o:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto c
d:
	Fn9120(m, b+688, 2)
	a = m.M
	aS = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aT
	Fn10157(m, b+672, b+456, 376, 5628984)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aX
	Fn9306(m, b+608, b+440, b+424)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	z = 4694506182033801216
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = z
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = A
	h = b + 408
	B = *(*int64)(unsafe.Add(a, uint32(h)+8))
	C = B + -1
	if 3 < uint64(C) {
		goto h
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto w
	}
	D = *(*int64)(unsafe.Add(a, uint32(h)))
	if 18444492273895866367 < uint64(D) {
		goto x
	}
	E = D
y:
	r = E
i:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = r
	F = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = G
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = G
	Fn9895(m, b+592, b+392, b+376, b+360, 1, b+584)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a2
	Fn10015(m, b+344)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if y == 0 {
		goto e
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aR
	ad = Fn10003(m, b+472)
	a = m.M
	if ad == 0 {
		goto e
	}
	goto d
j:
	r = B<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(O)) | -2251799813685248
	goto i
h:
	bQ = *(*float64)(unsafe.Add(a, uint32(h)))
	O = bQ
	goto j
w:
	l = *(*float64)(unsafe.Add(a, uint32(h)))
	if base.F64_ge(l, float64(0)) == 0 {
		goto z
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		O = l
		goto j
	}
z:
	aY = Fn9997(m, l)
	a = m.M
	r = aY
	goto i
x:
	E = 9221120237041090560
	goto y
q:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bi
	ar = *(*int32)(unsafe.Add(a, _consts[38]))
	Fn9034(m, b+608, b+216, 32, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto s
A:
	Fn10017(m, 42, 96824)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 97192)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bD
	Fn10157(m, b+736, b+168, 710344, 5629416)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+744))
	if az != 72 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 1
	bU = *(*float64)(unsafe.Add(a, uint32(b)+736))
	aA = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(bU))))
	Q = base.F64_convert_i32_u(aA)
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = Q
	S = Q
C:
	q = base.F64_eq(S, float64(0))
k:
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(q)
	aC = *(*int32)(unsafe.Add(a, uint32(b)+760))
	if aC == 0 {
		goto A
	}
	bH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bK
	Fn9166(m, b+688, b+136, 3152, b+120, 5629488, 1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	i = l2
	goto g
v:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = br
	Fn10157(m, b+640, b+104, 54560, 6309816)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bx
	Fn9870(m, b+608, b+88, b+72, b+56)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bz
	i = b + 720
	goto g
D:
	if base.I32_wrap_i64(s) != 1 {
		q = 0
		goto k
	}
	q = base.B2i32(base.I32_trunc_sat_f64_u(R) == 0)
	goto k
B:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bF
	Fn9872(m, b+608, b+152)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = s
	bG = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bG
	R = *(*float64)(unsafe.Add(a, uint32(b)+720))
	if s != 1 {
		goto D
	}
	S = R
	goto C
}
func Fn2364(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ap, b, aq, ar, as, at, C, c, g, au, h, t, av, D, E, F int32
	var aw, ax, G, ay, H, i, az, j, u, aA, I, J, K, aB, L, N int32
	var k, aC, l, v, aD, O, P, Q, aE, aF, R, n, aG, o, w, aH int32
	var S, T, U, aI, aJ, aK, V, p, q, aL, r, x, aM, W, X, Y int32
	var aN, Z, aO int32
	var d, aa, ab, ac, aP, aQ, ad, aR, aS, aT, aU, aV, aW, ae, af, aX int64
	var aY, e, s, ag, aZ, a0, a1, a2, a3, ah, a4, a5, a6, a7, ai, aj int64
	var a8, a9, ba, bb, ak, al, bc, bd, be, bf, bg, bh, bi, bj, bk, bl int64
	var bm, bn, bo, bp, bq, br, bs, y, bt, bu, bv, bw, bx, by, bz int64
	var bA, am, an, bB, bC, f, z, A, B, ao, bD, bE, bF, bG, bH, bI float64
	var bJ, bK float64
	_ = ay
	ap = m.G0
	b = ap - 2544
	m.G0 = b
	if 33030144 <= uint32(b+496) {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(aq-(b+496)) < 131073 {
		goto g
	}
	Fn8678(m, b+496)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
g:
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
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aa == d {
		goto b
	}
	if aa != 7 {
		goto p
	}
	bA = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(bA) == 0 {
		goto b
	}
p:
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ab
	ac = 4635892866424504320
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ac
	aP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ab
	Fn9906(m, b+384, b+336, b+320)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if 1 < uint64(ad+-1) {
		goto q
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+384))
	an = float64(0)
	if base.F64_gt(am, an)|base.F64_lt(am, an) == 1 {
		goto h
	}
b:
	V = 0
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	bJ = *(*float64)(unsafe.Add(a, uint32(l1)))
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bo == 7 {
		goto r
	}
	q = V
s:
	if q == 0 {
		r = V
		goto t
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(p+q)+6)))
	r = aL
t:
	if r == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(p+r<<2&28)+uint32(_consts[39])))
	if int32(uint32(x)>>16) != r {
		goto i
	}
	aM = *(*int32)(unsafe.Add(a, uint32(p+q)+12))
	W = p + aM
	X = x & 65535
	Y = X << 3
	bp = int64(*(*uint8)(unsafe.Add(a, uint32(W+X+Y&524224))))
	y = bp
	Z = W + Y + x&65528 + 8
u:
	bK = *(*float64)(unsafe.Add(a, uint32(Z)))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	bt = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bz
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
v:
	m.G0 = b + 2544
	return
a:
	return
h:
	C = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bB = *(*float64)(unsafe.Add(a, uint32(l1)))
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aT == 7 {
		goto w
	}
	g = C
x:
	if g == 0 {
		h = C
		goto y
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = au
y:
	if h == 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[40])))
	if int32(uint32(t)>>16) != h {
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	D = c + av
	E = t & 65535
	F = E << 3
	aU = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aU
	bC = *(*float64)(unsafe.Add(a, uint32(D+F+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = bC
z:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ae
	aX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aY
	Fn9881(m, b+352, b+272, b+256)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+352))
	e = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if e != 1 {
		goto A
	}
	if base.F64_ne(f, float64(44)) != 0 {
		goto d
	}
c:
	H = 0
	bD = *(*float64)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aZ == 7 {
		goto B
	}
	i = H
C:
	if i == 0 {
		j = H
		goto D
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = az
D:
	if j == 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[41])))
	if int32(uint32(u)>>16) != j {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	I = c + aA
	J = u & 65535
	K = J << 3
	a0 = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	L = I + K + u&65528 + 8
	ah = a0
E:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ah
	bE = *(*float64)(unsafe.Add(a, uint32(L)))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bE
	N = 0
	bF = *(*float64)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a4 == 7 {
		goto F
	}
	k = N
G:
	if k == 0 {
		l = N
		goto H
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aC
H:
	if l == 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[42])))
	if int32(uint32(v)>>16) != l {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	O = c + aD
	P = v & 65535
	Q = P << 3
	a5 = int64(*(*uint8)(unsafe.Add(a, uint32(O+P+Q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a5
	bG = *(*float64)(unsafe.Add(a, uint32(O+Q+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = bG
I:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ai
	Fn10157(m, b+432, b+208, 262944, 3373656)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	R = 0
	bH = *(*float64)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a8 == 7 {
		goto J
	}
	n = R
K:
	if n == 0 {
		o = R
		goto L
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = aG
L:
	if o == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[43])))
	if int32(uint32(w)>>16) != o {
		goto m
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	S = c + aH
	T = w & 65535
	U = T << 3
	a9 = int64(*(*uint8)(unsafe.Add(a, uint32(S+T+U&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a9
	bI = *(*float64)(unsafe.Add(a, uint32(S+U+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = bI
M:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ak
	bc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bf
	Fn9870(m, b+400, b+176, b+160, b+144)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bj = *(*int64)(unsafe.Add(a, uint32(l1)))
	bk = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bi
	Fn9876(m, l0, b+128, b+112, b+96, b+80)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto v
q:
	if ad == 0 {
		goto b
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aS
	at = Fn10003(m, b+304)
	a = m.M
	if at == 0 {
		goto b
	}
	goto h
w:
	g = base.I32_trunc_sat_f64_u(bB)
	goto x
j:
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aW
	Fn9162(m, b+352, b+288, 264792, 3373440)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto z
d:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = f
	z = *(*float64)(unsafe.Add(a, uint32(l2)))
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if s != 1 {
		goto N
	}
	if base.F64_ne(z, float64(3)) != 0 {
		goto O
	}
P:
	B = float64(93)
Q:
	ao = *(*float64)(unsafe.Add(a, uint32(b)+480))
	ag = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if ag != 1 {
		goto R
	}
	if base.F64_ne(ao, B) != 0 {
		goto e
	}
	goto c
A:
	if base.I32_wrap_i64(e) != 1 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(f) == 44 {
		goto c
	}
	goto d
n:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = A
	B = A
	goto Q
f:
	A = float64(41)
	goto n
o:
	A = float64(125)
	goto n
O:
	if base.F64_ne(z, float64(8)) != 0 {
		goto f
	}
	goto o
N:
	G = base.I32_trunc_sat_f64_u(z)
	ay = base.B2i32(base.I32_wrap_i64(s) != 1)
	if base.I32_wrap_i64(s) != 1 {
		goto S
	}
	if G == 3 {
		goto P
	}
S:
	if base.I32_wrap_i64(s) != 1 {
		goto f
	}
	if G == 8 {
		goto o
	}
	goto f
e:
	if e != 1 {
		goto T
	}
	if base.F64_ne(f, float64(61)) != 0 {
		goto b
	}
	goto c
R:
	if base.I32_wrap_i64(ag) != 1 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(ao) == base.I32_trunc_sat_f64_u(B) {
		goto c
	}
	goto e
T:
	if base.I32_wrap_i64(e) != 1 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(f) != 61 {
		goto b
	}
	goto c
B:
	i = base.I32_trunc_sat_f64_u(bD)
	goto C
k:
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a2
	Fn9162(m, b+352, b+240, 269984, 3373512)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	L = b + 352
	ah = a3
	goto E
F:
	k = base.I32_trunc_sat_f64_u(bF)
	goto G
l:
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a7
	Fn9162(m, b+352, b+224, 245536, 3373584)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto I
J:
	n = base.I32_trunc_sat_f64_u(bH)
	goto K
m:
	ba = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bb
	Fn9162(m, b+352, b+192, 269696, 3373728)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto M
r:
	q = base.I32_trunc_sat_f64_u(bJ)
	goto s
i:
	bq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = br
	Fn9162(m, b+352, b+64, 269568, 3373800)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+360))
	y = bs
	Z = b + 352
	goto u
}
func Fn2511(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var O, b, P, Q, R, e, d, S, f, v, k, T, U, V, w, W int32
	var X, l, Y, Z, n, aa, ab, ac, x, ad, ae, af, ag, ah, ai, g int32
	var h, y, z, aj, ak, al int32
	var c, am, an, ao, o, i, A, B, ap, aq, ar, as, at, au, av, aw int64
	var ax, C, ay, az, D, aA, aB, E, aC, aD, F, aE, aF, G, aG, aH int64
	var aI, j, H, I, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU int64
	var aV, aW, aX, aY, aZ, a0, a1, a2, J, a3, a4, a5, a6, a7, a8, a9 int64
	var ba, bb, bc, bd, K int64
	var L, p, q, be, N, r, bf, bg, bh, bi, s, t, u, bj, bk, bl float64
	var bm float64
	O = m.G0
	b = O - 2896
	m.G0 = b
	if 33030144 <= uint32(b+832) {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(P-(b+832)) < 131073 {
		goto f
	}
	Fn8678(m, b+832)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
f:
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
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	R = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	d = e + l1
	S = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(S)
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = c
	f = int32(*(*uint8)(unsafe.Add(a, uint32(d)+96)))
	L = *(*float64)(unsafe.Add(a, uint32(d)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = base.I64_extend_i32_u(f)
	if f == R {
		goto g
	}
	v = base.I32_trunc_sat_f64_u(L)
	if f != 7 {
		goto k
	}
	if v == 0 {
		goto g
	}
k:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d)+112)))
	p = *(*float64)(unsafe.Add(a, uint32(d)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = base.I64_extend_i32_u(k) & 255
	if 1 < uint32((k+-1)&255) {
		goto l
	}
	q = float64(0)
	if base.F64_gt(p, q)|base.F64_lt(p, q) != 1 {
		goto b
	}
	N = q
m:
	r = N
	o = 195
n:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	w = e + V
	bf = *(*float64)(unsafe.Add(a, uint32(w)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = bf
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = r
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = i
	A = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = A
	bg = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = bg
	B = int64(*(*uint8)(unsafe.Add(a, uint32(w)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = B
	ap = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = o
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = A
	Fn9876(m, b+752, b+464, b+448, b+432, b+416)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if o != 1 {
		goto h
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if at != 1 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	bh = *(*float64)(unsafe.Add(a, uint32(b)+752))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_add(r, bh)
c:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aB
o:
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = E
	aC = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aD
	F = 4687607021447413760
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = E
	Fn9233(m, b+704, b+336, b+320)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+112)))
	s = *(*float64)(unsafe.Add(a, uint32(d)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = base.I64_extend_i32_u(n) & 255
	if 1 < uint32((n+-1)&255) {
		goto p
	}
	t = float64(0)
	if base.F64_gt(s, t)|base.F64_lt(s, t) != 1 {
		goto d
	}
	u = t
i:
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = u
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = G
	aG = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = G
	aI = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aI
	Fn9558(m, b+672, b+288, b+272)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	x = e + ac
	bj = *(*float64)(unsafe.Add(a, uint32(x)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = bj
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = j
	H = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = H
	bk = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = bk
	I = int64(*(*uint8)(unsafe.Add(a, uint32(x)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = H
	aM = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aK
	aN = *(*int64)(unsafe.Add(a, uint32(b)+680))
	Fn9876(m, b+624, b+256, b+240, b+224, b+208)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if aN != 1 {
		goto j
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if aO != 1 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 1
	bl = *(*float64)(unsafe.Add(a, uint32(b)+672))
	bm = *(*float64)(unsafe.Add(a, uint32(b)+624))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_add(bl, bm)
q:
	if f != 72 {
		goto r
	}
	af = *(*int32)(unsafe.Add(a, uint32(e+v)+12))
	if af == 0 {
		goto s
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aU
	Fn10157(m, b+592, b+96, 111680, 3904584)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a0
	Fn9870(m, b+2880, b+80, b+64, b+48)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
e:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	m.G0 = b + 2896
	return
a:
	return
g:
	Fn10017(m, 42, 97192)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(l1)
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	be = *(*float64)(unsafe.Add(a, uint32(d)+24))
	r = be
	o = ao
	goto n
l:
	if k&255 == 0 {
		goto b
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = an
	T = Fn10003(m, b+480)
	a = m.M
	if T == 0 {
		goto b
	}
	N = float64(0)
	goto m
h:
	au = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ax
	Fn9558(m, b+736, b+400, b+384)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+744))
	if l < 6 {
		goto c
	}
	bi = *(*float64)(unsafe.Add(a, uint32(b)+736))
	if base.B2i32(l == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bi) == 0) != 0 {
		goto c
	}
	if l|128 == 195 {
		goto c
	}
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = C
	ay = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = az
	D = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = C
	Fn9293(m, b+720, b+368, b+352)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto o
d:
	u = float64(46576)
	goto i
p:
	if n&255 == 0 {
		goto d
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aF
	aa = Fn10003(m, b+304)
	a = m.M
	if aa != 0 {
		u = float64(0)
		goto i
	}
	goto d
j:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aS
	Fn9558(m, b+608, b+192, b+176)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto q
r:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a7
	Fn10157(m, b+576, b+160, 111680, 6223128)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bd
	Fn9870(m, b+2880, b+144, b+128, b+112)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto e
s:
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	g = Fn10049(m, ai, 72)
	a = m.M
	h = e + g
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	y = 16
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g + y
	z = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = z
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a2
	Fn10109(m, g, z, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(g)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b))) = a5
	Fn9301(m, b+2880, b+y, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn2705(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Y, b, Z, aa, f, ab, e, ac, ad, ae, g, h, af, ag, ah, ai int32
	var i, aj, ak, al, j, am, k, an, l, ao, ap, n, o, aq, ar, as int32
	var at, au, p, av, aw, ax, ay, q, r, az, s, aA, t, aB, aC, u int32
	var aD, aE, aF, aG, v, aH, aI, aJ, aK, w, aL, aM, aN, aO, aP, aQ int32
	var d, aR, c float64
	var x, y, aS, aT, aU, aV, z, A, aW, aX, B, C, aY, aZ, a0, a1 int64
	var a2, a3, D, E, a4, a5, F, G, a6, a7, H, I, a8, a9, J, K int64
	var ba, bb, bc, bd, L, N, be, bf, bg, bh, bi, bj, O, P, bk, bl int64
	var bm, bn, Q, R, bo, bp, bq, br, S, T, bs, bt, bu, bv, U, V int64
	var bw, bx, by, bz, W, X, bA, bB, bC, bD int64
	Y = m.G0
	b = Y - 2848
	m.G0 = b
	if 33030144 <= uint32(b+800) {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(Z-(b+800)) < 131073 {
		goto c
	}
	Fn8678(m, b+800)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto e
	}
c:
	d = float64(0)
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f|128 != 195 {
		c = d
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	aR = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = ab + base.I32_trunc_sat_f64_u(aR)
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	switch ac + -11 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		c = d
	case 3:
		goto h
	case 4:
		goto i
	case 5:
		goto j
	case 6:
		goto k
	case 10:
		goto l
	case 11:
		goto m
	case 13:
		goto n
	}
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 2848
	return
e:
	return
o:
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = W
	X = 4681468173151633408
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = X
	bA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = W
	aP = Fn10130(m, b+80, b+64)
	a = m.M
	if aP == 0 {
		c = d
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bD
	aQ = Fn10129(m, b+48, 131176, 5)
	a = m.M
	c = base.F64_convert_i32_s(aQ)
	goto a
p:
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = U
	V = 4682106439651557376
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = V
	bw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = U
	aN = Fn10130(m, b+432, b+416)
	a = m.M
	if aN == 0 {
		c = d
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bz
	aO = Fn10129(m, b+400, 142504, 7)
	a = m.M
	c = base.F64_convert_i32_s(aO)
	goto a
m:
	if f != 195 {
		goto q
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	w = aJ
r:
	if w != 79 {
		c = d
		goto a
	}
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = S
	T = 4681781533965549568
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = T
	bs = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = S
	aL = Fn10130(m, b+576, b+560)
	a = m.M
	if aL == 0 {
		c = d
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bv
	aM = Fn10129(m, b+544, 124488, 9)
	a = m.M
	c = base.F64_convert_i32_s(aM)
	goto a
n:
	if f != 195 {
		goto s
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	v = aF
t:
	if v != 79 {
		c = d
		goto a
	}
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = Q
	R = 4681778235430666240
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = R
	bo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = Q
	aH = Fn10130(m, b+528, b+512)
	a = m.M
	if aH == 0 {
		c = d
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = br
	aI = Fn10129(m, b+496, 111688, 8)
	a = m.M
	c = base.F64_convert_i32_s(aI)
	goto a
i:
	if f != 195 {
		goto u
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	u = aB
v:
	if u != 83 {
		c = d
		goto a
	}
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = O
	P = 4681512153616744448
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = P
	bk = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = O
	aD = Fn10130(m, b+480, b+464)
	a = m.M
	if aD == 0 {
		c = d
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bn
	aE = Fn10129(m, b+448, 142104, 5)
	a = m.M
	c = base.F64_convert_i32_s(aE)
	goto a
g:
	if f != 195 {
		goto w
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	q = ax
x:
	r = q & 65535
	if r == 84 {
		goto p
	}
	if r != 70 {
		c = d
		goto a
	}
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = L
	N = 4681505006791163904
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = N
	be = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = L
	az = Fn10130(m, b+384, b+368)
	a = m.M
	if az == 0 {
		c = d
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bh
	s = Fn10129(m, b+352, 127048, 4)
	a = m.M
	if s != 0 {
		t = s
		goto y
	}
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bj
	aA = Fn10129(m, b+336, 134776, 6)
	a = m.M
	t = aA
y:
	c = base.F64_convert_i32_s(t)
	goto a
b:
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bd
	aw = Fn10129(m, b+192, 127048, 4)
	a = m.M
	c = base.F64_convert_i32_s(aw)
	goto a
j:
	if f != 195 {
		goto z
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	p = at
A:
	if p != 68 {
		c = d
		goto a
	}
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = J
	K = 4681503357523722240
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = K
	ba = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = J
	av = Fn10130(m, b+320, b+304)
	a = m.M
	if av == 0 {
		c = d
		goto a
	}
	goto b
h:
	if f != 195 {
		goto B
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	n = ao
C:
	o = n & 65535
	if o == 70 {
		goto D
	}
	if o != 87 {
		c = d
		goto a
	}
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = D
	E = 4681496760453955584
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = E
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	aq = Fn10130(m, b+224, b+208)
	a = m.M
	if aq != 0 {
		goto b
	}
	c = d
	goto a
d:
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a1
	k = Fn10129(m, b+112, 127032, 10)
	a = m.M
	if k != 0 {
		l = k
		goto E
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a3
	an = Fn10129(m, b+96, 127056, 9)
	a = m.M
	l = an
E:
	c = base.F64_convert_i32_s(l)
	goto a
f:
	if f != 195 {
		goto F
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	j = ak
G:
	if j != 73 {
		c = d
		goto a
	}
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = B
	C = 4681573176512086016
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = C
	aY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	am = Fn10130(m, b+176, b+160)
	a = m.M
	if am == 0 {
		c = d
		goto a
	}
	goto d
l:
	if f != 195 {
		goto H
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	i = ah
I:
	if i != 67 {
		c = d
		goto a
	}
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = z
	A = 4681570977488830464
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = A
	aW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	aj = Fn10130(m, b+144, b+128)
	a = m.M
	if aj != 0 {
		goto d
	}
	c = d
	goto a
k:
	if f != 195 {
		goto J
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	g = ad
K:
	h = g & 65535
	if h == 65 {
		goto o
	}
	if h != 76 {
		c = d
		goto a
	}
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = x
	y = 4681479168267911168
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = y
	aS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	af = Fn10130(m, b+32, b+16)
	a = m.M
	if af == 0 {
		c = d
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	ag = Fn10129(m, b, 131176, 5)
	a = m.M
	c = base.F64_convert_i32_s(ag)
	goto a
J:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	g = ae
	goto K
H:
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	i = ai
	goto I
F:
	al = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	j = al
	goto G
B:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	n = ap
	goto C
D:
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = F
	G = 4681495111186513920
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = G
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = F
	ar = Fn10130(m, b+288, b+272)
	a = m.M
	if ar != 0 {
		goto b
	}
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = H
	I = 4681498409721397248
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = I
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = H
	as = Fn10130(m, b+256, b+240)
	a = m.M
	if as != 0 {
		goto b
	}
	c = d
	goto a
z:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	p = au
	goto A
w:
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	q = ay
	goto x
u:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	u = aC
	goto v
s:
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	v = aG
	goto t
q:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	w = aK
	goto r
}
func Fn2761(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ab, b, ac, ad, ae, r, af, ag, s, ah, d, t, f, ai, g, l int32
	var aj, u, v, w, ak, al, x, h, am, i, n, an, y, z, A, ao int32
	var ap, e, B, aq, ar, as, at, au, av, aw, ax, C, j, ay, k, o int32
	var az, D, E, F, aA, aB, aC int32
	var c, aD, aE, G, aF, aG, aH, aI, aJ, aK, aL, aM, p, q, H, I int64
	var aN, aO, aP, aQ, aR, aS, J, K, aT, aU, L, aV, aW, aX, N, aY int64
	var aZ, a0, a1, O, P, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int64
	var bd, Q, R, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, S int64
	var T, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, U, V, bC int64
	var bD, bE, bF, W int64
	var X, Y, bG, bH, bI, bJ, bK, Z, aa, bL, bM float64
	ab = m.G0
	b = ab - 2800
	m.G0 = b
	if 33030144 <= uint32(b+752) {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(ac-(b+752)) < 131073 {
		goto c
	}
	Fn8678(m, b+752)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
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
	aD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aE
	Fn10157(m, b+736, b+528, 135424, 3851736)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if 1 < uint64(G+-1) {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	X = *(*float64)(unsafe.Add(a, uint32(b)+736))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) == 1 {
		d = r
		goto d
	}
	e = r
b:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(l1)
	B = e + l1
	L = int64(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	bK = *(*float64)(unsafe.Add(a, uint32(B)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = L
	aV = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aV
	Fn10157(m, b+704, b+384, 445072, 3851952)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+712))
	if ar != 6 {
		goto k
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aX
	Fn8778(m, b+592, b+256)
	a = m.M
	N = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if 1 < uint64(N+-1) {
		goto l
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+592))
	aa = float64(0)
	if base.F64_gt(Z, aa)|base.F64_lt(Z, aa) == 1 {
		goto e
	}
f:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bp
	S = 2
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = S
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = T
	bq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	Fn9933(m, b+672, b+112, b+96, b+80, b+64, b+48)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
m:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bx
n:
	C = 0
	bL = *(*float64)(unsafe.Add(a, uint32(l3)))
	by = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if by == 7 {
		goto o
	}
	j = C
p:
	if j == 0 {
		k = C
		goto q
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(e+j)+6)))
	k = ay
q:
	if k == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(e+k<<2&28)+uint32(_consts[44])))
	if int32(uint32(o)>>16) != k {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(e+j)+12))
	D = e + az
	E = o & 65535
	F = E << 3
	bz = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bz
	bM = *(*float64)(unsafe.Add(a, uint32(D+F+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bM
r:
	U = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	bC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bD
	Fn9881(m, b+624, b+16, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aC == 0 {
		goto s
	}
	bE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bF
t:
	m.G0 = b + 2800
	return
a:
	return
d:
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aI
	t = 0
	bG = *(*float64)(unsafe.Add(a, uint32(l3)))
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aJ == 7 {
		goto u
	}
	f = t
v:
	if f == 0 {
		g = t
		goto w
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(d+f)+6)))
	g = ai
w:
	if g == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(d+g<<2&28)+uint32(_consts[45])))
	if int32(uint32(l)>>16) != g {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d+f)+12))
	u = d + aj
	v = l & 65535
	w = v << 3
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(u+v+w&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aK
	bH = *(*float64)(unsafe.Add(a, uint32(u+w+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bH
x:
	p = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = p
	H = 4683893146046693376
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = H
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = q
	aN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = H
	Fn9870(m, b+624, b+480, b+464, b+448)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	x = 0
	bI = *(*float64)(unsafe.Add(a, uint32(l3)))
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aP == 7 {
		goto y
	}
	h = x
z:
	if h == 0 {
		i = x
		goto A
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(d+h)+6)))
	i = am
A:
	if i == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(d+i<<2&28)+uint32(_consts[46])))
	if int32(uint32(n)>>16) != i {
		goto i
	}
	an = *(*int32)(unsafe.Add(a, uint32(d+h)+12))
	y = d + an
	z = n & 65535
	A = z << 3
	aQ = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aQ
	bJ = *(*float64)(unsafe.Add(a, uint32(y+A+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bJ
B:
	J = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = J
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aU
	Fn9881(m, b+624, b+416, b+400)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	e = d
	goto b
j:
	if G == 0 {
		af = *(*int32)(unsafe.Add(a, _consts[0]))
		e = af
		goto b
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aG
	ag = 0
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = Fn10003(m, b+512)
	a = m.M
	if ah == ag {
		e = s
		goto b
	}
	d = s
	goto d
u:
	f = base.I32_trunc_sat_f64_u(bG)
	goto v
h:
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aM
	Fn9162(m, b+624, b+496, 444072, 3851808)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto x
y:
	h = base.I32_trunc_sat_f64_u(bI)
	goto z
i:
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aS
	Fn9162(m, b+624, b+432, 444040, 3851880)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto B
k:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bd
	Fn10157(m, b+640, b+368, 96720, 6220752)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Q = 2
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = Q
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = R
	be = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Q
	Fn9924(m, b+688, b+352, b+336, b+320, b+304, b+288, b+272)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto n
e:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a1
	Fn10157(m, b+656, b+224, 96720, 3852024)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	O = 2
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = O
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = P
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	Fn9924(m, b+672, b+208, b+192, b+176, b+160, b+144, b+128)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto m
l:
	if N == 0 {
		goto f
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aZ
	as = Fn10003(m, b+240)
	a = m.M
	if as == 0 {
		goto f
	}
	goto e
o:
	j = base.I32_trunc_sat_f64_u(bL)
	goto p
g:
	bA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bB
	Fn9162(m, b+624, b+32, 268064, 3852096)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto r
s:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	goto t
}
func Fn4131(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var O, b, P, Q, k, e, f, R, g, i, S, l, n, o, T, p int32
	var U, V, c, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, al, am, an, ao int32
	var d, ap, aq, ar, as, at, h, au, av, aw, ax, q, r, ay, az, s int64
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP int64
	var aQ, aR, aS, aT, aU, aV, t, aW, aX, u, aY, aZ, a0, a1, v, w int64
	var a2, a3, a4, a5, a6, a7, x, y, a8, a9, ba, bb, bc, bd, be, bf int64
	var z, bg, bh, A, bi, bj, bk, bl, B, C, bm, bn, bo, bp, bq, br int64
	var D, E, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, F int64
	var bC, j, G, bD, H, I, bE, J, K, bF, L, N float64
	O = m.G0
	b = O - 2768
	m.G0 = b
	if 33030144 <= uint32(b+704) {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(P-(b+704)) < 131073 {
		goto c
	}
	Fn8678(m, b+704)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d
	k = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	bC = *(*float64)(unsafe.Add(a, uint32(l3)))
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ap == 7 {
		goto p
	}
	f = k
q:
	if f == 0 {
		g = k
		goto r
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(e+f)+6)))
	g = R
r:
	if g == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(e+g<<2&28)+uint32(_consts[47])))
	if int32(uint32(i)>>16) != g {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(e+f)+12))
	l = e + S
	n = i & 65535
	o = n << 3
	aq = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	p = l + o + i&65528 + 8
	h = aq
s:
	j = *(*float64)(unsafe.Add(a, uint32(p)))
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = h
	if 1 < uint64(h+-1) {
		goto t
	}
	G = float64(0)
	if base.F64_gt(j, G)|base.F64_lt(j, G) == 1 {
		goto e
	}
f:
	c = e + l1
	r = int64(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = r
	bD = *(*float64)(unsafe.Add(a, uint32(c)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = bD
	if r != 6 {
		goto u
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = az
	Fn8778(m, b+640, b+496)
	a = m.M
	s = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if 1 < uint64(s+-1) {
		goto v
	}
	H = *(*float64)(unsafe.Add(a, uint32(b)+640))
	I = float64(0)
	if base.F64_gt(H, I)|base.F64_lt(H, I) == 1 {
		goto g
	}
h:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aV
	Fn9881(m, b+2752, b+400, b+384)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
i:
	t = int64(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = t
	bE = *(*float64)(unsafe.Add(a, uint32(c)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = bE
	if t != 6 {
		goto w
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aX
	Fn8778(m, b+624, b+304)
	a = m.M
	u = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if 1 < uint64(u+-1) {
		goto x
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+624))
	K = float64(0)
	if base.F64_gt(J, K)|base.F64_lt(J, K) == 1 {
		goto j
	}
k:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bf
	Fn9881(m, b+2752, b+208, b+192)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
l:
	z = int64(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = z
	bF = *(*float64)(unsafe.Add(a, uint32(c)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = bF
	if z != 6 {
		goto y
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bh
	Fn8778(m, b+608, b+112)
	a = m.M
	A = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if 1 < uint64(A+-1) {
		goto z
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+608))
	N = float64(0)
	if base.F64_gt(L, N)|base.F64_lt(L, N) == 1 {
		goto m
	}
n:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bz
	Fn9881(m, b+2752, b+16, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
o:
	ao = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ao == 0 {
		goto A
	}
	bA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bB
b:
	m.G0 = b + 2768
	return
a:
	return
p:
	f = base.I32_trunc_sat_f64_u(bC)
	goto q
d:
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = as
	Fn9162(m, b+2752, b+592, 454784, 4194384)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	p = b + 2752
	h = at
	goto s
e:
	V = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if V == 0 {
		goto B
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ax
	goto b
t:
	if h == 0 {
		goto f
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = av
	U = Fn10003(m, b+576)
	a = m.M
	if U == 0 {
		goto f
	}
	goto e
B:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto b
u:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aL
	Fn10157(m, b+656, b+560, 96720, 6236952)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aR
	Fn9870(m, b+2752, b+544, b+528, b+512)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto i
g:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aD
	Fn10157(m, b+672, b+464, 96720, 4194456)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aJ
	Fn9870(m, b+2752, b+448, b+432, b+416)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto i
v:
	if s == 0 {
		goto h
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aB
	W = Fn10003(m, b+480)
	a = m.M
	if W == 0 {
		goto h
	}
	goto g
w:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a7
	Fn10157(m, b+2752, b+368, 96720, 6237024)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = x
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bb
	Fn9870(m, b+2752, b+352, b+336, b+320)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto l
j:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a1
	Fn10157(m, b+2752, b+272, 96720, 4194528)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = v
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a5
	Fn9870(m, b+2752, b+256, b+240, b+224)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto l
x:
	if u == 0 {
		goto k
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aZ
	ac = Fn10003(m, b+288)
	a = m.M
	if ac == 0 {
		goto k
	}
	goto j
y:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = br
	Fn10157(m, b+2752, b+176, 96720, 6237096)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	bs = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bv
	Fn9870(m, b+2752, b+160, b+144, b+128)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto o
m:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bl
	Fn10157(m, b+2752, b+80, 96720, 4194600)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	bm = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bp
	Fn9870(m, b+2752, b+64, b+48, b+32)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto o
z:
	if A == 0 {
		goto n
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bj
	ai = Fn10003(m, b+96)
	a = m.M
	if ai == 0 {
		goto n
	}
	goto m
A:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto b
}
func Fn4518(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var y, b, z, A, B, C, D, E, F, G, H, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, l, d int32
	var e, ac, f, g, ad, n, o, p, ae, af, ag, ah int32
	var c, ai, aj, q, ak, al, am, an, ao, ap, aq, ar, as, at, au, av int64
	var aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int64
	var aM, aN, aO, aP, aQ, aR, h, i, r, s, aS, aT, t, u, aU, aV int64
	var aW, aX, v, w, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 int64
	var ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp int64
	var bq, br, bs, bt, bu, bv, bw, bx, j, k, by, bz, bA, bB, bC, bD int64
	var x int64
	var bE, bF, bG float64
	y = m.G0
	b = y - 2736
	m.G0 = b
	if 33030144 <= uint32(b+688) {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(z-(b+688)) < 131073 {
		goto b
	}
	Fn8678(m, b+688)
	a = m.M
	A = m.ExcPending
	if A != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aj
	Fn10157(m, b+672, b+512, 132312, 6105120)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if q == 0 {
		goto c
	}
	if q != 7 {
		goto h
	}
	bE = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.I32_trunc_sat_f64_u(bE) == 0 {
		goto c
	}
h:
	ak = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = an
	Fn10157(m, b+624, b+496, 132312, 6105192)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ap
	Fn10157(m, b+608, b+480, 111736, 6105264)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ar
	E = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	switch E + -11 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ax
	Fn10157(m, b+576, b+432, 293344, 6105336)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
d:
	ay = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aD
	Fn4507(m, b+656, b+416, b+400, b+384)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aF
	Fn10157(m, b+640, b+368, 132312, 6105408)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aJ
	Fn5682(m, b+560, l1, b+352)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aL
	L = *(*int32)(unsafe.Add(a, uint32(b)+632))
	if L == 0 {
		goto k
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aP
	Fn9166(m, b+592, b+336, 111736, b+320, 6105480, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
c:
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aR
	Fn10157(m, b+528, b+304, 622144, 6105552)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = h
	i = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h
	Fn10157(m, b+528, b+288, 139696, 6105624)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = r
	Q = Fn10129(m, b+272, 123616, 5)
	a = m.M
	if Q != 0 {
		goto l
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aT
	Fn10157(m, b+528, b+256, 139696, 6105696)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = t
	S = Fn10129(m, b+240, 123656, 8)
	a = m.M
	if S == 0 {
		goto m
	}
l:
	aU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aX
	Fn10157(m, b+528, b+224, 149488, 6105768)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = v
	U = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	switch U + -11 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a7
	Fn10157(m, b+528, b+176, 293344, 6105840)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a9
e:
	ba = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bf
	Fn4507(m, b+544, b+160, b+144, b+128)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bj
	Fn5682(m, b+528, l1, b+112)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bl
	aa = *(*int32)(unsafe.Add(a, uint32(b)+648))
	if aa == 0 {
		goto p
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bp
	Fn9166(m, b+528, b+96, 149488, b+80, 6105912, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = br
m:
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bt
	l = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	bF = *(*float64)(unsafe.Add(a, uint32(l2)))
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bu == 7 {
		goto q
	}
	e = l
r:
	if e == 0 {
		f = l
		goto s
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = ac
s:
	if f == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[48])))
	if int32(uint32(g)>>16) != f {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	n = d + ad
	o = g & 65535
	p = o << 3
	bv = int64(*(*uint8)(unsafe.Add(a, uint32(n+o+p&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bv
	bG = *(*float64)(unsafe.Add(a, uint32(n+p+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = bG
g:
	j = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	by = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bD
	Fn9876(m, b+528, b+48, b+32, b+16, b)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		x = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
		*(*int64)(unsafe.Add(a, uint32(l0))) = x
		m.G0 = b + 2736
		return
	}
a:
	return
p:
	Fn10017(m, 42, 96824)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn10017(m, 42, 96824)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	au = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = av
	Fn8796(m, b+576, b+464)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto d
j:
	as = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = at
	Fn8760(m, b+576, b+448)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto d
n:
	a2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a3
	Fn8796(m, b+528, b+208)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a5
	goto e
o:
	aY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aZ
	Fn8760(m, b+528, b+192)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a1
	goto e
q:
	e = base.I32_trunc_sat_f64_u(bF)
	goto r
f:
	bw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bx
	Fn9162(m, b+528, b+64, 872136, 6105984)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn4602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aj, b, ak, al, t, c, e, am, f, p, an, u, v, w, ao, ap int32
	var x, g, aq, h, q, ar, y, z, A, as, at, au, av, aw, B, i int32
	var ax, j, r, ay, C, D, E, az, aA, aB, F, aC, aD, G, k, aE int32
	var l, s, aF, H, I, J, aG, aH, aI, K, aJ, aK, aL int32
	var d, aM, aN, aO, aP, L, N, aQ, aR, aS, aT, O, P, aU, aV, aW int64
	var aX, Q, aY, aZ, R, S, a0, a1, a2, a3, a4, a5, T, U, a6, a7 int64
	var V, a8, a9, W, n, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk int64
	var bl, bm, X, Y, bn, bo, Z, bp, bq, aa, o, br, bs, bt, bu, bv int64
	var bw, bx, by, bz, ab, ac, bA, bB int64
	var bC, bD, bE, bF, ad, ae, bG, bH, af, ag, bI, bJ, bK, ah, ai, bL float64
	aj = m.G0
	b = aj - 2720
	m.G0 = b
	if 33030144 <= uint32(b+672) {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(ak-(b+672)) < 131073 {
		goto d
	}
	Fn8678(m, b+672)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	t = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bC = *(*float64)(unsafe.Add(a, uint32(l3)))
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aM == 7 {
		goto m
	}
	e = t
n:
	if e == 0 {
		f = t
		goto o
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = am
o:
	if f == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[49])))
	if int32(uint32(p)>>16) != f {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	u = c + an
	v = p & 65535
	w = v << 3
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(u+v+w&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aN
	bD = *(*float64)(unsafe.Add(a, uint32(u+w+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bD
p:
	L = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = L
	ap = Fn10129(m, b+432, 127048, 4)
	a = m.M
	if ap == 0 {
		goto c
	}
	x = 0
	bE = *(*float64)(unsafe.Add(a, uint32(l3)))
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aQ == 7 {
		goto q
	}
	g = x
r:
	if g == 0 {
		h = x
		goto s
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = aq
s:
	if h == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[50])))
	if int32(uint32(q)>>16) != h {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	y = c + ar
	z = q & 65535
	A = z << 3
	aR = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aR
	bF = *(*float64)(unsafe.Add(a, uint32(y+A+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bF
t:
	O = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = O
	Fn10157(m, b+624, b+400, 97816, 4145784)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aX
	Fn9881(m, b+560, b+384, b+368)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if 1 < uint64(Q+-1) {
		goto u
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+560))
	ae = float64(0)
	if base.F64_gt(ad, ae)|base.F64_lt(ad, ae) != 1 {
		goto c
	}
v:
	B = 0
	bG = *(*float64)(unsafe.Add(a, uint32(l3)))
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if a2 == 7 {
		goto w
	}
	i = B
x:
	if i == 0 {
		j = B
		goto y
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = ax
y:
	if j == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[51])))
	if int32(uint32(r)>>16) != j {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	C = c + ay
	D = r & 65535
	E = D << 3
	a3 = int64(*(*uint8)(unsafe.Add(a, uint32(C+D+E&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a3
	bH = *(*float64)(unsafe.Add(a, uint32(C+E+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bH
z:
	T = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = T
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a7
	Fn9881(m, b+528, b+320, b+304)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if 1 < uint64(V+-1) {
		goto A
	}
	af = *(*float64)(unsafe.Add(a, uint32(b)+528))
	ag = float64(0)
	if base.F64_gt(af, ag)|base.F64_lt(af, ag) == 1 {
		goto h
	}
i:
	G = 0
	bJ = *(*float64)(unsafe.Add(a, uint32(l3)))
	bj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bj == 7 {
		goto B
	}
	k = G
C:
	if k == 0 {
		l = G
		goto D
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aE
D:
	if l == 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[52])))
	if int32(uint32(s)>>16) != l {
		goto j
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	H = c + aF
	I = s & 65535
	J = I << 3
	bk = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bk
	bK = *(*float64)(unsafe.Add(a, uint32(H+J+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bK
E:
	X = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = X
	bn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bo
	Fn9881(m, b+496, b+176, b+160)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if 1 < uint64(Z+-1) {
		goto F
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+496))
	ai = float64(0)
	if base.F64_gt(ah, ai)|base.F64_lt(ah, ai) == 1 {
		goto k
	}
l:
	aL = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aL == 0 {
		goto G
	}
	ab = 2
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ab
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ab
	bA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bB
	Fn10004(m, l0, b+48, b+32)
	a = m.M
b:
	m.G0 = b + 2720
	return
a:
	return
m:
	e = base.I32_trunc_sat_f64_u(bC)
	goto n
e:
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aP
	Fn9162(m, b+576, b+448, 130592, 4145640)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto p
c:
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aw == 0 {
		goto H
	}
	R = 2
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = R
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto b
q:
	g = base.I32_trunc_sat_f64_u(bE)
	goto r
f:
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aT
	Fn9162(m, b+576, b+416, 428544, 4145712)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto t
u:
	if Q == 0 {
		goto c
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aZ
	av = Fn10003(m, b+352)
	a = m.M
	if av != 0 {
		goto v
	}
	goto c
H:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
w:
	i = base.I32_trunc_sat_f64_u(bG)
	goto x
g:
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a5
	Fn9162(m, b+576, b+336, 101728, 4145856)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto z
h:
	F = c + l1
	W = int64(*(*uint8)(unsafe.Add(a, uint32(F)+48)))
	bI = *(*float64)(unsafe.Add(a, uint32(F)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bI
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	ba = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bc
	Fn9870(m, b+608, b+272, b+256, b+240)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aD == 0 {
		goto I
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bg
	Fn10004(m, l0, b+224, b+208)
	a = m.M
	goto b
A:
	if V == 0 {
		goto i
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a9
	aB = Fn10003(m, b+288)
	a = m.M
	if aB == 0 {
		goto i
	}
	goto h
I:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bi
	goto b
B:
	k = base.I32_trunc_sat_f64_u(bJ)
	goto C
j:
	bl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bm
	Fn9162(m, b+576, b+192, 98624, 4145928)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto E
k:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(l1)
	K = c + l1
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(K)+64)))
	bL = *(*float64)(unsafe.Add(a, uint32(K)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bL
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	br = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bt
	Fn9870(m, b+592, b+128, b+112, b+96)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aK == 0 {
		goto J
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bx
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto b
F:
	if Z == 0 {
		goto l
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bq
	aI = Fn10003(m, b+144)
	a = m.M
	if aI == 0 {
		goto l
	}
	goto k
J:
	by = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bz
	goto b
G:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
}
func Fn4807(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var K, b, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, n, j, e, o, ad, ae, af, ag, ah, p, d, q, ai int32
	var aj, ak, al int32
	var c, am, an, r, ao, ap, aq, ar, as, at, au, av, aw, s, t, ax int64
	var ay, u, v, w, f, x, az, aA, y, z, g, A, aB, B, aC, aD int64
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int64
	var C, aU, aV, aW, aX, aY, aZ, h, a0, a1, a2, a3, a4, k, a5, D int64
	var a6, a7, a8, a9, ba, bb, bc, E, F, bd, be, bf, bg int64
	var G, H, bh, bi, bj, bk, bl, bm, bn, I, i, J, bo, l, bp, bq float64
	K = m.G0
	b = K - 2832
	m.G0 = b
	if 33030144 <= uint32(b+768) {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(L-(b+768)) < 131073 {
		goto c
	}
	Fn8678(m, b+768)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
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
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = an
	Fn10157(m, b+736, b+496, 128088, 6122256)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if 1 < uint64(r+-1) {
		goto h
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+736))
	H = float64(0)
	if base.F64_gt(G, H)|base.F64_lt(G, H) == 1 {
		goto d
	}
e:
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = at
	Fn10157(m, b+2816, b+448, 130624, 6122400)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
i:
	bh = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	au = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = au
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = bh
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aw
	Fn10157(m, b+2816, b+432, 111688, 6122472)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = t
	ax = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	Fn9900(m, l0, b+416, b+400)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if u == 0 {
		goto j
	}
	if u != 7 {
		goto f
	}
	bi = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(bi) != 0 {
		goto f
	}
j:
	v = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = v
	w = 6
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = w
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = f
	x = 7
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	Fn9121(m, b+2816, b+384, b+368, b+352)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aA
	y = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = y
	z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = z
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = g
	A = 7
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = g
	Fn9121(m, b+2816, b+336, b+320, b+304)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	bj = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	bk = *(*float64)(unsafe.Add(a, uint32(l2)))
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = B
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aC
	Fn10157(m, b+720, b+288, 682528, 6122544)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aE
	Fn10157(m, b+2816, b+272, 183536, 6122616)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	bl = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aH
	Fn10157(m, b+704, b+256, 682528, 6122688)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aJ
	Fn10157(m, b+2816, b+240, 593160, 6122760)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	bm = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aM
	Fn10157(m, b+688, b+224, 682528, 6122832)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aO
	Fn10157(m, b+672, b+208, 430584, 6122904)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aS
	Fn9891(m, b+2816, b+192, b+176)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	bn = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	n = 3
	Fn9120(m, b+656, n)
	a = m.M
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	I = *(*float64)(unsafe.Add(a, uint32(b)+656))
	e = j + base.I32_trunc_sat_f64_u(I)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(aK)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(aF)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(aT)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = bl
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = bm
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = bn
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(n)
	o = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[53])))
	if o != 0 {
		goto k
	}
	ad = Fn10115(m, 895896)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(ad)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = C
	aU = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aW
	Fn9394(m, b+2816, b+160, 2614056, b+144)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
l:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+664))
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aZ
	Fn10157(m, b+2816, b+128, 683048, 6122976)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	h = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = i
	if 1 < uint64(h+-1) {
		goto m
	}
	J = float64(0)
	if base.F64_gt(i, J)|base.F64_lt(i, J) != 1 {
		goto b
	}
	k = h
	l = i
g:
	p = 5
	Fn9120(m, b+640, p)
	a = m.M
	bp = *(*float64)(unsafe.Add(a, uint32(b)+640))
	d = j + base.I32_trunc_sat_f64_u(bp)
	bq = *(*float64)(unsafe.Add(a, uint32(b)+736))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = bq
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(aX)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(a5)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(aB)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(k)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = bj
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = bk
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = I
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = l
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[54])))
	if q != 0 {
		goto n
	}
	ai = Fn10115(m, 895936)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(ai)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
	Fn9394(m, b+2816, b+80, 2614128, b+64)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
o:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bc
	Fn10157(m, b+2816, b+48, 111688, 6123120)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = F
	bd = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	bf = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b))) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bg
	Fn9901(m, b+2816, b+32, b+16, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
f:
	m.G0 = b + 2832
	return
a:
	return
d:
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ar
	Fn10157(m, b+2816, b+464, 895600, 6122328)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto i
h:
	if r == 0 {
		goto e
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ap
	P = Fn10003(m, b+480)
	a = m.M
	if P == 0 {
		goto e
	}
	goto d
k:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(o)
	goto l
b:
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a3
	Fn10157(m, b+2816, b+96, 128088, 6123048)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	bo = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	k = a4
	l = bo
	goto g
m:
	if h == 0 {
		goto b
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a1
	ag = Fn10003(m, b+112)
	a = m.M
	if ag != 0 {
		k = h
		l = i
		goto g
	}
	goto b
n:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(q)
	goto o
}
func Fn4834(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var R, b, S, T, j, d, p, U, V, W, X, Y, Z, aa, k, ab int32
	var t, ac, ad, ae, f, l, u, af, g, n, ag, e, v, ah, ai, aj int32
	var ak, al, am, an, ao, ap int32
	var c, aq, ar, w, as, at, au, o, av, x, aw, ax, ay, az, aA, y int64
	var aB, aC, aD, aE, aF, aG, aH, aI, z, aJ, aK, aL, aM, aN, aO, aP int64
	var A, aQ, aR, aS, B, aT, aU, C, aV, aW, aX, aY, D, aZ, a0, a1 int64
	var a2, a3, a4, a5, a6, E, F, G, a7, q, H, I, J, a8, r, K int64
	var L, a9, ba, N, bb, bc, bd, be, bf, bg, bh int64
	var s, O, bi, bj, bk, bl, bm, bn, h, i, bo, P, Q, bp, bq float64
	R = m.G0
	b = R - 2800
	m.G0 = b
	if 33030144 <= uint32(b+736) {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(S-(b+736)) < 131073 {
		goto g
	}
	Fn8678(m, b+736)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
g:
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
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	d = j + l1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	s = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = base.I64_extend_i32_u(p) & 255
	if 1 < uint32((p+-1)&255) {
		goto l
	}
	O = float64(0)
	if base.F64_gt(s, O)|base.F64_lt(s, O) != 1 {
		goto b
	}
c:
	bb = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bb
	bq = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bq
	ao = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ao == 0 {
		goto m
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bf
	Fn10004(m, l0, b+16, b)
	a = m.M
n:
	m.G0 = b + 2800
	return
a:
	return
d:
	Fn10017(m, 42, 243456)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bi = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(l1)
	w = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = w
	as = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = as
	Fn10157(m, b+688, b+384, 6328, 4444656)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = au
	Fn9120(m, b+656, 2)
	a = m.M
	bj = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bj
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = o
	av = int64(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = av
	bk = *(*float64)(unsafe.Add(a, uint32(d)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = bk
	x = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = x
	aw = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aw
	Fn9881(m, b+608, b+368, b+352)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ay
	Fn10157(m, b+592, b+336, 6328, 4444728)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aA
	Fn10157(m, b+576, b+320, 429912, 4444800)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	bl = *(*float64)(unsafe.Add(a, uint32(d)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bl
	y = int64(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = y
	aB = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aB
	Fn10157(m, b+544, b+304, 129664, 4444872)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aH
	Fn9870(m, b+2784, b+288, b+272, b+256)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	bm = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	Fn9120(m, b+528, 2)
	a = m.M
	bn = *(*float64)(unsafe.Add(a, uint32(b)+528))
	k = j + base.I32_trunc_sat_f64_u(bn)
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(aI)
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = bm
	ab = 1
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(ab)
	t = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[55])))
	if t != 0 {
		goto o
	}
	ac = Fn10115(m, 520440)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(ac)
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aL
	Fn9394(m, b+2784, b+240, 2316480, b+224)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
p:
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	f = Fn10049(m, ae, 72)
	a = m.M
	l = j + f
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = f + 16
	u = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = u
	aM = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aN
	Fn10109(m, f, u, b+208)
	a = m.M
	aO = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aP
	Fn10109(m, f, 1, b+192)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(f)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = A
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aS
	Fn9309(m, b+2784, b+176, b+160)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	h = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	Fn9120(m, b+2784, 2)
	a = m.M
	aT = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aU
	C = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	i = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	g = b + 432
	n = b + 144
	ag = m.G0
	e = ag - 48
	m.G0 = e
	v = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if v == 6 {
		goto q
	}
	if v != 33 {
		goto r
	}
	aV = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aW
	Fn8721(m, e+32, e+16)
	a = m.M
	aX = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = aY
	Fn8779(m, g, e)
	a = m.M
h:
	m.G0 = e + 48
	D = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if 1 < uint64(D+-1) {
		goto s
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+432))
	Q = float64(0)
	if base.F64_gt(P, Q)|base.F64_lt(P, Q) == 1 {
		goto i
	}
	goto d
l:
	if p&255 == 0 {
		goto b
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ar
	U = Fn10003(m, b+400)
	a = m.M
	if U != 0 {
		goto c
	}
	goto b
o:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(t)
	goto p
q:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	bo = *(*float64)(unsafe.Add(a, uint32(n)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+base.I32_trunc_sat_f64_u(bo))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[7]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(aj)>>4) & 1)
	goto h
r:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto h
i:
	Fn9120(m, b+512, 4)
	a = m.M
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a2
	Fn10157(m, b+496, b+112, 376, 4444944)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a6
	Fn9306(m, b+2784, b+96, b+80)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	E = B + -1
	if 3 < uint64(E) {
		goto e
	}
	switch base.I32_wrap_i64(E) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto t
	}
	F = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(F) {
		goto u
	}
	G = F
v:
	q = G
j:
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = q
	H = C + -1
	if 3 < uint64(H) {
		goto f
	}
	switch base.I32_wrap_i64(H) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto w
	}
	I = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(I) {
		goto x
	}
	J = I
y:
	r = J
k:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = r
	K = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	Fn9895(m, b+2784, b+64, b+48, b+32, 2, b+416)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	bp = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	N = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(N)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = bp
	if uint32(base.I32_wrap_i64(N)) < 3 {
		goto c
	}
	Fn10056(m, l1)
	a = m.M
	goto c
s:
	if D == 0 {
		goto d
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a0
	ak = Fn10003(m, b+128)
	a = m.M
	if ak == 0 {
		goto d
	}
	goto i
e:
	q = B<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto j
t:
	if base.F64_ge(h, float64(0)) == 0 {
		goto z
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto e
	}
z:
	a7 = Fn9997(m, h)
	a = m.M
	q = a7
	goto j
u:
	G = 9221120237041090560
	goto v
f:
	r = C<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto k
w:
	if base.F64_ge(i, float64(0)) == 0 {
		goto A
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto f
	}
A:
	a8 = Fn9997(m, i)
	a = m.M
	r = a8
	goto k
x:
	J = 9221120237041090560
	goto y
m:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bh
	goto n
}
func Fn4859(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var aj, b, ak, al, h, e, am, an, A, B, v, l, ao, ap, aq, ar int32
	var i, C, as, n, D, E, f, at, F, au, av, aw, ax, ay, G, H int32
	var w, o, az, aA, aB, aC, g, I, aD, p, aE, J, K, x, q, aF int32
	var aG, aH, aI, j, L, aJ, r, N, O, P, c, aK, Q, aL, aM, aN int32
	var aO, aP, aQ, R, aR, aS int32
	var d, S, T, U, V, aT, aU, aV, aW, aX, aY, W, aZ, a0, a1, a2 int64
	var a3, a4, a5, a6, a7, a8, a9, X, ba, bb, bc, bd, be, bf, bg, Y int64
	var bh, bi, bj, Z, bk, s, aa, ab, bl, y, ac, bm, bn, bo, bp, t int64
	var bq, br, bs, bt, bu, bv, bw, ad, bx, by, bz, ae, bA, bB, af, bC int64
	var bD, bE, bF, bG, ag, k, bH, ah, ai, bI, bJ, bK, bL, bM, bN, bO int64
	var bP, bQ, bR int64
	var bS, bT, bU, bV, bW, bX, bY, bZ, b0, z, b1, b2, u, b3 float64
	aj = m.G0
	b = aj - 2832
	m.G0 = b
	if 33030144 <= uint32(b+784) {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(ak-(b+784)) < 131073 {
		goto c
	}
	Fn8678(m, b+784)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d
	S = int64(*(*uint32)(unsafe.Add(a, uint32(l8)+8)))
	if S != d {
		U = S
		goto d
	}
	T = 2
	*(*int64)(unsafe.Add(a, uint32(l8)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l8))) = 0
	U = T
d:
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	e = h + l1
	bS = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[56])))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = bS
	V = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[57]))))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = V
	aT = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aT
	Fn10157(m, b+736, b+464, 244040, 5454168)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aV
	an = 2
	A = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[10]))))
	v = A * 12
	l = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[11])))
	ao = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[12])))
	if uint32(ao) <= uint32(l) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[11]))) = l + B
	ap = *(*int32)(unsafe.Add(a, _consts[13]))
	aq = 72
	*(*uint8)(unsafe.Add(a, uint32(ap+int32(uint32(l)>>4)))) = uint8(aq)
	i = l
f:
	C = 0
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	n = as + i
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = i + 16
	*(*int32)(unsafe.Add(a, uint32(n))) = C
	aW = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aX
	Fn10109(m, i, 0, b+448)
	a = m.M
	D = h + i
	*(*int32)(unsafe.Add(a, uint32(D))) = 2
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = -536561674073752
	E = 3
	Fn9120(m, b+704, E)
	a = m.M
	bT = *(*float64)(unsafe.Add(a, uint32(b)+704))
	f = h + base.I32_trunc_sat_f64_u(bT)
	bU = *(*float64)(unsafe.Add(a, uint32(b)+720))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = bU
	aY = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(aY)
	at = 49992
	*(*uint16)(unsafe.Add(a, uint32(f)+17)) = uint16(at)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = base.F64_convert_i32_u(i)
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = 4684027286465282048
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(E)
	F = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[58])))
	if F != 0 {
		goto g
	}
	au = Fn10115(m, 712184)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(au)
	W = 72
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = W
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a1
	Fn9394(m, b+640, b+432, 2470776, b+416)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
h:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	a7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a6
	Fn9876(m, b+768, b+400, b+384, b+368, b+352)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bV = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[59])))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = bV
	X = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[60]))))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = X
	ba = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ba
	Fn10157(m, b+640, b+336, 538136, 5454240)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bg
	bW = *(*float64)(unsafe.Add(a, uint32(l8)))
	ay = 3
	G = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(G<<1)+uint32(_consts[10]))))
	w = G * 12
	o = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[11])))
	az = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[12])))
	if uint32(az) <= uint32(o) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[11]))) = o + H
	aA = *(*int32)(unsafe.Add(a, _consts[13]))
	aB = 72
	*(*uint8)(unsafe.Add(a, uint32(aA+int32(uint32(o)>>4)))) = uint8(aB)
	g = o
j:
	I = 0
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	p = aD + g
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(p))) = I
	aE = 2
	J = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[10]))))
	x = J * 12
	q = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[11])))
	aF = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[12])))
	if uint32(aF) <= uint32(q) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[11]))) = q + K
	aG = *(*int32)(unsafe.Add(a, _consts[13]))
	aH = 72
	*(*uint8)(unsafe.Add(a, uint32(aG+int32(uint32(q)>>4)))) = uint8(aH)
	j = q
l:
	L = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[0]))
	r = aJ + j
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = j + 16
	*(*int32)(unsafe.Add(a, uint32(r))) = L
	bX = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[62])))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bX
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[63]))))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Y
	bh = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bh
	N = 0
	Fn10109(m, j, N, b+320)
	a = m.M
	bi = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bj
	O = 1
	Fn10109(m, j, O, b+304)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(j)
	Z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Z
	bk = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bk
	Fn10112(m, g, N, b+288)
	a = m.M
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = s
	aa = 4694380700269281280
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	Fn10112(m, g, O, b+272)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = s
	ab = 4694380906427711488
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = s
	Fn10112(m, g, 2, b+256)
	a = m.M
	P = 8
	Fn9120(m, b+672, P)
	a = m.M
	bY = *(*float64)(unsafe.Add(a, uint32(b)+672))
	c = h + base.I32_trunc_sat_f64_u(bY)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(U)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = bW
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+704))
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = bZ
	bl = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(bl)
	aK = 514
	*(*uint16)(unsafe.Add(a, uint32(c)+18)) = uint16(aK)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 33735496
	y = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = y
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = base.F64_convert_i32_u(g)
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 4684027286465282048
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = y
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = y
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(P)
	Q = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[64])))
	if Q != 0 {
		goto m
	}
	aL = Fn10115(m, 714088)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(aL)
	ac = 72
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ac
	bm = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bo
	Fn9394(m, b+640, b+240, 2472648, b+224)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
n:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bp
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = t
	bq = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bw
	Fn9933(m, b+688, b+208, b+192, b+176, b+160, b+144)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	b0 = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[65])))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = b0
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[66]))))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ad
	bx = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bx
	Fn10157(m, b+640, b+128, 6328, 5464680)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bz
	z = float64(0)
	ae = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if ae == 0 {
		u = z
		goto b
	}
	if ae != 7 {
		goto o
	}
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.I32_trunc_sat_f64_u(b1) == 0 {
		u = z
		goto b
	}
o:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bB
	Fn10157(m, b+720, b+112, 125304, 5464752)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if af == 0 {
		u = z
		goto b
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+720))
	u = base.F64_convert_i32_u(base.B2i32(af != 7) | base.B2i32(base.I32_trunc_sat_f64_u(b2) != 0))
b:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = u
	bC = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if bC&4294967167 != 67 {
		goto p
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bE
q:
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ag
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = k
	bH = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bH
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+640))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = 4694381868500385792
	R = b + 640
	Fn10143(m, R, 3, b+496)
	a = m.M
	ah = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	bI = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	Fn9876(m, R, b+80, b+64, b+48, b+32)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aS == 0 {
		goto r
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bP
	Fn10004(m, l0, b+16, b)
	a = m.M
s:
	m.G0 = b + 2832
	return
a:
	return
e:
	ar = Fn10019(m, B, 72)
	a = m.M
	i = ar
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(F)
	goto h
i:
	aC = Fn10019(m, H, 72)
	a = m.M
	g = aC
	goto j
k:
	aI = Fn10019(m, K, 72)
	a = m.M
	j = aI
	goto l
m:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(Q)
	goto n
p:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bG
	Fn9072(m, b+640, b+96)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto q
r:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bR
	goto s
}
func Fn6670(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ae, b, af, ag, v, c, d, ah, e, n, ai, w, x, y, aj, ak int32
	var al, am, an, ao, z, o, ap, aq, ar, A, f, as, g, p, at, B int32
	var C, D, au, av, aw, ax, E, h, ay, i, q, az, F, G, H, aA int32
	var aB, I, j, aC, k, r, aD, J, K, L, aE, aF, aG, aH int32
	var l, aI, aJ, aK, aL, aM, aN, N, O, aO, aP, aQ, aR, aS, aT, aU int64
	var aV, aW, aX, s, aY, P, aZ, a0, a1, a2, a3, a4, a5, a6, Q, a7 int64
	var a8, a9, ba, bb, bc, bd, be, bf, R, S, bg, bh, bi, bj, T, bk int64
	var bl, bm, bn, bo, bp, bq, br, t, u, U, V, bs, bt, bu, bv, bw int64
	var bx, by, bz, bA, bB, bC, bD, W, X, bE, bF, bG, bH, bI, bJ, Y int64
	var bK, bL, Z, aa, ab, bM, bN, ac, ad, bO, bP, bQ, bR float64
	ae = m.G0
	b = ae - 2592
	m.G0 = b
	if 33030144 <= uint32(b+544) {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(af-(b+544)) < 131073 {
		goto e
	}
	Fn8678(m, b+544)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
e:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = l
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aJ
	v = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bK = *(*float64)(unsafe.Add(a, uint32(l2)))
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aK == 7 {
		goto k
	}
	d = v
l:
	if d == 0 {
		e = v
		goto m
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = ah
m:
	if e == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[67])))
	if int32(uint32(n)>>16) != e {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	w = c + ai
	x = n & 65535
	y = x << 3
	aL = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aL
	bL = *(*float64)(unsafe.Add(a, uint32(w+y+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bL
n:
	N = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = N
	aO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aP
	Fn10157(m, b+480, b+400, 97528, 3876360)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aR
	al = Fn10129(m, b+384, 108800, 14)
	a = m.M
	if al != 0 {
		goto o
	}
	aS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aT
	Fn10157(m, b+464, b+368, 97528, 3876432)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aV
	an = Fn10129(m, b+352, 108368, 17)
	a = m.M
	if an == 0 {
		goto b
	}
o:
	aW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aX
	Fn10157(m, b+448, b+336, 127912, 3876504)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = s
	aY = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aY
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	Z = *(*float64)(unsafe.Add(a, uint32(l3)))
	aa = *(*float64)(unsafe.Add(a, uint32(b)+464))
	if s != 1 {
		goto p
	}
	if P != 1 {
		goto b
	}
	if base.F64_ne(aa, Z) != 0 {
		goto b
	}
c:
	ab = float64(246704)
q:
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = ab
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	bb = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a9
	Fn9870(m, b+448, b+256, b+240, b+224)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	A = 0
	bM = *(*float64)(unsafe.Add(a, uint32(l2)))
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bc == 7 {
		goto r
	}
	f = A
s:
	if f == 0 {
		g = A
		goto t
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = as
t:
	if g == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[68])))
	if int32(uint32(p)>>16) != g {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	B = c + at
	C = p & 65535
	D = C << 3
	bd = int64(*(*uint8)(unsafe.Add(a, uint32(B+C+D&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bd
	bN = *(*float64)(unsafe.Add(a, uint32(B+D+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bN
u:
	R = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = R
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bh
	Fn9881(m, b+448, b+192, b+176)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bj
	Fn10157(m, b+528, b+160, 128088, 3876648)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if 1 < uint64(T+-1) {
		goto v
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+528))
	ad = float64(0)
	if base.F64_gt(ac, ad)|base.F64_lt(ac, ad) == 1 {
		goto h
	}
d:
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bv
	I = 0
	bQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	bw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bw == 7 {
		goto w
	}
	j = I
x:
	if j == 0 {
		k = I
		goto y
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = aC
y:
	if k == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[69])))
	if int32(uint32(r)>>16) != k {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	J = c + aD
	K = r & 65535
	L = K << 3
	bx = int64(*(*uint8)(unsafe.Add(a, uint32(J+K+L&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bx
	bR = *(*float64)(unsafe.Add(a, uint32(J+L+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bR
z:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bD
	Fn10157(m, b+448, b+48, 127912, 3876864)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = X
	bE = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = X
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bG
	Fn9870(m, b+448, b+32, b+16, b)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aH == 0 {
		goto A
	}
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bJ
B:
	m.G0 = b + 2592
	return
a:
	return
k:
	d = base.I32_trunc_sat_f64_u(bK)
	goto l
f:
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aN
	Fn9162(m, b+448, b+416, 241168, 3876288)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto n
b:
	ab = float64(243512)
	goto q
p:
	z = base.I32_wrap_i64(P)
	o = base.I32_wrap_i64(s)
	if o&-129 != 67 {
		goto C
	}
	if z&-129 == 67 {
		goto D
	}
C:
	if o != z {
		goto b
	}
	if o != 4 {
		goto E
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a2
	ap = Fn10146(m, b+320, b+304)
	a = m.M
	if ap == 0 {
		goto c
	}
	goto b
D:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a6
	aq = Fn10130(m, b+288, b+272)
	a = m.M
	if aq != 0 {
		goto c
	}
	goto b
E:
	if base.I32_trunc_sat_f64_u(aa) == base.I32_trunc_sat_f64_u(Z) {
		goto c
	}
	goto b
r:
	f = base.I32_trunc_sat_f64_u(bM)
	goto s
g:
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bf
	Fn9162(m, b+448, b+208, 444040, 3876576)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto u
h:
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bn
	E = 0
	bO = *(*float64)(unsafe.Add(a, uint32(l2)))
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bo == 7 {
		goto F
	}
	h = E
G:
	if h == 0 {
		i = E
		goto H
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = ay
H:
	if i == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[70])))
	if int32(uint32(q)>>16) != i {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	F = c + az
	G = q & 65535
	H = G << 3
	bp = int64(*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bp
	bP = *(*float64)(unsafe.Add(a, uint32(F+H+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bP
I:
	t = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = t
	U = 4634063279075885056
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = U
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = U
	Fn9870(m, b+448, b+112, b+96, b+80)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto d
v:
	if T == 0 {
		goto d
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bl
	ax = Fn10003(m, b+144)
	a = m.M
	if ax == 0 {
		goto d
	}
	goto h
F:
	h = base.I32_trunc_sat_f64_u(bO)
	goto G
j:
	bq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = br
	Fn9162(m, b+448, b+128, 444056, 3876720)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto I
w:
	j = base.I32_trunc_sat_f64_u(bQ)
	goto x
i:
	by = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bz
	Fn9162(m, b+448, b+64, 443768, 3876792)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto z
A:
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y
	goto B
}
func Fn7042(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ao, b, ap, aq, ar, as, d, x, n, y, z, r, A, k, s, B int32
	var at, au, C, av, aw, ax, D, e, ay, az, aA, E, aB, aC, aD, aE int32
	var o, aF, aG, F, aH, aI, t, aJ, G, p, aK, aL, aM, H, q, I int32
	var J, u, aN, aO, l, K, L, aP, aQ, aR, N, O, P, Q, R, aS int32
	var S, T, aT, aU, U, V, aV int32
	var j, aW, aX, f, aY, v, W, aZ, a0, g, a1, X, a2, a3, h, a4 int64
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, Y, Z, bh, aa int64
	var ab, bi, bj, ac, ad, bk, bl, ae, bm, bn, bo, af, bp, bq, br, bs int64
	var bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI int64
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, ag int64
	var bS, bT, bU, ah, bV, c, ai, aj, bW, bX, ak, al, bY, bZ, i, b0 float64
	var b1, am, w, an float64
	ao = m.G0
	b = ao - 2560
	m.G0 = b
	if 33030144 <= uint32(b+496) {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(ap-(b+496)) < 131073 {
		goto i
	}
	Fn8678(m, b+496)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
i:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = j
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aX
	Fn9551(m, b+2544, b+384)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	bS = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	x = base.I32_trunc_sat_f64_u(bS)
	n = d + x
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if y < 1 {
		goto p
	}
	bT = *(*float64)(unsafe.Add(a, uint32(l2)))
	z = base.I32_trunc_sat_f64_u(bT)
	r = d + z
	A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	k = as
	s = d
	B = y
q:
	if uint32(B) <= uint32(k) {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(at) <= uint32(k) {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(n)+4))
	f = *(*int64)(unsafe.Add(a, uint32(s+au)))
	if f == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(f) {
		goto r
	}
	c = base.F64_reinterpret_i64(f)
	g = 1
j:
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = g
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a1
	Fn7041(m, b+2544, b+352)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	if 1 < uint64(X+-1) {
		goto s
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	aj = float64(0)
	if base.F64_gt(ai, aj)|base.F64_lt(ai, aj) != 1 {
		goto d
	}
b:
	U = k + 1
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if U < V {
		k = U
		s = s + 8
		B = V
		goto q
	}
p:
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(l0))) = ag
	m.G0 = b + 2560
	return
a:
	return
t:
	Fn10017(m, 42, 96824)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(x)
	W = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = W
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aZ
	Fn9424(m, b+2544, b+368, k)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	bV = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	c = bV
	g = a0
	goto j
r:
	if f&4398046511104 == 0 {
		goto u
	}
	C = b + 2544
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(C))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	bU = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	ah = bU
	v = aY
v:
	if base.I32_wrap_i64(v) != 0 {
		c = ah
		g = v
		goto j
	}
	goto c
u:
	ah = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	v = int64(uint64(f)>>43) & 255
	goto v
d:
	if A != 72 {
		goto w
	}
	if g != 1 {
		goto e
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto k
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto k
	}
	e = base.I32_trunc_sat_f64_u(c)
x:
	if 2147483646 < uint32(e) {
		goto l
	}
	if base.F64_ne(c, base.F64_convert_i32_u(e)) != 0 {
		goto l
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(ay) <= uint32(e) {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(az) <= uint32(e) {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(r)+4))
	h = *(*int64)(unsafe.Add(a, uint32(d+aA+e<<3)))
	if h == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(h) {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = h
g:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = Z
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bh
	aa = Z & 4294967295
	if aa != 0 {
		ac = aa
		goto z
	}
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(z)
	ab = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ab
	bi = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bi
	Fn9424(m, b+464, b+224, e)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bj = int64(*(*uint32)(unsafe.Add(a, uint32(b)+472)))
	ac = bj
z:
	bX = *(*float64)(unsafe.Add(a, uint32(b)+464))
	ad = ac
	ak = bX
A:
	if base.I32_wrap_i64(ad) != 6 {
		goto b
	}
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bl
	Fn9120(m, b+448, 2)
	a = m.M
	al = *(*float64)(unsafe.Add(a, uint32(b)+448))
	o = d + base.I32_trunc_sat_f64_u(al)
	aF = 6
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(aF)
	*(*float64)(unsafe.Add(a, uint32(o)+24)) = ak
	aG = 1
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(aG)
	F = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[71])))
	if F != 0 {
		goto B
	}
	aH = Fn10115(m, 429808)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(aH)
	ae = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ae
	bm = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bo
	Fn9394(m, b+2544, b+208, 2252904, b+192)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
C:
	af = int64(*(*uint32)(unsafe.Add(a, uint32(b)+472)))
	if base.I32_wrap_i64(g) != 1 {
		goto D
	}
	t = base.I32_wrap_i64(af)
	if t == 72 {
		goto E
	}
	if t == 81 {
		goto F
	}
	if t != 0 {
		goto G
	}
	Fn10017(m, 42, 96824)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if X == 0 {
		goto d
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a3
	ax = Fn10003(m, b+336)
	a = m.M
	if ax != 0 {
		goto b
	}
	goto d
f:
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = Y
	goto g
h:
	bg = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2552)))
	bW = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	ad = bg
	ak = bW
	goto A
e:
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bf
	Fn9878(m, b+2544, b+288, b+272)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto h
w:
	if A&-129 != 67 {
		goto e
	}
	if g != 1 {
		goto e
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bb
	Fn9060(m, b+2544, b+320, b+304)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto h
k:
	if base.F64_gt(c, float64(0)) != 0 {
		goto H
	}
	D = 0
I:
	e = D
	goto x
H:
	D = -1
	goto I
l:
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a7
	Fn9878(m, b+2544, b+256, b+240)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto h
y:
	if h&4398046511104 != 0 {
		E = b + 2544
		*(*int64)(unsafe.Add(a, uint32(E)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(E))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto g
B:
	*(*uint16)(unsafe.Add(a, uint32(o)+6)) = uint16(F)
	goto C
D:
	if af == 0 {
		goto t
	}
	bM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bR
	Fn9292(m, b+2544, b+176, b+160, b+144)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
G:
	bG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b))) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bL
	Fn9292(m, b+2544, b+32, b+16, b)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
F:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if bx == 1 {
		i = al
		goto J
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if aL != 1 {
		goto K
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = bz
L:
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	i = bZ
J:
	if base.F64_gt(c, float64(-1)) == 0 {
		goto m
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto m
	}
	q = base.I32_trunc_sat_f64_u(c)
M:
	if base.F64_ne(c, base.F64_convert_i32_u(q)) != 0 {
		goto b
	}
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+464))
	I = d + base.I32_trunc_sat_f64_u(b0)
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J != -1 {
		R = J
		goto N
	}
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bD
	u = b + 112
	aN = 0
	aO = m.G0
	l = aO - 16
	m.G0 = l
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	b1 = *(*float64)(unsafe.Add(a, uint32(u)))
	L = K + base.I32_trunc_sat_f64_u(b1)
	aP = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(L)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(aP-aQ+K)))
	if aR&2147483647 == 2147483646 {
		Q = aN
		goto O
	}
	bE = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(l))) = bF
	N = Fn9061(m, l)
	a = m.M
	O = 0
	if O < N {
		goto P
	}
	P = O
Q:
	Q = P
O:
	m.G0 = l + 16
	R = Q
N:
	if uint32(R) <= uint32(q) {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto R
	}
	T = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
S:
	*(*uint8)(unsafe.Add(a, uint32(d+aS+q)+4)) = uint8(T)
	goto b
E:
	bY = *(*float64)(unsafe.Add(a, uint32(b)+464))
	if base.F64_gt(c, float64(-1)) == 0 {
		goto n
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto n
	}
	p = base.I32_trunc_sat_f64_u(c)
T:
	if 2147483646 < uint32(p) {
		goto o
	}
	if base.F64_ne(c, base.F64_convert_i32_u(p)) != 0 {
		goto o
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bq
	Fn10112(m, base.I32_trunc_sat_f64_u(bY), p, b+48)
	a = m.M
	goto b
n:
	if base.F64_gt(c, float64(0)) != 0 {
		goto U
	}
	G = 0
V:
	p = G
	goto T
U:
	G = -1
	goto V
o:
	br = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bw
	Fn9292(m, b+2544, b+96, b+80, b+64)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
K:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bB
	Fn9062(m, b+2544, b+128)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto L
m:
	if base.F64_gt(c, float64(0)) != 0 {
		goto W
	}
	H = 0
X:
	q = H
	goto M
W:
	H = -1
	goto X
P:
	P = N
	goto Q
R:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		S = 0
		goto Y
	}
	am = float64(4.294967296e+09)
	w = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), am)), i)
	if base.F64_lt(w, float64(0)) != 0 {
		goto Z
	}
	an = w
aa:
	S = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(an))
Y:
	T = S
	goto S
Z:
	an = base.F64_add(w, am)
	goto aa
}
func Fn7411(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var K, b, L, N, O, d, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var c, h, am, an, ao, ap, aq, ar, as, i, at, au, av, aw, j, e int64
	var k, ax, ay, az, aA, l, aB, aC, f, n, aD, aE, aF, aG, aH, o int64
	var aI, aJ, aK, p, aL, aM, q, r, aN, aO, s, aP, aQ, aR, t, aS int64
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8 int64
	var a9, u, ba, bb, bc, v, w, x, y, bd, be, bf, bg, bh, bi, bj int64
	var z int64
	var bk, A, B, g, bl, bm, C, D, bn, bo, E, F, G, H, bp, I float64
	var J, bq, br float64
	K = m.G0
	b = K - 2880
	m.G0 = b
	if 33030144 <= uint32(b+832) {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(L-(b+832)) < 131073 {
		goto f
	}
	Fn8678(m, b+832)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
f:
	c = 0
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
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	d = O + l1
	h = int64(*(*uint8)(unsafe.Add(a, uint32(d)+208)))
	bk = *(*float64)(unsafe.Add(a, uint32(d)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = h
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = h
	Fn9878(m, b+784, b+560, b+544)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = as
	Fn9900(m, b+816, b+528, b+512)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if 1 < uint64(i+-1) {
		goto m
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+816))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) == 1 {
		goto g
	}
h:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
i:
	m.G0 = b + 2880
	return
a:
	return
g:
	g = base.F64_convert_i32_u(l1)
	av = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aw
	Fn10157(m, b+656, b+480, 3152, 4369416)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	bl = *(*float64)(unsafe.Add(a, uint32(b)+656))
	j = *(*int64)(unsafe.Add(a, uint32(b)+664))
	bm = *(*float64)(unsafe.Add(a, uint32(d)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = bm
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = bl
	k = int64(*(*uint8)(unsafe.Add(a, uint32(d)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = k
	ax = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = j
	Fn9876(m, b+640, b+464, b+448, b+432, b+416)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if 1 < uint64(l+-1) {
		goto n
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+640))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto j
	}
k:
	r = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(r+-1) {
		goto o
	}
	G = *(*float64)(unsafe.Add(a, uint32(l4)))
	H = float64(0)
	if base.F64_gt(G, H)|base.F64_lt(G, H) == 1 {
		goto l
	}
b:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b))) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bi
	Fn10157(m, b+656, b, 3152, 4369848)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	br = *(*float64)(unsafe.Add(a, uint32(b)+656))
	bj = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bj
	*(*float64)(unsafe.Add(a, uint32(l0))) = br
	goto i
m:
	if i == 0 {
		goto h
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = au
	R = Fn10003(m, b+496)
	a = m.M
	if R == 0 {
		goto h
	}
	goto g
p:
	Fn10017(m, 42, 96824)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 37
	bn = *(*float64)(unsafe.Add(a, uint32(d)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = bn
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = f
	n = int64(*(*uint8)(unsafe.Add(a, uint32(d)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f
	aD = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aH
	Fn9876(m, b+656, b+384, b+368, b+352, b+336)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 37
	bo = *(*float64)(unsafe.Add(a, uint32(d)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = bo
	o = int64(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = o
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	aK = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aI
	Fn9878(m, b+592, b+320, b+304)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if 1 < uint64(p+-1) {
		goto q
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+592))
	F = float64(0)
	if base.F64_gt(E, F)|base.F64_lt(E, F) != 1 {
		goto c
	}
	goto b
n:
	if l == 0 {
		goto k
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aC
	U = Fn10003(m, b+400)
	a = m.M
	if U == 0 {
		goto k
	}
	goto j
c:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto i
q:
	if p == 0 {
		goto c
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aM
	X = Fn10003(m, b+288)
	a = m.M
	if X != 0 {
		goto b
	}
	goto c
l:
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 37
	bp = *(*float64)(unsafe.Add(a, uint32(d)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = bp
	s = int64(*(*uint8)(unsafe.Add(a, uint32(d)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = s
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	aR = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aP
	Fn9878(m, b+576, b+256, b+240)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if 1 < uint64(t+-1) {
		goto r
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+576))
	J = float64(0)
	if base.F64_gt(I, J)|base.F64_lt(I, J) == 1 {
		goto d
	}
e:
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 37
	bq = *(*float64)(unsafe.Add(a, uint32(d)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = bq
	u = int64(*(*uint8)(unsafe.Add(a, uint32(d)+176)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = u
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	Fn9878(m, b+656, b+96, b+80)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	Fn10157(m, b+720, b+64, 488048, 4369776)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	bd = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bg
	Fn9870(m, b+656, b+48, b+32, b+16)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
o:
	if r == 0 {
		goto b
	}
	aN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aO
	Y = Fn10003(m, b+272)
	a = m.M
	if Y == 0 {
		goto b
	}
	goto l
d:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aV
	Fn10157(m, b+736, b+208, 3152, 4369488)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aX
	aY = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aY
	aZ = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aZ
	Fn10157(m, b+704, b+192, 48232, 4369560)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a1
	Fn10157(m, b+688, b+176, 488616, 4369632)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a5
	Fn9881(m, b+672, b+160, b+144)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+728))
	if af == 0 {
		goto p
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a9
	Fn9166(m, b+656, b+128, 488616, b+112, 4369704, 1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto e
r:
	if t == 0 {
		goto e
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aT
	aa = Fn10003(m, b+224)
	a = m.M
	if aa == 0 {
		goto e
	}
	goto d
	goto d
}
func Fn7673(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var au, b, av, aw, C, c, i, ax, j, t, ay, D, E, F, az, G int32
	var aA, aB, H, I, J, k, aC, l, u, aD, K, L, N, aE, O, n int32
	var aF, o, v, aG, P, Q, R, aH, aI, aJ, aK, aL, S, T, U, p int32
	var aM, q, w, aN, V, W, X, aO, Y, aP, Z, r, aQ, s, x, aR int32
	var aa, ab, ac, aS, aT, aU, aV int32
	var d, aW, aX, aY, aZ, a0, g, ad, ae, af, a1, a2, a3, a4, a5, a6 int64
	var a7, a8, a9, ba, bb, bc, bd, be, bf, ag, ah, bg, bh, bi, bj, bk int64
	var bl, bm, bn, bo, h, ai, bp, bq, br, bs, bt, aj, ak, bu, bv, bw int64
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, al int64
	var bK, y, bL, bM, e, am, z, an, A, bN, bO, bP, bQ, bR, f, ao float64
	var B, ap, aq, ar, as, bS, at, bT, bU float64
	au = m.G0
	b = au - 2576
	m.G0 = b
	if 33030144 <= uint32(b+496) {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(av-(b+496)) < 131073 {
		goto c
	}
	Fn8678(m, b+496)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
c:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	C = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bK = *(*float64)(unsafe.Add(a, uint32(l1)))
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aW == 7 {
		goto k
	}
	i = C
l:
	if i == 0 {
		j = C
		goto m
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = ax
m:
	if j == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[73])))
	if int32(uint32(t)>>16) != j {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	D = c + ay
	E = t & 65535
	F = E << 3
	aX = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	G = D + F + t&65528 + 8
	g = aX
n:
	y = *(*float64)(unsafe.Add(a, uint32(G)))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = g
	ad = g & 4294967295
	if ad != 4 {
		goto o
	}
	ae = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ae
	af = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = af
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = af
	Fn9070(m, b+2560, 6, b+304, b+288)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bL = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	A = bL
p:
	if base.F64_eq(A, float64(0)) != 0 {
		goto q
	}
	if base.F64_ne(A, float64(1)) != 0 {
		goto b
	}
	J = 0
	bN = *(*float64)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a5 == 7 {
		goto r
	}
	k = J
s:
	if k == 0 {
		l = J
		goto t
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aC
t:
	if l == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[74])))
	if int32(uint32(u)>>16) != l {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	K = c + aD
	L = u & 65535
	N = L << 3
	a6 = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = a6
	bO = *(*float64)(unsafe.Add(a, uint32(K+N+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = bO
u:
	be = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bf
	if ad != 4 {
		goto v
	}
	ag = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ag
	ah = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ah
	bg = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ah
	Fn9070(m, b+2560, 6, b+240, b+224)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	aq = bQ
w:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 2
	ar = float64(0)
	if base.F64_gt(aq, ar) != 0 {
		goto x
	}
	as = ar
y:
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = as
	U = 0
	bS = *(*float64)(unsafe.Add(a, uint32(l1)))
	bk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bk == 7 {
		goto z
	}
	p = U
A:
	if p == 0 {
		q = U
		goto B
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = aM
B:
	if q == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[75])))
	if int32(uint32(w)>>16) != q {
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	V = c + aN
	W = w & 65535
	X = W << 3
	bl = int64(*(*uint8)(unsafe.Add(a, uint32(V+W+X&524224))))
	Y = V + X + w&65528 + 8
	h = bl
C:
	if h == 0 {
		goto D
	}
	at = *(*float64)(unsafe.Add(a, uint32(Y)))
	if h != 7 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(at) != 0 {
		goto g
	}
D:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ai
E:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bF = *(*int64)(unsafe.Add(a, uint32(l1)))
	bG = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bE
	Fn9876(m, b+2560, b+80, b+64, b+48, b+32)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
b:
	al = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(l0))) = al
	m.G0 = b + 2576
	return
a:
	return
k:
	i = base.I32_trunc_sat_f64_u(bK)
	goto l
d:
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aZ
	Fn9162(m, b+2560, b+336, 445048, 4019928)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	G = b + 2560
	g = a0
	goto n
o:
	if g == 1 {
		e = y
		goto F
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a4
	Fn9067(m, b+2560, b+320)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bM = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	e = bM
F:
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto G
	}
	I = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
H:
	A = base.F64_convert_i32_u(I & 3)
	goto p
G:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		H = 0
		goto I
	}
	am = float64(4.294967296e+09)
	z = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), am)), e)
	if base.F64_lt(z, float64(0)) != 0 {
		goto J
	}
	an = z
K:
	H = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(an))
I:
	I = H
	goto H
J:
	an = base.F64_add(z, am)
	goto K
L:
	Fn10017(m, 42, 96824)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bd
	Fn9162(m, b+2560, b+272, 445000, 4020072)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto u
q:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aE == 0 {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = 4617315517961601024
	O = 0
	bP = *(*float64)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a7 == 7 {
		goto M
	}
	n = O
N:
	if n == 0 {
		o = O
		goto O
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = aF
O:
	if o == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[76])))
	if int32(uint32(v)>>16) != o {
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	P = c + aG
	Q = v & 65535
	R = Q << 3
	*(*int64)(unsafe.Add(a, uint32(P+R+v&65528)+8)) = 4617315517961601024
	aH = 1
	*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))) = uint8(aH)
	goto b
r:
	k = base.I32_trunc_sat_f64_u(bN)
	goto s
M:
	n = base.I32_trunc_sat_f64_u(bP)
	goto N
h:
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b))) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bb
	Fn9166(m, b+2560, b+16, 445048, b, 4020000, 1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
v:
	if g == 1 {
		f = y
		goto P
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bj
	Fn9067(m, b+2560, b+256)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bR = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	f = bR
P:
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto Q
	}
	T = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
R:
	aq = base.F64_convert_i32_u(T & 4)
	goto w
Q:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		S = 0
		goto S
	}
	ao = float64(4.294967296e+09)
	B = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), ao)), f)
	if base.F64_lt(B, float64(0)) != 0 {
		goto T
	}
	ap = B
U:
	S = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ap))
S:
	T = S
	goto R
T:
	ap = base.F64_add(B, ao)
	goto U
x:
	as = float64(1)
	goto y
z:
	p = base.I32_trunc_sat_f64_u(bS)
	goto A
f:
	bm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bn
	Fn9162(m, b+2560, b+208, 443848, 4020144)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	Y = b + 2560
	h = bo
	goto C
g:
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	bp = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bp
	Fn10157(m, b+400, b+192, 443864, 4020216)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	Z = 0
	bT = *(*float64)(unsafe.Add(a, uint32(l1)))
	bq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bq == 7 {
		goto V
	}
	r = Z
W:
	if r == 0 {
		s = Z
		goto X
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = aQ
X:
	if s == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[77])))
	if int32(uint32(x)>>16) != s {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	aa = c + aR
	ab = x & 65535
	ac = ab << 3
	br = int64(*(*uint8)(unsafe.Add(a, uint32(aa+ab+ac&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = br
	bU = *(*float64)(unsafe.Add(a, uint32(aa+ac+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = bU
j:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ak
	bu = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ak
	by = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bB
	Fn9933(m, b+432, b+160, b+144, b+128, b+112, b+96)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto E
V:
	r = base.I32_trunc_sat_f64_u(bT)
	goto W
i:
	bs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bt
	Fn9162(m, b+2560, b+176, 450648, 4020288)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn7910(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aq, b, ar, as, C, c, k, at, l, p, au, D, E, F, av, aw int32
	var ax, ay, az, q, G, n, aA, o, r, aB, H, I, J, aC, K, L int32
	var e, N, s, aD, aE, aF, O, aG, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var P, Q, R, aP, aQ, S, T, aR int32
	var i, aS, aT, aU, aV, U, aW, aX, aY, V, W, X, aZ, a0, a1, a2 int64
	var a3, a4, a5, a6, Y, a7, f, a8, t, u, Z, a9, ba, bb, bc, bd int64
	var be, bf, bg, bh, bi, bj, bk, bl, v, w, bm, bn, bo, bp, g, bq int64
	var aa, ab, br, bs, bt, bu, bv, bw, ac, ad, bx, by, bz, bA, bB, bC int64
	var bD, bE, bF, bG, bH, ae, d, bI, bJ, bK, bL, af, x, ag, ah, ai float64
	var bM, j, aj, y, ak, al, z, am, bN, bO, h, an, A, ao, B, ap float64
	_ = aM
	aq = m.G0
	b = aq - 2528
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(ar-(b+480)) < 131073 {
		goto d
	}
	Fn8678(m, b+480)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
d:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = i
	C = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bD = *(*float64)(unsafe.Add(a, uint32(l1)))
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aS == 7 {
		goto k
	}
	k = C
l:
	if k == 0 {
		l = C
		goto m
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = at
m:
	if l == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[78])))
	if int32(uint32(p)>>16) != l {
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	D = c + au
	E = p & 65535
	F = E << 3
	aT = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aT
	bE = *(*float64)(unsafe.Add(a, uint32(D+F+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = bE
n:
	U = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = U
	aW = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aW
	if base.I32_wrap_i64(U) != 72 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
	bF = *(*float64)(unsafe.Add(a, uint32(b)+464))
	aw = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bF))))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(aw)
	q = b + 448
f:
	bH = *(*float64)(unsafe.Add(a, uint32(q)))
	ae = base.F64_add(bH, float64(-1))
p:
	d = ae
q:
	G = 0
	bI = *(*float64)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a3 == 7 {
		goto r
	}
	n = G
s:
	if n == 0 {
		o = G
		goto t
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = aA
t:
	if o == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+2987160+o<<2&28)))
	if int32(uint32(r)>>16) != o {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	H = c + aB
	I = r & 65535
	J = I << 3
	a4 = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a4
	bJ = *(*float64)(unsafe.Add(a, uint32(H+J+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = bJ
u:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = Y
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = d
	K = base.I32_wrap_i64(Y)
	if K != 72 {
		goto v
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto h
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto h
	}
	e = base.I32_trunc_sat_f64_u(d)
w:
	if 2147483646 < uint32(e) {
		goto i
	}
	if base.F64_ne(d, base.F64_convert_i32_u(e)) != 0 {
		goto i
	}
	bK = *(*float64)(unsafe.Add(a, uint32(b)+464))
	N = base.I32_trunc_sat_f64_u(bK)
	s = c + N
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(aD) <= uint32(e) {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(aE) <= uint32(e) {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(s)+4))
	f = *(*int64)(unsafe.Add(a, uint32(c+aF+e<<3)))
	if f == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(f) {
		goto x
	}
	u = 1
	x = base.F64_reinterpret_i64(f)
y:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = x
	w = u
	ah = x
z:
	if w != 7 {
		goto A
	}
	if base.I32_trunc_sat_f64_u(ah) == 0 {
		goto j
	}
A:
	if base.I32_wrap_i64(w) != 9 {
		goto B
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bn
	Fn8798(m, b+400, b+96)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
C:
	g = *(*int64)(unsafe.Add(a, uint32(b)+408))
	ai = *(*float64)(unsafe.Add(a, uint32(b)+400))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = g
	bq = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bq
	aM = base.B2i32(base.I32_wrap_i64(g) != 4)
	if base.I32_wrap_i64(g) != 4 {
		goto D
	}
	aa = 4655327833957072896
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aa
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ab
	br = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ab
	Fn9070(m, b+400, 6, b+64, b+48)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bu
	bM = *(*float64)(unsafe.Add(a, uint32(b)+448))
	z = bM
E:
	am = float64(0)
	if base.F64_gt(z, am)|base.F64_lt(z, am) != 1 {
		goto F
	}
	if base.I32_wrap_i64(g) != 4 {
		goto G
	}
	ac = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ac
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ad
	bx = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = by
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	Fn9070(m, b+400, 6, b+16, b)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bN = *(*float64)(unsafe.Add(a, uint32(b)+400))
	B = bN
H:
	ap = float64(0)
	if base.F64_gt(B, ap)|base.F64_lt(B, ap) == 0 {
		goto I
	}
F:
	d = base.F64_add(d, float64(-1))
	goto q
a:
	return
k:
	k = base.I32_trunc_sat_f64_u(bD)
	goto l
e:
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aV
	Fn9162(m, b+400, b+320, 261336, 2987088)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto n
o:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aY
	Fn9872(m, b+448, b+304)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if base.I32_wrap_i64(V) != 4 {
		goto J
	}
	W = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = W
	X = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = X
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = X
	Fn9070(m, b+400, 1, b+272, b+256)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bG = *(*float64)(unsafe.Add(a, uint32(b)+400))
	ae = bG
	goto p
J:
	if V == 1 {
		q = b + 448
		goto f
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a2
	Fn9067(m, b+400, b+288)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	q = b + 400
	goto f
I:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bC
	m.G0 = b + 2528
	return
K:
	Fn10017(m, 42, 96968)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	n = base.I32_trunc_sat_f64_u(bI)
	goto s
g:
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a6
	Fn9162(m, b+400, b+240, 261336, 2987160)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto u
j:
	goto K
c:
	v = *(*int64)(unsafe.Add(a, uint32(b)+408))
	ag = *(*float64)(unsafe.Add(a, uint32(b)+400))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = v
	if v == 0 {
		goto j
	}
	w = v
	ah = ag
	goto z
v:
	if K&-129 != 67 {
		goto L
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bh
	Fn9060(m, b+400, b+192, b+176)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto c
h:
	if base.F64_gt(d, float64(0)) != 0 {
		goto M
	}
	L = 0
N:
	e = L
	goto w
M:
	L = -1
	goto N
i:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bd
	Fn9878(m, b+400, b+160, b+144)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto c
b:
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(N)
	Z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Z
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a9
	Fn9424(m, b+400, b+128, e)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto c
x:
	if f&4398046511104 == 0 {
		goto O
	}
	O = b + 400
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(O))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	bL = *(*float64)(unsafe.Add(a, uint32(b)+400))
	t = a8
	af = bL
P:
	if base.I32_wrap_i64(t) == 0 {
		goto b
	}
	u = t
	x = af
	goto y
O:
	t = int64(uint64(f)>>43) & 255
	af = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto P
L:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bl
	Fn9878(m, b+400, b+224, b+208)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto c
B:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bp
	Fn10157(m, b+400, b+112, 46304, 2987232)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto C
D:
	if g == 1 {
		P = b + 464
		goto Q
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bw
	Fn9067(m, b+400, b+80)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	P = b + 400
Q:
	j = *(*float64)(unsafe.Add(a, uint32(P)))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto R
	}
	R = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
S:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
	al = base.F64_convert_i32_u(R & 1731)
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = al
	z = al
	goto E
R:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		Q = 0
		goto T
	}
	aj = float64(4.294967296e+09)
	y = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), aj)), j)
	if base.F64_lt(y, float64(0)) != 0 {
		goto U
	}
	ak = y
V:
	Q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ak))
T:
	R = Q
	goto S
U:
	ak = base.F64_add(y, aj)
	goto V
G:
	if g == 1 {
		h = ai
		goto W
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bA
	Fn9067(m, b+400, b+32)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bO = *(*float64)(unsafe.Add(a, uint32(b)+400))
	h = bO
W:
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto X
	}
	T = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
Y:
	B = base.F64_convert_i32_u(T & 4)
	goto H
X:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		S = 0
		goto Z
	}
	an = float64(4.294967296e+09)
	A = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), an)), h)
	if base.F64_lt(A, float64(0)) != 0 {
		goto aa
	}
	ao = A
ab:
	S = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ao))
Z:
	T = S
	goto Y
aa:
	ao = base.F64_add(A, an)
	goto ab
}
func Fn8035(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Y, b, Z, aa, t, d, g, ab, h, o, ac, u, v, w, ad, ae int32
	var f, e, af, x, ag, i, p, ah, y, z, A, ai, aj, ak, al, j int32
	var q, am, B, C, D, an, ao, ap, aq, k, l, E, ar, as, at, au int32
	var n, r, av, F, G, H, aw, ax, ay, az, aA, aB int32
	var c, aC, aD, aE, aF, I, J, aG, aH, aI, aJ, aK, aL, aM, aN, K int64
	var L, aO, aP, aQ, aR, N, aS, aT, aU, aV, aW, O, aX, aY, aZ, a0 int64
	var a1, a2, a3, a4, a5, a6, a7, P, a8, a9, ba, bb, bc, bd, be, bf int64
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, Q, bu int64
	var bv, bw, bx, s, by, bz, bA, R int64
	var bB, bC, bD, bE, S, T, bF, bG, bH, U, V, W, X float64
	Y = m.G0
	b = Y - 2640
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(Z-(b+592)) < 131073 {
		goto d
	}
	Fn8678(m, b+592)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
d:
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
	t = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	bB = *(*float64)(unsafe.Add(a, uint32(l1)))
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aC == 7 {
		goto l
	}
	g = t
m:
	if g == 0 {
		h = t
		goto n
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(d+g)+6)))
	h = ab
n:
	if h == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(d+h<<2&28)+uint32(_consts[79])))
	if int32(uint32(o)>>16) != h {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d+g)+12))
	u = d + ac
	v = o & 65535
	w = v << 3
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(u+v+w&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aD
	bC = *(*float64)(unsafe.Add(a, uint32(u+w+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bC
o:
	I = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = I
	Fn10157(m, b+544, b+384, 268120, 4063272)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aH
	bD = *(*float64)(unsafe.Add(a, uint32(l1)))
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aI == 7 {
		goto p
	}
	f = 0
q:
	e = d + f
	af = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
f:
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aK
	x = 0
	if f == x {
		i = x
		goto r
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	i = ag
r:
	if i == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(d+4063416+i<<2&28)))
	if int32(uint32(p)>>16) != i {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)+12))
	y = d + ah
	z = p & 65535
	A = z << 3
	aL = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aL
	bE = *(*float64)(unsafe.Add(a, uint32(y+A+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bE
s:
	K = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = K
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aP = *(*int64)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aO
	Fn9870(m, b+448, b+352, b+336, b+320)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if 1 < uint64(N+-1) {
		goto t
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+448))
	T = float64(0)
	if base.F64_gt(S, T)|base.F64_lt(S, T) == 1 {
		goto h
	}
b:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	m.G0 = b + 2640
	return
a:
	return
l:
	g = base.I32_trunc_sat_f64_u(bB)
	goto m
e:
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aF
	Fn9162(m, b+464, b+400, 430584, 4063200)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto o
p:
	f = base.I32_trunc_sat_f64_u(bD)
	goto q
g:
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aN
	Fn9162(m, b+464, b+368, 455280, 4063416)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto s
h:
	if f != 0 {
		goto u
	}
	j = 0
v:
	if j == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(d+4063488+j<<2&28)))
	if int32(uint32(q)>>16) != j {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)+12))
	B = d + am
	C = q & 65535
	D = C << 3
	aU = int64(*(*uint8)(unsafe.Add(a, uint32(B+C+D&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aU
	bF = *(*float64)(unsafe.Add(a, uint32(B+D+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bF
w:
	O = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = O
	aX = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aX
	if base.I32_wrap_i64(O) != 72 {
		goto x
	}
	bG = *(*float64)(unsafe.Add(a, uint32(b)+512))
	ao = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(bG))+12))
	if ao == 0 {
		goto y
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aZ
	Fn10157(m, b+496, b+208, 111680, 4063560)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a5
	Fn9870(m, b+464, b+192, b+176, b+160)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
j:
	if f != 0 {
		goto z
	}
	n = 0
A:
	if n == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(d+4063632+n<<2&28)))
	if int32(uint32(r)>>16) != n {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)+12))
	F = d + av
	G = r & 65535
	H = G << 3
	bj = int64(*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bj
	bH = *(*float64)(unsafe.Add(a, uint32(F+H+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bH
B:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bp
	Fn10157(m, b+528, b+80, 430584, 4063704)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bt
	Fn9889(m, b+416, b+64, b+48)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(Q+-1) {
		goto C
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+416))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) != 1 {
		goto c
	}
	goto b
t:
	if N == 0 {
		goto b
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aT
	ak = Fn10003(m, b+304)
	a = m.M
	if ak == 0 {
		goto b
	}
	goto h
u:
	al = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	j = al
	goto v
i:
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aW
	Fn9162(m, b+464, b+288, 455248, 4063488)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto w
x:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bc
	Fn10157(m, b+480, b+272, 111680, 6229392)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bi
	Fn9870(m, b+464, b+256, b+240, b+224)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto j
y:
	k = Fn10049(m, af, 72)
	a = m.M
	l = d + k
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = k + 16
	E = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a7
	Fn10109(m, k, E, b+144)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(k)
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = P
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ba
	Fn9301(m, b+464, b+128, b+112)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto j
z:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	n = au
	goto A
k:
	bk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bl
	Fn9162(m, b+464, b+96, 455176, 4063632)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto B
c:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bx
	Fn10157(m, b+560, b+16, 317016, 4063344)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = s
	by = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = by
	if 1 < uint64(s+-1) {
		goto D
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+560))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) == 1 {
		goto f
	}
	goto b
C:
	if Q == 0 {
		goto c
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bv
	az = Fn10003(m, b+32)
	a = m.M
	if az != 0 {
		goto b
	}
	goto c
D:
	if s == 0 {
		goto b
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b))) = bA
	aB = Fn10003(m, b)
	a = m.M
	if aB != 0 {
		goto f
	}
	goto b
	goto b
}
func Fn8111(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Q, b, R, S, s, d, e, T, f, n, U, t, u, v, V, W int32
	var X, Y, Z, aa, ab, ac, ad, g, h, w, ae, af, ag, ah, ai, x int32
	var i, aj, j, o, ak, y, z, A, al, am, B, k, an, l, p, ao int32
	var C, D, E, ap, aq, ar, as, at, au, av int32
	var c, aw, ax, ay, az, F, aA, G, H, aB, aC, aD, aE, aF, aG, aH int64
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, I, aR, aS, aT, aU, aV, J int64
	var K, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int64
	var bb, q, r, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, L, bm, bn int64
	var bo, N, O, bp, bq, br, bs, bt, bu, bv, bw, bx, by, P int64
	var bz, bA, bB, bC, bD, bE, bF, bG float64
	Q = m.G0
	b = Q - 2752
	m.G0 = b
	if 33030144 <= uint32(b+704) {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(R-(b+704)) < 131073 {
		goto c
	}
	Fn8678(m, b+704)
	a = m.M
	S = m.ExcPending
	if S != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	s = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	bz = *(*float64)(unsafe.Add(a, uint32(l1)))
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aw == 7 {
		goto g
	}
	e = s
h:
	if e == 0 {
		f = s
		goto i
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = T
i:
	if f == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[80])))
	if int32(uint32(n)>>16) != f {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	t = d + U
	u = n & 65535
	v = u << 3
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(t+u+v&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ax
	bA = *(*float64)(unsafe.Add(a, uint32(t+v+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bA
j:
	F = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = F
	aA = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aA
	if base.I32_wrap_i64(F) != 72 {
		goto k
	}
	bB = *(*float64)(unsafe.Add(a, uint32(b)+688))
	W = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(bB))+12))
	if W == 0 {
		goto l
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = G
	Fn10157(m, b+624, b+368, 111680, 6032904)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aC
	Fn10157(m, b+608, b+352, 268120, 6032976)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aE
	Fn10157(m, b+592, b+336, 111736, 6033048)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aK
	Fn9870(m, b+656, b+320, b+304, b+288)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
m:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aV
n:
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = a7
	x = 0
	bC = *(*float64)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a8 == 7 {
		goto o
	}
	i = x
p:
	if i == 0 {
		j = x
		goto q
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(d+i)+6)))
	j = aj
q:
	if j == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(d+j<<2&28)+uint32(_consts[81])))
	if int32(uint32(o)>>16) != j {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d+i)+12))
	y = d + ak
	z = o & 65535
	A = z << 3
	a9 = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a9
	bD = *(*float64)(unsafe.Add(a, uint32(y+A+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bD
r:
	q = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = r
	bc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bh
	Fn9876(m, b+512, b+176, b+160, b+144, b+128)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	B = 0
	bE = *(*float64)(unsafe.Add(a, uint32(l1)))
	bi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bi == 7 {
		goto s
	}
	k = B
t:
	if k == 0 {
		l = B
		goto u
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(d+k)+6)))
	l = an
u:
	if l == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(d+l<<2&28)+uint32(_consts[82])))
	if int32(uint32(p)>>16) != l {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d+k)+12))
	C = d + ao
	D = p & 65535
	E = D << 3
	bj = int64(*(*uint8)(unsafe.Add(a, uint32(C+D+E&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bj
	bF = *(*float64)(unsafe.Add(a, uint32(C+E+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bF
v:
	L = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = L
	bm = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bm
	if base.I32_wrap_i64(L) != 72 {
		goto w
	}
	bG = *(*float64)(unsafe.Add(a, uint32(b)+688))
	aq = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(bG))+12))
	if aq == 0 {
		goto x
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bo
	Fn10157(m, b+512, b+48, 212544, 6033408)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	bp = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bq
	Fn9881(m, b+512, b+32, b+16)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
b:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	m.G0 = b + 2752
	return
a:
	return
g:
	e = base.I32_trunc_sat_f64_u(bz)
	goto h
d:
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = az
	Fn9162(m, b+512, b+480, 677776, 6032832)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto j
k:
	J = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = J
	Fn10157(m, b+560, b+464, 111680, 6321552)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aX
	Fn10157(m, b+544, b+448, 268120, 6321624)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aZ
	Fn10157(m, b+528, b+432, 111736, 6321696)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a5
	Fn9870(m, b+672, b+416, b+400, b+384)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto n
l:
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aM
	Fn10157(m, b+640, b+272, 268120, 6033120)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aO
	Fn10157(m, b+624, b+256, 111736, 6033192)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	g = Fn10049(m, ad, 72)
	a = m.M
	h = d + g
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g + 16
	w = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	aP = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aQ
	Fn10109(m, g, w, b+240)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(g)
	I = 72
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = I
	aR = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aT
	Fn9301(m, b+656, b+224, b+208)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto m
o:
	i = base.I32_trunc_sat_f64_u(bC)
	goto p
e:
	ba = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bb
	Fn9162(m, b+512, b+192, 872176, 6033264)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto r
s:
	k = base.I32_trunc_sat_f64_u(bE)
	goto t
f:
	bk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bl
	Fn9162(m, b+512, b+112, 677776, 6033336)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto v
w:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bu
	Fn10157(m, b+576, b+96, 212544, 6321768)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = by
	Fn9881(m, b+512, b+80, b+64)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
x:
	br = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b))) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bs
	Fn8734(m, b+512, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9055(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aa, aM, aN, aO, aP, aQ, aR, I, i, ab, aS, aT, aU, ac, aV, aW int64
	var aX, aY, l, ad, J, ae, aZ, a0, a1, a2, a3, a4, a5, af, a6, a7 int64
	var a8, a9, ba, bb, bc, bd, be, j, ag, bf, bg, bh, bi, bj, bk, bl int64
	var bm, bn, ah, bo, bp, bq, br, bs, bt, bu int64
	var bv, b, ai, bw, f, bx, r, v, by, n, w, K, L, N, aj, ak int32
	var bz, bA, O, bB, bC, x, g, s, c, al, o, bD, bE, bF, bG, am int32
	var bH, an, y, ao, bI, z, A, P, ap, aq, ar, as, Q, bJ, bK, bL int32
	var at, B, bM, au, R, bN, av, t, S, aw, u, T, h, U, bO, bP int32
	var bQ, ax, bR, bS, bT, ay, bU, C, az, bV, D, V, aA, aB, aC, aD int32
	var E, bW, aE, aF, bX, aG int32
	var bY, F, W, aH, bZ, p, X, aI, G, d, Y, aJ, q, b0, b1, b2 float64
	var k, H, e, aK, Z, aL float64
	_ = by
	aa = 0
	bv = m.G0
	b = bv - 448
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aa
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ai == 0 {
		goto w
	}
	if ai == 6 {
		goto j
	}
	Fn10017(m, 42, 53600)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aN
	f = Fn9099(m, b+304)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	r = Fn10106(m, 0, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(r)
	v = 0
	by = base.B2i32(v < f)
	if v < f {
		goto x
	}
	n = v
y:
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	K = w + r
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(L) <= uint32(n) {
		O = w
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if uint32(N) <= uint32(n) {
		O = w
		goto k
	}
	if uint32(L) < uint32(N) {
		goto z
	}
	aj = N
A:
	ak = (aj - n) << 3
	if ak == 0 {
		goto B
	}
	bz = *(*int32)(unsafe.Add(a, uint32(K)+4))
	base.MemoryFill(m, w+bz+n<<3, int32(0), ak)
B:
	bA = *(*int32)(unsafe.Add(a, _consts[0]))
	O = bA
k:
	*(*int32)(unsafe.Add(a, uint32(O+r))) = n
	if v < f {
		goto C
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aR
	Fn9007(m, b+400, b+288, f, b+272)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
D:
	bt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bu
	m.G0 = b + 448
	return
w:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 6
	*(*int64)(unsafe.Add(a, uint32(l2))) = 4681205389872594944
	goto j
a:
	return
x:
	n = f
	goto y
z:
	aj = L
	goto A
C:
	bC = 0
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	bY = *(*float64)(unsafe.Add(a, uint32(l1)))
	g = x + base.I32_trunc_sat_f64_u(bY)
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = bC
E:
	if 80 < s {
		goto F
	}
	if s == 67 {
		goto l
	}
	if base.B2i32(s == 72) == 0 {
		goto m
	}
	F = base.F64_convert_i32_s(c)
	if -1 < c {
		o = c
		goto G
	}
	if base.F64_gt(F, float64(0)) != 0 {
		goto H
	}
	al = 0
I:
	o = al
G:
	if 2147483646 < uint32(o) {
		goto n
	}
	if base.F64_ne(F, base.F64_convert_i32_u(o)) != 0 {
		goto n
	}
	W = float64(0)
	I = 0
	bD = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(bD) <= uint32(o) {
		p = W
		l = I
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(bE) <= uint32(o) {
		p = W
		l = I
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	i = *(*int64)(unsafe.Add(a, uint32(x+bF+o<<3)))
	if i == 0 {
		p = W
		l = I
		goto b
	}
	if 18444492273895866367 < uint64(i) {
		goto J
	}
	p = base.F64_reinterpret_i64(i)
	l = 1
b:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = p
	q = F
f:
	if -1 < c {
		B = c
		goto K
	}
	if base.F64_gt(q, float64(0)) != 0 {
		goto L
	}
	at = 0
M:
	B = at
K:
	if 2147483646 < uint32(B) {
		goto o
	}
	if base.F64_ne(q, base.F64_convert_i32_u(B)) != 0 {
		goto o
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a5
	Fn10112(m, r, B, b+112)
	a = m.M
N:
	au = c + 1
	if au < c {
		goto O
	}
	R = au
P:
	if R < f {
		c = R
		goto E
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = be
	Fn9007(m, b+400, b+96, f, b+80)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	av = 0
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	S = t + r
	b0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aw = base.I32_trunc_sat_f64_u(b0)
	u = t + aw
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = av
	U = av
Q:
	bO = *(*int32)(unsafe.Add(a, uint32(S)))
	if uint32(bO) <= uint32(h) {
		goto g
	}
	bP = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if uint32(bP) <= uint32(h) {
		goto g
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(S)+4))
	j = *(*int64)(unsafe.Add(a, uint32(t+(U+bQ))))
	if j == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(j) {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = j
h:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bg
	if T == 72 {
		goto S
	}
	if T == 81 {
		goto T
	}
	if T != 0 {
		goto U
	}
	Fn10017(m, 42, 66040)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ae = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ae
	aJ = base.F64_convert_i32_s(c)
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = aJ
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aZ
	Fn9290(m, b+400, b+192, b+176)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a3
	q = aJ
	goto f
V:
	X = base.F64_convert_i32_s(c)
	if -1 < c {
		y = c
		goto W
	}
	if base.F64_gt(X, float64(0)) != 0 {
		goto X
	}
	an = 0
Y:
	y = an
W:
	aI = float64(0)
	ad = 0
	if base.F64_ne(X, base.F64_convert_i32_u(y)) != 0 {
		Y = aI
		J = ad
		goto p
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if ao != -1 {
		Q = ao
		goto q
	}
	G = float64(0)
	bI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	A = *(*int32)(unsafe.Add(a, uint32(x+(bI-z)+-4)))
	if A < 0 {
		d = G
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if -1 < P {
		goto Z
	}
	if A < z {
		d = G
		goto c
	}
	ap = A - z
	if 0 <= ap {
		aq = ap
		goto r
	}
	d = G
c:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto s
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto s
	}
	Q = base.I32_trunc_sat_f64_s(d)
q:
	if uint32(Q) <= uint32(y) {
		Y = aI
		J = ad
		goto p
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(x+bJ+y)+4)))
	Y = base.F64_convert_i32_u(bK)
	J = 1
p:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = Y
	q = X
	goto f
t:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+408))
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+400))
	p = bZ
	l = aY
	goto b
n:
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ac
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = F
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aW = *(*int64)(unsafe.Add(a, uint32(l1)))
	aX = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aV
	Fn9290(m, b+400, b+224, b+208)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto t
J:
	if i&4398046511104 == 0 {
		goto aa
	}
	am = b + 400
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(am))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
	goto t
l:
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ab
	aH = base.F64_convert_i32_s(c)
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aH
	aS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ab
	Fn9060(m, b+416, b+256, b+240)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	q = aH
	goto f
F:
	if s == 81 {
		goto V
	}
	if base.B2i32(s == 195) == 0 {
		goto m
	}
	goto l
H:
	al = -1
	goto I
aa:
	p = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	l = int64(uint64(i)>>43) & 255
	goto b
X:
	an = -1
	goto Y
r:
	d = base.F64_convert_i32_u(aq)
	goto c
Z:
	if A < P+z {
		d = G
		goto c
	}
	aq = P
	goto r
s:
	if base.F64_lt(d, float64(0)) != 0 {
		goto ab
	}
	ar = 2147483647
ac:
	if base.F64_ne(d, d) != 0 {
		goto ad
	}
	as = ar
ae:
	Q = as
	goto q
ab:
	ar = -2147483648
	goto ac
ad:
	as = 0
	goto ae
L:
	at = -1
	goto M
o:
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = q
	af = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = af
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = af
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ba
	Fn9292(m, b+400, b+160, b+144, b+128)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto N
O:
	R = 2147483647
	goto P
g:
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ag
	goto h
R:
	if j&4398046511104 != 0 {
		ax = b + 400
		*(*int64)(unsafe.Add(a, uint32(ax)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ax))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto h
d:
	aG = h + 1
	if f != aG {
		h = aG
		U = U + 8
		goto Q
	}
	goto D
U:
	ah = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(h)
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bp = *(*int64)(unsafe.Add(a, uint32(l1)))
	bq = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ah
	br = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b))) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bo
	Fn9292(m, b+400, b+32, b+16, b)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto d
T:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if bj != 1 {
		goto af
	}
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+416))
	k = b1
ag:
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if ay != -1 {
		E = ay
		goto i
	}
	bU = *(*int32)(unsafe.Add(a, uint32(u)+4))
	C = *(*int32)(unsafe.Add(a, uint32(u)+8))
	az = bU - C + t
	bV = *(*int32)(unsafe.Add(a, uint32(az)))
	if bV&2147483647 == 2147483646 {
		E = 0
		goto i
	}
	H = float64(0)
	D = *(*int32)(unsafe.Add(a, uint32(az+-4)))
	if D < 0 {
		e = H
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if -1 < V {
		goto ah
	}
	if D < C {
		e = H
		goto e
	}
	aA = D - C
	if 0 <= aA {
		aB = aA
		goto u
	}
	e = H
e:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto v
	}
	E = base.I32_trunc_sat_f64_s(e)
i:
	if uint32(E) <= uint32(h) {
		goto d
	}
	bW = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto ai
	}
	aF = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
aj:
	*(*uint8)(unsafe.Add(a, uint32(t+(h+bW)+4))) = uint8(aF)
	goto d
S:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bi
	Fn10112(m, aw, h, b+48)
	a = m.M
	goto d
af:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if bS != 1 {
		goto ak
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bl
al:
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+400))
	k = b2
	goto ag
ak:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bn
	Fn9062(m, b+400, b+64)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto al
u:
	e = base.F64_convert_i32_u(aB)
	goto e
ah:
	if D < V+C {
		e = H
		goto e
	}
	aB = V
	goto u
v:
	if base.F64_lt(e, float64(0)) != 0 {
		goto am
	}
	aC = 2147483647
an:
	if base.F64_ne(e, e) != 0 {
		goto ao
	}
	aD = aC
ap:
	E = aD
	goto i
am:
	aC = -2147483648
	goto an
ao:
	aD = 0
	goto ap
ai:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		aE = 0
		goto aq
	}
	aK = float64(4.294967296e+09)
	Z = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), aK)), k)
	if base.F64_lt(Z, float64(0)) != 0 {
		goto ar
	}
	aL = Z
as:
	aE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aL))
aq:
	aF = aE
	goto aj
ar:
	aL = base.F64_add(Z, aK)
	goto as
}
func Fn9627(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aU, b, aV, d, aW, k, c, aX, z, A, ac, ad, ae, u, K, af int32
	var ag, L, B, aY, aZ, ah, ai, aj, ak, al, n, a0, C, D, am, an int32
	var ao, v, N, ap, aq, O, P, ar, as, at, a1, Q, w, a2, au, av int32
	var R, x, aw, ax, e, ay, o, a3, a4, a5, a6, az, a7, aA, E, aB int32
	var a8, F, G, S, aC, aD, aE, aF, T, a9, ba, bb, U, bc, bd, aG int32
	var be, bf int32
	var aH, bg, bh, bi, aI, V, aJ, aK, bj, W, X, l, aL, bk, bl, bm int64
	var aM, bn, bo, bp, aN, bq, br, bs, bt, i, bu, bv, bw, bx, by, bz int64
	var bA, bB int64
	var bC, p, H, bD, bE, q, Y, aO, aP, f, Z, r, I, s, g, t float64
	var aQ, aa, ab, aR, J, h, bF, j, aS, aT, y float64
	aU = m.G0
	b = aU - 272
	m.G0 = b
	aV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aV != 0 {
		goto B
	}
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aH
	*(*int64)(unsafe.Add(a, uint32(l3))) = aH
B:
	bg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	d = base.I32_wrap_i64(bg)
	if uint32(d+-92) <= 4294967283 {
		goto C
	}
	aW = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	bC = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = k + base.I32_trunc_sat_f64_u(bC)
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = *(*int32)(unsafe.Add(a, uint32(k+(aX-z)+-4)))
	if A < aW {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if -1 < ac {
		B = ac
		goto j
	}
	if 83 <= uint32(d) {
		goto D
	}
	u = 1
k:
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if -1 < K {
		goto E
	}
	if A < z {
		goto i
	}
	p = base.F64_floor(base.F64_div(base.F64_convert_i32_s(A-z), base.F64_convert_i32_u(u)))
	if base.F64_gt(p, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(p, float64(2.147483648e+09)) == 0 {
		goto o
	}
	L = base.I32_trunc_sat_f64_s(p)
F:
	if -1 < L {
		B = L
		goto j
	}
i:
	Fn10017(m, 42, 52488)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn10017(m, 42, 52456)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	H = float64(-1)
	if B == 0 {
		y = H
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aY != 1 {
		goto G
	}
	bD = *(*float64)(unsafe.Add(a, uint32(l3)))
	q = bD
H:
	Y = float64(0)
	if base.F64_gt(q, Y)|base.F64_lt(q, Y) != 1 {
		f = Y
		goto l
	}
	if base.F64_ne(base.F64_abs(q), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto I
	}
	f = q
l:
	Z = base.F64_convert_i32_u(B)
	if base.F64_ge(f, Z) != 0 {
		y = H
		goto d
	}
	if base.F64_ge(f, float64(0)) == 0 {
		goto J
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto K
	}
	n = base.I32_trunc_sat_f64_s(f)
e:
	I = float64(0)
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(k+(a0-C)+-4)))
	if D < 0 {
		g = I
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if -1 < am {
		P = am
		goto p
	}
	if 83 <= uint32(d) {
		goto L
	}
	v = 1
m:
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if -1 < N {
		goto M
	}
	if D < C {
		g = I
		goto f
	}
	s = base.F64_floor(base.F64_div(base.F64_convert_i32_s(D-C), base.F64_convert_i32_u(v)))
	if base.F64_gt(s, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(s, float64(2.147483648e+09)) == 0 {
		goto q
	}
	O = base.I32_trunc_sat_f64_s(s)
N:
	if O < 0 {
		g = I
		goto f
	}
	P = O
p:
	g = base.F64_convert_i32_u(P)
f:
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto r
	}
	at = base.I32_trunc_sat_f64_s(g)
O:
	a1 = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	Q = Fn10049(m, a1, 72)
	a = m.M
	w = k + Q
	*(*float64)(unsafe.Add(a, uint32(w)+16)) = Z
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = Q + 16
	*(*int32)(unsafe.Add(a, uint32(w))) = 2
	aI = base.I64_reinterpret_f64(base.F64_convert_i32_s(at))
	if 18444492273895866367 < uint64(aI) {
		goto P
	}
	V = aI
Q:
	if V == 0 {
		goto R
	}
	aJ = V
S:
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = aJ
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(Q)
	aK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aK
	bj = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bj
	Fn8762(m, b+256, b+160)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+256))
	if base.F64_gt(t, float64(-2.147483649e+09)) == 0 {
		goto s
	}
	if base.F64_lt(t, float64(2.147483648e+09)) == 0 {
		goto s
	}
	R = base.I32_trunc_sat_f64_s(t)
T:
	if R <= n {
		y = H
		goto d
	}
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	x = d & 255
	aw = 67
	ax = base.I32_wrap_i64(W)
	e = n
U:
	if 80 < x {
		goto V
	}
	if x == aw {
		goto t
	}
	if base.B2i32(x == 72) == 0 {
		goto u
	}
	aa = base.F64_convert_i32_s(e)
	if -1 < e {
		o = e
		goto W
	}
	if base.F64_gt(aa, float64(0)) != 0 {
		goto X
	}
	ay = 0
Y:
	o = ay
W:
	if 2147483646 < uint32(o) {
		goto v
	}
	if base.F64_ne(aa, base.F64_convert_i32_u(o)) != 0 {
		goto v
	}
	ab = float64(0)
	X = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(a3) <= uint32(o) {
		j = ab
		i = X
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(a4) <= uint32(o) {
		j = ab
		i = X
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int64)(unsafe.Add(a, uint32(k+a5+o<<3)))
	if l == 0 {
		j = ab
		i = X
		goto c
	}
	if 18444492273895866367 < uint64(l) {
		goto Z
	}
	j = base.F64_reinterpret_i64(l)
	i = 1
c:
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = i
	if i != 1 {
		goto aa
	}
	aS = j
ab:
	if W != 1 {
		goto a
	}
	if base.F64_ne(aS, aQ) != 0 {
		goto a
	}
n:
	y = base.F64_convert_i32_s(e)
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = y
	m.G0 = b + 272
	return
D:
	if !(85 <= uint32(d)) {
		u = 2
		goto k
	}
	if !(87 <= uint32(d)) {
		u = 4
		goto k
	}
	if d == 90 {
		goto ac
	}
	ad = 8
ad:
	if d == 89 {
		goto ae
	}
	ae = ad
af:
	u = ae
	goto k
ac:
	ad = 4
	goto ad
ae:
	ae = 2
	goto af
E:
	if A < K*u+z {
		goto i
	}
	B = K
	goto j
o:
	if base.F64_lt(p, float64(0)) != 0 {
		goto ag
	}
	af = 2147483647
ah:
	if base.F64_ne(p, p) != 0 {
		goto ai
	}
	ag = af
aj:
	L = ag
	goto F
ag:
	af = -2147483648
	goto ah
ai:
	ag = 0
	goto aj
G:
	bh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bi
	Fn9062(m, b+256, b+176)
	a = m.M
	aZ = m.ExcPending
	if aZ == 0 {
		bE = *(*float64)(unsafe.Add(a, uint32(b)+256))
		q = bE
		goto H
	}
b:
	return
I:
	aO = float64(0)
	aP = base.F64_trunc(q)
	if base.F64_eq(aP, aO) != 0 {
		f = aO
		goto l
	}
	f = aP
	goto l
J:
	aj = 0
	r = base.F64_add(f, Z)
	if base.F64_gt(r, float64(0)) == aj {
		n = aj
		goto e
	}
	if base.F64_lt(r, float64(2.147483648e+09)) == 0 {
		goto ak
	}
	n = base.I32_trunc_sat_f64_s(r)
	goto e
K:
	if base.F64_lt(f, float64(0)) != 0 {
		goto al
	}
	ah = 2147483647
am:
	if base.F64_ne(f, f) != 0 {
		goto an
	}
	ai = ah
ao:
	n = ai
	goto e
al:
	ah = -2147483648
	goto am
an:
	ai = 0
	goto ao
ak:
	if base.F64_lt(r, float64(0)) != 0 {
		goto ap
	}
	ak = 2147483647
aq:
	if base.F64_ne(r, r) != 0 {
		goto ar
	}
	al = ak
as:
	n = al
	goto e
ap:
	ak = -2147483648
	goto aq
ar:
	al = 0
	goto as
L:
	if !(85 <= uint32(d)) {
		v = 2
		goto m
	}
	if !(87 <= uint32(d)) {
		v = 4
		goto m
	}
	if d == 90 {
		goto at
	}
	an = 8
au:
	if d == 89 {
		goto av
	}
	ao = an
aw:
	v = ao
	goto m
at:
	an = 4
	goto au
av:
	ao = 2
	goto aw
q:
	if base.F64_lt(s, float64(0)) != 0 {
		goto ax
	}
	ap = 2147483647
ay:
	if base.F64_ne(s, s) != 0 {
		goto az
	}
	aq = ap
aA:
	O = aq
	goto N
M:
	if N*v+C <= D {
		P = N
		goto p
	}
	g = I
	goto f
ax:
	ap = -2147483648
	goto ay
az:
	aq = 0
	goto aA
r:
	if base.F64_lt(g, float64(0)) != 0 {
		goto aB
	}
	ar = 2147483647
aC:
	if base.F64_ne(g, g) != 0 {
		goto aD
	}
	as = ar
aE:
	at = as
	goto O
aB:
	ar = -2147483648
	goto aC
aD:
	as = 0
	goto aE
P:
	V = 9221120237041090560
	goto Q
R:
	aJ = -2243003720663040
	goto S
s:
	if base.F64_lt(t, float64(0)) != 0 {
		goto aF
	}
	au = 2147483647
aG:
	if base.F64_ne(t, t) != 0 {
		goto aH
	}
	av = au
aI:
	R = av
	goto T
aF:
	au = -2147483648
	goto aG
aH:
	av = 0
	goto aI
aJ:
	y = H
	goto d
a:
	aG = e + 1
	if R != aG {
		e = aG
		goto U
	}
	goto aJ
aK:
	by = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bB
	bd = Fn10130(m, b+16, b)
	a = m.M
	if bd == 0 {
		goto a
	}
	goto n
w:
	if base.I32_trunc_sat_f64_u(aT) == base.I32_trunc_sat_f64_u(aQ) {
		goto n
	}
	goto a
x:
	if base.B2i32(W&4294967295 == 0) == 0 {
		goto a
	}
	aT = float64(0)
	goto w
aa:
	U = base.I32_wrap_i64(i)
	if U&-129 != 67 {
		goto aL
	}
	if ax&-129 == aw {
		goto aK
	}
aL:
	if U != ax {
		goto a
	}
	if U != 4 {
		aT = j
		goto w
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bx
	bc = Fn10146(m, b+48, b+32)
	a = m.M
	if bc != 0 {
		goto a
	}
	goto n
g:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+264))
	bF = *(*float64)(unsafe.Add(a, uint32(b)+256))
	j = bF
	i = bt
	goto c
u:
	aN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aN
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_s(e)
	bq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	br = *(*int64)(unsafe.Add(a, uint32(l1)))
	bs = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bq
	Fn9290(m, b+256, b+80, b+64)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	goto g
aM:
	aR = base.F64_convert_i32_s(e)
	if -1 < e {
		E = e
		goto aN
	}
	if base.F64_gt(aR, float64(0)) != 0 {
		goto aO
	}
	aA = 0
aP:
	E = aA
aN:
	if base.F64_ne(aR, base.F64_convert_i32_u(E)) != 0 {
		goto x
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if aB != -1 {
		T = aB
		goto y
	}
	J = float64(0)
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(k+(a8-F)+-4)))
	if G < 0 {
		h = J
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if -1 < S {
		goto aQ
	}
	if G < F {
		h = J
		goto h
	}
	aC = G - F
	if 0 <= aC {
		aD = aC
		goto z
	}
	h = J
h:
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto A
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto A
	}
	T = base.I32_trunc_sat_f64_s(h)
y:
	if uint32(T) <= uint32(E) {
		goto x
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(k+a9+E)+4)))
	aS = base.F64_convert_i32_u(ba)
	goto ab
v:
	aM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aM
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = aa
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bo = *(*int64)(unsafe.Add(a, uint32(l1)))
	bp = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bn
	Fn9290(m, b+256, b+112, b+96)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	goto g
Z:
	if l&4398046511104 == 0 {
		goto aR
	}
	az = b + 256
	*(*int64)(unsafe.Add(a, uint32(az)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(az))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
	goto g
t:
	aL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aL
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_s(e)
	bk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bl = *(*int64)(unsafe.Add(a, uint32(l1)))
	bm = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bk
	Fn9060(m, b+256, b+144, b+128)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	goto g
V:
	if x == 81 {
		goto aM
	}
	if base.B2i32(x == 195) == 0 {
		goto u
	}
	goto t
X:
	ay = -1
	goto Y
aR:
	j = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	i = int64(uint64(l)>>43) & 255
	goto c
aO:
	aA = -1
	goto aP
z:
	h = base.F64_convert_i32_u(aD)
	goto h
aQ:
	if G < S+F {
		h = J
		goto h
	}
	aD = S
	goto z
A:
	if base.F64_lt(h, float64(0)) != 0 {
		goto aS
	}
	aE = 2147483647
aT:
	if base.F64_ne(h, h) != 0 {
		goto aU
	}
	aF = aE
aV:
	T = aF
	goto y
aS:
	aE = -2147483648
	goto aT
aU:
	aF = 0
	goto aV
}
