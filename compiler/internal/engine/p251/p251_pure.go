package p251

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p250"
	"unsafe"
)

func Fn32(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var K, b, L, N, o, p, e, h, O, d, q, P, Q, R, S, T int32
	var U, V, W, r, X, Y, Z, s, aa, ab, ac, ad, ae, af, ag, ah int32
	var ai, aj, ak, al, am int32
	var c, t, an, ao, ap, aq, ar, u, as, at, au, av, aw, ax, ay, az int64
	var v, w, x, y, aA, k, z, A, B, C, aB, l, D, E, aC, aD int64
	var aE, aF, n, aG, aH, aI, aJ, aK, aL, aM, aN, i, aO, aP, aQ, aR int64
	var aS, aT, aU, aV, F, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int64
	var a7, a8, a9, ba, bb, bc, bd, j, be, bf, bg, bh, bi, bj, bk, bl int64
	var bm, bn, bo, bp int64
	var bq, br, G, H, f, g, bs, I, J float64
	K = m.G0
	b = K - 2800
	m.G0 = b
	if 33030144 <= uint32(b+752) {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(L-(b+752)) < 131073 {
		goto e
	}
	Fn8678(m, b+752)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
e:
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
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	p = o + l1
	t = int64(*(*uint8)(unsafe.Add(a, uint32(p)+368)))
	bq = *(*float64)(unsafe.Add(a, uint32(p)+360))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = t
	an = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = an
	e = b + 576
	h = b + 480
	O = m.G0
	d = O - 48
	m.G0 = d
	q = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if q == 6 {
		goto o
	}
	if q != 33 {
		goto p
	}
	ao = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ap
	Fn8721(m, d+32, d+16)
	a = m.M
	aq = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = ar
	Fn8779(m, e, d)
	a = m.M
f:
	m.G0 = d + 48
	u = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if 1 < uint64(u+-1) {
		goto q
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+576))
	H = float64(0)
	if base.F64_gt(G, H)|base.F64_lt(G, H) == 1 {
		goto g
	}
h:
	Fn10017(m, 42, 243456)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
o:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	br = *(*float64)(unsafe.Add(a, uint32(h)))
	Q = *(*int32)(unsafe.Add(a, uint32(P+base.I32_trunc_sat_f64_u(br))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[1]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(R)>>4) & 1)
	goto f
p:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto f
g:
	Fn9120(m, b+720, 8)
	a = m.M
	au = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = av
	Fn10157(m, b+704, b+448, 376, 4233048)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = az
	Fn9306(m, b+560, b+432, b+416)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	f = *(*float64)(unsafe.Add(a, uint32(l4)))
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	w = v + -1
	if 3 < uint64(w) {
		goto b
	}
	switch base.I32_wrap_i64(w) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto r
	}
	x = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(x) {
		goto s
	}
	y = x
t:
	k = y
i:
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = k
	g = *(*float64)(unsafe.Add(a, uint32(l5)))
	z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	A = z + -1
	if 3 < uint64(A) {
		goto c
	}
	switch base.I32_wrap_i64(A) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto u
	}
	B = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(B) {
		goto v
	}
	C = B
w:
	l = C
j:
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = l
	D = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = E
	aC = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = E
	Fn9895(m, b+688, b+400, b+384, b+368, 2, b+544)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aF
	Fn10157(m, b+672, b+352, 3128, 4233120)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if n == 0 {
		goto k
	}
	bs = *(*float64)(unsafe.Add(a, uint32(b)+672))
	r = base.I32_trunc_sat_f64_u(bs)
	if n != 7 {
		goto x
	}
	if r == 0 {
		goto k
	}
x:
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[3]))
	Z = Fn10113(m, Y+3825, X)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(Z)
	s = base.I32_wrap_i64(n)
	if s == 81 {
		goto y
	}
	if s != 72 {
		goto z
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o+r)+12))
	if aa == 0 {
		goto A
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aH
	Fn10157(m, b+608, b+192, 97256, 4233552)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aN
	Fn9870(m, b+624, b+176, b+160, b+144)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
B:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aT
l:
	al = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if al == 0 {
		goto C
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bn
	Fn10004(m, l0, b+16, b)
	a = m.M
D:
	m.G0 = b + 2800
	return
q:
	if u == 0 {
		goto h
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = at
	S = Fn10003(m, b+464)
	a = m.M
	if S == 0 {
		goto h
	}
	goto g
b:
	k = v<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto i
r:
	if base.F64_ge(f, float64(0)) == 0 {
		goto E
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto b
	}
E:
	aA = Fn9997(m, f)
	a = m.M
	k = aA
	goto i
s:
	y = 9221120237041090560
	goto t
c:
	l = z<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto j
u:
	if base.F64_ge(g, float64(0)) == 0 {
		goto F
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto c
	}
F:
	aB = Fn9997(m, g)
	a = m.M
	l = aB
	goto j
v:
	C = 9221120237041090560
	goto w
m:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bj
	goto l
d:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = j
	be = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	Fn9106(m, b+624, b+240, b+224, b+208)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto m
k:
	Fn10017(m, 42, 97192)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a7
	Fn10157(m, b+592, b+80, 97256, 6240768)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bd
	Fn9870(m, b+640, b+64, b+48, b+32)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto l
y:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aV
	Fn8778(m, b+512, b+336)
	a = m.M
	F = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if 1 < uint64(F+-1) {
		goto G
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+512))
	J = float64(0)
	if base.F64_gt(I, J)|base.F64_lt(I, J) == 1 {
		goto n
	}
	goto d
A:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = i
	aO = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	Fn8733(m, b+624, b+128, b+112, b+96)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto B
n:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aZ
	Fn10157(m, b+608, b+304, 97256, 4233624)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a5
	Fn9870(m, b+624, b+288, b+272, b+256)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto m
G:
	if F == 0 {
		goto d
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aX
	ae = Fn10003(m, b+320)
	a = m.M
	if ae == 0 {
		goto d
	}
	goto n
C:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bp
	goto D
}
func Fn1547(m *base.Module, l0 int32, l1 int32) {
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
	Q = *(*int32)(unsafe.Add(a, _consts[2]))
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
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = 4695187810523545600
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4695187673084592128
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(n)
	o = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[4])))
	if o != 0 {
		goto c
	}
	T = Fn10115(m, 808008)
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
	Fn9394(m, b+272, b+176, 2522760, b+160)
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
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = 4695187810523545600
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4695188222840406016
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[5])))
	if q != 0 {
		goto e
	}
	W = Fn10115(m, 808056)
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
	Fn9394(m, b+272, b+144, 2522832, b+128)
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
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = 4695187810523545600
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4695187673084592128
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(r)
	s = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[6])))
	if s != 0 {
		goto g
	}
	Z = Fn10115(m, 808088)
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
	Fn9394(m, b+272, b+112, 2522904, b+96)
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
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = 4695187810523545600
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4695187673084592128
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(t)
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[7])))
	if u != 0 {
		goto i
	}
	ac = Fn10115(m, 808120)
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
	Fn9394(m, b+272, b+80, 2522976, b+64)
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
	w = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[8])))
	if w != 0 {
		goto k
	}
	ae = Fn10115(m, 808152)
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
	Fn9394(m, b+272, b+48, 2523048, b+32)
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
	ah = *(*int32)(unsafe.Add(a, _consts[3]))
	ai = Fn10113(m, ah+6624, ag)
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
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4695189872107847680
	G = 4695189734668894208
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = G
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 4695190078266277888
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 4695190284424708096
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 4694781815854989312
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 4694781884574466048
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 4694782022013419520
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 4694477800889909248
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 4694782159452372992
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -4340410372440505533
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 4694450656696598528
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = 4694451137732935680
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = 4694782228171849728
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = -1010580541
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = 4694782296891326464
	ak = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(ak)
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = 4694782365610803200
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = 4695190421863661568
	y = 17347
	*(*uint16)(unsafe.Add(a, uint32(c)+93)) = uint16(y)
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = 4695190696741568512
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = 4695190834180521984
	al = 67
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(al)
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = 4695190971619475456
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = 4695191109058428928
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = 4695191315216859136
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = 4695191521375289344
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = 4695191796253196288
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = 4695192071131103232
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = 4695192414728486912
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = 4846791580151137091
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = 4695192827045347328
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = 4695193033203777536
	am = 17219
	*(*uint16)(unsafe.Add(a, uint32(c)+232)) = uint16(am)
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = 4694548032195133440
	*(*uint16)(unsafe.Add(a, uint32(c)+234)) = uint16(y)
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = G
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(x)
	z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[9])))
	if z != 0 {
		goto n
	}
	an = Fn10115(m, 808632)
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
	Fn9394(m, b+272, b+16, 2523120, b)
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
	ap = *(*int32)(unsafe.Add(a, _consts[3]))
	aq = Fn10113(m, ap+6625, h)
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
func Fn1729(m *base.Module, l0 int32, l1 int32) {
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
	S = *(*int32)(unsafe.Add(a, _consts[2]))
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
	U = 17219
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(U)
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = 4695348888977014784
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4695348751538061312
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[10])))
	if p != 0 {
		goto c
	}
	V = Fn10115(m, 826760)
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
	Fn9394(m, b+272, b+176, 2527368, b+160)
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
	X = 17219
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(X)
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = 4695348888977014784
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4695349301293875200
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(q)
	r = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[11])))
	if r != 0 {
		goto e
	}
	Y = Fn10115(m, 826808)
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
	Fn9394(m, b+272, b+144, 2527440, b+128)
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
	aa = 17219
	*(*uint16)(unsafe.Add(a, uint32(k)+16)) = uint16(aa)
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = 4695348888977014784
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4695349713610735616
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(s)
	t = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[12])))
	if t != 0 {
		goto g
	}
	ab = Fn10115(m, 826856)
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
	Fn9394(m, b+272, b+112, 2527512, b+96)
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
	ad = 17219
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(ad)
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = 4695348888977014784
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4695349713610735616
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(u)
	v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[13])))
	if v != 0 {
		goto i
	}
	ae = Fn10115(m, 826888)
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
	Fn9394(m, b+272, b+80, 2527584, b+64)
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
	x = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[14])))
	if x != 0 {
		goto k
	}
	ag = Fn10115(m, 826920)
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
	Fn9394(m, b+272, b+48, 2527656, b+32)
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
	aj = *(*int32)(unsafe.Add(a, _consts[3]))
	ak = Fn10113(m, aj+6676, ai)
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
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4695351294158700544
	H = 4695351156719747072
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = H
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 4695351569036607488
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 4694925027244507136
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 4695351775195037696
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 4695352050072944640
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 4695352393670328320
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 4695352737267712000
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 4695353012145618944
	I = 4846791580151137091
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = I
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 4695353287023525888
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = 4695353561901432832
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = 4695353836779339776
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 1128481603
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = 4695354111657246720
	z = 67
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(z)
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = 4695354386535153664
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = 4695354730132537344
	n = 17219
	*(*uint16)(unsafe.Add(a, uint32(c)+93)) = uint16(n)
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = 4695355142449397760
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = 4695355486046781440
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(z)
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = 4695355760924688384
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = 4695356035802595328
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = 4695356379399979008
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = 4695356722997362688
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = 4695357066594746368
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = 4695357410192130048
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = 4695357822508990464
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = I
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = 4695358372264804352
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = 4695358784581664768
	*(*uint16)(unsafe.Add(a, uint32(c)+232)) = uint16(n)
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = 4695359059459571712
	*(*uint16)(unsafe.Add(a, uint32(c)+234)) = uint16(n)
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = H
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(y)
	A = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[15])))
	if A != 0 {
		goto n
	}
	am = Fn10115(m, 827960)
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
	Fn9394(m, b+272, b+16, 2527728, b)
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
	ao = *(*int32)(unsafe.Add(a, _consts[3]))
	ap = Fn10113(m, ao+6677, h)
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
func Fn1735(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var S, b, T, U, V, W, X, r, c, e, Y, g, k, Z, s, t int32
	var u, v, aa, ab, ac, ad, ae, af, ag, ah, l, ai, aj, ak, al, w int32
	var f, am, h, n, an, x, y, z, A, ao, B, i, ap, j, o, aq int32
	var C, D, E, ar, as, at int32
	var d, F, G, au, av, aw, H, ax, ay, I, az, J, aA, aB, aC, aD int64
	var K, L, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int64
	var N, aS, aT, aU, aV, aW, aX, aY, aZ, a0, O, P, a1, a2, a3, a4 int64
	var a5, Q, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, p, q, bg, bh int64
	var bi, bj, bk, bl, R int64
	var bm, bn, bo, bp, bq, br, bs, bt, bu float64
	S = m.G0
	b = S - 2672
	m.G0 = b
	if 33030144 <= uint32(b+608) {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(T-(b+608)) < 131073 {
		goto b
	}
	Fn8678(m, b+608)
	a = m.M
	U = m.ExcPending
	if U != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if V == 0 {
		goto l
	}
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = F
	G = 4694283324770746368
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = G
	au = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = F
	Fn9303(m, b+592, b+416, b+400, -440392388)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if aw != 1 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 1
	bm = *(*float64)(unsafe.Add(a, uint32(b)+592))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_add(bm, float64(1))
n:
	r = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bn = *(*float64)(unsafe.Add(a, uint32(l1)))
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if az == 7 {
		goto o
	}
	e = r
p:
	if e == 0 {
		g = r
		goto q
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	g = Y
q:
	if g == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[16])))
	if int32(uint32(k)>>16) != g {
		goto c
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+488))
	Z = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	s = c + Z
	t = k & 65535
	u = 3
	v = t << (uint(u) % 32)
	bo = *(*float64)(unsafe.Add(a, uint32(b)+480))
	*(*float64)(unsafe.Add(a, uint32(s+v+k&65528)+8)) = bo
	*(*uint8)(unsafe.Add(a, uint32(s+t+v&524224))) = uint8(J)
	if uint32(base.I32_wrap_i64(J)) < uint32(u) {
		goto d
	}
	Fn10056(m, e)
	a = m.M
d:
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = K
	L = 4694283530929176576
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = L
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aE
	Fn8916(m, b+2656, b+320, b+304, 1557536718, 6001368)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aJ
	Fn10157(m, b+576, b+288, 268120, 6321120)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aL
	Fn10157(m, b+560, b+272, 143416, 6321192)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+568))
	switch ae + -11 {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aR
	Fn10157(m, b+544, b+224, 293344, 6321264)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
e:
	N = *(*int64)(unsafe.Add(a, uint32(b)+600))
	l = base.I32_wrap_i64(N)
	if l == 58 {
		goto f
	}
	if l == 195 {
		goto f
	}
	if l != 67 {
		goto t
	}
f:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aV
	Fn9281(m, b+528, b+208, b+192)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
g:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if ak != 58 {
		goto u
	}
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = O
	P = 4694283530929176576
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = P
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = O
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a4
	Fn9241(m, b+512, b+112, b+96, 1557536718, b+80, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
v:
	B = 0
	bt = *(*float64)(unsafe.Add(a, uint32(l1)))
	bc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bc == 7 {
		goto w
	}
	i = B
x:
	if i == 0 {
		j = B
		goto y
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = ap
y:
	if j == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[17])))
	if int32(uint32(o)>>16) != j {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	C = c + aq
	D = o & 65535
	E = D << 3
	bd = int64(*(*uint8)(unsafe.Add(a, uint32(C+D+E&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = bd
	bu = *(*float64)(unsafe.Add(a, uint32(C+E+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = bu
i:
	p = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	bg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bl
	Fn9876(m, b+2656, b+48, b+32, b+16, b)
	a = m.M
	as = m.ExcPending
	if as == 0 {
		R = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
		*(*int64)(unsafe.Add(a, uint32(l0))) = R
		m.G0 = b + 2672
		return
	}
a:
	return
l:
	Fn10017(m, 42, 96824)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = H
	ax = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ay
	I = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = H
	Fn9558(m, b+480, b+384, b+368)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto n
o:
	e = base.I32_trunc_sat_f64_u(bn)
	goto p
c:
	aA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aD
	Fn9166(m, b+2656, b+352, 702696, b+336, 6001296, 1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto d
r:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aP
	Fn8796(m, b+544, b+256)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto e
s:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aN
	Fn8760(m, b+544, b+240)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto e
t:
	if N != 1 {
		goto z
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if aW == 1 {
		*(*int64)(unsafe.Add(a, uint32(b)+536)) = 1
		bp = *(*float64)(unsafe.Add(a, uint32(b)+592))
		bq = *(*float64)(unsafe.Add(a, uint32(b)+544))
		*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_add(bp, bq)
		goto g
	}
z:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a0
	Fn9558(m, b+528, b+176, b+160)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto g
u:
	w = 0
	br = *(*float64)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a5 == 7 {
		goto A
	}
	f = w
B:
	if f == 0 {
		h = w
		goto C
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	h = am
C:
	if h == 0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[18])))
	if int32(uint32(n)>>16) != h {
		goto j
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+536))
	an = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	x = c + an
	y = n & 65535
	z = 3
	A = y << (uint(z) % 32)
	bs = *(*float64)(unsafe.Add(a, uint32(b)+528))
	*(*float64)(unsafe.Add(a, uint32(x+A+n&65528)+8)) = bs
	*(*uint8)(unsafe.Add(a, uint32(x+y+A&524224))) = uint8(Q)
	if uint32(base.I32_wrap_i64(Q)) < uint32(z) {
		goto k
	}
	Fn10056(m, f)
	a = m.M
k:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bb
	goto v
A:
	f = base.I32_trunc_sat_f64_u(br)
	goto B
j:
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a9
	Fn9166(m, b+2656, b+144, 702720, b+128, 6001440, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto k
w:
	i = base.I32_trunc_sat_f64_u(bt)
	goto x
h:
	be = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bf
	Fn9162(m, b+2656, b+64, 872224, 6001512)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn1835(m *base.Module, l0 int32, l1 int32) {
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
	Q = *(*int32)(unsafe.Add(a, _consts[2]))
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
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = 4694778998356443136
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4694778860917489664
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(n)
	o = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[19])))
	if o != 0 {
		goto c
	}
	T = Fn10115(m, 760440)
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
	Fn9394(m, b+272, b+176, 2508216, b+160)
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
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = 4694778998356443136
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4694779616831733760
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[20])))
	if q != 0 {
		goto e
	}
	W = Fn10115(m, 760488)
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
	Fn9394(m, b+272, b+144, 2508288, b+128)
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
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = 4694778998356443136
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4694780029148594176
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(r)
	s = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[21])))
	if s != 0 {
		goto g
	}
	Z = Fn10115(m, 760536)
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
	Fn9394(m, b+272, b+112, 2508360, b+96)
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
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = 4694778998356443136
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4694780029148594176
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(t)
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[22])))
	if u != 0 {
		goto i
	}
	ac = Fn10115(m, 760568)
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
	Fn9394(m, b+272, b+80, 2508432, b+64)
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
	w = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[23])))
	if w != 0 {
		goto k
	}
	ae = Fn10115(m, 760600)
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
	Fn9394(m, b+272, b+48, 2508504, b+32)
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
	ah = *(*int32)(unsafe.Add(a, _consts[3]))
	ai = Fn10113(m, ah+6472, ag)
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
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4694781266099175424
	G = 4694781128660221952
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = G
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 4694781540977082368
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 4694781678416035840
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 4694781815854989312
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 4694781884574466048
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 4694782022013419520
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 4694477800889909248
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 4694782159452372992
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -4340410372440505533
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 4694450656696598528
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = 4694451137732935680
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = 4694782228171849728
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = -1010580541
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = 4694782296891326464
	ak = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(ak)
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = 4694782365610803200
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = 4694782503049756672
	y = 17347
	*(*uint16)(unsafe.Add(a, uint32(c)+93)) = uint16(y)
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = 4694782915366617088
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = 4694783258964000768
	al = 67
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(al)
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = 4694783533841907712
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = 4694783808719814656
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = 4694784014878244864
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = 4694784221036675072
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = 4694784633353535488
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = 4694785045670395904
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = 4694785526706733056
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = 4846791580151137091
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = 4694786076462546944
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = 4694786420059930624
	am = 17219
	*(*uint16)(unsafe.Add(a, uint32(c)+232)) = uint16(am)
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = 4694548032195133440
	*(*uint16)(unsafe.Add(a, uint32(c)+234)) = uint16(y)
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = G
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(x)
	z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[24])))
	if z != 0 {
		goto n
	}
	an = Fn10115(m, 761328)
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
	Fn9394(m, b+272, b+16, 2508576, b)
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
	ap = *(*int32)(unsafe.Add(a, _consts[3]))
	aq = Fn10113(m, ap+6473, h)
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
func Fn1882(m *base.Module, l0 int32, l1 int32) {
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
	Q = *(*int32)(unsafe.Add(a, _consts[2]))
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
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = 4695385241580208128
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4695385172860731392
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(n)
	o = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[25])))
	if o != 0 {
		goto c
	}
	T = Fn10115(m, 830984)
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
	Fn9394(m, b+272, b+176, 2528232, b+160)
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
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = 4695385241580208128
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4695385585177591808
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[26])))
	if q != 0 {
		goto e
	}
	W = Fn10115(m, 831024)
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
	Fn9394(m, b+272, b+144, 2528304, b+128)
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
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = 4695385241580208128
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4695385928774975488
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(r)
	s = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	if s != 0 {
		goto g
	}
	Z = Fn10115(m, 831064)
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
	Fn9394(m, b+272, b+112, 2528376, b+96)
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
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = 4695385241580208128
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4695385928774975488
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(t)
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[28])))
	if u != 0 {
		goto i
	}
	ac = Fn10115(m, 831096)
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
	Fn9394(m, b+272, b+80, 2528448, b+64)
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
	w = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[29])))
	if w != 0 {
		goto k
	}
	ae = Fn10115(m, 831128)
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
	Fn9394(m, b+272, b+48, 2528520, b+32)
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
	ah = *(*int32)(unsafe.Add(a, _consts[3]))
	ai = Fn10113(m, ah+6686, ag)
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
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4695387578042417152
	G = 4695387509322940416
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = G
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 4694703544370987008
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 4695387715481370624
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
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = 4695387852920324096
	y = 17347
	*(*uint16)(unsafe.Add(a, uint32(c)+93)) = uint16(y)
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = 4695388059078754304
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = 4695388196517707776
	al = 67
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(al)
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = 4695388333956661248
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = 4695388471395614720
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = 4695388608834568192
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = 4695388746273521664
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = 4695388883712475136
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = 4695389021151428608
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = 4695389296029335552
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = 4846791580151137091
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = 4695389570907242496
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = 4695389777065672704
	am = 17219
	*(*uint16)(unsafe.Add(a, uint32(c)+232)) = uint16(am)
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = 4694548032195133440
	*(*uint16)(unsafe.Add(a, uint32(c)+234)) = uint16(y)
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = G
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(x)
	z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
	if z != 0 {
		goto n
	}
	an = Fn10115(m, 831528)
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
	Fn9394(m, b+272, b+16, 2528592, b)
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
	ap = *(*int32)(unsafe.Add(a, _consts[3]))
	aq = Fn10113(m, ap+6687, h)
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
func Fn1899(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Z, b, aa, ab, v, c, e, ac, f, n, ad, w, x, y, ae, af int32
	var ag, ah, z, g, ai, h, o, aj, A, B, C, ak, al, am, an, ao int32
	var ap, D, i, aq, j, p, ar, E, F, G, as, at, au, av, H, k int32
	var aw, l, q, ax, I, J, K, ay, az, aA, aB, aC int32
	var d, aD, aE, aF, aG, aH, aI, L, N, aJ, aK, aL, aM, O, aN, aO int64
	var P, aP, aQ, aR, aS, aT, aU, aV, aW, r, s, aX, aY, aZ, a0, a1 int64
	var a2, a3, a4, a5, a6, Q, R, a7, a8, S, a9, ba, bb, bc, bd, be int64
	var bf, bg, T, U, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs int64
	var t, u, V, W, bt, bu, bv, bw int64
	var bx, by, bz, bA, X, Y, bB, bC, bD, bE float64
	Z = m.G0
	b = Z - 2640
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(aa-(b+592)) < 131073 {
		goto c
	}
	Fn8678(m, b+592)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	aD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aE
	v = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bx = *(*float64)(unsafe.Add(a, uint32(l1)))
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aF == 7 {
		goto j
	}
	e = v
k:
	if e == 0 {
		f = v
		goto l
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = ac
l:
	if f == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[31])))
	if int32(uint32(n)>>16) != f {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	w = c + ad
	x = n & 65535
	y = x << 3
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aG
	by = *(*float64)(unsafe.Add(a, uint32(w+y+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = by
m:
	L = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = L
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aM
	Fn9870(m, b+576, b+384, b+368, b+352)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+584))
	if ag == 0 {
		goto n
	}
	O = 7
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = O
	aN = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aO
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = O
	Fn9166(m, b+560, b+336, 127936, b+320, 3162192, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aS
	z = 0
	bz = *(*float64)(unsafe.Add(a, uint32(l1)))
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aT == 7 {
		goto o
	}
	g = z
p:
	if g == 0 {
		h = z
		goto q
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = ai
q:
	if h == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[32])))
	if int32(uint32(o)>>16) != h {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	A = c + aj
	B = o & 65535
	C = B << 3
	aU = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aU
	bA = *(*float64)(unsafe.Add(a, uint32(A+C+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = bA
r:
	r = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = s
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a2
	Fn9876(m, b+496, b+288, b+272, b+256, b+240)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if am == 0 {
		goto s
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a6
	Fn9166(m, b+480, b+224, 111736, b+208, 3162336, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Q
	R = 4631811479262199808
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = R
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = R
	Fn9906(m, b+448, b+192, b+176)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if 1 < uint64(S+-1) {
		goto t
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+448))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) == 1 {
		goto f
	}
b:
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bo
	H = 0
	bD = *(*float64)(unsafe.Add(a, uint32(l1)))
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bp == 7 {
		goto u
	}
	k = H
v:
	if k == 0 {
		l = H
		goto w
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aw
w:
	if l == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[33])))
	if int32(uint32(q)>>16) != l {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	I = c + ax
	J = q & 65535
	K = J << 3
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bq
	bE = *(*float64)(unsafe.Add(a, uint32(I+K+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = bE
h:
	t = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = u
	V = 4681811220779499520
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = V
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	bt = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bw
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	az = m.ExcPending
	if az == 0 {
		m.G0 = b + 2640
		return
	}
a:
	return
j:
	e = base.I32_trunc_sat_f64_u(bx)
	goto k
d:
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aI
	Fn9162(m, b+480, b+400, 269176, 3162120)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto m
x:
	Fn10017(m, 42, 96824)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn10017(m, 42, 96824)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn10017(m, 42, 96824)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	g = base.I32_trunc_sat_f64_u(bz)
	goto p
e:
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aW
	Fn9162(m, b+480, b+304, 278016, 3162264)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto r
f:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bc
	D = 0
	bB = *(*float64)(unsafe.Add(a, uint32(l1)))
	bd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bd == 7 {
		goto y
	}
	i = D
z:
	if i == 0 {
		j = D
		goto A
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aq
A:
	if j == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[34])))
	if int32(uint32(p)>>16) != j {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	E = c + ar
	F = p & 65535
	G = F << 3
	be = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = be
	bC = *(*float64)(unsafe.Add(a, uint32(E+G+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = bC
B:
	T = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = T
	bh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bi
	Fn9881(m, b+528, b+128, b+112)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if au == 0 {
		goto x
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bm
	Fn9166(m, b+512, b+96, 127936, b+80, 3162480, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
t:
	if S == 0 {
		goto b
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ba
	ap = Fn10003(m, b+160)
	a = m.M
	if ap == 0 {
		goto b
	}
	goto f
y:
	i = base.I32_trunc_sat_f64_u(bB)
	goto z
i:
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bg
	Fn9162(m, b+480, b+144, 278056, 3162408)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto B
u:
	k = base.I32_trunc_sat_f64_u(bD)
	goto v
g:
	br = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	Fn9162(m, b+480, b+64, 245008, 3162552)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn1928(m *base.Module, l0 int32, l1 int32) {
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
	Q = *(*int32)(unsafe.Add(a, _consts[2]))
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
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = 4695331159352016896
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4695330953193586688
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(n)
	o = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[35])))
	if o != 0 {
		goto c
	}
	T = Fn10115(m, 824696)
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
	Fn9394(m, b+272, b+176, 2526936, b+160)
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
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = 4695331159352016896
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4695331571668877312
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36])))
	if q != 0 {
		goto e
	}
	W = Fn10115(m, 824744)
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
	Fn9394(m, b+272, b+144, 2527008, b+128)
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
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = 4695331159352016896
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4695331983985737728
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(r)
	s = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[37])))
	if s != 0 {
		goto g
	}
	Z = Fn10115(m, 824800)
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
	Fn9394(m, b+272, b+112, 2527080, b+96)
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
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = 4695331159352016896
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4695331983985737728
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(t)
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[38])))
	if u != 0 {
		goto i
	}
	ac = Fn10115(m, 824832)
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
	Fn9394(m, b+272, b+80, 2527152, b+64)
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
	w = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[39])))
	if w != 0 {
		goto k
	}
	ae = Fn10115(m, 824864)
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
	Fn9394(m, b+272, b+48, 2527224, b+32)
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
	ah = *(*int32)(unsafe.Add(a, _consts[3]))
	ai = Fn10113(m, ah+6670, ag)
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
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4695333564533702656
	G = 4695333289655795712
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = G
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 4694703544370987008
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 4695334045570039808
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
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = 4695334183008993280
	y = 17347
	*(*uint16)(unsafe.Add(a, uint32(c)+93)) = uint16(y)
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = 4695334526606376960
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = 4695334732764807168
	al = 67
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(al)
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = 4695334938923237376
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = 4695335213801144320
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = 4695335488679051264
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = 4695335763556958208
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = 4695336038434865152
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = 4695336313312772096
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = 4695336794349109248
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = 4846791580151137091
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = 4695337344104923136
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = 4695241617873829888
	am = 17219
	*(*uint16)(unsafe.Add(a, uint32(c)+232)) = uint16(am)
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = 4694548032195133440
	*(*uint16)(unsafe.Add(a, uint32(c)+234)) = uint16(y)
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = G
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(x)
	z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[40])))
	if z != 0 {
		goto n
	}
	an = Fn10115(m, 825424)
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
	Fn9394(m, b+272, b+16, 2527296, b)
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
	ap = *(*int32)(unsafe.Add(a, _consts[3]))
	aq = Fn10113(m, ap+6671, h)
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
func Fn1976(m *base.Module, l0 int32, l1 int32) {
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
	Q = *(*int32)(unsafe.Add(a, _consts[2]))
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
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = 4694922415904391168
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4694922209745960960
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(n)
	o = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[41])))
	if o != 0 {
		goto c
	}
	T = Fn10115(m, 777120)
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
	Fn9394(m, b+272, b+176, 2512968, b+160)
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
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = 4694922415904391168
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4694922896940728320
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[42])))
	if q != 0 {
		goto e
	}
	W = Fn10115(m, 777168)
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
	Fn9394(m, b+272, b+144, 2513040, b+128)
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
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = 4694922415904391168
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4694923309257588736
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(r)
	s = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[43])))
	if s != 0 {
		goto g
	}
	Z = Fn10115(m, 777216)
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
	Fn9394(m, b+272, b+112, 2513112, b+96)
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
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = 4694922415904391168
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4694923309257588736
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(t)
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44])))
	if u != 0 {
		goto i
	}
	ac = Fn10115(m, 777248)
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
	Fn9394(m, b+272, b+80, 2513184, b+64)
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
	w = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[45])))
	if w != 0 {
		goto k
	}
	ae = Fn10115(m, 777280)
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
	Fn9394(m, b+272, b+48, 2513256, b+32)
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
	ah = *(*int32)(unsafe.Add(a, _consts[3]))
	ai = Fn10113(m, ah+6525, ag)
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
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4694924821086076928
	G = 4694924683647123456
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = G
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 4694703544370987008
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 4694925027244507136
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
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = 4694925164683460608
	y = 17347
	*(*uint16)(unsafe.Add(a, uint32(c)+93)) = uint16(y)
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = 4694925508280844288
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = 4694925714439274496
	al = 67
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(al)
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = 4694925920597704704
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = 4694926195475611648
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = 4694926401634041856
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = 4694926607792472064
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = 4694926813950902272
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = 4694927020109332480
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = 4694927432426192896
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = 4846791580151137091
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = 4694927844743053312
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = 4694928050901483520
	am = 17219
	*(*uint16)(unsafe.Add(a, uint32(c)+232)) = uint16(am)
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = 4694548032195133440
	*(*uint16)(unsafe.Add(a, uint32(c)+234)) = uint16(y)
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = G
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(x)
	z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[46])))
	if z != 0 {
		goto n
	}
	an = Fn10115(m, 777776)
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
	Fn9394(m, b+272, b+16, 2513328, b)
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
	ap = *(*int32)(unsafe.Add(a, _consts[3]))
	aq = Fn10113(m, ap+6526, h)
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
func Fn2049(m *base.Module, l0 int32, l1 int32) {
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
	Q = *(*int32)(unsafe.Add(a, _consts[2]))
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
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = 4695395893099102208
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4695395824379625472
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(n)
	o = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[47])))
	if o != 0 {
		goto c
	}
	T = Fn10115(m, 832224)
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
	Fn9394(m, b+272, b+176, 2528664, b+160)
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
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = 4695395893099102208
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4695396236696485888
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[48])))
	if q != 0 {
		goto e
	}
	W = Fn10115(m, 832272)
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
	Fn9394(m, b+272, b+144, 2528736, b+128)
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
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = 4695395893099102208
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4695396649013346304
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(r)
	s = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[49])))
	if s != 0 {
		goto g
	}
	Z = Fn10115(m, 832312)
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
	Fn9394(m, b+272, b+112, 2528808, b+96)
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
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = 4695395893099102208
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4695396649013346304
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(t)
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[50])))
	if u != 0 {
		goto i
	}
	ac = Fn10115(m, 832344)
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
	Fn9394(m, b+272, b+80, 2528880, b+64)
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
	w = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[51])))
	if w != 0 {
		goto k
	}
	ae = Fn10115(m, 832376)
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
	Fn9394(m, b+272, b+48, 2528952, b+32)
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
	ah = *(*int32)(unsafe.Add(a, _consts[3]))
	ai = Fn10113(m, ah+6691, ag)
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
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4695397748524974080
	G = 4695397679805497344
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = G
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
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = 4695397885963927552
	y = 17347
	*(*uint16)(unsafe.Add(a, uint32(c)+93)) = uint16(y)
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = 4695398092122357760
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = 4695398229561311232
	al = 67
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(al)
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = 4695398367000264704
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = 4695398504439218176
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = 4695398710597648384
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = 4695398916756078592
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = 4695399122914508800
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = 4695399329072939008
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = 4695399603950845952
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = 4846791580151137091
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = 4695399878828752896
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = 4695400084987183104
	am = 17219
	*(*uint16)(unsafe.Add(a, uint32(c)+232)) = uint16(am)
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = 4694548032195133440
	*(*uint16)(unsafe.Add(a, uint32(c)+234)) = uint16(y)
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = G
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(x)
	z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[52])))
	if z != 0 {
		goto n
	}
	an = Fn10115(m, 832728)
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
	Fn9394(m, b+272, b+16, 2529024, b)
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
	ap = *(*int32)(unsafe.Add(a, _consts[3]))
	aq = Fn10113(m, ap+6692, h)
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
func Fn2106(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, b, O, P, h, n, d, i, Q, o, R, S, p, j, T, q int32
	var U, V, r, k, W, s, X, Y, t, l, Z, u, aa, ab, v, e int32
	var w, ac, ad, g, ae, af, ag, ah, x, c, ai, aj, ak, al, am, y int32
	var an, ao, ap, aq int32
	var f, z, ar, as, at, au, A, av, aw, ax, ay, B, az, aA, aB, aC int64
	var C, aD, aE, aF, aG, D, aH, aI, aJ, E, aK, aL, F, aM, aN, aO int64
	var G int64
	var H, I, J, K, L, aP, aQ float64
	N = m.G0
	b = N - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[2]))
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
	n = 2
	Fn9120(m, b+368, n)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	H = *(*float64)(unsafe.Add(a, uint32(b)+368))
	i = d + base.I32_trunc_sat_f64_u(H)
	Q = 17219
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(Q)
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = 4695279276147081216
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4695279001269174272
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(n)
	o = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[53])))
	if o != 0 {
		goto c
	}
	R = Fn10115(m, 818688)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(R)
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z
	ar = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = at
	Fn9394(m, b+272, b+176, 2525640, b+160)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
d:
	au = *(*int64)(unsafe.Add(a, uint32(b)+376))
	p = 2
	Fn9120(m, b+352, p)
	a = m.M
	I = *(*float64)(unsafe.Add(a, uint32(b)+352))
	j = d + base.I32_trunc_sat_f64_u(I)
	T = 17219
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(T)
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = 4695279276147081216
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4695279963341848576
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[54])))
	if q != 0 {
		goto e
	}
	U = Fn10115(m, 818744)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(U)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	av = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ax
	Fn9394(m, b+272, b+144, 2525712, b+128)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
f:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+360))
	r = 2
	Fn9120(m, b+336, r)
	a = m.M
	J = *(*float64)(unsafe.Add(a, uint32(b)+336))
	k = d + base.I32_trunc_sat_f64_u(J)
	W = 17219
	*(*uint16)(unsafe.Add(a, uint32(k)+16)) = uint16(W)
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = 4695279276147081216
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4695280444378185728
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(r)
	s = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[55])))
	if s != 0 {
		goto g
	}
	X = Fn10115(m, 818800)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(X)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	az = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aB
	Fn9394(m, b+272, b+112, 2525784, b+96)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
h:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+344))
	t = 2
	Fn9120(m, b+320, t)
	a = m.M
	K = *(*float64)(unsafe.Add(a, uint32(b)+320))
	l = d + base.I32_trunc_sat_f64_u(K)
	Z = 17219
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(Z)
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = 4695279276147081216
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4695280444378185728
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(t)
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[56])))
	if u != 0 {
		goto i
	}
	aa = Fn10115(m, 818832)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(aa)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	aD = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
	Fn9394(m, b+272, b+80, 2525856, b+64)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
j:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+328))
	v = 4
	Fn9120(m, b+304, v)
	a = m.M
	L = *(*float64)(unsafe.Add(a, uint32(b)+304))
	e = d + base.I32_trunc_sat_f64_u(L)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(aC)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(au)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(ay)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(aG)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = I
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = H
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = J
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = K
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(v)
	w = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[57])))
	if w != 0 {
		goto k
	}
	ac = Fn10115(m, 818864)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(ac)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	aH = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aJ
	Fn9394(m, b+272, b+48, 2525928, b+32)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
l:
	g = d + h
	E = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(E)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = L
	if uint32(base.I32_wrap_i64(E)) < 3 {
		goto m
	}
	Fn10056(m, h)
	a = m.M
m:
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[3]))
	ag = Fn10113(m, af+6655, ae)
	a = m.M
	ah = 6
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(ah)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = base.F64_convert_i32_u(ag)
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
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4695282505962487808
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4695282299804057600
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
	ai = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(ai)
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = 4694782365610803200
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = 4695282849559871488
	aj = 17347
	*(*uint16)(unsafe.Add(a, uint32(c)+93)) = uint16(aj)
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = 4695283124437778432
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = 4695283330596208640
	ak = 67
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(ak)
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = 4695283536754638848
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = 4695283811632545792
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = 4695284086510452736
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = 4695284361388359680
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = 4695284636266266624
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = 4695284911144173568
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = 4695285323461033984
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = 4846791580151137091
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = 4695285735777894400
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = 4695285941936324608
	al = 17219
	*(*uint16)(unsafe.Add(a, uint32(c)+232)) = uint16(al)
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = 4694548032195133440
	am = 50115
	*(*uint16)(unsafe.Add(a, uint32(c)+234)) = uint16(am)
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = 4676459347931299840
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(x)
	y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[58])))
	if y != 0 {
		goto n
	}
	an = Fn10115(m, 819440)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(an)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	aM = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = aO
	Fn9394(m, b+272, b+16, 2526000, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
o:
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+368))
	G = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*uint8)(unsafe.Add(a, uint32(g)+48)) = uint8(G)
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = aQ
	if uint32(base.I32_wrap_i64(G)) < 3 {
		goto p
	}
	Fn10056(m, h)
	a = m.M
p:
	ap = *(*int32)(unsafe.Add(a, _consts[3]))
	aq = Fn10113(m, ap+6656, h)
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
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(y)
	goto o
}
func Fn2155(m *base.Module, l0 int32, l1 int32) {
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
	Q = *(*int32)(unsafe.Add(a, _consts[2]))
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
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = 4694972237525024768
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4694972100086071296
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(n)
	o = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[59])))
	if o != 0 {
		goto c
	}
	T = Fn10115(m, 782912)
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
	Fn9394(m, b+272, b+176, 2514984, b+160)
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
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = 4694972237525024768
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4694972649841885184
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[60])))
	if q != 0 {
		goto e
	}
	W = Fn10115(m, 782960)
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
	Fn9394(m, b+272, b+144, 2515056, b+128)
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
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = 4694972237525024768
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4694973062158745600
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(r)
	s = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[61])))
	if s != 0 {
		goto g
	}
	Z = Fn10115(m, 783008)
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
	Fn9394(m, b+272, b+112, 2515128, b+96)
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
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = 4694972237525024768
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4694973062158745600
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(t)
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[62])))
	if u != 0 {
		goto i
	}
	ac = Fn10115(m, 783040)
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
	Fn9394(m, b+272, b+80, 2515200, b+64)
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
	w = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[63])))
	if w != 0 {
		goto k
	}
	ae = Fn10115(m, 783072)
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
	Fn9394(m, b+272, b+48, 2515272, b+32)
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
	ah = *(*int32)(unsafe.Add(a, _consts[3]))
	ai = Fn10113(m, ah+6545, ag)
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
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4694974299109326848
	G = 4694974161670373376
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = G
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 4694974573987233792
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 4694974780145664000
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 4694781815854989312
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 4694781884574466048
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 4694782022013419520
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 4694477800889909248
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 4694782159452372992
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -4340410372440505533
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 4694450656696598528
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = 4694451137732935680
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = 4694782228171849728
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = -1010580541
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = 4694782296891326464
	ak = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(ak)
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = 4694782365610803200
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = 4694974986304094208
	y = 17347
	*(*uint16)(unsafe.Add(a, uint32(c)+93)) = uint16(y)
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = 4694975261182001152
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = 4694975467340431360
	al = 67
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(al)
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = 4694975673498861568
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = 4694975948376768512
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = 4694976154535198720
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = 4694976360693628928
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = 4694976566852059136
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = 4694976773010489344
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = 4694977116607873024
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = 4846791580151137091
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = 4694977666363686912
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = 4694977941241593856
	am = 17219
	*(*uint16)(unsafe.Add(a, uint32(c)+232)) = uint16(am)
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = 4694548032195133440
	*(*uint16)(unsafe.Add(a, uint32(c)+234)) = uint16(y)
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = G
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(x)
	z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[64])))
	if z != 0 {
		goto n
	}
	an = Fn10115(m, 783584)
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
	Fn9394(m, b+272, b+16, 2515344, b)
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
	ap = *(*int32)(unsafe.Add(a, _consts[3]))
	aq = Fn10113(m, ap+6546, h)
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
func Fn2205(m *base.Module, l0 int32, l1 int32) {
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
	Q = *(*int32)(unsafe.Add(a, _consts[2]))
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
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = 4695126444030820352
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4695126306591866880
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(n)
	o = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[65])))
	if o != 0 {
		goto c
	}
	T = Fn10115(m, 800872)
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
	Fn9394(m, b+272, b+176, 2520600, b+160)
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
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = 4695126444030820352
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4695126925067157504
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[66])))
	if q != 0 {
		goto e
	}
	W = Fn10115(m, 800920)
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
	Fn9394(m, b+272, b+144, 2520672, b+128)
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
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = 4695126444030820352
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4695127337384017920
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(r)
	s = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[67])))
	if s != 0 {
		goto g
	}
	Z = Fn10115(m, 800968)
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
	Fn9394(m, b+272, b+112, 2520744, b+96)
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
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = 4695126444030820352
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4695127337384017920
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(t)
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[68])))
	if u != 0 {
		goto i
	}
	ac = Fn10115(m, 801000)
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
	Fn9394(m, b+272, b+80, 2520816, b+64)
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
	w = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[69])))
	if w != 0 {
		goto k
	}
	ae = Fn10115(m, 801032)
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
	Fn9394(m, b+272, b+48, 2520888, b+32)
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
	ah = *(*int32)(unsafe.Add(a, _consts[3]))
	ai = Fn10113(m, ah+6599, ag)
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
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4695128849212506112
	G = 4695128711773552640
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = G
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 4694703544370987008
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 4695129192809889792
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
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = 4695129330248843264
	y = 17347
	*(*uint16)(unsafe.Add(a, uint32(c)+93)) = uint16(y)
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = 4695129673846226944
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = 4695129880004657152
	al = 67
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(al)
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = 4695130086163087360
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = 4695130429760471040
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = 4695130704638377984
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = 4695130979516284928
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = 4695131185674715136
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = 4695131391833145344
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = 4695131804150005760
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = 4846791580151137091
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = 4695132285186342912
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = 4695132491344773120
	am = 17219
	*(*uint16)(unsafe.Add(a, uint32(c)+232)) = uint16(am)
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = 4694548032195133440
	*(*uint16)(unsafe.Add(a, uint32(c)+234)) = uint16(y)
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = G
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(x)
	z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[70])))
	if z != 0 {
		goto n
	}
	an = Fn10115(m, 801576)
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
	Fn9394(m, b+272, b+16, 2520960, b)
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
	ap = *(*int32)(unsafe.Add(a, _consts[3]))
	aq = Fn10113(m, ap+6600, h)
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
func Fn2249(m *base.Module, l0 int32, l1 int32) {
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
	R = *(*int32)(unsafe.Add(a, _consts[2]))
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
	T = 49987
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(T)
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = 4695368886344744960
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4695368748905791488
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(n)
	o = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[71])))
	if o != 0 {
		goto c
	}
	U = Fn10115(m, 829080)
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
	Fn9394(m, b+272, b+176, 2527800, b+160)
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
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = 4695368886344744960
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4686654569499852800
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[72])))
	if q != 0 {
		goto e
	}
	X = Fn10115(m, 829112)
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
	Fn9394(m, b+272, b+144, 2527872, b+128)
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
	Z = 49987
	*(*uint16)(unsafe.Add(a, uint32(k)+16)) = uint16(Z)
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = 4695368886344744960
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4695369504820035584
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(r)
	s = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[73])))
	if s != 0 {
		goto g
	}
	aa = Fn10115(m, 829168)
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
	Fn9394(m, b+272, b+112, 2527944, b+96)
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
	ac = 49987
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(ac)
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = 4695368886344744960
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4695369504820035584
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(t)
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[74])))
	if u != 0 {
		goto i
	}
	ad = Fn10115(m, 829200)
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
	Fn9394(m, b+272, b+80, 2528016, b+64)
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
	w = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[75])))
	if w != 0 {
		goto k
	}
	af = Fn10115(m, 829232)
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
	Fn9394(m, b+272, b+48, 2528088, b+32)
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
	ai = *(*int32)(unsafe.Add(a, _consts[3]))
	aj = Fn10113(m, ai+6681, ah)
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
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4695371085368000512
	H = 4695370879209570304
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = H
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
	y = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(y)
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = 4694782365610803200
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = 4695371360245907456
	z = 17347
	*(*uint16)(unsafe.Add(a, uint32(c)+93)) = uint16(z)
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = 4695371635123814400
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = 4695371772562767872
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(y)
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = 4695371978721198080
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = 4695372391038058496
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = 4695372665915965440
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = 4695372940793872384
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = 4695373146952302592
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = 4695373353110732800
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = 4695373765427593216
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = 4846791580151137091
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = 4695374177744453632
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = 4695374383902883840
	al = 17219
	*(*uint16)(unsafe.Add(a, uint32(c)+232)) = uint16(al)
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = 4694548032195133440
	*(*uint16)(unsafe.Add(a, uint32(c)+234)) = uint16(z)
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = H
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(x)
	A = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[76])))
	if A != 0 {
		goto n
	}
	am = Fn10115(m, 829736)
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
	Fn9394(m, b+272, b+16, 2528160, b)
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
	ao = *(*int32)(unsafe.Add(a, _consts[3]))
	ap = Fn10113(m, ao+6682, h)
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
func Fn2295(m *base.Module, l0 int32, l1 int32) {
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
	Q = *(*int32)(unsafe.Add(a, _consts[2]))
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
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = 4695034016334610432
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4695033947615133696
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(n)
	o = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[77])))
	if o != 0 {
		goto c
	}
	T = Fn10115(m, 790104)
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
	Fn9394(m, b+272, b+176, 2517144, b+160)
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
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = 4695034016334610432
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4695034428651470848
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[78])))
	if q != 0 {
		goto e
	}
	W = Fn10115(m, 790152)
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
	Fn9394(m, b+272, b+144, 2517216, b+128)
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
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = 4695034016334610432
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4695034840968331264
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(r)
	s = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[79])))
	if s != 0 {
		goto g
	}
	Z = Fn10115(m, 790192)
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
	Fn9394(m, b+272, b+112, 2517288, b+96)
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
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = 4695034016334610432
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4695034840968331264
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(t)
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[80])))
	if u != 0 {
		goto i
	}
	ac = Fn10115(m, 790224)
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
	Fn9394(m, b+272, b+80, 2517360, b+64)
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
	w = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[81])))
	if w != 0 {
		goto k
	}
	ae = Fn10115(m, 790256)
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
	Fn9394(m, b+272, b+48, 2517432, b+32)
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
	ah = *(*int32)(unsafe.Add(a, _consts[3]))
	ai = Fn10113(m, ah+6570, ag)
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
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4695036146638389248
	G = 4695036009199435776
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = G
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 4694703544370987008
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 4695036352796819456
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
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = 4695036490235772928
	y = 17347
	*(*uint16)(unsafe.Add(a, uint32(c)+93)) = uint16(y)
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = 4695036627674726400
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = 4695036765113679872
	al = 67
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(al)
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = 4695036902552633344
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = 4695037039991586816
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = 4695037246150017024
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = 4695037452308447232
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = 4695037589747400704
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = 4695037727186354176
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = 4695038002064261120
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = 4846791580151137091
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = 4695038345661644800
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = 4695038551820075008
	am = 17219
	*(*uint16)(unsafe.Add(a, uint32(c)+232)) = uint16(am)
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = 4694548032195133440
	*(*uint16)(unsafe.Add(a, uint32(c)+234)) = uint16(y)
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = G
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(x)
	z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[82])))
	if z != 0 {
		goto n
	}
	an = Fn10115(m, 790640)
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
	Fn9394(m, b+272, b+16, 2517504, b)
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
	ap = *(*int32)(unsafe.Add(a, _consts[3]))
	aq = Fn10113(m, ap+6571, h)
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
func Fn2349(m *base.Module, l0 int32, l1 int32) {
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
	P = *(*int32)(unsafe.Add(a, _consts[2]))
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
	R = 17347
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(R)
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = 4695202585211043840
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4695202447772090368
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(n)
	o = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[83])))
	if o != 0 {
		goto c
	}
	S = Fn10115(m, 809728)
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
	Fn9394(m, b+272, b+176, 2523192, b+160)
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
	U = 17347
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(U)
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = 4695202585211043840
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4695202997527904256
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[84])))
	if q != 0 {
		goto e
	}
	V = Fn10115(m, 809776)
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
	Fn9394(m, b+272, b+144, 2523264, b+128)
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
	X = 17347
	*(*uint16)(unsafe.Add(a, uint32(k)+16)) = uint16(X)
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = 4695202585211043840
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4695203409844764672
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(r)
	s = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[85])))
	if s != 0 {
		goto g
	}
	Y = Fn10115(m, 809824)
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
	Fn9394(m, b+272, b+112, 2523336, b+96)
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
	aa = 17347
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(aa)
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = 4695202585211043840
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4695203409844764672
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(t)
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[86])))
	if u != 0 {
		goto i
	}
	ab = Fn10115(m, 809856)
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
	Fn9394(m, b+272, b+80, 2523408, b+64)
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
	w = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[87])))
	if w != 0 {
		goto k
	}
	ad = Fn10115(m, 809888)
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
	Fn9394(m, b+272, b+48, 2523480, b+32)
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
	ag = *(*int32)(unsafe.Add(a, _consts[3]))
	ah = Fn10113(m, ag+6629, af)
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
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4695204990392729600
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4695204784234299392
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 4694703544370987008
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 4694453680353574912
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 4694781815854989312
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 4694781884574466048
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 4694782022013419520
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 4694477800889909248
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 4694782159452372992
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -4340410370284600509
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 4694450656696598528
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = 4694451137732935680
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = 4694782228171849728
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = -1010580541
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = 4694782296891326464
	y = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(y)
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = 4694782365610803200
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = 4695205127831683072
	aj = 50115
	*(*uint16)(unsafe.Add(a, uint32(c)+93)) = uint16(aj)
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = 4695205471429066752
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = 4695205677587496960
	*(*uint8)(unsafe.Add(a, uint32(c)+95)) = uint8(y)
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = 4695205952465403904
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = 4695206158623834112
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = 4695206296062787584
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = 4695206433501741056
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = 4695206570940694528
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = 4695206708379648000
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = 4695207464293892096
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = 4846932869551211459
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = 4695208288927612928
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = 4695208838683426816
	ak = 49987
	*(*uint16)(unsafe.Add(a, uint32(c)+232)) = uint16(ak)
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = 4694548032195133440
	al = 17347
	*(*uint16)(unsafe.Add(a, uint32(c)+234)) = uint16(al)
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = 4695208976122380288
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(x)
	z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[88])))
	if z != 0 {
		goto n
	}
	am = Fn10115(m, 810480)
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
	Fn9394(m, b+272, b+16, 2523552, b)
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
	ao = *(*int32)(unsafe.Add(a, _consts[3]))
	ap = Fn10113(m, ao+6630, h)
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
func Fn2569(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var R, b, S, T, d, e, U, V, n, o, W, X, Y, Z, f, p int32
	var q, r, s, g, aa, h, l, ab, t, u, v, ac, ad, w, x, ae int32
	var af, ag, ah, ai, aj, ak, al, am, i, j, y, z, an, ao, ap, aq int32
	var c, A, ar, as, at, B, au, av, C, aw, ax, ay, D, E, az, aA int64
	var aB, aC, aD, F, aE, aF, aG, aH, aI, G, aJ, aK, aL, aM, aN, aO int64
	var aP, aQ, aR, H, aS, k, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int64
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, I, bd, be, bf, bg, bh int64
	var bi, bj, bk, bl, bm, bn, J int64
	var bo, K, L, bp, N, O, P, bq, Q, br, bs, bt float64
	R = m.G0
	b = R - 2816
	m.G0 = b
	if 33030144 <= uint32(b+736) {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(S-(b+736)) < 131073 {
		goto d
	}
	Fn8678(m, b+736)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c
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
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = d + l1
	A = int64(*(*uint8)(unsafe.Add(a, uint32(e)+64)))
	bo = *(*float64)(unsafe.Add(a, uint32(e)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = A
	ar = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = at
	Fn9900(m, b+688, b+464, b+448)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if 1 < uint64(B+-1) {
		goto i
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+688))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) != 1 {
		goto c
	}
e:
	C = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = C
	aw = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aw
	if base.I32_wrap_i64(C) != 72 {
		goto j
	}
	bp = *(*float64)(unsafe.Add(a, uint32(b)+720))
	W = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(bp))))
	O = base.F64_convert_i32_u(W)
k:
	if base.F64_gt(O, float64(0)) != 0 {
		goto f
	}
b:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	m.G0 = b + 2816
	return
a:
	return
c:
	n = 0
	o = Fn10106(m, n, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+o))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(o)
	goto e
i:
	if B == 0 {
		goto c
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = av
	V = Fn10003(m, b+432)
	a = m.M
	if V != 0 {
		goto e
	}
	goto c
g:
	Fn10017(m, 42, 97192)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(e)+80)))
	P = *(*float64)(unsafe.Add(a, uint32(e)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = base.I64_extend_i32_u(f)
	if f == 0 {
		goto g
	}
	p = base.I32_trunc_sat_f64_u(P)
	if f != 7 {
		goto l
	}
	if p == 0 {
		goto g
	}
l:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	r = d + q
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(r)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aD
	bq = *(*float64)(unsafe.Add(a, uint32(r)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = bq
	Q = *(*float64)(unsafe.Add(a, uint32(e)+88))
	F = int64(*(*uint8)(unsafe.Add(a, uint32(e)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = Q
	s = 0
	if F == 7 {
		goto m
	}
	g = s
n:
	if g == 0 {
		h = s
		goto o
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(d+g)+6)))
	h = aa
o:
	if h == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(d+h<<2&28)+uint32(_consts[89])))
	if int32(uint32(l)>>16) != h {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d+g)+12))
	t = d + ab
	u = l & 65535
	v = u << 3
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(t+u+v&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = aE
	br = *(*float64)(unsafe.Add(a, uint32(t+v+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = br
	w = q
p:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aI
	x = d + w
	bs = *(*float64)(unsafe.Add(a, uint32(x)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = bs
	G = int64(*(*uint8)(unsafe.Add(a, uint32(x)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = G
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aJ
	Fn10157(m, b+624, b+352, 128816, 4281792)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aL
	Fn10157(m, b+608, b+336, 183536, 4281864)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aR
	Fn9870(m, b+592, b+320, b+304, b+288)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	bt = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bt
	H = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = H
	aS = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aS
	Fn10157(m, b+560, b+272, 268120, 4281936)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = k
	aT = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a2
	Fn9924(m, b+544, b+256, b+240, b+224, b+208, b+192, b+176)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if f != 72 {
		goto q
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d+p)+12))
	if aj == 0 {
		goto r
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a4
	Fn10157(m, b+528, b+96, 111680, 4282008)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ba
	Fn9870(m, b+2800, b+80, b+64, b+48)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
s:
	az = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aC
	Y = Fn10149(m, b+400, b+384)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 1 {
		goto b
	}
	goto f
j:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ay
	Fn9872(m, b+2800, b+416)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	D = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = 0
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = E
	if D != E {
		goto s
	}
	O = N
	goto k
m:
	g = base.I32_trunc_sat_f64_u(Q)
	goto n
h:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aG
	Fn9162(m, b+2784, b+368, 318152, 4281720)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	w = ad
	goto p
q:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bh
	Fn10157(m, b+512, b+160, 111680, 6242208)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bn
	Fn9870(m, b+2800, b+144, b+128, b+112)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
r:
	am = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
	i = Fn10049(m, am, 72)
	a = m.M
	j = d + i
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	y = 16
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = i + y
	z = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = z
	bb = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bc
	Fn10109(m, i, z, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(i)
	I = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	bd = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b))) = bf
	Fn9301(m, b+2800, b+y, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2866(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var al, b, am, an, w, c, d, ao, e, q, ap, x, y, z, aq, ar int32
	var A, f, as, g, r, at, B, C, D, au, av, E, h, aw, i, s int32
	var ax, F, G, H, ay, az, I, j, aA, k, t, aB, J, K, L, aC int32
	var aD, N, l, aE, n, u, aF, O, P, Q, aG, aH, aI, R, o, aJ int32
	var p, v, aK, S, T, U, aL, aM, aN int32
	var V, aO, aP, aQ, aR, aS, aT, W, X, Y, Z, aU, aV, aW, aX, aY int64
	var aZ, aa, ab, a0, a1, a2, a3, a4, a5, a6, a7, ac, ad, ae, af, a8 int64
	var a9, ba, bb, bc, bd, ag, ah, be, bf, bg, bh, bi, bj, bk, bl, bm int64
	var bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, ai, aj, bA int64
	var bB, bC, bD, ak int64
	var bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP float64
	al = m.G0
	b = al - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(am-(b+448)) < 131073 {
		goto b
	}
	Fn8678(m, b+448)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
b:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = V
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aP
	w = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bE = *(*float64)(unsafe.Add(a, uint32(l2)))
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aQ == 7 {
		goto i
	}
	d = w
j:
	if d == 0 {
		e = w
		goto k
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = ao
k:
	if e == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[91])))
	if int32(uint32(q)>>16) != e {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	x = c + ap
	y = q & 65535
	z = y << 3
	aR = int64(*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aR
	bF = *(*float64)(unsafe.Add(a, uint32(x+z+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = bF
l:
	W = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = X
	Y = 4683248282477002752
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Y
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = W
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aU
	Fn9870(m, b+384, b+320, b+304, b+288)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	A = 0
	bG = *(*float64)(unsafe.Add(a, uint32(l2)))
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aW == 7 {
		goto m
	}
	f = A
n:
	if f == 0 {
		g = A
		goto o
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = as
o:
	if g == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[92])))
	if int32(uint32(r)>>16) != g {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	B = c + at
	C = r & 65535
	D = C << 3
	aX = int64(*(*uint8)(unsafe.Add(a, uint32(B+C+D&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aX
	bH = *(*float64)(unsafe.Add(a, uint32(B+D+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = bH
p:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aa
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a1
	Fn9881(m, b+384, b+256, b+240)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a3
	E = 0
	bI = *(*float64)(unsafe.Add(a, uint32(l2)))
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a4 == 7 {
		goto q
	}
	h = E
r:
	if h == 0 {
		i = E
		goto s
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = aw
s:
	if i == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[93])))
	if int32(uint32(s)>>16) != i {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	F = c + ax
	G = s & 65535
	H = G << 3
	a5 = int64(*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a5
	bJ = *(*float64)(unsafe.Add(a, uint32(F+H+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = bJ
t:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ad
	ae = 4633781804099174400
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ae
	af = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ac
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a8
	Fn9870(m, b+384, b+208, b+192, b+176)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	I = 0
	bK = *(*float64)(unsafe.Add(a, uint32(l2)))
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ba == 7 {
		goto u
	}
	j = I
v:
	if j == 0 {
		k = I
		goto w
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = aA
w:
	if k == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[94])))
	if int32(uint32(t)>>16) != k {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	J = c + aB
	K = t & 65535
	L = K << 3
	bb = int64(*(*uint8)(unsafe.Add(a, uint32(J+K+L&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bb
	bL = *(*float64)(unsafe.Add(a, uint32(J+L+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = bL
x:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ag
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bf
	Fn9881(m, b+384, b+144, b+128)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bh
	N = 0
	bM = *(*float64)(unsafe.Add(a, uint32(l2)))
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bi == 7 {
		goto y
	}
	l = N
z:
	if l == 0 {
		n = N
		goto A
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = aE
A:
	if n == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[95])))
	if int32(uint32(u)>>16) != n {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	O = c + aF
	P = u & 65535
	Q = P << 3
	bj = int64(*(*uint8)(unsafe.Add(a, uint32(O+P+Q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bj
	bN = *(*float64)(unsafe.Add(a, uint32(O+Q+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = bN
B:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bp
	Fn10157(m, b+400, b+96, 133880, 3854976)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	bu = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bs
	Fn9870(m, b+384, b+80, b+64, b+48)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	R = 0
	bO = *(*float64)(unsafe.Add(a, uint32(l2)))
	bw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bw == 7 {
		goto C
	}
	o = R
D:
	if o == 0 {
		p = R
		goto E
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = aJ
E:
	if p == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[96])))
	if int32(uint32(v)>>16) != p {
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	S = c + aK
	T = v & 65535
	U = T << 3
	bx = int64(*(*uint8)(unsafe.Add(a, uint32(S+T+U&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bx
	bP = *(*float64)(unsafe.Add(a, uint32(S+U+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = bP
F:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	bA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bB
	Fn9881(m, b+384, b+16, b)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aN == 0 {
		goto G
	}
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bD
H:
	m.G0 = b + 2496
	return
a:
	return
i:
	d = base.I32_trunc_sat_f64_u(bE)
	goto j
c:
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aT
	Fn9162(m, b+384, b+336, 444072, 3854616)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto l
m:
	f = base.I32_trunc_sat_f64_u(bG)
	goto n
d:
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aZ
	Fn9162(m, b+384, b+272, 444040, 3854688)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto p
q:
	h = base.I32_trunc_sat_f64_u(bI)
	goto r
e:
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a7
	Fn9162(m, b+384, b+224, 444056, 3854760)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto t
u:
	j = base.I32_trunc_sat_f64_u(bK)
	goto v
f:
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bd
	Fn9162(m, b+384, b+160, 444040, 3854832)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto x
y:
	l = base.I32_trunc_sat_f64_u(bM)
	goto z
g:
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bl
	Fn9162(m, b+384, b+112, 443768, 3854904)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto B
C:
	o = base.I32_trunc_sat_f64_u(bO)
	goto D
h:
	by = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bz
	Fn9162(m, b+384, b+32, 268064, 3855048)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto F
G:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(l0))) = ak
	goto H
}
func Fn3115(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var z, b, A, B, C, D, E, F, G, H, I, J, K, i, h, L int32
	var N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac int32
	var ad int32
	var c, ae, af, ag, ah, ai, e, j, aj, ak, al, k, am, an, l, n int64
	var ao, ap, aq, ar, as, at, au, av, aw, ax, o, ay, az, aA, aB, aC int64
	var aD, aE, aF, aG, aH, aI, aJ, p, q, aK, aL, r, aM, aN, aO, aP int64
	var aQ, aR, aS, aT, aU, aV, s, aW, aX, aY, aZ, t, u, f, a0, a1 int64
	var a2, a3, d, v, w, x, a4, a5, a6, a7 int64
	var a8, a9, g, ba, bb, y, bc, bd, be, bf, bg float64
	z = m.G0
	b = z - 2816
	m.G0 = b
	if 33030144 <= uint32(b+752) {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(A-(b+752)) < 131073 {
		goto d
	}
	Fn8678(m, b+752)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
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
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = af
	Fn10157(m, b+736, b+352, 151544, 2754024)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+744))
	if D != 72 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+736))
	F = *(*int32)(unsafe.Add(a, uint32(E+base.I32_trunc_sat_f64_u(a8))))
	g = base.F64_convert_i32_u(F)
	e = 1
f:
	j = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	if j != 72 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 1
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	ba = *(*float64)(unsafe.Add(a, uint32(l5)))
	I = *(*int32)(unsafe.Add(a, uint32(H+base.I32_trunc_sat_f64_u(ba))))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(I)
h:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 1
	bb = *(*float64)(unsafe.Add(a, uint32(b)+720))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_add(bb, float64(1))
i:
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = e
	n = *(*int64)(unsafe.Add(a, uint32(b)+600))
	y = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if e != 1 {
		goto j
	}
	if n != 1 {
		goto b
	}
	if base.F64_ne(g, y) != 0 {
		goto b
	}
c:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if O == 0 {
		goto k
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ax
l:
	m.G0 = b + 2816
	return
a:
	return
e:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ah
	Fn9872(m, b+2800, b+336)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	g = a9
	e = ai
	goto f
m:
	k = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = k
	am = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = an
	l = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k
	Fn9558(m, b+592, b+304, b+288)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto i
g:
	aj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ak
	Fn9872(m, b+720, b+320)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if al != 1 {
		goto m
	}
	goto h
b:
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = az
	Fn10157(m, b+704, b+208, 97528, 2754096)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if aA&4294967167 != 67 {
		goto n
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = aC
o:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aG
	if j != 72 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 1
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	bc = *(*float64)(unsafe.Add(a, uint32(l5)))
	S = *(*int32)(unsafe.Add(a, uint32(R+base.I32_trunc_sat_f64_u(bc))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(S)
q:
	bd = *(*float64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = base.F64_add(bd, float64(1))
r:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aP
	Fn9072(m, b+544, b+128)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
s:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aT
	Fn10157(m, b+640, b+112, 151544, 2754168)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+648))
	if X != 72 {
		goto t
	}
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	bf = *(*float64)(unsafe.Add(a, uint32(b)+640))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+base.I32_trunc_sat_f64_u(bf))))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = base.F64_convert_i32_u(Z)
u:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aZ
	Fn9072(m, b+544, b+80)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
v:
	t = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = u
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = 4684450323564068864
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = 4685213384633745408
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = 4684453622098952192
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = f
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	Fn10143(m, b+608, 7, b+432)
	a = m.M
	v = 6
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	w = 7
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	x = 4680777130093576192
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a5
	Fn9125(m, b+416, b+64, b+48, b+32, b+16)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b))) = a7
	Fn10015(m, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	i = base.I32_wrap_i64(n)
	h = base.I32_wrap_i64(e)
	if h&-129 != 67 {
		goto w
	}
	if i&-129 == 67 {
		goto x
	}
w:
	if h != i {
		goto b
	}
	if h != 4 {
		goto y
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ar
	L = Fn10146(m, b+272, b+256)
	a = m.M
	if L != 0 {
		goto b
	}
	goto c
y:
	if base.I32_trunc_sat_f64_u(g) != base.I32_trunc_sat_f64_u(y) {
		goto b
	}
	goto c
x:
	as = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = av
	N = Fn10130(m, b+240, b+224)
	a = m.M
	if N != 0 {
		goto c
	}
	goto b
k:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	goto l
n:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aE
	Fn9072(m, b+2800, b+192)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto o
z:
	p = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = p
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = q
	aK = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	Fn9558(m, b+2800, b+160, b+144)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	be = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	r = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = be
	if r&4294967167 != 67 {
		goto r
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aN
	goto s
p:
	aH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aI
	Fn9872(m, b+672, b+176)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if aJ != 1 {
		goto z
	}
	goto q
t:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aV
	Fn9872(m, b+2800, b+96)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	bg = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	s = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = bg
	if s&4294967167 != 67 {
		goto u
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aX
	goto v
}
func Fn3557(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var K, b, L, N, i, j, O, P, Q, R, k, r, e, s, l, S int32
	var T, U, t, V, W, X, Y, u, v, f, w, n, Z, aa, ab, x int32
	var ac, ad, ae, af, ag, ah, ai int32
	var c, aj, y, ak, al, z, A, am, an, ao, ap, aq, ar, g, as, at int64
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, B, C int64
	var aI, D, aJ, aK, aL, aM, aN, h, aO, o, E, aP, aQ, p, aR, aS int64
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8 int64
	var a9, ba, bb, bc, bd, be, bf, bg, bh, bi int64
	var bj, d, F, G, H, I, bk, bl, J, bm, q float64
	K = m.G0
	b = K - 2608
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(L-(b+528)) < 131073 {
		goto g
	}
	Fn8678(m, b+528)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
g:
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
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	Fn9120(m, b+2592, 2)
	a = m.M
	bj = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aj
	*(*float64)(unsafe.Add(a, uint32(l0))) = bj
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	j = i + l1
	d = float64(0)
o:
	y = int64(*(*uint8)(unsafe.Add(a, uint32(j)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = y
	F = *(*float64)(unsafe.Add(a, uint32(j)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = F
	if y != 72 {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(i+base.I32_trunc_sat_f64_u(F))))
	H = base.F64_convert_i32_u(O)
q:
	if base.F64_lt(d, H) != 0 {
		goto h
	}
r:
	m.G0 = b + 2608
	return
a:
	return
h:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = d
	aq = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ar
	I = *(*float64)(unsafe.Add(a, uint32(j)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = I
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = base.I64_extend_i32_u(k)
	if k != 72 {
		goto s
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto i
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto i
	}
	e = base.I32_trunc_sat_f64_u(d)
t:
	if 2147483646 < uint32(e) {
		goto j
	}
	if base.F64_ne(d, base.F64_convert_i32_u(e)) != 0 {
		goto j
	}
	s = base.I32_trunc_sat_f64_u(I)
	l = i + s
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(S) <= uint32(e) {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(T) <= uint32(e) {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)+4))
	g = *(*int64)(unsafe.Add(a, uint32(i+U+e<<3)))
	if g == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(g) {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = g
d:
	C = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = C
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aI
	if base.I32_wrap_i64(C) != 0 {
		goto v
	}
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(s)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aJ
	Fn9424(m, b+432, b+208, e)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
v:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aL
e:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = d
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if u != 72 {
		goto w
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto k
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto k
	}
	f = base.I32_trunc_sat_f64_u(d)
x:
	if 2147483646 < uint32(f) {
		goto l
	}
	if base.F64_ne(d, base.F64_convert_i32_u(f)) != 0 {
		goto l
	}
	bk = *(*float64)(unsafe.Add(a, uint32(l2)))
	w = base.I32_trunc_sat_f64_u(bk)
	n = i + w
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(Z) <= uint32(f) {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(aa) <= uint32(f) {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)+4))
	h = *(*int64)(unsafe.Add(a, uint32(i+ab+f<<3)))
	if h == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(h) {
		goto y
	}
	p = 1
	q = base.F64_reinterpret_i64(h)
m:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = q
f:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if ag != 1 {
		goto z
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b))) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bc
	Fn9292(m, b+2592, b+32, b+16, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
n:
	d = base.F64_add(d, float64(1))
	goto o
A:
	am = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ap
	Q = Fn10149(m, b+336, b+320)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != -1 {
		goto r
	}
	goto h
p:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = al
	Fn9872(m, b+2592, b+352)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	z = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = G
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = A
	if z != A {
		goto A
	}
	H = G
	goto q
c:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = B
	goto d
s:
	if k&127 != 67 {
		goto B
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = az
	Fn9060(m, b+2592, b+272, b+256)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aB
	goto e
i:
	if base.F64_gt(d, float64(0)) != 0 {
		goto C
	}
	r = 0
D:
	e = r
	goto t
C:
	r = -1
	goto D
j:
	as = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = av
	Fn9878(m, b+448, b+240, b+224)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto e
u:
	if g&4398046511104 != 0 {
		t = b + 2592
		*(*int64)(unsafe.Add(a, uint32(t)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(t))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto d
B:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aF
	Fn9878(m, b+2592, b+304, b+288)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aH
	goto e
w:
	if u&-129 != 67 {
		goto E
	}
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aY
	Fn9060(m, b+2592, b+160, b+144)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a0
	goto f
k:
	if base.F64_gt(d, float64(0)) != 0 {
		goto F
	}
	v = 0
G:
	f = v
	goto x
F:
	v = -1
	goto G
l:
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aU
	Fn9878(m, b+400, b+128, b+112)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto f
b:
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(w)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = E
	aP = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aP
	Fn9424(m, b+2592, b+96, f)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	bm = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	p = aQ
	q = bm
	goto m
y:
	if h&4398046511104 == 0 {
		goto H
	}
	x = b + 2592
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(x))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	bl = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	o = aO
	J = bl
I:
	if base.I32_wrap_i64(o) != 0 {
		p = o
		q = J
		goto m
	}
	goto b
H:
	o = int64(uint64(h)>>43) & 255
	J = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto I
E:
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a4
	Fn9878(m, b+2592, b+192, b+176)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a6
	goto f
z:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bi
	Fn9292(m, b+2592, b+80, b+64, b+48)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto n
	goto n
}
func Fn3785(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var R, b, S, T, n, d, e, j, U, o, V, W, X, f, Y, p int32
	var h, Z, q, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int32
	var r, i, an, s, ao, ap, aq, g, t, u, ar, v, w, as, at int32
	var c, x, au, av, aw, y, z, ax, ay, az, aA, aB, aC, A, aD, aE int64
	var aF, B, C, aG, aH, aI, aJ, aK, aL, aM, aN, D, aO, aP, aQ, aR int64
	var aS, E, aT, aU, aV, aW, aX, F, aY, aZ, a0, a1, a2, a3, a4, G int64
	var a5, a6, a7, H, I, a8, a9, ba, bb, J, k, bc, K, L, l, bd int64
	var N, O int64
	var be, P, bf, Q, bg, bh, bi, bj, bk float64
	R = m.G0
	b = R - 2736
	m.G0 = b
	if 33030144 <= uint32(b+688) {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(S-(b+688)) < 131073 {
		goto b
	}
	Fn8678(m, b+688)
	a = m.M
	T = m.ExcPending
	if T != 0 {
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
	n = 2
	d = Fn10114(m, l1, n)
	a = m.M
	Fn9120(m, b+656, n)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	be = *(*float64)(unsafe.Add(a, uint32(b)+656))
	j = e + base.I32_trunc_sat_f64_u(be)
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(n)
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4607182418800017408
	U = 1
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(U)
	o = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[97])))
	if o != 0 {
		goto c
	}
	V = Fn10115(m, 471328)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(V)
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = x
	au = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aw
	Fn9394(m, b+672, b+416, 2288904, b+400)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
d:
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = y
	z = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = z
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = y
	az = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aA
	Fn9304(m, b+672, b+384, b+368, b+352)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aC
	f = *(*int32)(unsafe.Add(a, _consts[3]))
	Y = Fn10113(m, f+3898, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 6
	P = base.F64_convert_i32_u(Y)
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = P
	p = 2
	Fn9120(m, b+640, p)
	a = m.M
	bf = *(*float64)(unsafe.Add(a, uint32(b)+640))
	h = e + base.I32_trunc_sat_f64_u(bf)
	Z = 1538
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(Z)
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = P
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[98])))
	if q != 0 {
		goto e
	}
	aa = Fn10115(m, 471376)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(aa)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = A
	aD = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aF
	Fn9394(m, b+512, b+336, 2288976, b+320)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
f:
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = B
	C = 4691841378164932608
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = C
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = B
	aI = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aJ
	Fn9304(m, b+512, b+304, b+288, b+272)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = Fn10113(m, f+3900, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(ad)
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ae == 0 {
		goto g
	}
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aN
	Fn9166(m, b+672, b+256, 470624, b+240, 4260840, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn10113(m, f+3901, d)
	a = m.M
	D = 6
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(ag)
	aO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	Fn9166(m, b+512, b+224, 470640, b+208, 4261128, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aS
	ai = Fn10113(m, f+3902, d)
	a = m.M
	E = 6
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(ai)
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = E
	Fn9166(m, b+512, b+192, 470680, b+176, 4261416, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aX
	ak = Fn10113(m, f+3903, d)
	a = m.M
	F = 6
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(ak)
	aY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = F
	Fn9166(m, b+512, b+160, 470696, b+144, 4261704, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a2
	am = Fn10113(m, f+3899, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 6
	Q = base.F64_convert_i32_u(am)
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = Q
	r = 2
	Fn9120(m, b+512, r)
	a = m.M
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a4
	bg = *(*float64)(unsafe.Add(a, uint32(b)+640))
	i = e + base.I32_trunc_sat_f64_u(bg)
	an = 1538
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(an)
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = Q
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(r)
	s = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[99])))
	if s != 0 {
		goto h
	}
	ao = Fn10115(m, 471424)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(ao)
	G = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = G
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a7
	Fn9394(m, b+512, b+128, 2289048, b+112)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
i:
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = H
	I = 4691842340237606912
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = I
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = H
	ba = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bb
	Fn9304(m, b+512, b+96, b+80, b+64)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 37
	g = e + d
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(t)
	u = e + t
	J = int64(*(*uint8)(unsafe.Add(a, uint32(u)+2736)))
	bh = *(*float64)(unsafe.Add(a, uint32(u)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = J
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	bc = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bc
	Fn9881(m, b+512, b+48, b+32)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	bi = *(*float64)(unsafe.Add(a, uint32(b)+512))
	K = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(K)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = bi
	if uint32(base.I32_wrap_i64(K)) < 3 {
		goto j
	}
	Fn10056(m, d)
	a = m.M
j:
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 37
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(v)
	w = e + v
	L = int64(*(*uint8)(unsafe.Add(a, uint32(w)+2720)))
	bj = *(*float64)(unsafe.Add(a, uint32(w)+2712))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = L
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	bd = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bd
	Fn9881(m, b+512, b+16, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bk = *(*float64)(unsafe.Add(a, uint32(b)+512))
	N = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(N)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = bk
	if uint32(base.I32_wrap_i64(N)) < 3 {
		goto k
	}
	Fn10056(m, d)
	a = m.M
k:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	m.G0 = b + 2736
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(o)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(q)
	goto f
g:
	Fn10017(m, 42, 96824)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(s)
	goto i
}
func Fn3816(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var z, b, A, B, C, D, E, F, G, H, I, J, K, i, h, L int32
	var N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac int32
	var ad int32
	var c, ae, af, ag, ah, ai, e, j, aj, ak, al, k, am, an, l, n int64
	var ao, ap, aq, ar, as, at, au, av, aw, ax, o, ay, az, aA, aB, aC int64
	var aD, aE, aF, aG, aH, aI, aJ, p, q, aK, aL, r, aM, aN, aO, aP int64
	var aQ, aR, aS, aT, aU, aV, s, aW, aX, aY, aZ, t, u, f, a0, a1 int64
	var a2, a3, d, v, w, x, a4, a5, a6, a7 int64
	var a8, a9, g, ba, bb, y, bc, bd, be, bf, bg float64
	z = m.G0
	b = z - 2816
	m.G0 = b
	if 33030144 <= uint32(b+752) {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(A-(b+752)) < 131073 {
		goto d
	}
	Fn8678(m, b+752)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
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
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = af
	Fn10157(m, b+736, b+352, 151544, 2728752)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+744))
	if D != 72 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+736))
	F = *(*int32)(unsafe.Add(a, uint32(E+base.I32_trunc_sat_f64_u(a8))))
	g = base.F64_convert_i32_u(F)
	e = 1
f:
	j = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	if j != 72 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 1
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	ba = *(*float64)(unsafe.Add(a, uint32(l5)))
	I = *(*int32)(unsafe.Add(a, uint32(H+base.I32_trunc_sat_f64_u(ba))))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(I)
h:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 1
	bb = *(*float64)(unsafe.Add(a, uint32(b)+720))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_add(bb, float64(1))
i:
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = e
	n = *(*int64)(unsafe.Add(a, uint32(b)+600))
	y = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if e != 1 {
		goto j
	}
	if n != 1 {
		goto b
	}
	if base.F64_ne(g, y) != 0 {
		goto b
	}
c:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if O == 0 {
		goto k
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ax
l:
	m.G0 = b + 2816
	return
a:
	return
e:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ah
	Fn9872(m, b+2800, b+336)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	g = a9
	e = ai
	goto f
m:
	k = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = k
	am = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = an
	l = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k
	Fn9558(m, b+592, b+304, b+288)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto i
g:
	aj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ak
	Fn9872(m, b+720, b+320)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if al != 1 {
		goto m
	}
	goto h
b:
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = az
	Fn10157(m, b+704, b+208, 97528, 2728824)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if aA&4294967167 != 67 {
		goto n
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = aC
o:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aG
	if j != 72 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 1
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	bc = *(*float64)(unsafe.Add(a, uint32(l5)))
	S = *(*int32)(unsafe.Add(a, uint32(R+base.I32_trunc_sat_f64_u(bc))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(S)
q:
	bd = *(*float64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = base.F64_add(bd, float64(1))
r:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aP
	Fn9072(m, b+544, b+128)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
s:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aT
	Fn10157(m, b+640, b+112, 151544, 2728896)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+648))
	if X != 72 {
		goto t
	}
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	bf = *(*float64)(unsafe.Add(a, uint32(b)+640))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+base.I32_trunc_sat_f64_u(bf))))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = base.F64_convert_i32_u(Z)
u:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aZ
	Fn9072(m, b+544, b+80)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
v:
	t = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = u
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = 4684450323564068864
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = 4684450873319882752
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = 4684453622098952192
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = f
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	Fn10143(m, b+608, 7, b+432)
	a = m.M
	v = 6
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	w = 7
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	x = 4680777130093576192
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a5
	Fn9125(m, b+416, b+64, b+48, b+32, b+16)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b))) = a7
	Fn10015(m, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	i = base.I32_wrap_i64(n)
	h = base.I32_wrap_i64(e)
	if h&-129 != 67 {
		goto w
	}
	if i&-129 == 67 {
		goto x
	}
w:
	if h != i {
		goto b
	}
	if h != 4 {
		goto y
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ar
	L = Fn10146(m, b+272, b+256)
	a = m.M
	if L != 0 {
		goto b
	}
	goto c
y:
	if base.I32_trunc_sat_f64_u(g) != base.I32_trunc_sat_f64_u(y) {
		goto b
	}
	goto c
x:
	as = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = av
	N = Fn10130(m, b+240, b+224)
	a = m.M
	if N != 0 {
		goto c
	}
	goto b
k:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	goto l
n:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aE
	Fn9072(m, b+2800, b+192)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto o
z:
	p = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = p
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = q
	aK = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	Fn9558(m, b+2800, b+160, b+144)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	be = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	r = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = be
	if r&4294967167 != 67 {
		goto r
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aN
	goto s
p:
	aH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aI
	Fn9872(m, b+672, b+176)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if aJ != 1 {
		goto z
	}
	goto q
t:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aV
	Fn9872(m, b+2800, b+96)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	bg = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	s = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = bg
	if s&4294967167 != 67 {
		goto u
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aX
	goto v
}
func Fn4249(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, b, q, r, s, t, u, v, w, x, y, z, i, d, A, B int32
	var C, D, E, F, G, H, I, J, K, L, N, j, c, k, O, P int32
	var Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af int64
	var ag, ah, ai, aj, ak, al, am, an, l, ao, ap, aq, ar, e, as, at int64
	var au, av, aw, ax, ay, az, f, aA, aB, aC, aD, aE, aF, aG, aH, aI int64
	var aJ, aK, aL, aM, aN, aO, g, aP, aQ, aR, aS, aT, aU, aV, aW, aX int64
	var aY, aZ, a0, h, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, n, bb int64
	var bc, bd int64
	var be, bf, bg, bh, bi, bj, bk, bl, o, bm, bn, bo, bp, bq, br, bs float64
	var bt float64
	p = m.G0
	b = p - 2896
	m.G0 = b
	if 33030144 <= uint32(b+848) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(q-(b+848)) < 131073 {
		goto b
	}
	Fn8678(m, b+848)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = R
	Fn10157(m, b+832, b+544, 313864, 4481088)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	be = *(*float64)(unsafe.Add(a, uint32(b)+832))
	S = *(*int64)(unsafe.Add(a, uint32(b)+840))
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = U
	Fn10157(m, b+832, b+528, 313824, 4481160)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+840))
	bf = *(*float64)(unsafe.Add(a, uint32(b)+832))
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = X
	Fn10157(m, b+832, b+512, 313824, 4481232)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+840))
	bg = *(*float64)(unsafe.Add(a, uint32(b)+832))
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aa
	Fn10157(m, b+832, b+496, 313824, 4481304)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+840))
	bh = *(*float64)(unsafe.Add(a, uint32(b)+832))
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ad
	Fn10157(m, b+832, b+480, 313848, 4481376)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+840))
	bi = *(*float64)(unsafe.Add(a, uint32(b)+832))
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ag
	Fn10157(m, b+832, b+464, 313808, 4481448)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+840))
	bj = *(*float64)(unsafe.Add(a, uint32(b)+832))
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aj
	Fn10157(m, b+832, b+448, 313848, 4481520)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+840))
	bk = *(*float64)(unsafe.Add(a, uint32(b)+832))
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = am
	Fn10157(m, b+832, b+432, 313888, 4481592)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+840))
	bl = *(*float64)(unsafe.Add(a, uint32(b)+832))
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	d = i + l1
	l = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = l
	o = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = o
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ap
	Fn10157(m, b+800, b+416, 313872, 4481664)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ar
	Fn10157(m, b+784, b+400, 313912, 4481736)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e
	as = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ax
	Fn9876(m, b+768, b+384, b+368, b+352, b+336)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = az
	Fn10157(m, b+752, b+320, 313680, 4481808)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	aA = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aF
	Fn9876(m, b+736, b+304, b+288, b+272, b+256)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+744))
	bm = *(*float64)(unsafe.Add(a, uint32(b)+736))
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aI
	Fn10157(m, b+736, b+240, 313888, 4481880)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+744))
	bn = *(*float64)(unsafe.Add(a, uint32(b)+736))
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aK
	bo = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = bo
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aM
	Fn10157(m, b+720, b+224, 313800, 4481952)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aO
	Fn10157(m, b+704, b+208, 313680, 4482024)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	aP = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aU
	Fn9876(m, b+688, b+192, b+176, b+160, b+144)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	bp = *(*float64)(unsafe.Add(a, uint32(b)+688))
	aV = *(*int64)(unsafe.Add(a, uint32(b)+696))
	aW = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aW
	bq = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = bq
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aY
	Fn10157(m, b+672, b+128, 313800, 4482096)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a0
	Fn10157(m, b+656, b+112, 313680, 4482168)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a6
	Fn9876(m, b+592, b+96, b+80, b+64, b+48)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	br = *(*float64)(unsafe.Add(a, uint32(b)+592))
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a9
	Fn10157(m, b+592, b+32, 313664, 4482240)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	bs = *(*float64)(unsafe.Add(a, uint32(b)+592))
	ba = *(*int64)(unsafe.Add(a, uint32(b)+600))
	j = 13
	Fn9120(m, l0, j)
	a = m.M
	bt = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = i + base.I32_trunc_sat_f64_u(bt)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = bf
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = be
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = bg
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(V)
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = bh
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(Y)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = bi
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = bj
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(ae)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = bk
	*(*uint8)(unsafe.Add(a, uint32(c)+21)) = uint8(ah)
	*(*float64)(unsafe.Add(a, uint32(c)+80)) = bl
	*(*uint8)(unsafe.Add(a, uint32(c)+22)) = uint8(ak)
	*(*float64)(unsafe.Add(a, uint32(c)+96)) = bm
	*(*uint8)(unsafe.Add(a, uint32(c)+23)) = uint8(an)
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = bn
	*(*uint8)(unsafe.Add(a, uint32(c)+88)) = uint8(aG)
	*(*uint8)(unsafe.Add(a, uint32(c)+89)) = uint8(aJ)
	*(*uint8)(unsafe.Add(a, uint32(c)+90)) = uint8(aV)
	*(*uint8)(unsafe.Add(a, uint32(c)+91)) = uint8(a7)
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(ba)
	*(*float64)(unsafe.Add(a, uint32(c)+112)) = bp
	*(*float64)(unsafe.Add(a, uint32(c)+120)) = br
	*(*float64)(unsafe.Add(a, uint32(c)+128)) = bs
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(j)
	k = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[100])))
	if k != 0 {
		goto c
	}
	O = Fn10115(m, 553312)
	a = m.M
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(O)
	bb = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b))) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn9394(m, b+592, b+16, 2333688, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
d:
	m.G0 = b + 2896
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(k)
	goto d
}
func Fn4695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ab, b, ac, ad, t, d, i, ae, j, n, af, u, v, w, ag, ah int32
	var x, ai, aj, y, o, z, p, A, e, B, ak, al, C, am, q, an int32
	var ao, ap, D, aq, ar, h, as, k, r, at, E, F, G, au, av, aw int32
	var H, ax, ay, az int32
	var c, aA, aB, aC, aD, s, aE, aF, aG, I, aH, J, K, aI, aJ, aK int64
	var aL, aM, f, aN, aO, aP, aQ, g, L, N, aR, aS, O, P, aT, Q int64
	var aU, aV, aW, aX, aY, aZ, R, S, a0, l, a1, a2, a3, T, a4, a5 int64
	var a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, U int64
	var bh, bi, V, W, bj, bk, bl, bm, X, Y, bn, Z, aa, bo float64
	ab = m.G0
	b = ab - 2528
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ac-(b+480)) < 131073 {
		goto k
	}
	Fn8678(m, b+480)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
k:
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
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	t = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	bh = *(*float64)(unsafe.Add(a, uint32(l3)))
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aA == 7 {
		goto o
	}
	i = t
p:
	if i == 0 {
		j = t
		goto q
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(d+i)+6)))
	j = ae
q:
	if j == 0 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(d+j<<2&28)+uint32(_consts[101])))
	if int32(uint32(n)>>16) != j {
		goto l
	}
	af = *(*int32)(unsafe.Add(a, uint32(d+i)+12))
	u = d + af
	v = n & 65535
	w = v << 3
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(u+v+w&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aB
	bi = *(*float64)(unsafe.Add(a, uint32(u+w+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = bi
r:
	s = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = s
	aE = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aE
	if 1 < uint64(s+-1) {
		goto s
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+464))
	W = float64(0)
	if base.F64_gt(V, W)|base.F64_lt(V, W) == 1 {
		goto m
	}
b:
	az = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if az == 0 {
		goto t
	}
	bf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bg
c:
	m.G0 = b + 2528
	return
a:
	return
o:
	i = base.I32_trunc_sat_f64_u(bh)
	goto p
l:
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aD
	Fn9162(m, b+336, b+256, 428544, 4054920)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto r
m:
	x = d + l1
	bj = *(*float64)(unsafe.Add(a, uint32(x)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bj
	I = int64(*(*uint8)(unsafe.Add(a, uint32(x)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = I
	aH = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aH
	Fn10157(m, b+432, b+224, 454592, 4054992)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = J
	bk = *(*float64)(unsafe.Add(a, uint32(b)+432))
	K = int64(*(*uint32)(unsafe.Add(a, uint32(b)+440)))
	if K == 72 {
		goto u
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aJ
	Fn9115(m, b+416, b+208)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aL
	Fn10116(m, b+192)
	a = m.M
u:
	y = base.I32_trunc_sat_f64_u(bk)
	o = d + y
	z = 0
	bl = *(*float64)(unsafe.Add(a, uint32(l3)))
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aM == 7 {
		goto v
	}
	p = z
w:
	A = d + p
	e = z
d:
	if K != 72 {
		goto x
	}
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if B <= e {
		goto e
	}
	if uint32(B) <= uint32(e) {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(ak) <= uint32(e) {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)+4))
	f = *(*int64)(unsafe.Add(a, uint32(d+al+e<<3)))
	if f == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(f) {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
g:
	P = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = P
	aT = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aT
	if base.I32_wrap_i64(P) != 0 {
		goto z
	}
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(y)
	Q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Q
	aU = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aU
	Fn9424(m, b+368, b+144, e)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
z:
	h = e + 1
h:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aW
	if p != 0 {
		goto A
	}
	k = 0
B:
	if k == 0 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(d+4055064+k<<2&28)))
	if int32(uint32(r)>>16) != k {
		goto n
	}
	at = *(*int32)(unsafe.Add(a, uint32(A)+12))
	E = d + at
	F = r & 65535
	G = F << 3
	aX = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aX
	bn = *(*float64)(unsafe.Add(a, uint32(E+G+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = bn
C:
	R = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = S
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a0
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = l
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	Fn9876(m, b+288, b+112, b+96, b+80, b+64)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if 1 < uint64(T+-1) {
		goto D
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+288))
	aa = float64(0)
	if base.F64_gt(Z, aa)|base.F64_lt(Z, aa) != 1 {
		e = h
		goto d
	}
E:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = 4607182418800017408
	H = 1
F:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if a6 != 0 {
		goto G
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+416))
	if base.I32_trunc_sat_f64_u(bo) == 0 {
		goto H
	}
G:
	Fn10117(m)
	a = m.M
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a8
	Fn9116(m, b+336, b+32)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
H:
	if H == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ay == 0 {
		goto I
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bc
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto c
s:
	if s == 0 {
		goto b
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aG
	ah = Fn10003(m, b+240)
	a = m.M
	if ah == 0 {
		goto b
	}
	goto m
v:
	p = base.I32_trunc_sat_f64_u(bl)
	goto w
e:
	H = 0
	goto F
f:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = O
	goto g
x:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aO
	Fn9207(m, b+336, b+176)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aQ
	bm = *(*float64)(unsafe.Add(a, uint32(b)+416))
	q = d + base.I32_trunc_sat_f64_u(bm)
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(an) < 3 {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(ao) <= 2 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(q)+4))
	g = *(*int64)(unsafe.Add(a, uint32(d+ap)+16))
	if g == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(g) {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = g
j:
	N = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(N+-1) {
		goto K
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+304))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) == 1 {
		goto e
	}
	h = e
	goto h
y:
	if f&4398046511104 != 0 {
		C = b + 336
		*(*int64)(unsafe.Add(a, uint32(C)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(C))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto g
i:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = L
	goto j
J:
	if g&4398046511104 != 0 {
		D = b + 304
		*(*int64)(unsafe.Add(a, uint32(D)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(D))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto j
K:
	if N == 0 {
		h = e
		goto h
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aS
	aq = Fn10003(m, b+160)
	a = m.M
	if aq != 0 {
		goto e
	}
	h = e
	goto h
A:
	as = int32(*(*uint16)(unsafe.Add(a, uint32(A)+6)))
	k = as
	goto B
n:
	aY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aZ
	Fn9162(m, b+336, b+128, 428544, 4055064)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto C
D:
	if T == 0 {
		e = h
		goto d
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a5
	aw = Fn10003(m, b+48)
	a = m.M
	if aw == 0 {
		e = h
		goto d
	}
	goto E
I:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0))) = be
	goto c
t:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
	goto c
}
func Fn5668(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var K, b, L, N, O, n, P, e, i, Q, R, S, T, U, o, f int32
	var V, W, p, X, Y, q, h, Z, r, aa, ab, ac, s, g, ad, ae int32
	var t, af, ag, u, c, ah, v, ai, aj, ak, al, am, an, j, k, w int32
	var x, ao, ap, aq, ar int32
	var d, as, at, l, au, y, z, av, aw, ax, ay, az, aA, aB, aC, aD int64
	var aE, A, aF, aG, aH, aI, aJ, B, aK, aL, aM, aN, aO, aP, aQ, C int64
	var aR, aS, aT, aU, D, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int64
	var a6, a7, E, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, F int64
	var bj, bk, bl, bm, bn, G, bo, H, bp, I, bq, J, br float64
	K = m.G0
	b = K - 2736
	m.G0 = b
	if 33030144 <= uint32(b+640) {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(L-(b+640)) < 131073 {
		goto c
	}
	Fn8678(m, b+640)
	a = m.M
	N = m.ExcPending
	if N != 0 {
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
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = at
	Fn10157(m, b+624, b+400, 622176, 4754832)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = l
	au = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = au
	if l == 0 {
		goto d
	}
	bj = *(*float64)(unsafe.Add(a, uint32(b)+608))
	n = base.I32_trunc_sat_f64_u(bj)
	if l != 7 {
		goto e
	}
	if n == 0 {
		goto d
	}
e:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = y
	z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = z
	Fn3499(m, b+2720, l1, b+384)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	bk = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	i = e + l1
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[102]))))
	bl = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[103])))
	aw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ax
	Fn10157(m, b+592, b+368, 128032, 4754904)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = az
	Fn10157(m, b+2720, b+352, 621792, 4642224)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aD
	Fn2992(m, b+2704, l1, b+336, b+320)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	bm = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	bn = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[103])))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[102]))))
	o = 5
	Fn9120(m, b+480, o)
	a = m.M
	G = *(*float64)(unsafe.Add(a, uint32(b)+480))
	f = e + base.I32_trunc_sat_f64_u(G)
	V = 49922
	*(*uint16)(unsafe.Add(a, uint32(f)+18)) = uint16(V)
	W = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(W)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(aE)
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(U)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = bm
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4681760093488807936
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = 4693342142817370112
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = bn
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[104])))
	if p != 0 {
		goto f
	}
	X = Fn10115(m, 621816)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = base.F64_convert_i32_u(X)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = A
	aF = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aH
	Fn9394(m, b+2688, b+304, 2378112, b+288)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+480))
	H = bo
g:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+488))
	bp = *(*float64)(unsafe.Add(a, uint32(l4)))
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	q = 2
	Fn9120(m, b+576, q)
	a = m.M
	I = *(*float64)(unsafe.Add(a, uint32(b)+576))
	h = e + base.I32_trunc_sat_f64_u(I)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(aJ)
	Z = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(Z)
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = 4693358291894403072
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = bp
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(q)
	r = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[105])))
	if r != 0 {
		goto h
	}
	aa = Fn10115(m, 634224)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(aa)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = B
	aK = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aM
	Fn9394(m, b+2720, b+272, 2386320, b+256)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
i:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+584))
	aO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aP
	Fn10157(m, b+2720, b+240, 128032, 4754976)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	bq = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	s = 4
	Fn9120(m, b+560, s)
	a = m.M
	J = *(*float64)(unsafe.Add(a, uint32(b)+560))
	g = e + base.I32_trunc_sat_f64_u(J)
	ad = 7
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(ad)
	ae = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(ae)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(aN)
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(aQ)
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = I
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4693547751491764224
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = 0
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = bq
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(s)
	t = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[106])))
	if t != 0 {
		goto j
	}
	af = Fn10115(m, 634256)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(af)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = C
	aR = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aT
	Fn9394(m, b+2720, b+224, 2386392, b+208)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
k:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+568))
	u = 5
	Fn9120(m, b+544, u)
	a = m.M
	br = *(*float64)(unsafe.Add(a, uint32(b)+544))
	c = e + base.I32_trunc_sat_f64_u(br)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(aU)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(av)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(aI)
	ah = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(ah)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = bl
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = bk
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = H
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = J
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 0
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(u)
	v = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[107])))
	if v != 0 {
		goto l
	}
	ai = Fn10115(m, 634304)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(ai)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = D
	aV = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aX
	Fn9394(m, b+2720, b+192, 2386464, b+176)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
m:
	if base.I32_wrap_i64(l) != 72 {
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e+n)+12))
	if ak == 0 {
		goto o
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aZ
	Fn10157(m, b+528, b+96, 111680, 4755048)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a5
	Fn9870(m, b+2720, b+80, b+64, b+48)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
b:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	m.G0 = b + 2736
	return
a:
	return
d:
	Fn10017(m, 42, 97192)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(p)
	H = G
	goto g
h:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(r)
	goto i
j:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(t)
	goto k
l:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(v)
	goto m
n:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bc
	Fn10157(m, b+512, b+160, 111680, 6272016)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bi
	Fn9870(m, b+2720, b+144, b+128, b+112)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
o:
	an = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
	j = Fn10049(m, an, 72)
	a = m.M
	k = e + j
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	w = 16
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = j + w
	x = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = x
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a7
	Fn10109(m, j, x, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(j)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b))) = ba
	Fn9301(m, b+2720, b+w, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7137(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var S, b, T, U, V, W, X, r, c, e, Y, g, k, Z, s, t int32
	var u, v, aa, ab, ac, ad, ae, af, ag, ah, l, ai, aj, ak, al, w int32
	var f, am, h, n, an, x, y, z, A, ao, B, i, ap, j, o, aq int32
	var C, D, E, ar, as, at int32
	var d, F, G, au, av, aw, H, ax, ay, I, az, J, aA, aB, aC, aD int64
	var K, L, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int64
	var N, aS, aT, aU, aV, aW, aX, aY, aZ, a0, O, P, a1, a2, a3, a4 int64
	var a5, Q, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, p, q, bg, bh int64
	var bi, bj, bk, bl, R int64
	var bm, bn, bo, bp, bq, br, bs, bt, bu float64
	S = m.G0
	b = S - 2672
	m.G0 = b
	if 33030144 <= uint32(b+608) {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(T-(b+608)) < 131073 {
		goto b
	}
	Fn8678(m, b+608)
	a = m.M
	U = m.ExcPending
	if U != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if V == 0 {
		goto l
	}
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = F
	G = 4694283049892839424
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = G
	au = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = F
	Fn9303(m, b+592, b+416, b+400, 1479312879)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if aw != 1 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 1
	bm = *(*float64)(unsafe.Add(a, uint32(b)+592))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_add(bm, float64(1))
n:
	r = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bn = *(*float64)(unsafe.Add(a, uint32(l1)))
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if az == 7 {
		goto o
	}
	e = r
p:
	if e == 0 {
		g = r
		goto q
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	g = Y
q:
	if g == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[108])))
	if int32(uint32(k)>>16) != g {
		goto c
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+488))
	Z = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	s = c + Z
	t = k & 65535
	u = 3
	v = t << (uint(u) % 32)
	bo = *(*float64)(unsafe.Add(a, uint32(b)+480))
	*(*float64)(unsafe.Add(a, uint32(s+v+k&65528)+8)) = bo
	*(*uint8)(unsafe.Add(a, uint32(s+t+v&524224))) = uint8(J)
	if uint32(base.I32_wrap_i64(J)) < uint32(u) {
		goto d
	}
	Fn10056(m, e)
	a = m.M
d:
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = K
	L = 4694283187331792896
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = L
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aE
	Fn8916(m, b+2656, b+320, b+304, -1247406564, 6001080)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aJ
	Fn10157(m, b+576, b+288, 268120, 6320904)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aL
	Fn10157(m, b+560, b+272, 143416, 6320976)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+568))
	switch ae + -11 {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aR
	Fn10157(m, b+544, b+224, 293344, 6321048)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
e:
	N = *(*int64)(unsafe.Add(a, uint32(b)+600))
	l = base.I32_wrap_i64(N)
	if l == 58 {
		goto f
	}
	if l == 195 {
		goto f
	}
	if l != 67 {
		goto t
	}
f:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aV
	Fn9281(m, b+528, b+208, b+192)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
g:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if ak != 58 {
		goto u
	}
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = O
	P = 4694283187331792896
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = P
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = O
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a4
	Fn9241(m, b+512, b+112, b+96, -1247406564, b+80, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
v:
	B = 0
	bt = *(*float64)(unsafe.Add(a, uint32(l1)))
	bc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bc == 7 {
		goto w
	}
	i = B
x:
	if i == 0 {
		j = B
		goto y
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = ap
y:
	if j == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[109])))
	if int32(uint32(o)>>16) != j {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	C = c + aq
	D = o & 65535
	E = D << 3
	bd = int64(*(*uint8)(unsafe.Add(a, uint32(C+D+E&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = bd
	bu = *(*float64)(unsafe.Add(a, uint32(C+E+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = bu
i:
	p = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	bg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bl
	Fn9876(m, b+2656, b+48, b+32, b+16, b)
	a = m.M
	as = m.ExcPending
	if as == 0 {
		R = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
		*(*int64)(unsafe.Add(a, uint32(l0))) = R
		m.G0 = b + 2672
		return
	}
a:
	return
l:
	Fn10017(m, 42, 96824)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = H
	ax = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ay
	I = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = H
	Fn9558(m, b+480, b+384, b+368)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto n
o:
	e = base.I32_trunc_sat_f64_u(bn)
	goto p
c:
	aA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aD
	Fn9166(m, b+2656, b+352, 702664, b+336, 6001008, 1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto d
r:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aP
	Fn8796(m, b+544, b+256)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto e
s:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aN
	Fn8760(m, b+544, b+240)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto e
t:
	if N != 1 {
		goto z
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if aW == 1 {
		*(*int64)(unsafe.Add(a, uint32(b)+536)) = 1
		bp = *(*float64)(unsafe.Add(a, uint32(b)+592))
		bq = *(*float64)(unsafe.Add(a, uint32(b)+544))
		*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_add(bp, bq)
		goto g
	}
z:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a0
	Fn9558(m, b+528, b+176, b+160)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto g
u:
	w = 0
	br = *(*float64)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a5 == 7 {
		goto A
	}
	f = w
B:
	if f == 0 {
		h = w
		goto C
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	h = am
C:
	if h == 0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[110])))
	if int32(uint32(n)>>16) != h {
		goto j
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+536))
	an = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	x = c + an
	y = n & 65535
	z = 3
	A = y << (uint(z) % 32)
	bs = *(*float64)(unsafe.Add(a, uint32(b)+528))
	*(*float64)(unsafe.Add(a, uint32(x+A+n&65528)+8)) = bs
	*(*uint8)(unsafe.Add(a, uint32(x+y+A&524224))) = uint8(Q)
	if uint32(base.I32_wrap_i64(Q)) < uint32(z) {
		goto k
	}
	Fn10056(m, f)
	a = m.M
k:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bb
	goto v
A:
	f = base.I32_trunc_sat_f64_u(br)
	goto B
j:
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a9
	Fn9166(m, b+2656, b+144, 702680, b+128, 6001152, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto k
w:
	i = base.I32_trunc_sat_f64_u(bt)
	goto x
h:
	be = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bf
	Fn9162(m, b+2656, b+64, 872176, 6001224)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn7874(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ac, b, ad, ae, af, ag, x, ah, ai, aj, ak, al, am, an, ao, y int32
	var z, ap, aq, c, A, g, ar, h, r, as, B, C, D, at, E, au int32
	var F, i, av, j, s, aw, G, H, I, ax, ay, d, J, k, az, l int32
	var t, aA, K, L, N, aB, O, aC, f, P, n, aD, o, u, aE, Q int32
	var R, S, aF, T, aG, aH, aI int32
	var e, U, aJ, aK, V, aL, aM, aN, aO, aP, aQ, p, W, aR, aS, aT int64
	var aU, X, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, v, a6, a7 int64
	var a8, a9, ba, bb, bc, bd, be, Y, Z, bf, bg, bh, bi, bj, bk, bl int64
	var bm, bn, w, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, aa int64
	var bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, ab int64
	var bK, bL, bM, q, bN, bO, bP, bQ, bR, bS, bT, bU float64
	ac = m.G0
	b = ac - 2512
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ad-(b+448)) < 131073 {
		goto c
	}
	Fn8678(m, b+448)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if U == e {
		goto d
	}
	if U != 7 {
		goto k
	}
	bK = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(bK) == 0 {
		goto d
	}
k:
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aK
	Fn10157(m, b+416, b+352, 131160, 3813288)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = V
	aL = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = 0
	if base.I32_wrap_i64(V) != 195 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	bL = *(*float64)(unsafe.Add(a, uint32(b)+432))
	x = ag + base.I32_trunc_sat_f64_u(bL)
	ah = *(*int32)(unsafe.Add(a, uint32(x)))
	if ah < 1 {
		goto e
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	p = 1
	q = base.F64_convert_i32_u(ai)
l:
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = 4636526185122103296
	W = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = W
	if p != W {
		goto m
	}
	if base.F64_ge(q, float64(97)) == 0 {
		goto f
	}
n:
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = 4638285403726544896
	X = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = X
	if p != X {
		goto o
	}
	ao = 0
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	if base.F64_le(q, float64(122)) == ao {
		d = y
		goto b
	}
	c = y
p:
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a0
	A = 0
	bN = *(*float64)(unsafe.Add(a, uint32(l2)))
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a1 == 7 {
		goto q
	}
	g = A
r:
	if g == 0 {
		h = A
		goto s
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = ar
s:
	if h == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[111])))
	if int32(uint32(r)>>16) != h {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	B = c + as
	C = r & 65535
	D = C << 3
	a2 = int64(*(*uint8)(unsafe.Add(a, uint32(B+C+D&524224))))
	v = a2
	E = B + D + r&65528 + 8
t:
	bO = *(*float64)(unsafe.Add(a, uint32(E)))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = v
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a7
	Fn9870(m, b+2496, b+224, b+208, b+192)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	F = 0
	bP = *(*float64)(unsafe.Add(a, uint32(l2)))
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bb == 7 {
		goto u
	}
	i = F
v:
	if i == 0 {
		j = F
		goto w
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = av
w:
	if j == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[112])))
	if int32(uint32(s)>>16) != j {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	G = c + aw
	H = s & 65535
	I = H << 3
	bc = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = bc
	bQ = *(*float64)(unsafe.Add(a, uint32(G+I+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = bQ
x:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Y
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bg
	Fn9881(m, b+2496, b+160, b+144)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	f = c
y:
	bt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bu
	P = 0
	bT = *(*float64)(unsafe.Add(a, uint32(l2)))
	bv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bv == 7 {
		goto z
	}
	n = P
A:
	if n == 0 {
		o = P
		goto B
	}
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(f+n)+6)))
	o = aD
B:
	if o == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(f+o<<2&28)+uint32(_consts[113])))
	if int32(uint32(u)>>16) != o {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f+n)+12))
	Q = f + aE
	R = u & 65535
	S = R << 3
	bw = int64(*(*uint8)(unsafe.Add(a, uint32(Q+R+S&524224))))
	aa = bw
	T = Q + S + u&65528 + 8
C:
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aa
	bU = *(*float64)(unsafe.Add(a, uint32(T)))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = bU
	bA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bB
	Fn10157(m, b+368, b+48, 141216, 3813648)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	bG = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bE
	Fn9870(m, b+2496, b+32, b+16, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aI == 0 {
		goto D
	}
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bJ
E:
	m.G0 = b + 2512
	return
a:
	return
b:
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bi
	J = 0
	bR = *(*float64)(unsafe.Add(a, uint32(l2)))
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bj == 7 {
		goto F
	}
	k = J
G:
	if k == 0 {
		l = J
		goto H
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(d+k)+6)))
	l = az
H:
	if l == 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(d+l<<2&28)+uint32(_consts[114])))
	if int32(uint32(t)>>16) != l {
		goto j
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d+k)+12))
	K = d + aA
	L = t & 65535
	N = L << 3
	bk = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	w = bk
	O = K + N + t&65528 + 8
I:
	bS = *(*float64)(unsafe.Add(a, uint32(O)))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = w
	bo = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bq = *(*int64)(unsafe.Add(a, uint32(l2)))
	br = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bp
	Fn9870(m, b+2496, b+112, b+96, b+80)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	f = d
	goto y
d:
	Fn10017(m, 42, 96968)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aP
	Fn9869(m, b+2496, b+336, b+320)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	bM = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	p = aQ
	q = bM
	goto l
f:
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	d = am
	goto b
m:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aU
	ak = Fn10149(m, b+304, b+288)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if uint32(ak) < 2 {
		goto n
	}
	goto f
o:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aY
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	ap = Fn10149(m, b+272, b+256)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if 0 < ap {
		d = z
		goto b
	}
	c = z
	goto p
q:
	g = base.I32_trunc_sat_f64_u(bN)
	goto r
g:
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a4
	Fn9162(m, b+2496, b+240, 444072, 3813360)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	v = a5
	E = b + 2496
	goto t
u:
	i = base.I32_trunc_sat_f64_u(bP)
	goto v
h:
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = be
	Fn9162(m, b+2496, b+176, 444040, 3813432)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto x
F:
	k = base.I32_trunc_sat_f64_u(bR)
	goto G
j:
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bm
	Fn9162(m, b+2496, b+128, 444056, 3813504)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	w = bn
	O = b + 2496
	goto I
z:
	n = base.I32_trunc_sat_f64_u(bT)
	goto A
i:
	bx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = by
	Fn9162(m, b+2496, b+64, 443768, 3813576)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	aa = bz
	T = b + 2496
	goto C
D:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
	goto E
}
func Fn8996(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, ao, b, y, r, s, z, ap, e, aq, f, j, ar, as, at, A int32
	var au, av, aw, ax, ay, B, az, C, D, aA, aB, E, t, u, k, F int32
	var aC, aD, G, aE, H, aF, I, J, d, c, K, aG, aH, aI, v, aJ int32
	var aK, aL, L, aM, aN, aO, aP, aQ, aR, aS, N, O, w, P, Q, aT int32
	var x, aU, aV, aW int32
	var l, aX, aY, g, R, S, T, U, V, n, W, X, Y, Z, h, aa int64
	var aZ, a0, o, a1, a2, a3, a4, a5, a6, i, ab, ac, a7, a8, a9, ba int64
	var ad, ae, af, ag, ah, p, ai, aj, ak, al, am, an, bb, bc, bd int64
	var be, bf, bg, bh float64
	_, _, _ = az, aB, aC
	q = 0
	ao = m.G0
	b = ao - 672
	m.G0 = b
	y = -1
	r = q
	s = q
	z = q
l:
	if y == 1 {
		d = r
		c = s
		K = z
		goto h
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = s
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aY
	Fn8997(m, b+552, b+272)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = 72
	be = *(*float64)(unsafe.Add(a, uint32(b)+552))
	e = base.I32_trunc_sat_f64_u(be)
	*(*float64)(unsafe.Add(a, uint32(b)+616)) = base.F64_convert_i32_u(e)
	aq = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	j = f + e
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if ar == aq {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if as == 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(j)+4))
	g = *(*int64)(unsafe.Add(a, uint32(f+at)))
	if g == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(g) {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = g
c:
	S = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = e
	U = 1
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = U
	V = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = U
	au = Fn10151(m, b+256, b+240)
	a = m.M
	switch au {
	case 0, 2:
		goto n
	default:
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = n
	W = 2
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = W
	X = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = W
	Fn8993(m, b+520, b+208, b+192)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	bf = *(*float64)(unsafe.Add(a, uint32(b)+520))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bf))
i:
	m.G0 = b + 672
	return
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	bh = *(*float64)(unsafe.Add(a, uint32(b)+312))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bh))
	goto i
a:
	aS = int32(m.ExcTag)
	bd = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aS == 0 {
		goto p
	}
	m.ExcPending = 1
q:
	return
h:
	if K != 0 {
		goto r
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = c
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a4
	Fn9870(m, b+440, b+144, b+128, b+112)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, _consts[115])) = aI + -1
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a6
	v = d + c
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if aJ == aH {
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if aK == 0 {
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(v)+4))
	i = *(*int64)(unsafe.Add(a, uint32(d+aL)))
	if i == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(i) {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = i
e:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = c
	ag = 1
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ag
	ah = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ag
	aP = Fn10151(m, b+96, b+80)
	a = m.M
	switch aP {
	case 0, 2:
		goto t
	default:
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = p
	ai = 2
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ai
	aj = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	Fn8993(m, b+376, b+16, b)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	bg = *(*float64)(unsafe.Add(a, uint32(b)+376))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bg))
	goto i
b:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = R
	goto c
m:
	if g&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+668)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+664)) = f
		A = b + 536
		*(*int64)(unsafe.Add(a, uint32(A)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto c
n:
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = Y
	Z = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Z
	Fn10112(m, e, 0, b+224)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(aw) < 2 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(ax) <= 1 {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(j)+4))
	h = *(*int64)(unsafe.Add(a, uint32(f+ay)+8))
	if h == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(h) {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = h
g:
	az = 0
	C = *(*int32)(unsafe.Add(a, _consts[115]))
	D = C + 1
	*(*int32)(unsafe.Add(a, _consts[115])) = D
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a0
	aA = *(*int32)(unsafe.Add(a, _consts[116]))
	if C < aA {
		H = D
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = f
	aB = 0
	E = *(*int32)(unsafe.Add(a, _consts[115]))
	t = *(*int32)(unsafe.Add(a, _consts[116]))
	if E <= t {
		F = t
		goto v
	}
	u = t
w:
	if u != 0 {
		goto x
	}
	k = 8
y:
	if k < E {
		u = k
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[116])) = k
	F = k
v:
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[117]))
	G = Fn8674(m, aD, F*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[117])) = G
	if G != 0 {
		goto z
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aa
	goto g
u:
	if h&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+668)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+664)) = f
		B = b + 456
		*(*int64)(unsafe.Add(a, uint32(B)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+456)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto g
j:
	aF = *(*int32)(unsafe.Add(a, _consts[117]))
	I = aF + H*164 + -164
	J = b + 292
	if J == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	d = f
	c = e
	K = 0
	goto h
z:
	aE = *(*int32)(unsafe.Add(a, _consts[115]))
	H = aE
	goto j
x:
	k = u << 1
	goto y
A:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ad
	goto e
r:
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, _consts[115])) = aN + -1
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ab
	ac = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = c
	a7 = *(*int64)(unsafe.Add(a, _consts[118]))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a7
	a8 = *(*int64)(unsafe.Add(a, _consts[119]))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ac
	Fn10112(m, c, aM, b+176)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = d
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ba
	Fn10015(m, b+160)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if i&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+668)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+664)) = d
		L = b + 392
		*(*int64)(unsafe.Add(a, uint32(L)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(L))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+392)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto e
t:
	ak = 1
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ak
	al = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = al
	Fn10112(m, c, 0, b+64)
	a = m.M
	am = 2
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = am
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = c
	bb = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = am
	Fn8993(m, b+312, b+48, b+32)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto o
p:
	N = int32(bd)
	m.G0 = b
	O = *(*int32)(unsafe.Add(a, uint32(N+4)))
	w = *(*int32)(unsafe.Add(a, uint32(N)))
	P = b + 292
	Q = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if Q == 0 {
		goto k
	}
	if P == 0 {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(w)))
	if aT == P {
		goto B
	}
	x = 0
C:
	if x != 0 {
		aU = *(*int32)(unsafe.Add(a, uint32(b)+668))
		aV = *(*int32)(unsafe.Add(a, uint32(b)+664))
		y = x
		r = aV
		s = aU
		z = O
		goto l
	}
	Fn66(m, w, O)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	x = Q
	goto C
}
func Fn9379(m *base.Module) int32 {
	b := m.M
	var E, a, f, F, G, H, c, e, g, h, i, I, J, K, L, N int32
	var O, P, Q, R, S, j int32
	var k, l, n, o, p, d, T, q, r, s, t, U, V, u, v, w int64
	var x, W, X, y, z, Y, Z, aa, ab, A, B, ac, ad, ae, af, C int64
	var D, ag, ah, ai, aj int64
	_ = O
	E = m.G0
	a = E - 512
	m.G0 = a
	f = *(*int32)(unsafe.Add(b, _consts[120]))
	if f != 0 {
		j = f
		goto b
	}
	F = 0
	G = *(*int32)(unsafe.Add(b, _consts[0]))
	H = int32(*(*uint8)(unsafe.Add(b, _consts[121])))
	c = Fn10049(m, H, 7)
	b = m.M
	e = G + c
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = F
	*(*int64)(unsafe.Add(b, uint32(e))) = 281474977169408
	g = c + 16
	h = 2147483647
	if uint32(g) < uint32(h) {
		goto c
	}
	i = h
d:
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(b, _consts[120])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+496)) = base.F64_convert_i32_u(c)
	k = 4679418133721645056
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = k
	l = 4681281805930725376
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = l
	n = 7
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = n
	o = 195
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = o
	p = 6
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = p
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = p
	T = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = d
	Fn9341(m, a+432, a+288, a+272, a+256, a+240, 3)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	q = 4658604378607845376
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = q
	r = 195
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = r
	s = 4681282355686539264
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = s
	t = 6
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = t
	U = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = V
	Fn9338(m, a+432, a+224, a+208, a+192, 10)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	u = 4658639562979934208
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = u
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = v
	w = 4681282905442353152
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = w
	x = 6
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = x
	W = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = X
	Fn9338(m, a+432, a+176, a+160, a+144, 10)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	y = 4681281256174911488
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = y
	z = 6
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = z
	Y = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = Z
	aa = *(*int64)(unsafe.Add(b, _consts[122]))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aa
	ab = *(*int64)(unsafe.Add(b, _consts[123]))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ab
	Fn9338(m, a+432, a+128, a+112, a+96, 2)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = 4635329916471083008
	N = *(*int32)(unsafe.Add(b, _consts[124]))
	if N != 0 {
		goto e
	}
	O = Fn9378(m)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
e:
	A = 6
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = A
	B = 4680776030581948416
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = B
	ac = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = A
	Fn9338(m, a+432, a+80, a+64, a+48, 10)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	C = 4676876062838226944
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = C
	D = 195
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = D
	*(*int64)(unsafe.Add(b, uint32(a))) = C
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = D
	ag = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ah
	ai = *(*int64)(unsafe.Add(b, _consts[125]))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ai
	aj = *(*int64)(unsafe.Add(b, _consts[126]))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aj
	Fn9338(m, a+432, a+32, a+16, a, 2)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(b, _consts[120]))
	j = S
b:
	m.G0 = a + 512
	return j
c:
	i = g
	goto d
a:
	return 0
}
func Fn9434(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bW, b, P, bX, bY, x, Q, at, g, y, R, au, av, aw, ax, S int32
	var ay, T, o, az, aA, aB, aC, z, U, p, aD, aE, aF, V, W, aG int32
	var aH, aI, aJ, aK, A, bZ, aL, X, b0, b1, b2, Y, B, aM, aN, b3 int32
	var aO, C, Z, b4, aP, aa, aQ, aR, q, aS, aT, e, aU, c, h, D int32
	var b5, ab, r, aV, aW, aX, aY, E, aZ, b6, b7, a0, a1, s, ac, b8 int32
	var a2, b9, a3, a4, ca, a5, F, cb, ad, ae, G, a6, a7, cc, H, af int32
	var I, cd, a8, t, a9, ba, ce, bb, bc, cf, bd, ag, cg, ch, be, ah int32
	var bf, bg, u, bh, ci, cj, ai, aj, ak, ck, bi, cl, i, cm, bj, cn int32
	var co, J, bk, cp, cq, bl, bm, bn, bo, bp, j, cr, al, am, cs, bq int32
	var k, an, br, bs, K, L, ao, ct, bt, N, ap, l, cu, cv, cw, cx int32
	var cy, v, bu, O, aq, cz, bv, bw, bx, by, cA, ar, bz, bA, bB, bC int32
	var bD, bE, bF, cB, bG, bH, bI, as, cC, bJ, bK, cD, bL, bM, cE, bN int32
	var bO, bP, cF int32
	var bQ, cG, cH, cI, cJ, f, cK, cL, cM, bR, cN, cO, cP, cQ, bS, bT int64
	var cR, cS, bU, cT, cU, cV, cW, cX, cY int64
	var cZ, d, bV, c0, c1, w, n float64
	bW = m.G0
	b = bW - 256
	m.G0 = b
	bQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	P = base.I32_wrap_i64(bQ)
	if P == 7 {
		goto q
	}
	if P == 72 {
		goto r
	}
	if P != 33 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cJ
	Fn8789(m, b+192, b+48, b+32)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto e
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if bY != 0 {
		goto s
	}
	cZ = *(*float64)(unsafe.Add(a, uint32(b)+192))
	if base.I32_trunc_sat_f64_u(cZ) == 0 {
		goto a
	}
s:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
f:
	m.G0 = b + 256
	return
a:
	cV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cY
	Fn8774(m, l0, b+16, b)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto e
	}
	goto f
g:
	aU = base.I32_trunc_sat_f64_u(bV)
	if aU == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	h = c + aU
	D = int32(*(*uint16)(unsafe.Add(a, uint32(h)+6)))
	if D != 0 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bQ
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = bV
	b5 = *(*int32)(unsafe.Add(a, uint32(h)))
	ab = b5 * 20
	r = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aV = ab + r
	if x != 5 {
		goto u
	}
	if ab < 1 {
		goto a
	}
	aW = base.I32_trunc_sat_f64_u(d)
	aX = 2147483647
	if uint32(aW) < uint32(aX) {
		goto v
	}
	aY = aX
w:
	E = r
x:
	aZ = c + E
	b6 = *(*int32)(unsafe.Add(a, uint32(aZ+4)))
	if b6 != aY {
		goto y
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+18))))
	if b7&255 == 5 {
		i = E
		goto b
	}
y:
	a0 = E + 20
	if a0 < aV {
		E = a0
		goto x
	}
	goto a
c:
	aS = (int32(uint32(q)>>15) ^ q) * -2048144777
	aT = (int32(uint32(aS)>>13) ^ aS) * -1028477379
	e = int32(uint32(aT)>>16) ^ aT
	goto g
z:
	Y = R + g
	if R < 4 {
		C = g
		Z = 374761393
		goto A
	}
	B = g
	aM = 374761393
B:
	aN = B + 4
	b3 = *(*int32)(unsafe.Add(a, uint32(y+4+B)))
	aO = base.I32_rotl(b3*-1028477379+aM, int32(17)) * 668265263
	if B+8 <= Y {
		B = aN
		aM = aO
		goto B
	}
	C = aN
	Z = aO
A:
	if Y == C {
		aa = Z
		goto C
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(y+C)+4))
	aP = -1
	aa = base.I32_rotl(b4&int32(int64(aP<<(uint((Y-C)<<3)%32))^int64(aP))*-1028477379+Z, int32(17)) * 668265263
C:
	aQ = (int32(uint32(aa)>>15) ^ aa) * -2048144777
	aR = (int32(uint32(aQ)>>13) ^ aQ) * -1028477379
	e = int32(uint32(aR)>>16) ^ aR
	goto g
r:
	cK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cL
	A = Fn9209(m, b+176)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto e
	}
	if A == -1 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	c0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	X = aL + base.I32_trunc_sat_f64_u(c0)
	b0 = *(*int32)(unsafe.Add(a, uint32(X)))
	if uint32(b0) <= uint32(A) {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if uint32(b1) <= uint32(A) {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	cM = *(*int64)(unsafe.Add(a, uint32(aL+b2+A<<3)))
	if cM == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto f
q:
	d = *(*float64)(unsafe.Add(a, uint32(l2)))
	bV = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	x = base.I32_wrap_i64(f)
	if x == 5 {
		e = 0
		goto g
	}
	Q = base.I32_trunc_sat_f64_u(d)
	at = 2147483647
	if uint32(Q) < uint32(at) {
		goto D
	}
	g = at
E:
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	R = *(*int32)(unsafe.Add(a, uint32(y+Q)))
	if x != 67 {
		goto z
	}
	au = 1
	av = R << (uint(au) % 32)
	if au <= av {
		goto F
	}
	q = 374761393
	goto c
e:
	return
D:
	g = Q
	goto E
F:
	aw = av + g
	ax = 0
	S = ax
	ay = ax
	T = 374761393
	o = g + 2
G:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(y+o+2))))
	aA = int32(int64(az&255<<(uint(S)%32)) | int64(ay))
	aB = S + 8
	if aB != 32 {
		z = aB
		U = aA
		p = T
		goto H
	}
	aC = 0
	z = aC
	U = aC
	p = base.I32_rotl(aA*-1028477379+T, int32(17)) * 668265263
H:
	aD = int32(uint32(az) >> 8)
	if aD == 0 {
		V = z
		W = U
		goto I
	}
	aE = int32(int64(aD<<(uint(z)%32)) | int64(U))
	aF = z + 8
	if aF == 32 {
		goto J
	}
	V = aF
	W = aE
I:
	if aw <= o {
		goto K
	}
	aI = V
	aJ = W
	aK = p
L:
	S = aI
	ay = aJ
	T = aK
	o = o + 2
	goto G
K:
	if V == 0 {
		q = p
		goto c
	}
	q = base.I32_rotl(W*-1028477379+p, int32(17)) * 668265263
	goto c
J:
	aG = base.I32_rotl(aE*-1028477379+p, int32(17)) * 668265263
	aH = 0
	if o < aw {
		aI = aH
		aJ = aH
		aK = aG
		goto L
	}
	q = aG
	goto c
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto f
i:
	if bP == 0 {
		goto a
	}
	goto d
j:
	if base.F64_lt(n, float64(0)) != 0 {
		goto M
	}
	bN = 2147483647
N:
	if base.F64_ne(n, n) != 0 {
		goto O
	}
	bO = bN
P:
	bP = bO
	goto i
t:
	if x != 5 {
		goto Q
	}
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if bj == 0 {
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, _consts[127]))
	co = *(*int32)(unsafe.Add(a, uint32(c+cn+D*24)+8))
	J = co + c + 17
	bk = bj
R:
	cp = *(*int32)(unsafe.Add(a, uint32(J+-5)))
	if cp != base.I32_trunc_sat_f64_u(d) {
		goto S
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if cq&255 == 5 {
		goto d
	}
S:
	bl = bk + -1
	if bl == 0 {
		goto a
	}
	J = J + 12
	bk = bl
	goto R
b:
	if i == 0 {
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(h)+12))
	n = base.F64_add(base.F64_div(base.F64_convert_i32_s(i-cm), float64(20)), float64(1))
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto j
	}
	bP = base.I32_trunc_sat_f64_s(n)
	goto i
u:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if a1&8 != 0 {
		goto T
	}
	if ab < 1 {
		goto a
	}
	s = r
U:
	ac = c + s
	b8 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if b8 != e {
		goto V
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	if a2 == base.I32_trunc_sat_f64_u(d) {
		i = s
		goto b
	}
	bR = int64(*(*uint8)(unsafe.Add(a, uint32(ac+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_s(a2)
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bR
	cN = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cO
	b9 = Fn10130(m, b+80, b+64)
	a = m.M
	if b9 != 0 {
		i = s
		goto b
	}
V:
	a3 = s + 20
	if a3 < aV {
		s = a3
		goto U
	}
	goto a
v:
	aY = aW
	goto w
T:
	if a1&32 == 0 {
		goto W
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cQ
	a4 = b + 240
	ca = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	c1 = *(*float64)(unsafe.Add(a, uint32(b+128)))
	F = a5 + base.I32_trunc_sat_f64_u(c1)
	cb = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ad = a5 + cb
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+19)))
	G = ae & 31
	a6 = *(*int32)(unsafe.Add(a, uint32(F)))
	a7 = int32(1) << (uint(ae) % 32)
	if a7 < 16 {
		H = ca
		goto k
	}
	if 15 < uint32(G) {
		goto X
	}
	w = base.F64_convert_i32_u(int32(5) << (uint(G) % 32))
Y:
	if base.F64_gt(w, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(w, float64(2.147483648e+09)) == 0 {
		goto l
	}
	H = base.I32_trunc_sat_f64_s(w)
k:
	af = int32(int64(ad) + int64(int32(20)<<(uint(ae)%32)))
	if H == 0 {
		goto Z
	}
	base.MemoryFill(m, af, int32(0), H)
Z:
	if a6 < 1 {
		goto aa
	}
	I = 0
ab:
	cd = *(*int32)(unsafe.Add(a, uint32(ad+I*20)))
	a8 = cd
ac:
	t = a8 & int32(int64(int32(2)<<(uint(G)%32))+int64(int32(-1)))
	if a7 < 32769 {
		goto ad
	}
	a9 = 2
	ba = af + int32(uint32(t)>>(uint(a9)%32))*20 + t<<(uint(a9)%32)&12
	ce = *(*int32)(unsafe.Add(a, uint32(ba)))
	if ce != 0 {
		goto m
	}
	bb = I + 1
	*(*int32)(unsafe.Add(a, uint32(ba))) = bb
	ag = bb
ae:
	if ag != a6 {
		I = ag
		goto ab
	}
aa:
	bS = 0
	*(*int64)(unsafe.Add(a, uint32(a4))) = bS
	*(*int64)(unsafe.Add(a, uint32(a4)+8)) = bS
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(F)+4)))
	ch = cg & 223
	*(*uint8)(unsafe.Add(a, uint32(F)+4)) = uint8(ch)
W:
	be = c + r
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(be)+19)))
	bf = int32(int64(be) + int64(int32(20)<<(uint(ah)%32)))
	bg = e
af:
	u = bg & int32(int64(int32(2)<<(uint(ah)%32))+int64(int32(-1)))
	if int32(1)<<(uint(ah)%32) < 32769 {
		goto ag
	}
	bh = 2
	ci = *(*int32)(unsafe.Add(a, uint32(bf+int32(uint32(u)>>(uint(bh)%32))*20+u<<(uint(bh)%32)&12)))
	ai = ci
ah:
	if ai == 0 {
		goto a
	}
	aj = r + -20 + ai*20
	ak = c + aj
	ck = *(*int32)(unsafe.Add(a, uint32(ak)))
	if ck != e {
		goto ai
	}
	bi = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if bi == base.I32_trunc_sat_f64_u(d) {
		i = aj
		goto b
	}
	bT = int64(*(*uint8)(unsafe.Add(a, uint32(ak)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_s(bi)
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bT
	cR = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cS
	cl = Fn10130(m, b+112, b+96)
	a = m.M
	if cl != 0 {
		i = aj
		goto b
	}
ai:
	bg = u + 1
	goto af
l:
	cc = Fn10005(m, w)
	a = m.M
	H = cc
	goto k
X:
	w = base.F64_convert_i32_s(int32(10) << (uint(G) % 32))
	goto Y
aj:
	bd = I + 1
	*(*uint16)(unsafe.Add(a, uint32(bc))) = uint16(bd)
	ag = bd
	goto ae
m:
	a8 = t + 1
	goto ac
ad:
	bc = af + t>>3*20 + t<<1&14
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(bc))))
	if cf == 0 {
		goto aj
	}
	goto m
ag:
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(bf+u>>3*20+u<<1&14))))
	ai = cj
	goto ah
Q:
	if D == 1 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, _consts[127]))
	bn = D * 24
	bo = bm + bn
	bp = c + bo
	j = int32(*(*uint16)(unsafe.Add(a, uint32(bp)+6)))
	if 11 < uint32(j) {
		goto ak
	}
	if j == 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	al = c + cr + 8
	am = 0
al:
	cs = *(*int32)(unsafe.Add(a, uint32(al)))
	if cs == e {
		goto am
	}
	bq = am + 1
	if j != bq {
		al = al + 12
		am = bq
		goto al
	}
	goto a
n:
	cD = *(*int32)(unsafe.Add(a, uint32(c+bK+bn)+8))
	bL = c + cD + bJ*12
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	if bM == base.I32_trunc_sat_f64_u(d) {
		goto d
	}
	bU = int64(*(*uint8)(unsafe.Add(a, uint32(bL+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_s(bM)
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bU
	cT = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cU
	cE = Fn10130(m, b+160, b+144)
	a = m.M
	if cE == 0 {
		goto a
	}
	goto d
am:
	bJ = am + 1
	bK = bm
	goto n
ak:
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	an = k + bo
	br = *(*int32)(unsafe.Add(a, uint32(an)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(an)+8))
	K = 32
an:
	L = K << 1
	if K < j<<1 {
		K = L
		goto an
	}
	ao = K + -1
	if br != 0 {
		bz = br
		goto ao
	}
	if uint32(L) < 8193 {
		goto ap
	}
	ct = Fn10019(m, L, 0)
	a = m.M
	v = ct
h:
	bu = 2147483647
	if uint32(v) < uint32(bu) {
		goto aq
	}
	O = bu
ar:
	if j < 1 {
		goto as
	}
	aq = 0
at:
	cz = *(*int32)(unsafe.Add(a, uint32(k+bs+8+aq*12)))
	bv = cz
au:
	bw = bv & ao
	bx = 1
	by = k + O + bw<<(uint(bx)%32)
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(by))))
	if cA != 0 {
		bv = bw + bx
		goto au
	}
	ar = aq + 1
	*(*uint16)(unsafe.Add(a, uint32(by))) = uint16(ar)
	if ar < j {
		aq = ar
		goto at
	}
as:
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = O
	bz = O
ao:
	bA = k + bz
	bB = e & ao
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(bA+bB<<1))))
	if bC == 0 {
		goto o
	}
	bD = bC
	bE = bB
av:
	bF = bD & 65535
	cB = *(*int32)(unsafe.Add(a, uint32(k+bs+-4+bF*12)))
	if cB == e {
		goto aw
	}
	bG = 1
	bH = (bE + bG) & ao
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(bA+bH<<(uint(bG)%32)))))
	if bI == 0 {
		goto o
	}
	bD = bI
	bE = bH
	goto av
p:
	if as == 0 {
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, _consts[127]))
	bJ = as
	bK = cC
	goto n
ap:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(L)>>3))+uint32(_consts[128]))))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(bt<<1)+uint32(_consts[129]))))
	ap = bt * 12
	l = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[130])))
	cu = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[131])))
	if uint32(cu) <= uint32(l) {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[130]))) = l + N
	cv = 0
	cw = *(*int32)(unsafe.Add(a, _consts[132]))
	cx = 254
	*(*uint8)(unsafe.Add(a, uint32(cw+int32(uint32(l)>>4)))) = uint8(cx)
	if N == cv {
		v = l
		goto h
	}
	base.MemoryFill(m, k+l, int32(0), N)
	v = l
	goto h
ax:
	cy = Fn10019(m, N, 0)
	a = m.M
	v = cy
	goto h
aq:
	O = v
	goto ar
o:
	as = 0
	goto p
aw:
	as = bF
	goto p
M:
	bN = -2147483648
	goto N
O:
	bO = 0
	goto P
}
func Fn9851(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var fk, b, aF, fl, fm, bL, bM, aG, fn, fo, aH, bN, J, aI, aJ, bO int32
	var bP, aK, as, aL, fp, fq, bQ, bR, aM, fr, fs, aN, bS, K, aO, aP int32
	var bT, bU, bV, L, aQ, ft, fu, bW, bX, aR, fv, fw, aS, bY, N, aT int32
	var aU, bZ, b0, b1, aV, fx, fy, b2, b3, aW, fz, fA, aX, b4, O, aY int32
	var aZ, b5, b6, a0, a1, fB, fC, b7, b8, a2, fD, fE, a3, b9, P, a4 int32
	var a5, ca, cb, a6, cc, cd, ce, cf, a7, a8, a9, q, h, B, at, x int32
	var cg, ch, ci, z, cj, fF, Q, ck, cl, cm, cn, ba, fG, R, co, fH int32
	var cp, S, T, U, bb, bc, bd, be, bf, fI, fJ, cq, cr, bg, fK, fL int32
	var bh, cs, V, bi, bj, ct, cu, bk, fM, fN, fO, cv, fP, W, cw, cx int32
	var cy, cz, C, fQ, fR, fS, fT, cA, fU, X, cB, cC, fV, Y, cD, cE int32
	var cF, cG, cH, cI, fW, cJ, Z, cK, cL, cM, cN, cO, D, au, cP, fX int32
	var fY, cQ, aa, cR, cS, bl, cT, cU, cV, av, cW, fZ, ab, cX, cY, cZ int32
	var c0, c1, i, c2, c3, c4, c5, ac, f0, ad, c6, c7, f1, ae, c8, c9 int32
	var da, db, dc, dd, de, df, dg, dh, E, di, bm, bn, f2, af, dj, dk int32
	var f3, dl, ag, dm, f4, dn, ah, do, f5, dp, ai, dq, dr, ds, dt, du int32
	var F, dv, dw, j, f6, c, dx, dy, dz, dA, aj, dB, f7, ak, dC, dD int32
	var dE, dF int32
	var f8, bo, dG, dH, dI, dJ, f9, bp, dK, dL, dM, dN, ga, bq, dO, dP int64
	var dQ, dR, gb, br, dS, dT, dU, dV, dW, gc, bs, dX, dY, dZ, d0, d1 int64
	var bt, aw, ax, r, l, n, s, d, d2, d3, gd, d4, ge, d5, d6, gf int64
	var gg, d7, d8, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, al int64
	var am, an, ao, bu, bv, bw, bx, by, bz, gu, bA, d9, ea, eb, ec, gv int64
	var ed, t, ee, gw, gx, ay, az, gy, gz, ef, eg, eh, ei, ej, ek, el int64
	var em, en, eo, gA, ep, eq, gB, bB, er, u, es, gC, gD, aA, aB, gE int64
	var gF, et, aC, eu, ev, gG, ew, gH, ex, ey, gI, gJ, ez, eA, gK, gL int64
	var gM, gN, o, g, eB, gO, gP, G, A, bC, eC, eD, gQ, eE, gR, eF int64
	var gS, gT, eG, eH, eI, y, p, bD, eJ, eK, eL, gU, eM, gV, eN, eO int64
	var eP, gW, gX, eQ, v, eR, gY, gZ, aD, aE, eS, eT, g0, eU, g1, eV int64
	var eW, g2, eX, g3, g4, bE, bF, bG, bH, e, bI, eY, eZ, e0, g5, g6 int64
	var e1, e2, g7, g8, g9, ha, hb, hc, e3, e4, hd, he, hf, hg, hh, hi int64
	var hj, hk, hl, hm, w, k, f, bJ, e5, e6, e7, e8, hn, ho, e9, fa int64
	var hp, hq, ap, aq, hr, hs, ht, hu, fb, fc, hv, fd, hw, fe, ff, hx int64
	var hy, fg, fh, hz, hA, hB, hC, H, I int64
	var bK, fi, fj, ar float64
	fk = m.G0
	b = fk - 416
	m.G0 = b
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if aF == fl {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aF + 1
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	aK = fm
D:
	as = 0
	switch aK + -46 {
	case 0:
		b1 = as
		goto l
	default:
		a7 = aK
		a8 = as
		a9 = as
		bt = 0
	case 2:
		goto E
	}
m:
	aw = 0
	q = a7
	h = as
	B = a8
	at = a9
	ax = bt
	r = 4611404543450677248
	l = aw
	n = aw
	s = aw
	x = 0
	d = aw
n:
	cg = q + -48
	if uint32(cg) < 10 {
		ci = q
		goto o
	}
	ch = q | 32
	if q == 46 {
		goto F
	}
	if 5 < uint32(ch+-97) {
		goto p
	}
F:
	if q != 46 {
		ci = ch
		goto o
	}
	if B != 0 {
		goto p
	}
	bb = h
	bc = 1
	bd = at
	bu = d
	bv = r
	bw = l
	bx = n
	by = s
	be = x
	bz = d
G:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if bf == fI {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bf + 1
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	q = fJ
	h = bb
	B = bc
	at = bd
	ax = bu
	r = bv
	l = bw
	n = bx
	s = by
	x = be
	d = bz
	goto n
C:
	f8 = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	bo = f8 + base.I64_extend_i32_s(bL-bM)
	dG = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if dG == 0 {
		goto I
	}
	if dG <= bo {
		aH = bL
		bN = bM
		goto J
	}
I:
	aG = Fn9845(m, l1)
	a = m.M
	if -1 < aG {
		goto K
	}
	fn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	aH = fn
	bN = fo
J:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = aH
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = bo + base.I64_extend_i32_s(bN-aH)
	bP = -1
L:
	aK = bP
	goto D
K:
	dH = bo + 1
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dI = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if dI == 0 {
		aJ = aI
		goto q
	}
	dJ = dI - dH
	if base.I64_extend_i32_s(aI-J) <= dJ {
		aJ = aI
		goto q
	}
	aJ = J + base.I32_wrap_i64(dJ)
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = aJ
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = dH + base.I64_extend_i32_s(bO-J)
	if uint32(bO) < uint32(J) {
		goto M
	}
	*(*uint8)(unsafe.Add(a, uint32(J+-1))) = uint8(aG)
M:
	bP = aG
	goto L
r:
	a7 = cd
	a8 = ce
	a9 = cf
	bt = 0
	goto m
l:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if aV == fx {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aV + 1
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	a0 = fy
O:
	if a0 == 48 {
		goto P
	}
	cd = a0
	ce = 1
	cf = b1
	goto r
E:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if aL == fp {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aL + 1
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	bV = fq
R:
	L = bV
s:
	if L == 48 {
		goto S
	}
	if L != 46 {
		goto T
	}
	b1 = 1
	goto l
Q:
	f9 = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	bp = f9 + base.I64_extend_i32_s(bQ-bR)
	dK = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if dK == 0 {
		goto U
	}
	if dK <= bp {
		aN = bQ
		bS = bR
		goto V
	}
U:
	aM = Fn9845(m, l1)
	a = m.M
	if -1 < aM {
		goto W
	}
	fr = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	aN = fr
	bS = fs
V:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = aN
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = bp + base.I64_extend_i32_s(bS-aN)
	bU = -1
X:
	bV = bU
	goto R
W:
	dL = bp + 1
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dM = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if dM == 0 {
		aP = aO
		goto t
	}
	dN = dM - dL
	if base.I64_extend_i32_s(aO-K) <= dN {
		aP = aO
		goto t
	}
	aP = K + base.I32_wrap_i64(dN)
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = aP
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = dL + base.I64_extend_i32_s(bT-K)
	if uint32(bT) < uint32(K) {
		goto Y
	}
	*(*uint8)(unsafe.Add(a, uint32(K+-1))) = uint8(aM)
Y:
	bU = aM
	goto X
T:
	cd = L
	ce = 0
	cf = 1
	goto r
S:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if aQ != ft {
		*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aQ + 1
		fu = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
		L = fu
		goto s
	}
	ga = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	bq = ga + base.I64_extend_i32_s(bW-bX)
	dO = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if dO == 0 {
		goto Z
	}
	if dO <= bq {
		aS = bW
		bY = bX
		goto aa
	}
Z:
	aR = Fn9845(m, l1)
	a = m.M
	if -1 < aR {
		goto ab
	}
	fv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	aS = fv
	bY = fw
aa:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = aS
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = bq + base.I64_extend_i32_s(bY-aS)
	b0 = -1
ac:
	L = b0
	goto s
ab:
	dP = bq + 1
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dQ = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if dQ == 0 {
		aU = aT
		goto u
	}
	dR = dQ - dP
	if base.I64_extend_i32_s(aT-N) <= dR {
		aU = aT
		goto u
	}
	aU = N + base.I32_wrap_i64(dR)
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = aU
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = dP + base.I64_extend_i32_s(bZ-N)
	if uint32(bZ) < uint32(N) {
		goto ad
	}
	*(*uint8)(unsafe.Add(a, uint32(N+-1))) = uint8(aR)
ad:
	b0 = aR
	goto ac
N:
	gb = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	br = gb + base.I64_extend_i32_s(b2-b3)
	dS = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if dS == 0 {
		goto ae
	}
	if dS <= br {
		aX = b2
		b4 = b3
		goto af
	}
ae:
	aW = Fn9845(m, l1)
	a = m.M
	if -1 < aW {
		goto ag
	}
	fz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	aX = fz
	b4 = fA
af:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = aX
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = br + base.I64_extend_i32_s(b4-aX)
	b6 = -1
ah:
	a0 = b6
	goto O
ag:
	dT = br + 1
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dU = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if dU == 0 {
		aZ = aY
		goto v
	}
	dV = dU - dT
	if base.I64_extend_i32_s(aY-O) <= dV {
		aZ = aY
		goto v
	}
	aZ = O + base.I32_wrap_i64(dV)
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = aZ
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = dT + base.I64_extend_i32_s(b5-O)
	if uint32(b5) < uint32(O) {
		goto ai
	}
	*(*uint8)(unsafe.Add(a, uint32(O+-1))) = uint8(aW)
ai:
	b6 = aW
	goto ah
P:
	dW = 0
aj:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if a1 == fB {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = a1 + 1
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	a6 = fC
al:
	d1 = dW + -1
	if a6 == 48 {
		dW = d1
		goto aj
	}
	cc = 1
	a7 = a6
	a8 = cc
	a9 = cc
	bt = d1
	goto m
ak:
	gc = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	bs = gc + base.I64_extend_i32_s(b7-b8)
	dX = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if dX == 0 {
		goto am
	}
	if dX <= bs {
		a3 = b7
		b9 = b8
		goto an
	}
am:
	a2 = Fn9845(m, l1)
	a = m.M
	if -1 < a2 {
		goto ao
	}
	fD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	a3 = fD
	b9 = fE
an:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = a3
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = bs + base.I64_extend_i32_s(b9-a3)
	cb = -1
ap:
	a6 = cb
	goto al
ao:
	dY = bs + 1
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dZ = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if dZ == 0 {
		a5 = a4
		goto w
	}
	d0 = dZ - dY
	if base.I64_extend_i32_s(a4-P) <= d0 {
		a5 = a4
		goto w
	}
	a5 = P + base.I32_wrap_i64(d0)
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = a5
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = dY + base.I64_extend_i32_s(ca-P)
	if uint32(ca) < uint32(P) {
		goto aq
	}
	*(*uint8)(unsafe.Add(a, uint32(P+-1))) = uint8(a2)
aq:
	cb = a2
	goto ap
p:
	if at != 0 {
		goto ar
	}
	gv = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if gv < 0 {
		goto as
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bk + -1
	if l5 == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bk + -2
	if B == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bk + -3
h:
	cv = b + 96
	fP = m.G0
	W = fP - 16
	m.G0 = W
	ed = base.I64_reinterpret_f64(base.F64_copysign(float64(0), base.F64_convert_i32_s(l4)))
	t = ed & 9223372036854775807
	if 9214364837600034815 < uint64(t+-4503599627370496) {
		goto at
	}
	ay = int64(uint64(t)>>4) + 4323455642275676160
	az = t << 60
i:
	*(*int64)(unsafe.Add(a, uint32(cv))) = az
	*(*int64)(unsafe.Add(a, uint32(cv)+8)) = ay | ed&int64(-9223372036854775807-1)
	m.G0 = W + 16
	gy = *(*int64)(unsafe.Add(a, uint32(b)+104))
	gz = *(*int64)(unsafe.Add(a, uint32(b)+96))
	H = gz
	I = gy
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	m.G0 = b + 416
	return
o:
	if 57 < q {
		goto au
	}
	z = cg
av:
	if 7 < d {
		goto aw
	}
	T = z + h<<4
	al = r
	am = l
	an = n
	ao = s
	U = x
e:
	bb = T
	bc = B
	bd = 1
	bu = ax
	bv = al
	bw = am
	bx = an
	by = ao
	be = U
	bz = d + 1
	goto G
au:
	z = ci + -87
	goto av
aw:
	if 29 < uint64(d) {
		goto ax
	}
	cj = b + 48
	fF = m.G0
	Q = fF - 16
	m.G0 = Q
	if z != 0 {
		goto ay
	}
	d2 = 0
	d5 = d2
	d6 = d2
az:
	*(*int64)(unsafe.Add(a, uint32(cj))) = d5
	*(*int64)(unsafe.Add(a, uint32(cj)+8)) = d6
	m.G0 = Q + 16
	Fn17967(m, b+32, s, r, 0, 4610278643543834624)
	a = m.M
	ba = 16
	gf = *(*int64)(unsafe.Add(a, uint32(b)+48))
	gg = *(*int64)(unsafe.Add(a, uint32(b)+56))
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	Fn17967(m, b+ba, gf, gg, d7, d8)
	a = m.M
	gh = *(*int64)(unsafe.Add(a, uint32(b)+16))
	gi = *(*int64)(unsafe.Add(a, uint32(b)+24))
	fG = m.G0
	R = fG - ba
	m.G0 = R
	Fn17969(m, R, gh, gi, l, n)
	a = m.M
	gj = *(*int64)(unsafe.Add(a, uint32(R)+8))
	gk = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(b))) = gk
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gj
	m.G0 = R + ba
	gl = *(*int64)(unsafe.Add(a, uint32(b)+8))
	gm = *(*int64)(unsafe.Add(a, uint32(b)))
	T = h
	al = d8
	am = gm
	an = gl
	ao = d7
	U = x
	goto e
ax:
	if z == 0 {
		T = h
		al = r
		am = l
		an = n
		ao = s
		U = x
		goto e
	}
	if x != 0 {
		T = h
		al = r
		am = l
		an = n
		ao = s
		U = x
		goto e
	}
	Fn17967(m, b+80, s, r, 0, 4611123068473966592)
	a = m.M
	co = b + 64
	gn = *(*int64)(unsafe.Add(a, uint32(b)+80))
	gp = *(*int64)(unsafe.Add(a, uint32(b)+88))
	fH = m.G0
	cp = 16
	S = fH - cp
	m.G0 = S
	Fn17969(m, S, gn, gp, l, n)
	a = m.M
	gq = *(*int64)(unsafe.Add(a, uint32(S)+8))
	gr = *(*int64)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(co))) = gr
	*(*int64)(unsafe.Add(a, uint32(co)+8)) = gq
	m.G0 = S + cp
	gs = *(*int64)(unsafe.Add(a, uint32(b)+72))
	gt = *(*int64)(unsafe.Add(a, uint32(b)+64))
	T = h
	al = r
	am = gt
	an = gs
	ao = s
	U = 1
	goto e
ay:
	ck = 31
	cl = z >> (uint(ck) % 32)
	cm = z ^ cl - cl
	d3 = 0
	cn = base.I32_clz(cm) ^ ck
	Fn17984(m, Q, base.I64_extend_i32_u(cm), d3, 112-cn)
	a = m.M
	gd = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	if z < 0 {
		goto aA
	}
	d4 = d3
aB:
	ge = *(*int64)(unsafe.Add(a, uint32(Q)))
	d5 = ge
	d6 = base.I64_extend_i32_u(cn)<<48 + (gd ^ 281474976710656) + 4611404543450677248 | d4
	goto az
aA:
	d4 = int64(-9223372036854775807 - 1)
	goto aB
H:
	gu = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	bA = gu + base.I64_extend_i32_s(cq-cr)
	d9 = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if d9 == 0 {
		goto aC
	}
	if d9 <= bA {
		bh = cq
		cs = cr
		goto aD
	}
aC:
	bg = Fn9845(m, l1)
	a = m.M
	if -1 < bg {
		goto aE
	}
	fK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	bh = fK
	cs = fL
aD:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = bh
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = bA + base.I64_extend_i32_s(cs-bh)
	cu = -1
aF:
	q = cu
	h = bb
	B = bc
	at = bd
	ax = bu
	r = bv
	l = bw
	n = bx
	s = by
	x = be
	d = bz
	goto n
aE:
	ea = bA + 1
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eb = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if eb == 0 {
		bj = bi
		goto y
	}
	ec = eb - ea
	if base.I64_extend_i32_s(bi-V) <= ec {
		bj = bi
		goto y
	}
	bj = V + base.I32_wrap_i64(ec)
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = bj
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = ea + base.I64_extend_i32_s(ct-V)
	if uint32(ct) < uint32(V) {
		goto aG
	}
	*(*uint8)(unsafe.Add(a, uint32(V+-1))) = uint8(bg)
aG:
	cu = bg
	goto aF
ar:
	if 7 < d {
		C = h
		goto z
	}
	ef = 0
	eg = (ef - d) & 7
	if base.B2i32(eg == ef) == 0 {
		goto aH
	}
	cz = h
	el = d
aI:
	if uint64(d+-1) < 7 {
		C = cz
		goto z
	}
	em = el + -8
aJ:
	en = em + 8
	if en != 0 {
		em = en
		goto aJ
	}
	C = 0
z:
	if q&-33 != 80 {
		goto aK
	}
	eo = Fn9852(m, l1, l5)
	a = m.M
	if eo != int64(-9223372036854775807-1) {
		bB = eo
		goto A
	}
	if l5 == 0 {
		goto aL
	}
	gA = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if -1 < gA {
		goto B
	}
aM:
	bB = 0
A:
	if C != 0 {
		goto aN
	}
	cA = b + 112
	fU = m.G0
	X = fU - 16
	m.G0 = X
	er = base.I64_reinterpret_f64(base.F64_copysign(float64(0), base.F64_convert_i32_s(l4)))
	u = er & 9223372036854775807
	if 9214364837600034815 < uint64(u+-4503599627370496) {
		goto aO
	}
	aA = int64(uint64(u)>>4) + 4323455642275676160
	aB = u << 60
j:
	*(*int64)(unsafe.Add(a, uint32(cA))) = aB
	*(*int64)(unsafe.Add(a, uint32(cA)+8)) = aA | er&int64(-9223372036854775807-1)
	m.G0 = X + 16
	gE = *(*int64)(unsafe.Add(a, uint32(b)+120))
	gF = *(*int64)(unsafe.Add(a, uint32(b)+112))
	H = gF
	I = gE
	goto a
x:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = 0
	fM = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	fN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = base.I64_extend_i32_s(fM - fN)
	fO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = fO
	goto h
as:
	if l5 != 0 {
		goto h
	}
	goto x
at:
	if !(uint64(t) < 9218868437227405312) {
		ay = int64(uint64(t)>>4) | 9223090561878065152
		az = t << 60
		goto i
	}
	if base.B2i32(t == 0) != 0 {
		ee = 0
		ay = ee
		az = ee
		goto i
	}
	cw = base.I32_wrap_i64(base.I64_clz(t))
	Fn17984(m, W, t, 0, cw+49)
	a = m.M
	gw = *(*int64)(unsafe.Add(a, uint32(W)+8))
	gx = *(*int64)(unsafe.Add(a, uint32(W)))
	ay = base.I64_extend_i32_u(15361-(cw+117)&127)<<48 | (gw ^ 281474976710656)
	az = gx
	goto i
aH:
	cx = h
	eh = d
	ei = eg
aP:
	ej = eh + 1
	cy = cx << 4
	ek = ei + -1
	if ek != 0 {
		cx = cy
		eh = ej
		ei = ek
		goto aP
	}
	cz = cy
	el = ej
	goto aI
B:
	fT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = fT + -1
	goto aM
aK:
	eq = 0
	gB = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if gB < eq {
		bB = eq
		goto A
	}
	goto B
aL:
	ep = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = ep
	fQ = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	fR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = base.I64_extend_i32_s(fQ - fR)
	fS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = fS
	H = ep
	I = 0
	goto a
aN:
	if B != 0 {
		goto aQ
	}
	et = d
aR:
	aC = et<<2 + bB + -32
	if aC <= base.I64_extend_i32_u(0-l3) {
		goto aS
	}
	*(*int32)(unsafe.Add(a, _consts[133])) = 68
	cC = b + 160
	fV = m.G0
	Y = fV - 16
	m.G0 = Y
	if l4 != 0 {
		goto aT
	}
	eu = 0
	ex = eu
	ey = eu
aU:
	*(*int64)(unsafe.Add(a, uint32(cC))) = ex
	*(*int64)(unsafe.Add(a, uint32(cC)+8)) = ey
	m.G0 = Y + 16
	gI = *(*int64)(unsafe.Add(a, uint32(b)+160))
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+168))
	ez = -1
	eA = 9223090561878065151
	Fn17967(m, b+144, gI, gJ, ez, eA)
	a = m.M
	gK = *(*int64)(unsafe.Add(a, uint32(b)+144))
	gL = *(*int64)(unsafe.Add(a, uint32(b)+152))
	Fn17967(m, b+128, gK, gL, ez, eA)
	a = m.M
	gM = *(*int64)(unsafe.Add(a, uint32(b)+136))
	gN = *(*int64)(unsafe.Add(a, uint32(b)+128))
	H = gN
	I = gM
	goto a
aO:
	if !(uint64(u) < 9218868437227405312) {
		aA = int64(uint64(u)>>4) | 9223090561878065152
		aB = u << 60
		goto j
	}
	if base.B2i32(u == 0) != 0 {
		es = 0
		aA = es
		aB = es
		goto j
	}
	cB = base.I32_wrap_i64(base.I64_clz(u))
	Fn17984(m, X, u, 0, cB+49)
	a = m.M
	gC = *(*int64)(unsafe.Add(a, uint32(X)+8))
	gD = *(*int64)(unsafe.Add(a, uint32(X)))
	aA = base.I64_extend_i32_u(15361-(cB+117)&127)<<48 | (gC ^ 281474976710656)
	aB = gD
	goto j
aS:
	if aC < base.I64_extend_i32_s(l3+-226) {
		goto aV
	}
	if C < 0 {
		bl = C
		y = l
		p = n
		bD = aC
		goto aW
	}
	cH = C
	o = l
	g = n
	eB = aC
aX:
	cI = b + 400
	fW = m.G0
	cJ = 16
	Z = fW - cJ
	m.G0 = Z
	Fn17969(m, Z, o, g, 0, -4611967493404098560)
	a = m.M
	gO = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	gP = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(cI))) = gP
	*(*int64)(unsafe.Add(a, uint32(cI)+8)) = gO
	m.G0 = Z + cJ
	G = 0
	A = 4611123068473966592
	bC = g & 9223372036854775807
	eC = 9223090561878065152
	if bC == eC {
		goto aY
	}
	cK = base.B2i32(uint64(eC) < uint64(bC))
aZ:
	if cK != 0 {
		D = 35128272
		goto b
	}
	if base.B2i32(G|o|(4611123068473966592|bC) == 0) == 0 {
		goto a0
	}
	D = 35128280
b:
	eD = *(*int64)(unsafe.Add(a, uint32(D)))
	if eD&4294967296 == 0 {
		goto a1
	}
	au = base.I32_wrap_i64(eD)
a2:
	cP = b + 384
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	fX = base.B2i32(-1 < au)
	if -1 < au {
		goto a3
	}
	eE = o
a4:
	gR = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if -1 < au {
		goto a5
	}
	eF = g
a6:
	fY = m.G0
	cQ = 16
	aa = fY - cQ
	m.G0 = aa
	Fn17969(m, aa, o, g, eE, eF)
	a = m.M
	gS = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	gT = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(cP))) = gT
	*(*int64)(unsafe.Add(a, uint32(cP)+8)) = gS
	m.G0 = aa + cQ
	cR = cH << 1
	cS = cR | fX
	eG = eB + -1
	eH = *(*int64)(unsafe.Add(a, uint32(b)+392))
	eI = *(*int64)(unsafe.Add(a, uint32(b)+384))
	if -1 < cR {
		cH = cS
		o = eI
		g = eH
		eB = eG
		goto aX
	}
	bl = cS
	y = eI
	p = eH
	bD = eG
aW:
	eJ = bD + base.I64_extend_i32_u(32-l3)
	cT = base.I32_wrap_i64(eJ)
	cU = 0
	if cU < cT {
		goto a7
	}
	cV = cU
a8:
	if eJ < base.I64_extend_i32_u(l2) {
		goto a9
	}
	av = l2
ba:
	if uint32(av) < 113 {
		goto bb
	}
	cW = b + 368
	fZ = m.G0
	ab = fZ - 16
	m.G0 = ab
	if l4 != 0 {
		goto bc
	}
	eK = 0
	eN = eK
	eO = eK
bd:
	*(*int64)(unsafe.Add(a, uint32(cW))) = eN
	*(*int64)(unsafe.Add(a, uint32(cW)+8)) = eO
	m.G0 = ab + 16
	eP = 0
	gW = *(*int64)(unsafe.Add(a, uint32(b)+376))
	gX = *(*int64)(unsafe.Add(a, uint32(b)+368))
	bE = eP
	bF = gW
	bG = gX
	bH = eP
be:
	dc = b + 320
	e = 0
	bI = p & 9223372036854775807
	eY = 9223090561878065152
	if bI == eY {
		goto bf
	}
	dd = base.B2i32(uint64(eY) < uint64(bI))
bg:
	if dd != 0 {
		E = 35128272
		goto c
	}
	if base.B2i32(e|y|(0|bI) == 0) == 0 {
		goto bh
	}
	E = 35128280
c:
	eZ = *(*int64)(unsafe.Add(a, uint32(E)))
	if eZ&4294967296 == 0 {
		goto bi
	}
	di = base.I32_wrap_i64(eZ)
bj:
	bm = base.B2i32(bl&1 == 0) & (base.B2i32(uint32(av) < 32) & base.B2i32(di != 0))
	bn = bl | bm
	f2 = m.G0
	af = f2 - 16
	m.G0 = af
	if bn != 0 {
		goto bk
	}
	e0 = 0
	e1 = e0
	e2 = e0
bl:
	*(*int64)(unsafe.Add(a, uint32(dc))) = e1
	*(*int64)(unsafe.Add(a, uint32(dc)+8)) = e2
	m.G0 = af + 16
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	Fn17967(m, b+304, bG, bF, g7, g8)
	a = m.M
	dk = b + 272
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	ha = *(*int64)(unsafe.Add(a, uint32(b)+312))
	f3 = m.G0
	dl = 16
	ag = f3 - dl
	m.G0 = ag
	Fn17969(m, ag, g9, ha, bE, bH)
	a = m.M
	hb = *(*int64)(unsafe.Add(a, uint32(ag)+8))
	hc = *(*int64)(unsafe.Add(a, uint32(ag)))
	*(*int64)(unsafe.Add(a, uint32(dk))) = hc
	*(*int64)(unsafe.Add(a, uint32(dk)+8)) = hb
	m.G0 = ag + dl
	if bm != 0 {
		goto bm
	}
	e3 = y
bn:
	if bm != 0 {
		goto bo
	}
	e4 = p
bp:
	Fn17967(m, b+288, bG, bF, e3, e4)
	a = m.M
	dm = b + 256
	hd = *(*int64)(unsafe.Add(a, uint32(b)+288))
	he = *(*int64)(unsafe.Add(a, uint32(b)+296))
	hf = *(*int64)(unsafe.Add(a, uint32(b)+272))
	hg = *(*int64)(unsafe.Add(a, uint32(b)+280))
	f4 = m.G0
	dn = 16
	ah = f4 - dn
	m.G0 = ah
	Fn17969(m, ah, hd, he, hf, hg)
	a = m.M
	hh = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	hi = *(*int64)(unsafe.Add(a, uint32(ah)))
	*(*int64)(unsafe.Add(a, uint32(dm))) = hi
	*(*int64)(unsafe.Add(a, uint32(dm)+8)) = hh
	m.G0 = ah + dn
	do = b + 240
	hj = *(*int64)(unsafe.Add(a, uint32(b)+256))
	hk = *(*int64)(unsafe.Add(a, uint32(b)+264))
	f5 = m.G0
	dp = 16
	ai = f5 - dp
	m.G0 = ai
	Fn17969(m, ai, hj, hk, bE, bH^int64(-9223372036854775807-1))
	a = m.M
	hl = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	hm = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(do))) = hm
	*(*int64)(unsafe.Add(a, uint32(do)+8)) = hl
	m.G0 = ai + dp
	w = *(*int64)(unsafe.Add(a, uint32(b)+240))
	k = *(*int64)(unsafe.Add(a, uint32(b)+248))
	f = 0
	bJ = k & 9223372036854775807
	e5 = 9223090561878065152
	if bJ == e5 {
		goto bq
	}
	dq = base.B2i32(uint64(e5) < uint64(bJ))
br:
	if dq != 0 {
		F = 35128272
		goto d
	}
	if base.B2i32(f|w|(0|bJ) == 0) == 0 {
		goto bs
	}
	F = 35128280
d:
	e6 = *(*int64)(unsafe.Add(a, uint32(F)))
	if e6&4294967296 == 0 {
		goto bt
	}
	dv = base.I32_wrap_i64(e6)
bu:
	if dv != 0 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, _consts[133])) = 68
bv:
	dw = b + 224
	j = base.I32_wrap_i64(bD)
	f6 = m.G0
	c = f6 - 80
	m.G0 = c
	if j < 16384 {
		goto bw
	}
	Fn17967(m, c+32, w, k, 0, 9222809086901354496)
	a = m.M
	e7 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	e8 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	if 32767 <= uint32(j) {
		goto bx
	}
	ap = e8
	aq = e7
	aj = j + -16383
f:
	Fn17967(m, c, ap, aq, 0, base.I64_extend_i32_u(aj+16383)<<48)
	a = m.M
	hr = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(dw)+8)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(dw))) = hs
	m.G0 = c + 80
	ht = *(*int64)(unsafe.Add(a, uint32(b)+232))
	hu = *(*int64)(unsafe.Add(a, uint32(b)+224))
	H = hu
	I = ht
	goto a
aQ:
	et = ax
	goto aR
aT:
	cD = 31
	cE = l4 >> (uint(cD) % 32)
	cF = l4 ^ cE - cE
	ev = 0
	cG = base.I32_clz(cF) ^ cD
	Fn17984(m, Y, base.I64_extend_i32_u(cF), ev, 112-cG)
	a = m.M
	gG = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	if l4 < 0 {
		goto by
	}
	ew = ev
bz:
	gH = *(*int64)(unsafe.Add(a, uint32(Y)))
	ex = gH
	ey = base.I64_extend_i32_u(cG)<<48 + (gG ^ 281474976710656) + 4611404543450677248 | ew
	goto aU
by:
	ew = int64(-9223372036854775807 - 1)
	goto bz
aV:
	*(*int32)(unsafe.Add(a, _consts[133])) = 68
	dB = b + 208
	f7 = m.G0
	ak = f7 - 16
	m.G0 = ak
	if l4 != 0 {
		goto bA
	}
	fb = 0
	fe = fb
	ff = fb
bB:
	*(*int64)(unsafe.Add(a, uint32(dB))) = fe
	*(*int64)(unsafe.Add(a, uint32(dB)+8)) = ff
	m.G0 = ak + 16
	hx = *(*int64)(unsafe.Add(a, uint32(b)+208))
	hy = *(*int64)(unsafe.Add(a, uint32(b)+216))
	fg = 0
	fh = 281474976710656
	Fn17967(m, b+192, hx, hy, fg, fh)
	a = m.M
	hz = *(*int64)(unsafe.Add(a, uint32(b)+192))
	hA = *(*int64)(unsafe.Add(a, uint32(b)+200))
	Fn17967(m, b+176, hz, hA, fg, fh)
	a = m.M
	hB = *(*int64)(unsafe.Add(a, uint32(b)+184))
	hC = *(*int64)(unsafe.Add(a, uint32(b)+176))
	H = hC
	I = hB
	goto a
aY:
	cK = base.B2i32(o != G)
	goto aZ
a0:
	if A&g < 0 {
		goto bC
	}
	if g == A {
		goto bD
	}
	cL = base.B2i32(g < A)
bE:
	if cL == 0 {
		goto bF
	}
	D = 35128288
	goto b
bG:
	if o^G|(g^A) == 0 {
		goto bH
	}
	cO = 35128296
bI:
	D = cO
	goto b
bF:
	if o^G|(g^A) == 0 {
		goto bJ
	}
	cN = 35128296
bK:
	D = cN
	goto b
bC:
	if g == A {
		goto bL
	}
	cM = base.B2i32(A < g)
bM:
	if cM == 0 {
		goto bG
	}
	D = 35128288
	goto b
bD:
	cL = base.B2i32(uint64(o) < uint64(G))
	goto bE
bL:
	cM = base.B2i32(uint64(G) < uint64(o))
	goto bM
bJ:
	cN = 35128280
	goto bK
bH:
	cO = 35128280
	goto bI
a1:
	au = -1
	goto a2
a3:
	eE = gQ
	goto a4
a5:
	eF = gR
	goto a6
bb:
	c1 = b + 352
	bK = float64(1)
	i = 144 - av
	if i < 1024 {
		goto bN
	}
	fi = base.F64_mul(bK, float64(8.98846567431158e+307))
	if 2047 <= uint32(i) {
		goto bO
	}
	ar = fi
	ac = i + -1023
g:
	f0 = m.G0
	ad = f0 - 16
	m.G0 = ad
	eQ = base.I64_reinterpret_f64(base.F64_mul(ar, base.F64_reinterpret_i64(base.I64_extend_i32_u(ac+1023)<<52)))
	v = eQ & 9223372036854775807
	if 9214364837600034815 < uint64(v+-4503599627370496) {
		goto bP
	}
	aD = int64(uint64(v)>>4) + 4323455642275676160
	aE = v << 60
k:
	*(*int64)(unsafe.Add(a, uint32(c1))) = aE
	*(*int64)(unsafe.Add(a, uint32(c1)+8)) = aD | eQ&int64(-9223372036854775807-1)
	m.G0 = ad + 16
	c7 = b + 336
	f1 = m.G0
	ae = f1 - 16
	m.G0 = ae
	if l4 != 0 {
		goto bQ
	}
	eS = 0
	eV = eS
	eW = eS
bR:
	*(*int64)(unsafe.Add(a, uint32(c7))) = eV
	*(*int64)(unsafe.Add(a, uint32(c7)+8)) = eW
	m.G0 = ae + 16
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	eX = *(*int64)(unsafe.Add(a, uint32(b)+344))
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	bE = g4
	bF = eX
	bG = g3
	bH = g2&9223372036854775807 | eX&int64(-9223372036854775807-1)
	goto be
a7:
	cV = cT
	goto a8
a9:
	av = cV
	goto ba
bc:
	cX = 31
	cY = l4 >> (uint(cX) % 32)
	cZ = l4 ^ cY - cY
	eL = 0
	c0 = base.I32_clz(cZ) ^ cX
	Fn17984(m, ab, base.I64_extend_i32_u(cZ), eL, 112-c0)
	a = m.M
	gU = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	if l4 < 0 {
		goto bS
	}
	eM = eL
bT:
	gV = *(*int64)(unsafe.Add(a, uint32(ab)))
	eN = gV
	eO = base.I64_extend_i32_u(c0)<<48 + (gU ^ 281474976710656) + 4611404543450677248 | eM
	goto bd
bS:
	eM = int64(-9223372036854775807 - 1)
	goto bT
bN:
	if -1023 < i {
		ar = bK
		ac = i
		goto g
	}
	fj = base.F64_mul(bK, float64(2.004168360008973e-292))
	if uint32(i) <= 4294965304 {
		goto bU
	}
	ar = fj
	ac = i + 969
	goto g
bO:
	c2 = 3069
	if uint32(i) < uint32(c2) {
		goto bV
	}
	c3 = c2
bW:
	ar = base.F64_mul(fi, float64(8.98846567431158e+307))
	ac = c3 + -2046
	goto g
bV:
	c3 = i
	goto bW
bU:
	c4 = -2960
	if uint32(c4) < uint32(i) {
		goto bX
	}
	c5 = c4
bY:
	ar = base.F64_mul(fj, float64(2.004168360008973e-292))
	ac = c5 + 1938
	goto g
bX:
	c5 = i
	goto bY
bP:
	if !(uint64(v) < 9218868437227405312) {
		aD = int64(uint64(v)>>4) | 9223090561878065152
		aE = v << 60
		goto k
	}
	if base.B2i32(v == 0) != 0 {
		eR = 0
		aD = eR
		aE = eR
		goto k
	}
	c6 = base.I32_wrap_i64(base.I64_clz(v))
	Fn17984(m, ad, v, 0, c6+49)
	a = m.M
	gY = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	gZ = *(*int64)(unsafe.Add(a, uint32(ad)))
	aD = base.I64_extend_i32_u(15361-(c6+117)&127)<<48 | (gY ^ 281474976710656)
	aE = gZ
	goto k
bQ:
	c8 = 31
	c9 = l4 >> (uint(c8) % 32)
	da = l4 ^ c9 - c9
	eT = 0
	db = base.I32_clz(da) ^ c8
	Fn17984(m, ae, base.I64_extend_i32_u(da), eT, 112-db)
	a = m.M
	g0 = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	if l4 < 0 {
		goto bZ
	}
	eU = eT
b0:
	g1 = *(*int64)(unsafe.Add(a, uint32(ae)))
	eV = g1
	eW = base.I64_extend_i32_u(db)<<48 + (g0 ^ 281474976710656) + 4611404543450677248 | eU
	goto bR
bZ:
	eU = int64(-9223372036854775807 - 1)
	goto b0
bf:
	dd = base.B2i32(y != e)
	goto bg
bh:
	if e&p < 0 {
		goto b1
	}
	if p == e {
		goto b2
	}
	de = base.B2i32(p < e)
b3:
	if de == 0 {
		goto b4
	}
	E = 35128288
	goto c
b5:
	if y^e|(p^e) == 0 {
		goto b6
	}
	dh = 35128296
b7:
	E = dh
	goto c
b4:
	if y^e|(p^e) == 0 {
		goto b8
	}
	dg = 35128296
b9:
	E = dg
	goto c
b1:
	if p == e {
		goto ca
	}
	df = base.B2i32(e < p)
cb:
	if df == 0 {
		goto b5
	}
	E = 35128288
	goto c
b2:
	de = base.B2i32(uint64(y) < uint64(e))
	goto b3
ca:
	df = base.B2i32(uint64(e) < uint64(y))
	goto cb
b8:
	dg = 35128280
	goto b9
b6:
	dh = 35128280
	goto b7
bi:
	di = 1
	goto bj
bk:
	dj = base.I32_clz(bn) ^ 31
	Fn17984(m, af, base.I64_extend_i32_u(bn), 0, 112-dj)
	a = m.M
	g5 = *(*int64)(unsafe.Add(a, uint32(af)+8))
	g6 = *(*int64)(unsafe.Add(a, uint32(af)))
	e1 = g6
	e2 = base.I64_extend_i32_u(dj)<<48 + (g5 ^ 281474976710656) + 4611404543450677248
	goto bl
bm:
	e3 = 0
	goto bn
bo:
	e4 = 0
	goto bp
bq:
	dq = base.B2i32(w != f)
	goto br
bs:
	if f&k < 0 {
		goto cc
	}
	if k == f {
		goto cd
	}
	dr = base.B2i32(k < f)
ce:
	if dr == 0 {
		goto cf
	}
	F = 35128288
	goto d
cg:
	if w^f|(k^f) == 0 {
		goto ch
	}
	du = 35128296
ci:
	F = du
	goto d
cf:
	if w^f|(k^f) == 0 {
		goto cj
	}
	dt = 35128296
ck:
	F = dt
	goto d
cc:
	if k == f {
		goto cl
	}
	ds = base.B2i32(f < k)
cm:
	if ds == 0 {
		goto cg
	}
	F = 35128288
	goto d
cd:
	dr = base.B2i32(uint64(w) < uint64(f))
	goto ce
cl:
	ds = base.B2i32(uint64(f) < uint64(w))
	goto cm
cj:
	dt = 35128280
	goto ck
ch:
	du = 35128280
	goto ci
bt:
	dv = 1
	goto bu
bw:
	if -16383 < j {
		ap = w
		aq = k
		aj = j
		goto f
	}
	Fn17967(m, c+64, w, k, 0, 32088147345014784)
	a = m.M
	e9 = *(*int64)(unsafe.Add(a, uint32(c)+72))
	fa = *(*int64)(unsafe.Add(a, uint32(c)+64))
	if uint32(j) <= 4294934644 {
		goto cn
	}
	ap = fa
	aq = e9
	aj = j + 16269
	goto f
bx:
	Fn17967(m, c+16, e8, e7, 0, 9222809086901354496)
	a = m.M
	dx = 49149
	if uint32(j) < uint32(dx) {
		goto co
	}
	dy = dx
cp:
	hn = *(*int64)(unsafe.Add(a, uint32(c)+24))
	ho = *(*int64)(unsafe.Add(a, uint32(c)+16))
	ap = ho
	aq = hn
	aj = dy + -32766
	goto f
co:
	dy = j
	goto cp
cn:
	Fn17967(m, c+48, fa, e9, 0, 32088147345014784)
	a = m.M
	dz = -48920
	if uint32(dz) < uint32(j) {
		goto cq
	}
	dA = dz
cr:
	hp = *(*int64)(unsafe.Add(a, uint32(c)+56))
	hq = *(*int64)(unsafe.Add(a, uint32(c)+48))
	ap = hq
	aq = hp
	aj = dA + 32538
	goto f
cq:
	dA = j
	goto cr
bA:
	dC = 31
	dD = l4 >> (uint(dC) % 32)
	dE = l4 ^ dD - dD
	fc = 0
	dF = base.I32_clz(dE) ^ dC
	Fn17984(m, ak, base.I64_extend_i32_u(dE), fc, 112-dF)
	a = m.M
	hv = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	if l4 < 0 {
		goto cs
	}
	fd = fc
ct:
	hw = *(*int64)(unsafe.Add(a, uint32(ak)))
	fe = hw
	ff = base.I64_extend_i32_u(dF)<<48 + (hv ^ 281474976710656) + 4611404543450677248 | fd
	goto bB
cs:
	fd = int64(-9223372036854775807 - 1)
	goto ct
}
